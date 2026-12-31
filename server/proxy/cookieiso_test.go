package proxy

import (
	"bufio"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestStripIsoCookies(t *testing.T) {
	req := httptest.NewRequest("GET", "http://example.test/", nil)
	req.Header.Set("Cookie", "npiso20011_sysauth_https=aaa; other=bbb; npiso20011_lang=zh")
	stripIsoCookies(req, "npiso20011_")
	if got := req.Header.Get("Cookie"); got != "sysauth_https=aaa; lang=zh" {
		t.Fatalf("Cookie header = %q, want only stripped tunnel-prefixed cookies", got)
	}
}

func TestStripIsoCookiesDropsAllForeign(t *testing.T) {
	req := httptest.NewRequest("GET", "http://example.test/", nil)
	req.Header.Set("Cookie", "npiso20010_sysauth_https=aaa; plain=1")
	stripIsoCookies(req, "npiso20011_")
	if got := req.Header.Get("Cookie"); got != "" {
		t.Fatalf("Cookie header = %q, want empty (foreign cookies must be dropped)", got)
	}
}

func TestPrefixIsoSetCookies(t *testing.T) {
	resp := &http.Response{Header: http.Header{}}
	resp.Header.Add("Set-Cookie", "sysauth_https=abc; Path=/; HttpOnly")
	resp.Header.Add("Set-Cookie", "npiso20011_already=1; Path=/")
	prefixIsoSetCookies(resp, "npiso20011_")
	sc := resp.Header["Set-Cookie"]
	if len(sc) != 2 {
		t.Fatalf("Set-Cookie count = %d, want 2", len(sc))
	}
	if sc[0] != "npiso20011_sysauth_https=abc; Path=/; HttpOnly" {
		t.Fatalf("Set-Cookie[0] = %q", sc[0])
	}
	if sc[1] != "npiso20011_already=1; Path=/" {
		t.Fatalf("already-prefixed cookie must stay untouched, got %q", sc[1])
	}
}

func TestCookieIsoLooksLikeHTTP(t *testing.T) {
	for _, s := range []string{"GET / HTTP/1.1\r\n", "POST /cgi-bin/luci/ HTTP/1.1\r\n"} {
		if !isoLooksLikeHTTP(bufio.NewReader(strings.NewReader(s))) {
			t.Fatalf("expected HTTP sniff success for %q", s)
		}
	}
	for _, s := range []string{"SSH-2.0-OpenSSH_9.0\r\n", "\x16\x03\x01\x02\x00...", "PRI * HTTP/2.0\r\n"} {
		if isoLooksLikeHTTP(bufio.NewReader(strings.NewReader(s))) {
			t.Fatalf("expected HTTP sniff failure for %q", s)
		}
	}
}

func TestCookieIsoEndToEndSeparatesTunnels(t *testing.T) {
	type seen struct{ cookie, path string }
	seenCh := make(chan seen, 8)
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/chunked" {
			w.Header().Set("Content-Type", "text/plain")
			w.(http.Flusher).Flush()
			_, _ = io.WriteString(w, strings.Repeat("x", 5000))
			return
		}
		seenCh <- seen{r.Header.Get("Cookie"), r.URL.Path}
		http.SetCookie(w, &http.Cookie{Name: "sysauth_https", Value: "tok-" + r.URL.Path, Path: "/"})
		_, _ = io.WriteString(w, "ok")
	}))
	defer srv.Close()

	up, err := net.Dial("tcp", strings.TrimPrefix(srv.URL, "http://"))
	if err != nil {
		t.Fatal(err)
	}
	cli, relay := net.Pipe()
	defer cli.Close()
	go serveCookieIsolatedHTTP(relay, up, "npiso20011_", nil, nil)

	bw := bufio.NewWriter(cli)
	br := bufio.NewReader(cli)

	send := func(raw string) *http.Response {
		t.Helper()
		if _, err := bw.WriteString(raw); err != nil {
			t.Fatal(err)
		}
		if err := bw.Flush(); err != nil {
			t.Fatal(err)
		}
		resp, err := http.ReadResponse(br, nil)
		if err != nil {
			t.Fatal(err)
		}
		return resp
	}

	// 1) 请求只带本隧道前缀（另带一个别端口的前缀 + 无前缀旧 Cookie）
	r1 := send("GET /a HTTP/1.1\r\nHost: hb.leycc.com:20011\r\nCookie: npiso20011_sysauth_https=AAA; npiso20010_sysauth_https=BBB; junk=1\r\n\r\n")
	body1, _ := io.ReadAll(r1.Body)
	r1.Body.Close()
	if string(body1) != "ok" {
		t.Fatalf("body1 = %q", body1)
	}
	if sc := r1.Header.Values("Set-Cookie"); len(sc) != 1 || sc[0] != "npiso20011_sysauth_https=tok-/a; Path=/" {
		t.Fatalf("Set-Cookie = %v", sc)
	}
	if g := <-seenCh; g.cookie != "sysauth_https=AAA" || g.path != "/a" {
		t.Fatalf("upstream saw cookie=%q path=%q", g.cookie, g.path)
	}

	// 2) 同一条 keep-alive 连接上发第二个请求
	r2 := send("GET /b HTTP/1.1\r\nHost: hb.leycc.com:20011\r\nCookie: npiso20011_sysauth_https=CCC\r\n\r\n")
	_, _ = io.ReadAll(r2.Body)
	r2.Body.Close()
	if g := <-seenCh; g.cookie != "sysauth_https=CCC" || g.path != "/b" {
		t.Fatalf("second request upstream saw cookie=%q path=%q", g.cookie, g.path)
	}

	// 3) 只有别端口的前缀 → 上游不应收到任何 Cookie
	r3 := send("GET /c HTTP/1.1\r\nHost: hb.leycc.com:20011\r\nCookie: npiso20010_sysauth_https=DDD\r\n\r\n")
	_, _ = io.ReadAll(r3.Body)
	r3.Body.Close()
	if g := <-seenCh; g.cookie != "" {
		t.Fatalf("foreign-only cookie leaked upstream: %q", g.cookie)
	}

	// 4) chunked 响应（Flush 后）也要完整透传
	r4 := send("GET /chunked HTTP/1.1\r\nHost: hb.leycc.com:20011\r\n\r\n")
	body4, err := io.ReadAll(r4.Body)
	r4.Body.Close()
	if err != nil || len(body4) != 5000 {
		t.Fatalf("chunked body len=%d err=%v", len(body4), err)
	}
}

