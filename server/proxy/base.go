package proxy

import (
	"errors"
	"net"
	"net/http"
	"sync"

	"github.com/NekoBoxHQ/NatPunch/lib/common"
	"github.com/NekoBoxHQ/NatPunch/lib/conn"
	"github.com/NekoBoxHQ/NatPunch/lib/file"
	"github.com/astaxie/beego/logs"
)

type Service interface {
	Start() error
	Close() error
}

type NetBridge interface {
	SendLinkInfo(clientId int, link *conn.Link, t *file.Tunnel) (target net.Conn, err error)
}

// BaseServer struct
type BaseServer struct {
	bridge       NetBridge
	task         *file.Tunnel
	errorContent []byte
	errorCode    int
	sync.Mutex
}

// write fail bytes to the connection
func (s *BaseServer) writeConnFail(c net.Conn) {
	c.Write([]byte(common.ConnectionFailBytes))
	c.Write(s.errorContent)
}

// auth check for reverse-proxy hosts (401 + WWW-Authenticate).
func (s *BaseServer) auth(r *http.Request, c *conn.Conn, u, p string) error {
	return s.doAuth(r, c, u, p, common.UnauthorizedBytes, "401 Unauthorized")
}

// proxyAuth check for HTTP forward proxy (407 + Proxy-Authenticate).
func (s *BaseServer) proxyAuth(r *http.Request, c *conn.Conn, u, p string) error {
	return s.doAuth(r, c, u, p, common.ProxyAuthRequiredBytes, "407 Proxy Authentication Required")
}

func (s *BaseServer) doAuth(r *http.Request, c *conn.Conn, u, p, failBytes, errMsg string) error {
	// **配了任一半就必须认证**。原条件 u != "" && p != "" 在"只填了用户名、密码留空"
	// （或反过来）时整体跳过校验 —— 把代理直接变成开放代理，而且没有任何告警。
	// 这种半配置在面板上很容易出现（用户以为空密码 = 不要密码）。
	if (u != "" || p != "") && !common.CheckAuth(r, u, p) {
		c.Write([]byte(failBytes))
		c.Close()
		return errors.New(errMsg)
	}
	return nil
}

// check flow limit of the client ,and decrease the allow num of client
func (s *BaseServer) CheckFlowAndConnNum(client *file.Client) error {
	limit, in, out := client.Flow.Snapshot()
	if limit > 0 && (limit<<20) < (in+out) {
		return errors.New("Traffic exceeded")
	}
	if !client.GetConn() {
		return errors.New("Connections exceed the current client limit")
	}
	return nil
}

// in 判断 target 是否在列表里。
//
// 这里**不能** sort.Strings(str_array)：str_array 通常就是 file.Glob.BlackIpList
// 那一份底层切片，而本函数在每个连接 / 每个 UDP 包上都会被调用 —— 等于拿并发写
// 共享切片（数据竞争）。排序过程中别的读者还可能读到「新指针 + 旧长度」的 string，
// 比较或打日志时越界。黑名单量级很小，线性扫描更便宜也更安全。
func in(target string, str_array []string) bool {
	for _, v := range str_array {
		if v == target {
			return true
		}
	}
	return false
}

// create a new connection and start bytes copying
//
// 记账对象**固定是这条连接所属客户端的 Flow**，不由调用方传：
//   - 客户端列表的流量列、以及客户端的流量上限（flowExceeded / CheckFlowAndConnNum）
//     看的都是 client.Flow；
//   - 隧道自己那一份由 CopyBuffer 用 task 参数一并记（它内部会判 task.Flow != flow
//     再记一次，所以两边都涨，不会重复计）。
//
// 以前这里是调用方传一个 flow 进来，于是有人传 Client.Flow（tcp+udp 隧道）、
// 有人传 task.Flow（socks5 / transport / shadowsocks）—— 后几类在客户端列表里
// 流量**永远是 0**，客户端流量上限也永远不生效。收成一处就不会再漏。
func (s *BaseServer) DealClient(c *conn.Conn, client *file.Client, addr string,
	rb []byte, tp string, f func(), localProxy bool, task *file.Tunnel, host *file.Host) error {
	client.RLock()
	clientID := client.Id
	verifyKey := client.VerifyKey
	blackIPList := append([]string(nil), client.BlackIpList...)
	cryptEnabled, compressEnabled := client.Cnf.Crypt, client.Cnf.Compress
	clientRate, clientFlow := client.Rate, client.Flow
	ipWhite := client.IpWhite
	client.RUnlock()

	// 全局连接数上限（阶段三 #4，max_global_conn=0 不限）
	if !TryAcquireGlobalConn() {
		c.Close()
		return errors.New("global connections exceed the global limit")
	}
	defer ReleaseGlobalConn()

	// 判断访问地址是否在全局黑名单内
	if IsGlobalBlackIp(c.RemoteAddr().String()) {
		c.Close()
		return nil
	}

	// 判断访问地址是否在黑名单内
	if common.IsBlackIp(c.RemoteAddr().String(), verifyKey, blackIPList) {
		c.Close()
		return nil
	}

	protoVersion := ""
	if task != nil {
		protoVersion = task.ProtoVersion
	}

	link := conn.NewLink(tp, addr, cryptEnabled, compressEnabled, c.Conn.RemoteAddr().String(), localProxy, protoVersion)
	if target, err := s.bridge.SendLinkInfo(clientID, link, s.task); err != nil {
		logs.Warn("get connection from client id %d  error %s", clientID, err.Error())
		c.Close()
		return err
	} else {
		if f != nil {
			f()
		}
		if cookieIsolationApplies(task, rb, ipWhite) {
			// 同域名多隧道 Cookie 隔离：本服务端已终止 TLS，c.Conn 是明文 HTTP。
			up := conn.GetConn(target, link.Crypt, link.Compress, clientRate, true)
			serveCookieIsolatedHTTP(c.Conn, up, cookieIsoPrefix(task.Port), clientFlow, task)
			return nil
		}
		conn.CopyWaitGroup(target, c.Conn, link.Crypt, link.Compress, clientRate, clientFlow, true, rb, task, host)
	}
	return nil
}

// 判断访问地址是否在全局黑名单内
func IsGlobalBlackIp(ipPort string) bool {
	// 判断访问地址是否在全局黑名单内
	global := file.GetDb().GetGlobal()
	if global != nil {
		ip := common.GetIpByAddr(ipPort)
		if in(ip, global.BlackIpList) {
			logs.Error("IP地址[" + ip + "]在全局黑名单列表内")
			return true
		}
	}

	return false
}
