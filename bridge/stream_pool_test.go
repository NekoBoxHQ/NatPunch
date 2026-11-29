package bridge

import (
	"net"
	"sync"
	"testing"
	"time"

	"github.com/NekoBoxHQ/NatPunch/lib/conn"
	natpunch_mux "github.com/NekoBoxHQ/NatPunch/lib/natpunch_mux"
)

// 建一对 Mux（net.Pipe 上），返回服务端侧与服务端视角的「客户端侧」。
func newMuxPairForBridge(t *testing.T) (*natpunch_mux.Mux, *natpunch_mux.Mux) {
	t.Helper()
	c1, c2 := net.Pipe()
	muxServer := natpunch_mux.NewMux(c1, "tcp", 60)
	muxClient := natpunch_mux.NewMux(c2, "tcp", 60)
	t.Cleanup(func() {
		_ = muxServer.Close()
		_ = muxClient.Close()
		_ = c1.Close()
		_ = c2.Close()
	})
	return muxServer, muxClient
}

// keepAcceptForBridge 模拟客户端持续 Accept：只有 Accept 之后才会回 ack，
// 池里的流才能算「就绪」。
func keepAcceptForBridge(mux *natpunch_mux.Mux, buf int) <-chan net.Conn {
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
				_ = c.Close()
			}
		}
	}()
	return ch
}