func TestCookieIsoNonHTTPPassthrough(t *testing.T) {
	client, relay := net.Pipe()
	defer client.Close()
	upRelay, upstream := net.Pipe()
	defer upRelay.Close()

	go serveCookieIsolatedHTTP(relay, upstream, "npiso20000_", nil, nil)

	got := make(chan string, 1)
	go func() {
		buf := make([]byte, 128)
		_ = upRelay.SetReadDeadline(time.Now().Add(2 * time.Second))
		n, err := upRelay.Read(buf)
		if err != nil {
			got <- "read error: " + err.Error()
			return
		}
		_, _ = upRelay.Write(append([]byte("echo:"), buf[:n]...))
		got <- string(buf[:n])
	}()

	payload := []byte("SSH-2.0-Test\r\n")
	go func() { _, _ = client.Write(payload) }()

	_ = client.SetReadDeadline(time.Now().Add(2 * time.Second))
	out := make([]byte, 128)
	n, err := client.Read(out)
	if err != nil {
		t.Fatal(err)
	}
	if string(out[:n]) != "echo:SSH-2.0-Test\r\n" {
		t.Fatalf("passthrough response = %q", out[:n])
	}
	if gotUp := <-got; gotUp != string(payload) {
		t.Fatalf("upstream got %q, want raw payload", gotUp)
	}
}
