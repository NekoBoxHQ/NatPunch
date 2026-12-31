package proxy

// 同域名多隧道 Cookie 隔离。
//
// 背景：tcp+udp 隧道开了 Https 后，服务端用面板证书终止 TLS，再原样转发到内网。
// 浏览器访问同一个域名不同端口（如 https://host:20000 与 https://host:20010）时，
// Cookie 只按主机名隔离、端口不参与（RFC 6265），两个路由器/服务各写同名的会话
// Cookie 就会互相覆盖 —— 在 A 登录后切到 B 再切回 A 就得重新登录。
//
// 这里在 TLS 终止之后、转发之前做一层 HTTP/1.1 的 Cookie 命名空间隔离：
//   - 上行请求：只保留带本隧道前缀的 Cookie，并把前缀去掉还原给内网服务；
//   - 下行响应：Set-Cookie 的 Cookie 名加上本隧道前缀。
// 浏览器看到的就是每个端口各自独立的一组 Cookie（名字带端口，互不覆盖）。
// 地址、端口、证书都不用改，也不需要子域名。
//
// 只对 Https=true 的 tcp+udp 隧道按 HTTP/1.1 解析；嗅探不是 HTTP 的流量原样透传。
// 开关：tunnel_cookie_isolation（默认 false）。开启且客户端启用了 IP 白名单时
// 不走这里（白名单授权页在 CopyBuffer 里，回退原路径）。

import (
	"bufio"
	"bytes"
	"errors"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"

	"github.com/NekoBoxHQ/NatPunch/lib/file"
	"github.com/astaxie/beego"
)

// cookieIsoPrefix 返回某条隧道的 Cookie 命名空间前缀（按端口，全局唯一、好认）。
func cookieIsoPrefix(port int) string { return "npiso" + strconv.Itoa(port) + "_" }

func cookieIsoEnabled() bool {
	return beego.AppConfig.DefaultBool("tunnel_cookie_isolation", false)
}

// cookieIsolationApplies 决定这条连接是否走 Cookie 隔离转发。
func cookieIsolationApplies(task *file.Tunnel, rb []byte, ipWhite bool) bool {
	return task != nil && task.Https && task.Mode == "tcp" && rb == nil && !ipWhite && cookieIsoEnabled()
}

// stripIsoCookies 把请求里的 Cookie 头改成「只留本隧道前缀的、并去掉前缀」。
// 不带前缀的（别的端口留下的或旧的）一律丢掉，避免同名旧 Cookie 混进来。
func stripIsoCookies(req *http.Request, prefix string) {
	var kept []string
	for _, c := range req.Cookies() {
		if !strings.HasPrefix(c.Name, prefix) {
			continue
		}
		name := strings.TrimPrefix(c.Name, prefix)
		if name == "" {
			continue
		}
		kept = append(kept, (&http.Cookie{Name: name, Value: c.Value}).String())
	}
	if len(kept) == 0 {
		req.Header.Del("Cookie")
	} else {
		req.Header.Set("Cookie", strings.Join(kept, "; "))
	}
}

// prefixIsoSetCookies 给响应里每条 Set-Cookie 的 Cookie 名加本隧道前缀。
// 直接改原始值（不经过 Cookie.String()），属性原样保留。
func prefixIsoSetCookies(resp *http.Response, prefix string) {
	sc := resp.Header["Set-Cookie"]
	for i, v := range sc {
		semi := strings.IndexByte(v, ';')
		nameval, rest := v, ""
		if semi >= 0 {
			nameval, rest = v[:semi], v[semi:]
		}
		eq := strings.IndexByte(nameval, '=')
		if eq <= 0 {
			continue
		}
		name := strings.TrimSpace(nameval[:eq])
		if name == "" || strings.HasPrefix(name, prefix) {
			continue
		}
		sc[i] = prefix + name + nameval[eq:] + rest
	}
}

// isoLooksLikeHTTP 嗅探首批字节是不是 HTTP/1.x 请求行。
// 不是就整条连接走原始透传，不把非 HTTP 的 TLS 隧道弄坏。
func isoLooksLikeHTTP(br *bufio.Reader) bool {
	b, err := br.Peek(8)
	if err != nil {
		return false
	}
	for _, m := range []string{"GET ", "POST ", "HEAD ", "PUT ", "DELETE ", "OPTIONS ", "PATCH ", "CONNECT ", "TRACE "} {
		if bytes.HasPrefix(b, []byte(m)) {
			return true
		}
	}
	return false
}