func waitForBridge(t *testing.T, timeout time.Duration, what string, cond func() bool) {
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

// 配了 stream_pool_size 后，SendLinkInfo 必须优先从池里取流：
// 命中数 +1、这条流离开池、客户端侧能收到 link 字节。
func TestSendLinkInfoPrefersPool(t *testing.T) {
	oldSize, oldLow, oldTTL := PoolSize, PoolLow, PoolTTL
	PoolSize, PoolLow, PoolTTL = 2, 1, 300
	defer func() { PoolSize, PoolLow, PoolTTL = oldSize, oldLow, oldTTL }()

	muxServer, muxClient := newMuxPairForBridge(t)
	accepted := keepAcceptForBridge(muxClient, 8)

	b := NewTunnel(0, "tcp", false, &sync.Map{}, 60)
	cl := &Client{tunnel: muxServer, Version: "test"}
	cl.startPoolLocked()
	if cl.pool == nil {
		t.Fatal("PoolSize=2 时应该建出流池")
	}
	defer cl.pool.Close()
	b.Client.Store(7, cl)

	waitForBridge(t, 5*time.Second, "池被填满到 2", func() bool { return cl.pool.Idle() == 2 })

	link := &conn.Link{Host: "127.0.0.1:80", ConnType: "tcp"}
	target, err := b.SendLinkInfo(7, link, nil)
	if err != nil {
		t.Fatalf("SendLinkInfo: %v", err)
	}
	if target == nil {
		t.Fatal("SendLinkInfo 没返回 target")
	}
	defer target.Close()

	if got := cl.pool.Hits(); got != 1 {
		t.Fatalf("池命中数 = %d，期望 1（说明走的是 NewConn 而不是池）", got)
	}

	// 客户端侧应收到 link 字节
	var stream net.Conn
	select {
	case stream = <-accepted:
		if stream == nil {
			t.Fatal("客户端侧没有 Accept 到流")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("客户端侧没收到流")
	}
	defer stream.Close()

	_ = stream.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, 64)
	n, err := stream.Read(buf)
	if err != nil || n == 0 {
		t.Fatalf("读 link 失败: n=%d err=%v", n, err)
	}
}

// PoolSize=0 时必须完全退回旧行为：不建池，SendLinkInfo 照常可用。
func TestSendLinkInfoWithoutPool(t *testing.T) {
	oldSize := PoolSize
	PoolSize = 0
	defer func() { PoolSize = oldSize }()

	muxServer, muxClient := newMuxPairForBridge(t)
	accepted := keepAcceptForBridge(muxClient, 8)

	b := NewTunnel(0, "tcp", false, &sync.Map{}, 60)
	cl := &Client{tunnel: muxServer, Version: "test"}
	cl.startPoolLocked()
	if cl.pool != nil {
		t.Fatal("PoolSize=0 时不应建池")
	}
	b.Client.Store(8, cl)

	link := &conn.Link{Host: "127.0.0.1:80", ConnType: "tcp"}
	target, err := b.SendLinkInfo(8, link, nil)
	if err != nil {
		t.Fatalf("SendLinkInfo: %v", err)
	}
	if target == nil {
		t.Fatal("SendLinkInfo 没返回 target")
	}
	defer target.Close()

	select {
	case stream := <-accepted:
		if stream == nil {
			t.Fatal("客户端侧没有 Accept 到流")
		}
		_ = stream.Close()
	case <-time.After(5 * time.Second):
		t.Fatal("客户端侧没收到流")
	}
}

// DelClient 必须把池一起释放，否则客户端被删除后池里的流会一直占着 fd。
func TestDelClientClosesPool(t *testing.T) {
	oldSize, oldLow, oldTTL := PoolSize, PoolLow, PoolTTL
	PoolSize, PoolLow, PoolTTL = 2, 1, 300
	defer func() { PoolSize, PoolLow, PoolTTL = oldSize, oldLow, oldTTL }()

	muxServer, muxClient := newMuxPairForBridge(t)
	keepAcceptForBridge(muxClient, 8)

	b := NewTunnel(0, "tcp", false, &sync.Map{}, 60)
	cl := &Client{tunnel: muxServer, Version: "test"}
	cl.startPoolLocked()
	b.Client.Store(9, cl)

	waitForBridge(t, 5*time.Second, "池被填满到 2", func() bool { return cl.pool.Idle() == 2 })
	pool := cl.pool

	b.DelClient(9)
	if _, ok := b.Client.Load(9); ok {
		t.Fatal("客户端没有被删除")
	}
	if got := pool.Idle(); got != 0 {
		t.Fatalf("DelClient 之后池内还剩 %d 条", got)
	}
}

func TestPoolTTLFromSeconds(t *testing.T) {
	old := PoolTTL
	defer func() { PoolTTL = old }()

	PoolTTL = 0
	if d := poolTTL(); d != 0 {
		t.Fatalf("PoolTTL=0 应返回 0（交给 StreamPool 用默认值），实际 %v", d)
	}
	PoolTTL = 120
	if d := poolTTL(); d != 120*time.Second {
		t.Fatalf("PoolTTL=120 应返回 120s，实际 %v", d)
	}
}

// /metrics 依赖 PoolStats：命中一次后计数必须对得上，否则观测就是假的。
func TestPoolStatsReportsCounters(t *testing.T) {
	oldSize, oldLow, oldTTL := PoolSize, PoolLow, PoolTTL
	PoolSize, PoolLow, PoolTTL = 2, 0, 300
	defer func() { PoolSize, PoolLow, PoolTTL = oldSize, oldLow, oldTTL }()

	muxServer, muxClient := newMuxPairForBridge(t)
	keepAcceptForBridge(muxClient, 8)

	b := NewTunnel(0, "tcp", false, &sync.Map{}, 60)
	cl := &Client{tunnel: muxServer, Version: "test"}
	cl.startPoolLocked()
	if cl.pool == nil {
		t.Fatal("PoolSize=2 时应建出流池")
	}
	defer cl.pool.Close()
	b.Client.Store(3, cl)

	waitForBridge(t, 5*time.Second, "池被填满到 2", func() bool { return cl.pool.Idle() == 2 })

	if _, ok := cl.pool.Lease(); !ok {
		t.Fatal("池已满时 Lease 应该命中")
	}

	stats := b.PoolStats()
	if len(stats) != 1 {
		t.Fatalf("PoolStats 返回 %d 条，期望 1", len(stats))
	}
	st := stats[0]
	if st.ClientId != 3 {
		t.Fatalf("ClientId = %d，期望 3", st.ClientId)
	}
	if st.Hits != 1 || st.Misses != 0 {
		t.Fatalf("Hits=%d Misses=%d，期望 1/0", st.Hits, st.Misses)
	}
	if st.Size != 2 {
		t.Fatalf("Size = %d，期望 2", st.Size)
	}
	if st.Idle > 2 {
		t.Fatalf("Idle = %d，不应超过 Size", st.Idle)
	}
}
