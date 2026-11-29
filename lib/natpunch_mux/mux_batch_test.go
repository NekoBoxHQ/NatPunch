package natpunch_mux

import (
	"bytes"
	"errors"
	"io"
	"net"
	"testing"
	"time"
)

// 建一对 net.Pipe 上的 Mux，返回 (a, b)。
// a 是发起批量建流的一侧（服务端视角），b 是接受侧（客户端视角）。
func newMuxPair(t *testing.T) (*Mux, *Mux) {
	t.Helper()
	c1, c2 := net.Pipe()
	muxA := NewMux(c1, "tcp", 60)
	muxB := NewMux(c2, "tcp", 60)
	t.Cleanup(func() {
		_ = muxA.Close()
		_ = muxB.Close()
		_ = c1.Close()
		_ = c2.Close()
	})
	return muxA, muxB
}

// drainAccept 在 b 侧持续 Accept，把接到的流塞进 channel（容量 n）。
// 对端只有在 Accept 之后才会回 muxNewConnOk，所以「批量建流能否成功」
// 等价于「b 侧有没有人在收」。
func drainAccept(mux *Mux, n int) <-chan net.Conn {
	ch := make(chan net.Conn, n)
	go func() {
		defer close(ch)
		for i := 0; i < n; i++ {
			c, err := mux.Accept()
			if err != nil {
				return
			}
			ch <- c
		}
	}()
	return ch
}

func TestNewConnBatchSuccess(t *testing.T) {
	muxA, muxB := newMuxPair(t)
	const n = 4
	accepted := drainAccept(muxB, n)

	conns, err := muxA.NewConnBatch(n, 5*time.Second)
	if err != nil {
		t.Fatalf("NewConnBatch: %v", err)
	}
	if len(conns) != n {
		t.Fatalf("期望 %d 条流，实际 %d 条", n, len(conns))
	}
	defer func() {
		for _, c := range conns {
			_ = c.Close()
		}
	}()

	// 每条流都应该是「已 ack」的正常流：connMap 里有对应条目
	if got := muxA.connMap.Size(); got != n {
		t.Fatalf("connMap 条目数 = %d，期望 %d", got, n)
	}

	// b 侧应该已经 Accept 到同样数量（ack 就是 Accept 时发出的）
	got := 0
	timeout := time.After(5 * time.Second)
	for got < n {
		select {
		case _, ok := <-accepted:
			if !ok {
				t.Fatalf("b 侧只 Accept 到 %d 条，期望 %d", got, n)
			}
			got++
		case <-timeout:
			t.Fatalf("等待 b 侧 Accept 超时，只收到 %d 条", got)
		}
	}
}

// 批量建出来的流必须能正常收发数据 —— 只是「建好」不算成功。
func TestNewConnBatchStreamWorks(t *testing.T) {
	muxA, muxB := newMuxPair(t)
	accepted := drainAccept(muxB, 1)

	conns, err := muxA.NewConnBatch(1, 5*time.Second)
	if err != nil || len(conns) != 1 {
		t.Fatalf("NewConnBatch: conns=%d err=%v", len(conns), err)
	}
	client := conns[0]
	defer client.Close()

	var server net.Conn
	select {
	case server = <-accepted:
		if server == nil {
			t.Fatal("b 侧 Accept 失败")
		}
	case <-time.After(5 * time.Second):
		t.Fatal("等待 Accept 超时")
	}
	defer server.Close()

	payload := []byte("stream-pool-batch-payload")
	go func() { _, _ = client.Write(payload) }()

	_ = server.SetReadDeadline(time.Now().Add(5 * time.Second))
	buf := make([]byte, len(payload))
	if _, err := io.ReadFull(server, buf); err != nil {
		t.Fatalf("读回数据失败: %v", err)
	}
	if !bytes.Equal(buf, payload) {
		t.Fatalf("数据不一致: %q != %q", buf, payload)
	}
}

// 对端不 Accept → 没人回 ack → 超时；失败的流必须从 connMap 清掉，不能残留。
func TestNewConnBatchTimeoutCleansUp(t *testing.T) {
	muxA, _ := newMuxPair(t)
	// 故意不在 b 侧 Accept

	start := time.Now()
	conns, err := muxA.NewConnBatch(3, 300*time.Millisecond)
	if err == nil {
		t.Fatal("对端没有 Accept，NewConnBatch 不应成功")
	}
	if len(conns) != 0 {
		t.Fatalf("不应返回任何流，实际 %d 条", len(conns))
	}
	if elapsed := time.Since(start); elapsed > 3*time.Second {
		t.Fatalf("超时控制失效，耗时 %v", elapsed)
	}

	// Close 是同步的（once + closeProcess），这里应该已经清干净
	if got := muxA.connMap.Size(); got != 0 {
		t.Fatalf("超时后 connMap 残留 %d 条，期望 0", got)
	}
}

func TestNewConnBatchRejectsInvalidSize(t *testing.T) {
	muxA, _ := newMuxPair(t)
	for _, n := range []int{0, -1} {
		if _, err := muxA.NewConnBatch(n, time.Second); err == nil {
			t.Fatalf("n=%d 应该返回错误", n)
		}
	}
}

// 超过上限要截断，不能把 writeQueue 打满（打满会关闭整个 mux）。
func TestNewConnBatchCapsAtMaxBatchSize(t *testing.T) {
	muxA, muxB := newMuxPair(t)
	accepted := drainAccept(muxB, MaxBatchSize)

	conns, err := muxA.NewConnBatch(MaxBatchSize*2, 10*time.Second)
	if err != nil {
		t.Fatalf("NewConnBatch: %v", err)
	}
	defer func() {
		for _, c := range conns {
			_ = c.Close()
		}
	}()
	if len(conns) > MaxBatchSize {
		t.Fatalf("返回 %d 条，超过上限 %d", len(conns), MaxBatchSize)
	}
	// b 侧收下的不该超过上限
	got := 0
	for {
		select {
		case _, ok := <-accepted:
			if !ok {
				if got != len(conns) {
					t.Fatalf("b 侧收到 %d 条，与返回的 %d 条不一致", got, len(conns))
				}
				return
			}
			got++
		case <-time.After(5 * time.Second):
			t.Fatalf("等待 Accept 超时，收到 %d 条", got)
		}
	}
}

func TestNewConnBatchAfterMuxClosed(t *testing.T) {
	muxA, _ := newMuxPair(t)
	_ = muxA.Close()

	if _, err := muxA.NewConnBatch(2, time.Second); !errors.Is(err, ErrMuxClosed) {
		t.Fatalf("期望 ErrMuxClosed，实际 %v", err)
	}
	if _, err := muxA.NewConnAsync(); !errors.Is(err, ErrMuxClosed) {
		t.Fatalf("NewConnAsync 期望 ErrMuxClosed，实际 %v", err)
	}
}

func TestWaitConnReadyOnClosedStream(t *testing.T) {
	muxA, _ := newMuxPair(t)
	c, err := muxA.NewConnAsync()
	if err != nil {
		t.Fatalf("NewConnAsync: %v", err)
	}
	_ = c.Close()

	if err := muxA.WaitConnReady(c, time.Second); err == nil {
		t.Fatal("流已关闭时 WaitConnReady 应返回错误")
	}
}