// isoFlowWriter 把 http.Request.Write / http.Response.Write 写出的字节按原口径记入流量
// （与 lib/goroutine.CopyBuffer 的记账一致：toPub = 交给公网 = 下载 = ExportFlow）。
type isoFlowWriter struct {
	w     io.Writer
	flow  *file.Flow
	task  *file.Tunnel
	toPub bool
}

var errCookieIsoFlowLimit = errors.New("flow limit exceeded")

func (f *isoFlowWriter) Write(p []byte) (int, error) {
	n, err := f.w.Write(p)
	if n > 0 && f.flow != nil {
		if f.toPub {
			f.flow.Add(0, int64(n))
		} else {
			f.flow.Add(int64(n), 0)
		}
		limit, inFlow, outFlow := f.flow.Snapshot()
		if limit > 0 && (limit<<20) < (outFlow+inFlow) {
			return n, errCookieIsoFlowLimit
		}
	}
	if n > 0 && f.task != nil && f.task.Flow != nil && f.task.Flow != f.flow {
		if f.toPub {
			f.task.Flow.Add(0, int64(n))
		} else {
			f.task.Flow.Add(int64(n), 0)
		}
	}
	return n, err
}

// isoRawCopy 原始双向透传（非 HTTP 嗅探失败、或 Upgrade 101 之后）。
func isoRawCopy(client net.Conn, upstream io.ReadWriteCloser, cr, ur io.Reader, flow *file.Flow, task *file.Tunnel) {
	done := make(chan struct{})
	go func() {
		_, _ = io.Copy(&isoFlowWriter{w: upstream, flow: flow, task: task}, cr)
		_ = upstream.Close()
		done <- struct{}{}
	}()
	go func() {
		_, _ = io.Copy(&isoFlowWriter{w: client, flow: flow, task: task, toPub: true}, ur)
		_ = client.Close()
		done <- struct{}{}
	}()
	<-done
	<-done
}

// serveCookieIsolatedHTTP 在服务端 TLS 终止后的明文 HTTP/1.1 连接上做 Cookie 命名空间隔离。
// client 是公网（已 TLS 终止）的连接；upstream 是 GetConn 包装后的隧道侧（crypt/压缩/限速）。
func serveCookieIsolatedHTTP(client net.Conn, upstream io.ReadWriteCloser, prefix string, flow *file.Flow, task *file.Tunnel) {
	defer client.Close()
	defer upstream.Close()

	cr := bufio.NewReader(client)
	ur := bufio.NewReader(upstream)

	if !isoLooksLikeHTTP(cr) {
		isoRawCopy(client, upstream, cr, ur, flow, task)
		return
	}

	upW := &isoFlowWriter{w: upstream, flow: flow, task: task}
	clW := &isoFlowWriter{w: client, flow: flow, task: task, toPub: true}

	for {
		req, err := http.ReadRequest(cr)
		if err != nil {
			return
		}
		// 客户端带 Expect: 100-continue 时会等 100 才发 body；若我们先 req.Write 到上游，
		// 上游的 100 要等请求写完才被我们读到 —— 死锁。这里自己先回 100 并删掉 Expect。
		if strings.EqualFold(strings.TrimSpace(req.Header.Get("Expect")), "100-continue") {
			if _, err := io.WriteString(client, "HTTP/1.1 100 Continue\r\n\r\n"); err != nil {
				return
			}
			req.Header.Del("Expect")
		}
		stripIsoCookies(req, prefix)
		if err := req.Write(upW); err != nil {
			return
		}
		for {
			resp, err := http.ReadResponse(ur, req)
			if err != nil {
				return
			}
			prefixIsoSetCookies(resp, prefix)
			if err := resp.Write(clW); err != nil {
				return
			}
			if resp.StatusCode == http.StatusSwitchingProtocols {
				// 协议切换（WebSocket 等）：响应头之后的内容不能按 HTTP 再解析，原样透传。
				isoRawCopy(client, upstream, cr, ur, flow, task)
				return
			}
			if resp.StatusCode >= 200 {
				if req.Close || resp.Close {
					return
				}
				break
			}
			// 1xx 中间响应：继续读同一次请求的最终响应（resp.Write 已经转给客户端）。
		}
	}
}
