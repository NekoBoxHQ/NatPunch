package natpunch_mux

import (
	"errors"
	"net"
	"time"
)

// 批量建流：把「N 次建流」压成「1 次往返」。
//
// 背景（见 docs/stream-pool.md）：
//   - 现在每来一条公网连接，服务端都要 NewConn() —— 发 muxNewConn，再等对端 ack，
//     一次完整往返。短连接密集的场景（网页、API）里，这段延迟就是「卡一下」。
//   - 对端（客户端）Accept 之后会阻塞在 GetLinkInfo 等 link，所以**提前建好、先不写 link
//     的流天然就是一个池位**，不需要任何新消息。
//
// 因此这里只新增三个 API，不新增任何 mux 消息类型：
//   - NewConnAsync  只发 muxNewConn，不等 ack
//   - WaitConnReady 等待某条流的 ack（复用 conn 上已有的两个 chan）
//   - NewConnBatch  连发 n 个 muxNewConn，再统一等 ack —— 关键在于「先全部发出」，
//     这 n 个包在 writeQueue 里连续出队，共用一次网络往返。
//
// 并发约束：
//   - 批量大小必须设上限。一次塞太多包会打满 writeQueue（mux_write_queue_max），
//     而 sendInfo 在队列满时**会关闭整个 mux**（既有行为，见 mux.go），
//     一个补池动作把整条隧道关掉是不可接受的。
//   - 调用方（流池）还要保证补池是串行的，否则多路并发批量会在毫秒级叠出几十个包。

// MaxBatchSize 单次批量建流的上限。
const MaxBatchSize = 32

var (
	ErrMuxClosed        = errors.New("the mux has closed")
	ErrNilStream        = errors.New("nil stream")
	ErrStreamAckTimeout = errors.New("wait stream ack timeout")
	ErrStreamRefused    = errors.New("peer refused the stream")
)

// NewConnAsync 只发送建流请求，不等待对端确认。
//
// 调用方拿到 *conn 之后必须二选一：
//   - WaitConnReady 等它变成可用
//   - Close 掉它（对端会收到 muxConnClose）
//
// 否则会留下一条「对端 Accept 了但永远没人用」的流。
func (s *Mux) NewConnAsync() (*conn, error) {
	if s == nil || s.isClose.Load() {
		return nil, ErrMuxClosed
	}
	c := NewConn(s.getId(), s)
	s.connMap.Set(c.connId, c)
	s.sendInfo(muxNewConn, c.connId, nil)
	// sendInfo 在 mux 已关闭时直接 return（不报错），这里补一次状态检查，
	// 避免调用方拿到一条永远不会被 ack 的流。
	if s.isClose.Load() {
		s.connMap.Delete(c.connId)
		return nil, ErrMuxClosed
	}
	return c, nil
}

// WaitConnReady 等待对端确认这条流。
//
// 对端在把流交给 Accept() 的同时发 muxNewConnOk（见 mux.go 的 newConnQueue 消费循环），
// 所以「ack 到达」等价于「客户端已经有人接手这条流」。
// 超时或失败时这条流会被关闭，不会残留在 connMap 里。
func (s *Mux) WaitConnReady(c *conn, timeout time.Duration) error {
	if c == nil {
		return ErrNilStream
	}
	if c.isClose.Load() {
		return ErrStreamRefused
	}
	if timeout <= 0 {
		timeout = time.Millisecond
	}
	timer := time.NewTimer(timeout)
	defer timer.Stop()
	select {
	case <-c.connStatusOkCh:
		return nil
	case <-c.connStatusFailCh:
		_ = c.Close()
		return ErrStreamRefused
	case <-timer.C:
		_ = c.Close()
		return ErrStreamAckTimeout
	case <-s.done:
		_ = c.Close()
		return ErrMuxClosed
	}
}

// NewConnBatch 一次请求 n 条流，返回其中成功建立的部分。
//
// 语义：
//   - n <= 0 返回错误；n > MaxBatchSize 会被截断到 MaxBatchSize
//   - 只要有一条成功就返回 (conns, nil)，调用方自己按 len(conns) 记指标
//   - 一条都没成功才返回 error
//   - 失败的流一律 Close，避免对端挂着「Accept 了但没人用」的空流
//
// 返回的是 net.Conn 而不是 *conn：流池需要把元素存进容器对外暴露，
// *conn 是包内未导出类型，只能由本包内部持有。
func (s *Mux) NewConnBatch(n int, timeout time.Duration) ([]net.Conn, error) {
	if n <= 0 {
		return nil, errors.New("batch size must be positive")
	}
	if n > MaxBatchSize {
		n = MaxBatchSize
	}
	if s == nil || s.isClose.Load() {
		return nil, ErrMuxClosed
	}

	// 第一步：全部发出去（共用一次往返的关键）
	pending := make([]*conn, 0, n)
	for i := 0; i < n; i++ {
		c, err := s.NewConnAsync()
		if err != nil {
			for _, pc := range pending {
				_ = pc.Close()
			}
			return nil, err
		}
		pending = append(pending, c)
	}

	// 第二步：统一等 ack，共享同一个 deadline
	deadline := time.Now().Add(timeout)
	ready := make([]net.Conn, 0, len(pending))
	var firstErr error
	for _, c := range pending {
		remain := time.Until(deadline)
		if err := s.WaitConnReady(c, remain); err != nil {
			if firstErr == nil {
				firstErr = err
			}
			continue
		}
		ready = append(ready, c)
	}
	if len(ready) == 0 {
		if firstErr == nil {
			firstErr = ErrStreamAckTimeout
		}
		return nil, firstErr
	}
	return ready, nil
}
