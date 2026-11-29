package natpunch_mux

import (
	"net"
	"testing"
	"time"
)

// keepAccept 在 b 侧持续 Accept，直到 mux 关闭。
// 对端只有 Accept 之后才会回 ack，所以补池能不能成功取决于它。
func keepAccept(mux *Mux, buf int) <-chan net.Conn {
	ch := make(chan net.Conn, buf)
	go func() {
		for {
			c, err := mux.Accept()
			if err != nil {
				return
			}
			select {
			case ch <- c:
			default:
				_ = c.Close() // 测试里不关心的多余流
			}
		}
	}()
	return ch
}

func waitFor(t *testing.T, timeout time.Duration, what string, cond func() bool) {
	t.Helper()
	deadline := time.Now().Add(timeout)
	for time.Now().Before(deadline) {
		if cond() {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatalf("等待超时：%s", what)
}

func TestStreamPoolFillsAndRefills(t *testing.T) {
	muxA, muxB := newMuxPair(t)
	keepAccept(muxB, 64)

	p := NewStreamPool(muxA, 4, time.Hour)
	if p == nil {
		t.Fatal("NewStreamPool 返回 nil")
	}
	p.Start()
	defer p.Close()

	waitFor(t, 5*time.Second, "池被填满到 4", func() bool { return p.Idle() == 4 })

	c, ok := p.Lease()
	if !ok {
		t.Fatal("池已满时 Lease 应该命中")
	}
	defer c.Close()
	if p.Hits() != 1 {
		t.Fatalf("Hits = %d，期望 1", p.Hits())
	}

	// 取走一条后应自动补回满水位
	waitFor(t, 5*time.Second, "取走后补回 4", func() bool { return p.Idle() == 4 })
}

func TestStreamPoolLeaseMissWhenEmpty(t *testing.T) {
	muxA, _ := newMuxPair(t)
	p := NewStreamPool(muxA, 2, time.Hour)
	// 刻意不 Start：池永远是空的

	if _, ok := p.Lease(); ok {
		t.Fatal("空池 Lease 不应该命中")
	}
	if p.Misses() != 1 {
		t.Fatalf("Misses = %d，期望 1", p.Misses())
	}
	if ratio := p.HitRatio(); ratio != 0 {
		t.Fatalf("HitRatio = %v，期望 0", ratio)
	}
}

func TestStreamPoolExpiresIdleStreams(t *testing.T) {
	old := poolReapInterval
	poolReapInterval = 10 * time.Millisecond
	defer func() { poolReapInterval = old }()

	muxA, muxB := newMuxPair(t)
	keepAccept(muxB, 64)

	p := NewStreamPool(muxA, 2, 50*time.Millisecond)
	p.Start()
	defer p.Close()

	waitFor(t, 5*time.Second, "池被填满到 2", func() bool { return p.Idle() == 2 })
	waitFor(t, 5*time.Second, "出现过期回收", func() bool { return p.Expired() > 0 })
}

func TestStreamPoolCloseReleasesEverything(t *testing.T) {
	muxA, muxB := newMuxPair(t)
	keepAccept(muxB, 64)

	p := NewStreamPool(muxA, 3, time.Hour)
	p.Start()
	waitFor(t, 5*time.Second, "池被填满到 3", func() bool { return p.Idle() == 3 })

	p.Close()
	if got := p.Idle(); got != 0 {
		t.Fatalf("Close 之后池内还有 %d 条", got)
	}
	if _, ok := p.Lease(); ok {
		t.Fatal("Close 之后 Lease 不应该命中")
	}
	p.Close() // 重复 Close 不能 panic
}

func TestNewStreamPoolDisabled(t *testing.T) {
	muxA, _ := newMuxPair(t)
	if p := NewStreamPool(muxA, 0, time.Hour); p != nil {
		t.Fatal("size=0 应返回 nil")
	}
	if p := NewStreamPool(nil, 8, time.Hour); p != nil {
		t.Fatal("mux 为 nil 应返回 nil")
	}

	// nil 池上的方法必须安全
	var p *StreamPool
	if _, ok := p.Lease(); ok {
		t.Fatal("nil 池 Lease 应返回 false")
	}
	p.Close()
	p.Start()
	if p.Idle() != 0 || p.Size() != 0 || p.HitRatio() != 0 {
		t.Fatal("nil 池的观测方法应返回零值")
	}
}

func TestPoolFillFailures(t *testing.T) {
	cases := []struct {
		n, got int
		want   uint64
	}{
		{8, 8, 0},
		{8, 6, 2},
		{8, 0, 8},
		{0, 0, 0},
		{3, 5, 0},
	}
	for _, c := range cases {
		if got := poolFillFailures(c.n, c.got); got != c.want {
			t.Fatalf("n=%d got=%d: 期望 %d，实际 %d", c.n, c.got, c.want, got)
		}
	}
}
