package controllers

import (
	"fmt"
	"net"
	"strings"

	"github.com/NekoBoxHQ/NatPunch/server"

	"github.com/astaxie/beego"
)

// MetricsController 暴露流池计数（Prometheus 文本格式）。
//
// 只允许本机/内网访问：这些数字是运维内部信息（客户端数量、命中率），
// 面板本身可能挂在公网域名后面，不应该让任何人 scrpe。
//
// 只读接口，不影响任何状态；不接受参数。
type MetricsController struct {
	beego.Controller
}

func (c *MetricsController) Get() {
	// 默认关闭：这是运维内部接口，不该默认对外。
	if !beego.AppConfig.DefaultBool("metrics_enable", false) {
		c.Ctx.ResponseWriter.WriteHeader(404)
		_, _ = c.Ctx.ResponseWriter.Write([]byte("not found\n"))
		return
	}
	if !isInternalAddr(c.Ctx.Request.RemoteAddr) {
		c.Ctx.ResponseWriter.WriteHeader(403)
		_, _ = c.Ctx.ResponseWriter.Write([]byte("forbidden\n"))
		return
	}

	var b strings.Builder
	b.WriteString("# HELP natpunch_pool_idle 当前空闲（已 ack、等待 link）的流数量\n")
	b.WriteString("# TYPE natpunch_pool_idle gauge\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_idle{client=\"%d\"} %d\n", st.ClientId, st.Idle)
	}
	b.WriteString("# HELP natpunch_pool_size 目标池大小（stream_pool_size）\n")
	b.WriteString("# TYPE natpunch_pool_size gauge\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_size{client=\"%d\"} %d\n", st.ClientId, st.Size)
	}
	b.WriteString("# HELP natpunch_pool_hit_total 从池中取到现成流的次数\n")
	b.WriteString("# TYPE natpunch_pool_hit_total counter\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_hit_total{client=\"%d\"} %d\n", st.ClientId, st.Hits)
	}
	b.WriteString("# HELP natpunch_pool_miss_total 池为空、退回 NewConn 的次数\n")
	b.WriteString("# TYPE natpunch_pool_miss_total counter\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_miss_total{client=\"%d\"} %d\n", st.ClientId, st.Misses)
	}
	b.WriteString("# HELP natpunch_pool_fill_total 补池成功建立的流数量\n")
	b.WriteString("# TYPE natpunch_pool_fill_total counter\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_fill_total{client=\"%d\"} %d\n", st.ClientId, st.Fills)
	}
	b.WriteString("# HELP natpunch_pool_fill_errors_total 补池失败的流条数（含建流超时、对端拒绝）\n")
	b.WriteString("# TYPE natpunch_pool_fill_errors_total counter\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_fill_errors_total{client=\"%d\"} %d\n", st.ClientId, st.FillErrs)
	}
	b.WriteString("# HELP natpunch_pool_expire_total idle 超时被回收的流数量\n")
	b.WriteString("# TYPE natpunch_pool_expire_total counter\n")
	for _, st := range server.Bridge.PoolStats() {
		fmt.Fprintf(&b, "natpunch_pool_expire_total{client=\"%d\"} %d\n", st.ClientId, st.Expired)
	}

	c.Ctx.Output.Header("Content-Type", "text/plain; version=0.0.4; charset=utf-8")
	_ = c.Ctx.Output.Body([]byte(b.String()))
}

// isInternalAddr 判断 RemoteAddr 是否来自本机或内网。
func isInternalAddr(remote string) bool {
	host, _, err := net.SplitHostPort(remote)
	if err != nil {
		host = remote
	}
	ip := net.ParseIP(strings.TrimSpace(host))
	if ip == nil {
		return false
	}
	if ip.IsLoopback() {
		return true
	}
	return ip.IsPrivate()
}
