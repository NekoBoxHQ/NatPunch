package controllers

import "testing"

func TestIsInternalAddr(t *testing.T) {
	cases := []struct {
		remote string
		want   bool
	}{
		{"127.0.0.1:54321", true},
		{"[::1]:54321", true},
		{"192.168.1.5:80", true},
		{"10.0.0.1:80", true},
		{"172.16.5.4:80", true},
		{"8.8.8.8:53", false},
		{"203.0.113.9:80", false},
		{"172.32.0.1:80", false}, // 172.16/12 之外
		{"not-an-ip", false},
	}
	for _, c := range cases {
		if got := isInternalAddr(c.remote); got != c.want {
			t.Errorf("isInternalAddr(%q) = %v，期望 %v", c.remote, got, c.want)
		}
	}
}
