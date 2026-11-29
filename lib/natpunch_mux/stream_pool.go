package natpunch_mux

import (
	"errors"
	"net"
	"sync"
	"sync/atomic"
	"time"
)

// 流池：提前建好一批 mux 流并停在「已 ack、还没写 link」的状态。
//
// 为什么这样能省一次往返：客户端 Accept 之后会阻塞在 GetLinkInfo 等 link，
// 所以提前建好的流 = 一个现成的池位。公网连接到来时服务端直接从池里取一条、
// 立刻写 link，省掉「下发建流 → 等 ack」这一整个公网 RTT。
//
// 设计要点（与 docs/stream-pool.md 一致）：
//   - 补池必须是**串行**的：并发补池会在毫秒级叠出几十个 muxNewConn，
//     打满 writeQueue 会关闭整个 mux（既有行为）。
//   - Lease 必须**非阻塞**：池空就直接返回 false，调用方退回原来的 NewConn 路径，
//     保证最坏情况下的延迟不变差。
//   - 流被取走就离开池，不归还；靠补池恢复水位。
//   - idle 流超过 ttl 未使用要回收：中间设备可能已经悄悄掐断了半开连接，
//     留着它只会让命中变成「写进去没反应」。
const (
	poolFillBatchMax   = 32               // 单次补池最多建几条（缺多少补多少，最多这么多）
	poolFillTimeout    = 10 * time.Second // 一批 ack 的等待上限
	poolFillBackoffMin = 2 * time.Second  // 补池失败后的初始退避
	poolFillBackoffMax = 30 * time.Second // 退避上限
	poolCloseWait      = 3 * time.Second  // Close 等后台协程退出的上限
)

// poolReapInterval 定义成变量是为了测试能把它调小（默认 30s 对单测太慢）。
var poolReapInterval = 30 * time.Second

type pooledConn struct {
	conn net.Conn
	at   time.Time
}

// StreamPool 每个客户端一条，生命周期跟随 mux。
type StreamPool struct {
	mux  *Mux
	size int
	ttl  time.Duration

	idle chan pooledConn
	wake chan struct{}
	done chan struct{}

	closeOnce sync.Once
	wg        sync.WaitGroup

	hit     atomic.Uint64
	miss    atomic.Uint64
	fill    atomic.Uint64
	fillErr atomic.Uint64
	expire  atomic.Uint64
}

// NewStreamPool 创建流池。size <= 0 或 mux 为空时返回 nil，调用方据此走旧路径。
func NewStreamPool(mux *Mux, size int, ttl time.Duration) *StreamPool {
	if mux == nil || size <= 0 {
		return nil
	}
	if ttl <= 0 {
		ttl = 300 * time.Second
	}
	return &StreamPool{
		mux:  mux,
		size: size,
		ttl:  ttl,
		idle: make(chan pooledConn, size),
		wake: make(chan struct{}, 1),
		done: make(chan struct{}),
	}
}

// Start 起补池与回收两个 goroutine。重复调用无副作用。
func (p *StreamPool) Start() {
	if p == nil {
		return
	}
	p.wg.Add(2)
	go p.fillLoop()
	go p.reapLoop()
}

// Lease 非阻塞取一条已就绪的流。
// 返回 false 时调用方应退回 NewConn()，不要等待。
func (p *StreamPool) Lease() (net.Conn, bool) {
	if p == nil {
		return nil, false
	}
	select {
	case <-p.done:
		return nil, false
	default:
	}
	select {
	case pc := <-p.idle:
		p.hit.Add(1)
		p.wakeUp()
		return pc.conn, true
	default:
		p.miss.Add(1)
		p.wakeUp()
		return nil, false
	}
}

// Close 停掉补池、关闭池内所有流。可重复调用。
//
// 不无限期等待后台协程：补池可能正卡在一次 NewConnBatch 的 ack 等待上（最多 10s），
// 而调用方（客户端断线/重连）此时应该尽快往下走。这里最多等 poolCloseWait，
// 剩下的协程会在 batch 自身超时后自行退出。
func (p *StreamPool) Close() {
	if p == nil {
		return
	}
	p.closeOnce.Do(func() {
		close(p.done)
	})
	// 反复 Close 时也要把新落进池里的流关掉，所以 drain 放在 once 外面
	for {
		select {
		case pc := <-p.idle:
			_ = pc.conn.Close()
		default:
			exited := make(chan struct{})
			go func() {
				p.wg.Wait()
				close(exited)
			}()
			select {
			case <-exited:
			case <-time.After(poolCloseWait):
			}
			return
		}
	}
}

// ---- 观测 ----

func (p *StreamPool) Idle() int {
	if p == nil {
		return 0
	}
	return len(p.idle)
}

func (p *StreamPool) Size() int {
	if p == nil {
		return 0
	}
	return p.size
}

