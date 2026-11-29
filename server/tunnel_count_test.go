package server

import (
	"testing"

	"github.com/NekoBoxHQ/NatPunch/lib/file"
)

// TunnelCountByClient 决定面板里「隧道」按钮的配色，数错就会把没隧道的客户端点亮。
func TestTunnelCountByClient(t *testing.T) {
	db := file.GetDb()
	old := db.JsonDb
	t.Cleanup(func() { db.JsonDb = old })
	db.JsonDb = &file.JsonDb{}

	mk := func(taskId, clientId int) *file.Tunnel {
		return &file.Tunnel{Id: taskId, Client: &file.Client{Id: clientId}}
	}
	db.JsonDb.Tasks.Store(1, mk(1, 3))
	db.JsonDb.Tasks.Store(2, mk(2, 3))
	db.JsonDb.Tasks.Store(3, mk(3, 5))
	// 没有归属的隧道不能被算到任何客户端头上
	db.JsonDb.Tasks.Store(4, &file.Tunnel{Id: 4})

	counts := TunnelCountByClient()

	if got := counts[3]; got != 2 {
		t.Fatalf("client 3 的隧道数 = %d，期望 2", got)
	}
	if got := counts[5]; got != 1 {
		t.Fatalf("client 5 的隧道数 = %d，期望 1", got)
	}
	if _, ok := counts[0]; ok {
		t.Fatal("无归属的隧道不应产生 client 0 的计数")
	}
	if len(counts) != 2 {
		t.Fatalf("计数表里有 %d 个客户端，期望 2: %v", len(counts), counts)
	}
}

// 没有任何隧道时返回空表而不是 nil —— 前端会直接读 res.tunnelCounts。
func TestTunnelCountByClientEmpty(t *testing.T) {
	db := file.GetDb()
	old := db.JsonDb
	t.Cleanup(func() { db.JsonDb = old })
	db.JsonDb = &file.JsonDb{}

	counts := TunnelCountByClient()
	if counts == nil {
		t.Fatal("空库时应返回空 map，而不是 nil")
	}
	if len(counts) != 0 {
		t.Fatalf("空库时计数表应为空，实际 %v", counts)
	}
}
