package file

import "testing"

// 隧道管理列表的默认顺序要跟随客户端列表的手动顺序（Client.Sort），
// 同 Sort 按 Client.Id，同一客户端下按隧道 Id。
func TestSortTunnelsFollowsClientSort(t *testing.T) {
	c1 := &Client{Id: 1, Sort: 2}
	c2 := &Client{Id: 2, Sort: 0}
	c3 := &Client{Id: 3, Sort: 2}
	mk := func(id int, c *Client) *Tunnel { return &Tunnel{Id: id, Client: c} }
	list := []*Tunnel{mk(1, c1), mk(2, c2), mk(3, c3), mk(4, c1), mk(5, c3)}

	SortTunnels(list, "", "")
	got := make([]int, len(list))
	for i, x := range list {
		got[i] = x.Id
	}
	want := []int{2, 1, 4, 3, 5}
	for i := range want {
		if got[i] != want[i] {
			t.Fatalf("tunnel default order = %v, want %v", got, want)
		}
	}

	// 显式按 Id 排序时不受客户端 Sort 影响
	SortTunnels(list, "Id", "asc")
	for i, x := range list {
		if x.Id != i+1 {
			t.Fatalf("explicit Id sort should win: %v", list)
		}
	}
}