func (p *StreamPool) Hits() uint64 {
	if p == nil {
		return 0
	}
	return p.hit.Load()
}

func (p *StreamPool) Misses() uint64 {
	if p == nil {
		return 0
	}
	return p.miss.Load()
}

func (p *StreamPool) Fills() uint64 {
	if p == nil {
		return 0
	}
	return p.fill.Load()
}

func (p *StreamPool) FillErrs() uint64 {
	if p == nil {
		return 0
	}
	return p.fillErr.Load()
}

func (p *StreamPool) Expired() uint64 {
	if p == nil {
		return 0
	}
	return p.expire.Load()
}

// HitRatio 返回命中率（0~1）。无请求时返回 0。
func (p *StreamPool) HitRatio() float64 {
	if p == nil {
		return 0
	}
	h, m := p.hit.Load(), p.miss.Load()
	if h+m == 0 {
		return 0
	}
	return float64(h) / float64(h+m)
}

func (p *StreamPool) wakeUp() {
	select {
	case p.wake <- struct{}{}:
	default:
	}
}

// fillLoop 串行补池。
func (p *StreamPool) fillLoop() {
	defer p.wg.Done()
	var backoff time.Duration
	for {
		select {
		case <-p.done:
			return
		default:
		}

		deficit := p.size - len(p.idle)
		if deficit <= 0 {
			select {
			case <-p.wake:
			case <-p.done:
				return
			}
			continue
		}

		if backoff > 0 {
			select {
			case <-time.After(backoff):
			case <-p.done:
				return
			}
		}

		// 缺多少补多少（上限 poolFillBatchMax）：并发高时池会被一次打空，
		// 固定每批 8 条会让补池追不上消耗，表现为「命中率低、P95 变差」。
		n := deficit
		if n > poolFillBatchMax {
			n = poolFillBatchMax
		}
		if n > MaxBatchSize {
			// NewConnBatch 内部会把 n 截断到 MaxBatchSize，截断后 n 与实际条数不符，
			// 会多记失败，所以这里先对齐
			n = MaxBatchSize
		}
		conns, err := p.mux.NewConnBatch(n, poolFillTimeout)
		if err != nil {
			if errors.Is(err, ErrMuxClosed) {
				// mux 没了，补池没有意义；等 Close 或由上层重建池
				return
			}
			p.fillErr.Add(poolFillFailures(n, 0))
			switch {
			case backoff == 0:
				backoff = poolFillBackoffMin
			case backoff < poolFillBackoffMax:
				backoff *= 2
				if backoff > poolFillBackoffMax {
					backoff = poolFillBackoffMax
				}
			}
			continue
		}
		backoff = 0
		p.fillErr.Add(poolFillFailures(n, len(conns)))
		p.stash(conns)
	}
}

// poolFillFailures 返回这批补池里真正失败的条数。
// 整批失败传 got=0；部分成功传实际拿到的条数。
func poolFillFailures(n, got int) uint64 {
	if n > got {
		return uint64(n - got)
	}
	return 0
}

// stash 把新建的流放进池；池已满或已关闭时关掉多余的流。
func (p *StreamPool) stash(conns []net.Conn) {
	for _, c := range conns {
		select {
		case <-p.done:
			_ = c.Close()
			continue
		default:
		}
		select {
		case p.idle <- pooledConn{conn: c, at: time.Now()}:
			p.fill.Add(1)
		default:
			// 池满了：可能是 Lease 与补池并发导致的短暂超额，直接丢弃这条
			_ = c.Close()
		}
	}
}

// reapLoop 周期性回收超时的 idle 流。
func (p *StreamPool) reapLoop() {
	defer p.wg.Done()
	ticker := time.NewTicker(poolReapInterval)
	defer ticker.Stop()
	for {
		select {
		case <-p.done:
			return
		case <-ticker.C:
			p.reapOnce()
		}
	}
}

func (p *StreamPool) reapOnce() {
	if p == nil {
		return
	}
	n := len(p.idle)
	if n == 0 {
		return
	}
	now := time.Now()
	keep := make([]pooledConn, 0, n)
	drained := 0
	for drained < n {
		select {
		case pc := <-p.idle:
			drained++
			if now.Sub(pc.at) > p.ttl {
				_ = pc.conn.Close()
				p.expire.Add(1)
				continue
			}
			keep = append(keep, pc)
		default:
			drained = n // 池已被取空
		}
	}
	for _, pc := range keep {
		select {
		case p.idle <- pc:
		default:
			_ = pc.conn.Close()
		}
	}
	// 无条件唤醒补池：reap 只是回收过期的，池子缺多少由 fillLoop 自己算 deficit。
	// 原来只在剩余低于 low 时才补，部分过期时池会一直停在 size 以下，直到下一条真实连接才补。
	p.wakeUp()
}
