package file

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/NekoBoxHQ/NatPunch/lib/common"
)

func TestSortClientsUsesManualSortThenId(t *testing.T) {
	mk := func(id, sort int) *Client {
		c := NewClient("vkey-"+string(rune('a'+id)), false, false)
		c.Id = id
		c.Sort = sort
		return c
	}
	list := []*Client{mk(1, 2), mk(2, 0), mk(3, 1), mk(4, 0), mk(5, 2)}
	SortClients(list, "", "")
	got := make([]int, len(list))
	for i, c := range list {
		got[i] = c.Id
	}
	want := []int{2, 4, 3, 1, 5}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("manual order = %v, want %v", got, want)
		}
	}

	// 显式按某列排序时不受 Sort 影响（仍按 Id）
	SortClients(list, "Id", "asc")
	for i, c := range list {
		if c.Id != i+1 {
			t.Fatalf("sort by Id should win over manual Sort: %v", list)
		}
	}
}

func TestSaveClientOrderPersists(t *testing.T) {
	dir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(dir, "conf"), 0755); err != nil {
		t.Fatal(err)
	}
	db := &DbUtils{JsonDb: NewJsonDb(dir)}
	for i := 1; i <= 5; i++ {
		c := NewClient("vkey-order-"+string(rune('a'+i)), false, false)
		c.Id = i
		db.JsonDb.Clients.Store(i, c)
	}

	if err := db.SaveClientOrder([]int{2, 4, 3, 1, 5}); err != nil {
		t.Fatal(err)
	}
	order := func() []int {
		var list []*Client
		db.JsonDb.Clients.Range(func(_, v interface{}) bool { list = append(list, v.(*Client)); return true })
		SortClients(list, "", "")
		out := make([]int, len(list))
		for i, c := range list {
			out[i] = c.Id
		}
		return out
	}
	if got := order(); got[0] != 2 || got[1] != 4 || got[2] != 3 || got[3] != 1 || got[4] != 5 {
		t.Fatalf("after SaveClientOrder order = %v", got)
	}
	// 落盘后重新加载也保持顺序（Sort 字段写进了 clients.json）
	raw, err := os.ReadFile(filepath.Join(dir, "conf", "clients.json"))
	if err != nil {
		t.Fatal(err)
	}
	if len(raw) == 0 {
		t.Fatal("clients.json empty after SaveClientOrder")
	}
	var loaded []*Client
	for _, part := range strings.Split(string(raw), "\n"+common.CONN_DATA_SEQ) {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		c := new(Client)
		if err := json.Unmarshal([]byte(part), c); err != nil {
			t.Fatal(err)
		}
		loaded = append(loaded, c)
	}
	SortClients(loaded, "", "")
	if got := loaded; len(got) != 5 || got[0].Id != 2 || got[4].Id != 5 {
		t.Fatalf("reloaded order wrong: %v", got)
	}

	// 只重排当前页里的一部分（其它位置保持不动）：位置 4,5 是 1,5
	if err := db.SaveClientOrder([]int{5, 1}); err != nil {
		t.Fatal(err)
	}
	if got := order(); got[0] != 2 || got[1] != 4 || got[2] != 3 || got[3] != 5 || got[4] != 1 {
		t.Fatalf("partial reorder wrong: %v", got)
	}

	// 非法输入不改任何东西
	if err := db.SaveClientOrder([]int{99}); err == nil {
		t.Fatal("unknown client id must error")
	}
	if err := db.SaveClientOrder([]int{1, 1}); err == nil {
		t.Fatal("duplicate ids must error")
	}
	if got := order(); got[0] != 2 || got[4] != 1 {
		t.Fatalf("invalid calls must not change order: %v", got)
	}
}
