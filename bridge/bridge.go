package bridge

import (
	"crypto/tls"
	"encoding/binary"
	"errors"
	"fmt"
	"github.com/NekoBoxHQ/NatPunch/lib/natpunch_mux"
	"net"
	"sort"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/NekoBoxHQ/NatPunch/lib/common"
	"github.com/NekoBoxHQ/NatPunch/lib/conn"
	"github.com/NekoBoxHQ/NatPunch/lib/crypt"
	"github.com/NekoBoxHQ/NatPunch/lib/file"
	"github.com/NekoBoxHQ/NatPunch/lib/version"
	"github.com/NekoBoxHQ/NatPunch/server/connection"
	"github.com/NekoBoxHQ/NatPunch/server/tool"
	"github.com/astaxie/beego"
	"github.com/astaxie/beego/logs"
)

var ServerTlsEnable bool = false

// RequireTLS：是否**只**提供 TLS 桥接（不再监听明文桥接端口）。
//
// 由 bridge_require_tls 决定，默认 auto：面板装了证书（web_open_ssl + 证书文件可读）
// 且 tls_enable=1 时自动开启 —— 「面板用什么证书、桥接就按同样强度来」。
// 显式 off 可以保留明文口（老客户端 / 内网自签场景）。
var RequireTLS bool = false

// 流池参数，由 cmd/natpunch 从 stream_pool_size / stream_pool_low / stream_pool_ttl 注入。
//
// 池化的目的只有一个：省掉「下发建流 → 等对端 ack」这一整个公网往返。
// 客户端不需要任何改动 —— 它 Accept 之后本来就会阻塞在 GetLinkInfo 等 link，
// 所以提前建好、先不写 link 的流天然就是一个池位（见 docs/stream-pool.md）。
//
// PoolSize <= 0 表示关闭池化，完全回到旧行为。
var (
	PoolSize int
	PoolLow  int
	PoolTTL  int
)

type Client struct {
	mu        sync.Mutex // 保护 signal/tunnel/Version 等字段的并发读写
	tunnel    *natpunch_mux.Mux
	pool      *natpunch_mux.StreamPool // 绑定当前 tunnel；tunnel 换了就重建
	signal    *conn.Conn
	Version   string
	retryTime atomic.Int32 // it will be add 1 when ping not ok until to 3 will close the client
}

func NewClient(t *natpunch_mux.Mux, s *conn.Conn, vs string) *Client {
	return &Client{
		signal:  s,
		tunnel:  t,
		Version: vs,
	}
}

// startPoolLocked 为当前 tunnel 建一个新池并启动。调用方必须持有 c.mu。
//
// 每次 CHAN 重连都要调用：旧的池绑定的是已经关闭的旧 mux，必须换成新的，
// 否则池里那些流全部落在死连接上（Lease 命中后写 link 必然失败）。
func (c *Client) startPoolLocked() {
	c.pool = natpunch_mux.NewStreamPool(c.tunnel, PoolSize, PoolLow, poolTTL())
	if c.pool != nil {
		c.pool.Start()
	}
}

// poolTTL 把配置里的秒数换成 Duration；<=0 交给 NewStreamPool 用默认值。
func poolTTL() time.Duration {
	if PoolTTL <= 0 {
		return 0
	}
	return time.Duration(PoolTTL) * time.Second
}

// PoolStat 是单个客户端流池的只读快照，供 /metrics 使用。
type PoolStat struct {
	ClientId int
	Idle     int
	Size     int
	Hits     uint64
	Misses   uint64
	Fills    uint64
	FillErrs uint64
	Expired  uint64
}

// PoolStats 汇总所有在线客户端的流池计数。
//
// 存在的意义：池化的效果（命中率、补池失败）在连接层看不出来，
// 没有计数器就只能靠延迟分簇猜。这里只读，不改任何状态。
func (s *Bridge) PoolStats() []PoolStat {
	var out []PoolStat
	s.Client.Range(func(k, v interface{}) bool {
		cl, ok := v.(*Client)
		if !ok {
			return true
		}
		cl.mu.Lock()
		p := cl.pool
		cl.mu.Unlock()
		if p == nil {
			return true
		}
		id, _ := k.(int)
		out = append(out, PoolStat{
			ClientId: id,
			Idle:     p.Idle(),
			Size:     p.Size(),
			Hits:     p.Hits(),
			Misses:   p.Misses(),
			Fills:    p.Fills(),
			FillErrs: p.FillErrs(),
			Expired:  p.Expired(),
		})
		return true
	})
	sort.Slice(out, func(i, j int) bool { return out[i].ClientId < out[j].ClientId })
	return out
}

func (c *Client) GetVersion() string {
	if c == nil {
		return ""
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.Version
}

// tcpConnOf 尽量从底层连接取出 *net.TCPConn。
//
// TLS 桥接时 c.Conn 是 *tls.Conn，直接断言成 *net.TCPConn 会失败 —— 旧实现就是
// 这么写的，导致 MAIN 信号通道上的 keepalive 根本没设上，半开连接只能等内核默认
// 的探测周期（7200s 起）才回收。这里先试直接断言，再试 tls.Conn.NetConn()。
func tcpConnOf(c net.Conn) (*net.TCPConn, bool) {
	if tcp, ok := c.(*net.TCPConn); ok {
		return tcp, true
	}
	type netConner interface {
		NetConn() net.Conn
	}
	if nc, ok := c.(netConner); ok {
		if inner := nc.NetConn(); inner != nil {
			if tcp, ok := inner.(*net.TCPConn); ok {
				return tcp, true
			}
		}
	}
	return nil, false
}

type Bridge struct {
	TunnelPort     int //通信隧道端口
	Client         sync.Map
	Register       sync.Map
	tunnelType     string //bridge type kcp or tcp
	OpenTask       chan *file.Tunnel
	CloseTask      chan *file.Tunnel
	CloseClient    chan int
	ipVerify       bool
	runList        *sync.Map //map[int]interface{}
	disconnectTime int
}

func NewTunnel(tunnelPort int, tunnelType string, ipVerify bool, runList *sync.Map, disconnectTime int) *Bridge {
	return &Bridge{
		TunnelPort: tunnelPort,
		tunnelType: tunnelType,
		// 有缓冲：避免 DealBridgeTask 忙时生产者（client 消息循环）阻塞（阶段三 G6）
		OpenTask:       make(chan *file.Tunnel, 128),
		CloseTask:      make(chan *file.Tunnel, 128),
		CloseClient:    make(chan int, 128),
		ipVerify:       ipVerify,
		runList:        runList,
		disconnectTime: disconnectTime,
	}
}

func (s *Bridge) StartTunnel() error {
	go s.ping()
	if s.tunnelType == "kcp" {
		logs.Info("server start, the bridge type is %s, the bridge port is %d", s.tunnelType, s.TunnelPort)
		return conn.NewKcpListenerAndProcess(beego.AppConfig.String("bridge_ip")+":"+beego.AppConfig.String("bridge_port"), func(c net.Conn) {
			s.cliProcess(conn.NewConn(c))
		})
	} else {

		// 明文桥接端口。
		//
		// RequireTLS=true（默认在「面板装了证书」时自动开启）时**不再监听**明文端口：
		// 面板都上了 HTTPS，桥接却还留着一个明文口，等于把 MD5(vkey) 静态凭据暴露在
		// 中间人面前 —— 抓一次就能重放接管隧道。关掉它比"提醒用户"可靠。
		// 需要明文（老客户端 / 内网自签场景）就在配置里显式写 bridge_require_tls=off。
		if RequireTLS {
			logs.Info("bridge: plaintext listener disabled (bridge_require_tls), only tls_bridge_port is served")
		} else {
			listener, err := connection.GetBridgeListener(s.tunnelType)
			if err != nil {
				return fmt.Errorf("bridge listener start: %w", err)
			}
			go func() {
				conn.Accept(listener, func(c net.Conn) {
					s.cliProcess(conn.NewConn(c))
				})
			}()
		}

		// tls
		if ServerTlsEnable {
			// 监听TLS 端口
			tlsBridgePort := beego.AppConfig.DefaultInt("tls_bridge_port", 8025)
			logs.Info("tls server start, the bridge type is %s, the tls bridge port is %d", "tcp", tlsBridgePort)
			tlsListener, err := net.ListenTCP("tcp", &net.TCPAddr{IP: net.ParseIP(beego.AppConfig.String("bridge_ip")), Port: tlsBridgePort})
			if err != nil {
				return fmt.Errorf("tls bridge listener start: %w", err)
			}
			go func() {
				conn.Accept(tlsListener, func(c net.Conn) {
					s.cliProcess(conn.NewConn(tls.Server(c, crypt.BuildTlsServerConfig())))
				})
			}()
		}
	}
	return nil
}

// requestClientLocalAddr asks the client for private/LAN IPs on the main signal conn.
// New clients reply with WriteLenContent; old clients ignore the flag and we time out.
func (s *Bridge) requestClientLocalAddr(id int, c *conn.Conn) {
	if c == nil || c.Conn == nil {
		return
	}
	if _, err := c.Write([]byte(common.REPORT_LOCAL_IP)); err != nil {
		return
	}
	_ = c.Conn.SetReadDeadline(time.Now().Add(2 * time.Second))
	defer func() {
		// clear deadline so health / later reads are not affected
		_ = c.Conn.SetReadDeadline(time.Time{})
	}()
	b, err := c.GetShortLenContent()
	if err != nil {
		logs.Trace("clientId %d did not report local addr (old client or timeout): %v", id, err)
		return
	}
	localAddr := strings.TrimSpace(string(b))
	if localAddr == "" {
		return
	}
	if client, err := file.GetDb().GetClient(id); err == nil {
		client.Lock()
		client.LocalAddr = localAddr
		client.Unlock()
		logs.Info("clientId %d local addr: %s", id, localAddr)
		file.GetDb().JsonDb.StoreClientsToJsonFile()
	}
}

// get health information form client
func (s *Bridge) GetHealthFromClient(id int, c *conn.Conn) {
	for {
		if info, status, err := c.GetHealthInfo(); err != nil {
			break
		} else if !status { //the status is true , return target to the targetArr
			file.GetDb().JsonDb.Tasks.Range(func(key, value interface{}) bool {
				markTunnelUnhealthy(value.(*file.Tunnel), id, info)
				return true
			})
			file.GetDb().JsonDb.Hosts.Range(func(key, value interface{}) bool {
				markHostUnhealthy(value.(*file.Host), id, info)
				return true
			})
		} else { //the status is false,remove target from the targetArr
			file.GetDb().JsonDb.Tasks.Range(func(key, value interface{}) bool {
				markTunnelHealthy(value.(*file.Tunnel), id, info)
				return true
			})

			file.GetDb().JsonDb.Hosts.Range(func(key, value interface{}) bool {
				markHostHealthy(value.(*file.Host), id, info)
				return true
			})
		}
	}
	s.delClientIfCurrent(id, c)
}

func markTunnelUnhealthy(v *file.Tunnel, clientID int, targetAddr string) {
	if v == nil {
		return
	}
	v.Lock()
	defer v.Unlock()
	if v.Client == nil {
		return
	}
	v.Client.RLock()
	owner := v.Client.Id
	v.Client.RUnlock()
	if owner != clientID || v.Mode != "tcp" || v.Target == nil {
		return
	}
	target := v.Target
	target.Lock()
	defer target.Unlock()
	if target.TargetArr == nil {
		target.TargetArr = common.TrimArr(strings.Split(target.TargetStr, "\n"))
	}
	target.TargetArr = common.RemoveArrVal(target.TargetArr, targetAddr)
	if !common.IsArrContains(v.HealthRemoveArr, targetAddr) {
		v.HealthRemoveArr = append(v.HealthRemoveArr, targetAddr)
	}
}

func markTunnelHealthy(v *file.Tunnel, clientID int, targetAddr string) {
	if v == nil {
		return
	}
	v.Lock()
	defer v.Unlock()
	if v.Client == nil {
		return
	}
	v.Client.RLock()
	owner := v.Client.Id
	v.Client.RUnlock()
	if owner != clientID || v.Mode != "tcp" || v.Target == nil {
		return
	}
	target := v.Target
	target.Lock()
	defer target.Unlock()
	if common.IsArrContains(v.HealthRemoveArr, targetAddr) && !common.IsArrContains(target.TargetArr, targetAddr) {
		target.TargetArr = append(target.TargetArr, targetAddr)
		v.HealthRemoveArr = common.RemoveArrVal(v.HealthRemoveArr, targetAddr)
	}
}

func markHostUnhealthy(v *file.Host, clientID int, targetAddr string) {
	if v == nil {
		return
	}
	v.Lock()
	defer v.Unlock()
	if v.Client == nil {
		return
	}
	v.Client.RLock()
	owner := v.Client.Id
	v.Client.RUnlock()
	if owner != clientID || v.Target == nil {
		return
	}
	target := v.Target
	target.Lock()
	defer target.Unlock()
	if target.TargetArr == nil {
		target.TargetArr = common.TrimArr(strings.Split(target.TargetStr, "\n"))
	}
	target.TargetArr = common.RemoveArrVal(target.TargetArr, targetAddr)
	if !common.IsArrContains(v.HealthRemoveArr, targetAddr) {
		v.HealthRemoveArr = append(v.HealthRemoveArr, targetAddr)
	}
}

func markHostHealthy(v *file.Host, clientID int, targetAddr string) {
	if v == nil {
		return
	}
	v.Lock()
	defer v.Unlock()
	if v.Client == nil {
		return
	}
	v.Client.RLock()
	owner := v.Client.Id
	v.Client.RUnlock()
	if owner != clientID || v.Target == nil {
		return
	}
	target := v.Target
	target.Lock()
	defer target.Unlock()
	if common.IsArrContains(v.HealthRemoveArr, targetAddr) && !common.IsArrContains(target.TargetArr, targetAddr) {
		target.TargetArr = append(target.TargetArr, targetAddr)
		v.HealthRemoveArr = common.RemoveArrVal(v.HealthRemoveArr, targetAddr)
	}
}

// delClientIfCurrent 只在「这条连接仍是该客户端当前的 signal」时才真正回收。
//
// 原来的 GetHealthFromClient 结尾无条件 s.DelClient(id)：客户端重连后，旧连接
// 的 health 协程稍后才退出，于是它把**刚建立的新 signal** 关掉、删掉 map 条目，
// 还向 CloseClient 发消息删掉该客户端的 NoStore 隧道 —— 表现为随机掉线、隧道
// 短暂消失，然后客户端又被逼着重连一次。
func (s *Bridge) delClientIfCurrent(id int, c *conn.Conn) {
	v, ok := s.Client.Load(id)
	if !ok {
		return
	}
	cl := v.(*Client)
	cl.mu.Lock()
	cur := cl.signal
	cl.mu.Unlock()
	if cur != c {
		return
	}
	s.DelClient(id)
}

// 验证失败，返回错误验证flag，并且关闭连接
func (s *Bridge) verifyError(c *conn.Conn) {
	c.Write([]byte(common.VERIFY_EER))
	c.Close()
}

func (s *Bridge) verifySuccess(c *conn.Conn) {
	c.Write([]byte(common.VERIFY_SUCCESS))
}

func (s *Bridge) cliProcess(c *conn.Conn) {
	// 握手 10s 超时：扫描/半开连接不会一直占着 goroutine；成功后清掉
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))

	//read test flag
	if _, err := c.GetShortContent(3); err != nil {
		logs.Info("The client %s connect error", c.Conn.RemoteAddr(), err.Error())
		c.Close()
		return
	}
	//version check（版本不匹配仍兼容放行；读失败则断开）
	if _, err := c.GetShortLenContent(); err != nil {
		c.Close()
		return
	}
	//version get
	var vs []byte
	var err error
	if vs, err = c.GetShortLenContent(); err != nil {
		logs.Info("get client %s version error", err.Error())
		c.Close()
		return
	}
	//write server version to client
	c.Write([]byte(crypt.Md5(version.GetVersion())))
	_ = c.SetReadDeadline(time.Now().Add(10 * time.Second))
	var buf []byte
	//get vKey from client
	if buf, err = c.GetShortContent(32); err != nil {
		c.Close()
		return
	}
	//verify
	id, err := file.GetDb().GetIdByVerifyKey(string(buf), c.Conn.RemoteAddr().String())
	if err != nil {
		logs.Info("Current client connection validation error, close this client:", c.Conn.RemoteAddr())
		s.verifyError(c)
		return
	} else {
		s.verifySuccess(c)
	}
	if flag, err := c.ReadFlag(); err == nil {
		// 握手完成，交给 typeDeal 做长连接
		_ = c.SetReadDeadline(time.Time{})
		s.typeDeal(flag, c, id, string(vs))
	} else {
		logs.Warn(err, flag)
		c.Close()
	}
	return
}

func (s *Bridge) DelClient(id int) {
	if v, ok := s.Client.Load(id); ok {
		cl := v.(*Client)
		cl.mu.Lock()
		signalToClose := cl.signal
		cl.signal = nil
		poolToClose := cl.pool
		cl.pool = nil
		cl.mu.Unlock()
		if signalToClose != nil {
			signalToClose.Close()
		}
		// 池里的流也是连接，客户端被删除时一并释放，不能留着占 fd
		if poolToClose != nil {
			poolToClose.Close()
		}
		s.Client.Delete(id)
		if file.GetDb().IsPubClient(id) {
			return
		}
		if c, err := file.GetDb().GetClient(id); err == nil {
			s.CloseClient <- c.Id
		}
	}
}

// use different
func (s *Bridge) typeDeal(typeVal string, c *conn.Conn, id int, vs string) {
	isPub := file.GetDb().IsPubClient(id)
	switch typeVal {
	case common.WORK_MAIN:
		if isPub {
			c.Close()
			return
		}
		if tcpConn, ok := tcpConnOf(c.Conn); ok {
			// add tcp keep alive option for signal connection
			_ = tcpConn.SetKeepAlive(true)
			_ = tcpConn.SetKeepAlivePeriod(5 * time.Second)
		}
		//the vKey connect by another ,close the client of before
		if v, ok := s.Client.LoadOrStore(id, NewClient(nil, c, vs)); ok {
			cl := v.(*Client)
			cl.mu.Lock()
			oldSignal := cl.signal
			cl.signal = c
			cl.Version = vs
			cl.mu.Unlock()
			cl.retryTime.Store(0)
			if oldSignal != nil {
				// 先告诉对端"这条连接作废"，再**主动关掉**：只写 clse 的话，旧连接
				// 会一直挂到内核 keepalive 才发现（手机切网/合盖很常见），期间
				// 它的 health 协程醒来还会走到 delClientIfCurrent —— 见那里的注释。
				oldSignal.WriteClose()
				oldSignal.Close()
			}
		}
		// Request private/LAN IPs from client. Old clients ignore the flag; short timeout keeps compatibility.
		s.requestClientLocalAddr(id, c)
		go s.GetHealthFromClient(id, c)
		logs.Info("clientId %d connection succeeded, address:%s ", id, c.Conn.RemoteAddr())
	case common.WORK_CHAN:
		muxConn := natpunch_mux.NewMux(c.Conn, s.tunnelType, s.disconnectTime)
		v, existed := s.Client.LoadOrStore(id, NewClient(muxConn, nil, vs))
		cl := v.(*Client)
		cl.mu.Lock()
		oldTunnel := cl.tunnel
		oldPool := cl.pool
		cl.tunnel = muxConn
		// 池必须跟着新 mux 重建：旧池里的流全在已关闭的旧连接上
		cl.startPoolLocked()
		cl.mu.Unlock()
		// 先关旧池再关旧 mux：反过来的话补池协程会往已关闭的 mux 里建流
		if oldPool != nil {
			oldPool.Close()
		}
		if existed && oldTunnel != nil && oldTunnel != muxConn {
			oldTunnel.Close()
		}
	case common.WORK_CONFIG:
		client, err := file.GetDb().GetClient(id)
		if err != nil || (!isPub && !client.ConfigConnAllow) {
			c.Close()
			return
		}
		if err := binary.Write(c, binary.LittleEndian, isPub); err != nil {
			logs.Warn("write isPub error: %v", err)
			c.Close()
			return
		}
		go s.getConfig(c, isPub, client, id)
	case common.WORK_REGISTER:
		go s.register(c)
	}
	c.SetAlive(s.tunnelType)
	return
}

// register ip
func (s *Bridge) register(c *conn.Conn) {
	var hour int32
	if err := binary.Read(c, binary.LittleEndian, &hour); err == nil {
		s.Register.Store(common.GetIpByAddr(c.Conn.RemoteAddr().String()), time.Now().Add(time.Hour*time.Duration(hour)))
	}
}

func (s *Bridge) SendLinkInfo(clientId int, link *conn.Link, t *file.Tunnel) (target net.Conn, err error) {
	//if the proxy type is local
	if link.LocalProxy {
		// 目标可能位于死链路上：不能无超时地等内核把 SYN 重传耗完（Linux 上 130 秒以上），
		// 那会把这个请求连同客户端连接一起挂着。用与转发目标一致的 link.Option.Timeout。
		target, err = net.DialTimeout("tcp", link.Host, link.Option.Timeout)
		return
	}
	if v, ok := s.Client.Load(clientId); ok {
		//If ip is restricted to do ip verification
		if s.ipVerify {
			ip := common.GetIpByAddr(link.RemoteAddr)
			if v, ok := s.Register.Load(ip); !ok {
				return nil, errors.New(fmt.Sprintf("The ip %s is not in the validation list", ip))
			} else {
				if !v.(time.Time).After(time.Now()) {
					return nil, errors.New(fmt.Sprintf("The validity of the ip %s has expired", ip))
				}
			}
		}
		var tunnel *natpunch_mux.Mux
		var pool *natpunch_mux.StreamPool
		cl := v.(*Client)
		cl.mu.Lock()
		tunnel = cl.tunnel
		pool = cl.pool
		cl.mu.Unlock()
		if tunnel == nil {
			err = errors.New("the client connect error")
			return
		}
		// 流池优先：池里是「已经 ack、对端正阻塞等 link」的流，
		// 直接拿来就省掉「下发建流 → 等 ack」这一整个公网往返。
		// Lease 是非阻塞的：池空立刻返回 false，退回原来的 NewConn 路径，
		// 所以最坏情况下的延迟不会比现在更差。
		//
		// 注意：命中之后这条流就离开池了，**不归还**；补池由 StreamPool 自己负责。
		if pool != nil {
			if pooled, ok := pool.Lease(); ok {
				target = pooled
			}
		}
		if target == nil {
			if target, err = tunnel.NewConn(); err != nil {
				return
			}
		}
		if err = sendLinkInfo(target, link); err != nil {
			logs.Info("new connect error ,the target %s refuse to connect", link.Host)
			return
		}
	} else {
		err = errors.New(fmt.Sprintf("the client %d is not connect", clientId))
	}
	return
}

// sendLinkInfo 把 link 通过一条新的 mux 流发给客户端；失败时必须关闭这条流。
//
// 原实现在 SendInfo 失败时直接 return，target 既不 Close 也不通知对端：
// 客户端已经 Accept 到这条流、正阻塞在 GetLinkInfo 读，要等整个 mux 关闭才释放。
// 每次失败都会漏一条流 + 一个协程，长期会把 mux 的 connMap 撑大。
func sendLinkInfo(target net.Conn, link *conn.Link) error {
	if _, err := conn.NewConn(target).SendInfo(link, ""); err != nil {
		_ = target.Close()
		return err
	}
	return nil
}

// SendShellResize 向客户端下发 shell 终端尺寸（带外控制消息，经 mux 独立流发送，与终端数据零混流）。
// 客户端旧版本不认识 shellresize 类型，会走默认分支忽略，不影响现有终端功能。
func (s *Bridge) SendShellResize(clientId int, shellID string, cols, rows int) error {
	link := &conn.Link{ConnType: "shellresize", ShellID: shellID, Cols: cols, Rows: rows}
	_, err := s.SendLinkInfo(clientId, link, nil)
	return err
}

func (s *Bridge) ping() {
	ticker := time.NewTicker(time.Second * 5)
	defer ticker.Stop()
	for {
		select {
		case <-ticker.C:
			// staleClient 记录一条待清理的客户端。删除前必须校验「快照里的 tunnel 与
			// signal 仍是当前持有的那两个」—— 只比 tunnel 不够：客户端重连时 MAIN
			// 先到、CHAN 后到，中间那一秒 tunnel 还是旧的（已关闭），只比 tunnel 会
			// 放行删除，把刚建立的 MAIN 关掉，用户看到"偶发掉两次"。
			type staleClient struct {
				id     int
				client *Client
				tunnel *natpunch_mux.Mux
				signal *conn.Conn
			}
			arr := make([]staleClient, 0)
			s.Client.Range(func(key, value interface{}) bool {
				v := value.(*Client)
				v.mu.Lock()
				tunnel := v.tunnel
				signal := v.signal
				if tunnel == nil && signal == nil {
					// 纯占位条目（NEW_CONF 注册后、MAIN 还没到）：不能按"半连接"
					// 累计淘汰。原来这里会把它当死连接，15 秒后 DelClient →
					// CloseClient 删掉刚注册的 NoStore 隧道；而客户端 Start 成功后
					// 不再重发配置，于是面板显示在线、隧道却永久消失。
					v.mu.Unlock()
					return true
				}
				if tunnel == nil || signal == nil {
					// 半连接分支同样带快照：重连时 MAIN 到达会把 retryTime 清零、
					// signal 换成新的，按旧快照删依旧是误杀。
					if v.retryTime.Add(1) >= 3 {
						arr = append(arr, staleClient{id: key.(int), client: v, tunnel: tunnel, signal: signal})
					}
					v.mu.Unlock()
					return true
				}
				isClose := tunnel.IsClose()
				v.mu.Unlock()
				if isClose {
					arr = append(arr, staleClient{id: key.(int), client: v, tunnel: tunnel, signal: signal})
				}
				return true
			})
			for _, it := range arr {
				// 快照与删除之间客户端可能已经重连，此时按旧快照删会踢掉新连接。
				if !it.client.connStillCurrent(it.tunnel, it.signal) {
					continue
				}
				logs.Info("the client %d closed", it.id)
				s.DelClient(it.id)
			}
		}
	}
}

// connStillCurrent 判断 ping 巡检时快照的 tunnel 与 signal 是否仍是该客户端当前持有的。
//
// ping 是"先快照、后删"，中间有窗口。两项都要比：
//   - 只比 tunnel 时，客户端重连的 MAIN 已经换上、CHAN 还没到的那个间隙会被放行，
//     于是刚建立的 MAIN 被关掉；
//   - 只比 signal 时，CHAN 重连而 MAIN 尚未更新同样会放行。
//
// 任一项不等都说明记录已经被新连接替换，不能再按快照删除。
func (c *Client) connStillCurrent(snapTunnel *natpunch_mux.Mux, snapSignal *conn.Conn) bool {
	if c == nil {
		return false
	}
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.tunnel == snapTunnel && c.signal == snapSignal
}

// get config and add task from client config
// getConfig 处理客户端自报配置（NEW_CONF / NEW_HOST / NEW_TASK 等）。
// authId 是握手阶段用 vkey 认证出的客户端 id —— 客户端自报的 Id 必须与它对齐，
// 否则就是"用自己的连接改别人的记录"。
func (s *Bridge) getConfig(c *conn.Conn, isPub bool, client *file.Client, authId int) {
	var fail bool
loop:
	for {
		flag, err := c.ReadFlag()
		if err != nil {
			break
		}
		switch flag {
		case common.WORK_STATUS:
			if b, err := c.GetShortContent(32); err != nil {
				break loop
			} else {
				var str string
				id, err := file.GetDb().GetClientIdByVkey(string(b))
				if err != nil {
					break loop
				}
				file.GetDb().JsonDb.Hosts.Range(func(key, value interface{}) bool {
					v := value.(*file.Host)
					if v.Client.Id == id {
						str += v.Remark + common.CONN_DATA_SEQ
					}
					return true
				})
				file.GetDb().JsonDb.Tasks.Range(func(key, value interface{}) bool {
					v := value.(*file.Tunnel)
					//if _, ok := s.runList[v.Id]; ok && v.Client.Id == id {
					if _, ok := s.runList.Load(v.Id); ok && v.Client.Id == id {
						str += v.Remark + common.CONN_DATA_SEQ
					}
					return true
				})
				binary.Write(c, binary.LittleEndian, int32(len([]byte(str))))
				binary.Write(c, binary.LittleEndian, []byte(str))
			}
		case common.NEW_CONF:
			var err error
			if client, err = c.GetConfigInfo(); err != nil {
				fail = true
				c.WriteAddFail()
				break loop
			} else {
				// 客户端自报的 Id **不可信**：GetConfigInfo 原样保留了 JSON 里的 Id，
				// 而 NewClient 会按这个 Id 直接 Store。于是任何开了「配置注册」
				// （ConfigConnAllow）的客户端，只要在配置里把 Id 写成别人的，
				// 就能覆盖对方整条记录（vkey / web 密码 / 黑白名单 / 到期时间）：
				// 原客户端永久验证失败，重启后 tasks/hosts 还会按 Id 重绑到攻击者记录。
				//
				// 规则：
				//   - 用公共 vkey 认证的（合成条目，NoStore）是**新设备自注册** → 分配新 Id；
				//   - 已有客户端只能更新自己的非管理字段；状态、配额、到期时间、黑白名单、
				//     面板凭据与传输策略均由服务端管理，不能由客户端配置反向覆盖。
				if authRec, aerr := file.GetDb().GetClient(authId); aerr == nil && authRec != nil {
					if authRec.NoStore {
						client.Id = 0
					} else {
						if client.Id != 0 && client.Id != authId {
							logs.Warn("client id %d tried to register as id %d, forced to own id", authId, client.Id)
						}
						client.Id = authId
						mergeManagedClientFields(authRec, client)
					}
				}
				// 自报 vkey 还要过字符集/长度校验：它会被原样写回、也会出现在面板
				// “一键部署”命令里（sh -s -- '<vkey>'），含引号/分号就是命令注入。
				if client.VerifyKey != "" && !file.ValidVerifyKey(client.VerifyKey) {
					logs.Warn("client id %d reported an invalid verify key, rejected", authId)
					fail = true
					c.WriteAddFail()
					break loop
				}
				// **客户端自报配置注册进来的，同样是一条真实设备，必须落盘。**
				//
				// GetConfigInfo() 会把它标成 NoStore（历史语义：这条路上来的都当临时件），
				// 而 server.go 的 CloseClient 分支会在连接断开时**删掉 NoStore 条目**。
				// 删掉之后 GetIdByVerifyKey 再也找不到它 —— 客户端**永久失联**：
				// 每次重连都停在"验证失败"，因为它连自报配置的机会都拿不到（验证在配置之前）。
				// 也就是说这类客户端**断一次线就再也回不来**，对一个专门管「无公网设备」的
				// 工具来说是最不能有的故障。
				//
				// 2026-10-06 在 sg 上真机复现：clientId 3 断开后被删，之后一直
				// "Validation key ... incorrect"，直到在服务端补回一条正式条目才好。
				//
				// 合成条目（public_vkey 那条，server.go 里 NewClient(vkey,true,true)）不走这里，
				// 仍然是 NoStore —— 它每次开机重建，且从不建立连接，不会被这条路径删掉。
				client.NoStore = false
				// 注册上限在 file.NewClient 内与 Id 分配/写入同一临界区校验；
				// 这里不再先查一次，避免并发注册突破上限，也避免上限已满时误伤重连。
				if err = file.GetDb().NewClient(client); err != nil {
					fail = true
					c.WriteAddFail()
					break loop
				}
				c.WriteAddOk()
				// 用**带长度前缀**的格式回传 vkey：原来这里裸写 32 字节，而客户端
				// 只 GetShortContent(16) 读 16 字节 —— 拿到的是截断的 key，
				// 后续 MAIN 永远 "Validation key incorrect"，还会让后续应答错位；
				// 服务端则留下一条持久化的孤儿客户端。两端同版本才有意义。
				if err := c.WriteLenContent([]byte(client.VerifyKey)); err != nil {
					logs.Error("write vkey to client %d error: %v", client.Id, err)
					break loop
				}
				// LoadOrStore：不覆盖活跃条目，旧连接（signal/tunnel/file）显式关闭（阶段三 G6）
				if old, loaded := s.Client.LoadOrStore(client.Id, NewClient(nil, nil, "")); loaded {
					cl := old.(*Client)
					cl.mu.Lock()
					if cl.signal != nil {
						_ = cl.signal.Close()
						cl.signal = nil
					}
					if cl.tunnel != nil {
						_ = cl.tunnel.Close()
						cl.tunnel = nil
					}
					cl.mu.Unlock()
				}
			}
		case common.NEW_HOST:
			h, err := c.GetHostInfo()
			if err != nil {
				fail = true
				c.WriteAddFail()
				break loop
			}
			h.Client = client
			if h.Location == "" {
				h.Location = "/"
			}
			if !client.HasHost(h) {
				if file.GetDb().IsHostExist(h) {
					fail = true
					c.WriteAddFail()
					break loop
				} else {
					file.GetDb().NewHost(h)
					c.WriteAddOk()
				}
			} else {
				c.WriteAddOk()
			}
		case common.NEW_TASK:
			if t, err := c.GetTaskInfo(); err != nil {
				fail = true
				c.WriteAddFail()
				break loop
			} else {
				ports := common.GetPorts(t.Ports)
				targets := common.GetPorts(t.Target.TargetStr)
				if len(ports) > 1 && (t.Mode == "tcp" || t.Mode == "udp") && (len(ports) != len(targets)) {
					fail = true
					c.WriteAddFail()
					break loop
				}
				if len(ports) == 0 {
					fail = true
					c.WriteAddFail()
					break loop
				}
				for i := 0; i < len(ports); i++ {
					tl := new(file.Tunnel)
					tl.Mode = t.Mode
					tl.Port = ports[i]
					tl.ServerIp = t.ServerIp
					if len(ports) == 1 {
						tl.Target = t.Target
						tl.Remark = t.Remark
					} else {
						tl.Remark = t.Remark + "_" + strconv.Itoa(tl.Port)
						tl.Target = new(file.Target)
						if t.TargetAddr != "" {
							tl.Target.TargetStr = t.TargetAddr + ":" + strconv.Itoa(targets[i])
						} else {
							tl.Target.TargetStr = strconv.Itoa(targets[i])
						}
					}
					tl.Status = true
					tl.Flow = new(file.Flow)
					tl.NoStore = true
					tl.Client = client
					tl.Password = t.Password
					tl.LocalPath = t.LocalPath
					tl.StripPre = t.StripPre
					tl.MultiAccount = t.MultiAccount
					if !client.HasTunnel(tl) {
						// 每客户端隧道数上限校验（F1-8）：max_tunnels_per_client=0 表示不限
						if maxTunnels := beego.AppConfig.DefaultInt("max_tunnels_per_client", 0); maxTunnels > 0 && file.GetDb().GetTaskCountByClient(client.Id) >= maxTunnels {
							fail = true
							c.WriteAddFail()
							logs.Warn("add task rejected: client %d task count >= max_tunnels_per_client %d", client.Id, maxTunnels)
							break loop
						}
						if err := file.GetDb().NewTask(tl); err != nil {
							logs.Notice("Add task error ", err.Error())
							fail = true
							c.WriteAddFail()
							break loop
						}
						if b := tool.TestServerPort(tl.Port, tl.Mode); !b {
							_ = file.GetDb().DelTask(tl.Id)
							fail = true
							c.WriteAddFail()
							break loop
						} else {
							s.OpenTask <- tl
						}
					}
					c.WriteAddOk()
				}
			}
		}
	}
	if fail && client != nil {
		s.DelClient(client.Id)
	}
	c.Close()
}

// mergeManagedClientFields 把服务端管理字段从现有记录合并到客户端上报的配置上。
//
// 配置注册只允许设备更新“它自己要暴露什么”（备注以及后续明确加入白名单的字段）；
// 连接状态、限额、到期时间、黑白名单、面板凭据、vkey 与压缩/加密策略都必须以服务端
// 记录为准。否则设备只要重连并提交一份 flow_limit=0 / expire_time= 的配置，就能
// 清掉管理员设置的配额。
func mergeManagedClientFields(existing, reported *file.Client) {
	if existing == nil || reported == nil {
		return
	}
	existing.RLock()
	defer existing.RUnlock()

	reported.VerifyKey = existing.VerifyKey
	reported.Status = existing.Status
	reported.IsConnect = existing.IsConnect
	reported.Addr = existing.Addr
	reported.LocalAddr = existing.LocalAddr
	reported.RateLimit = existing.RateLimit
	reported.Flow = existing.Flow
	reported.Rate = existing.Rate
	reported.NoDisplay = existing.NoDisplay
	reported.MaxConn = existing.MaxConn
	reported.WebUserName = existing.WebUserName
	reported.WebPassword = existing.WebPassword
	reported.ConfigConnAllow = existing.ConfigConnAllow
	reported.MaxTunnelNum = existing.MaxTunnelNum
	reported.BlackIpList = cloneStringSlice(existing.BlackIpList)
	reported.CreateTime = existing.CreateTime
	reported.LastOnlineTime = existing.LastOnlineTime
	reported.IpWhite = existing.IpWhite
	reported.IpWhitePass = existing.IpWhitePass
	reported.IpWhiteList = cloneStringSlice(existing.IpWhiteList)
	reported.ExpireTime = existing.ExpireTime
	reported.Version = existing.Version
	reported.Cnf = existing.Cnf
}

func cloneStringSlice(in []string) []string {
	if in == nil {
		return nil
	}
	return append([]string(nil), in...)
}
