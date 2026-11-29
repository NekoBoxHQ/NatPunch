# 流池设计（Stream Pool）

> 状态：**已实现（第 ①②③ 步），待真机压测（第 ④ 步）**。
> 代码：`lib/natpunch_mux/mux_batch.go`（批量建流）、`lib/natpunch_mux/stream_pool.go`（池）、
> `bridge/bridge.go`（接入）、`cmd/natpunch/natpunch.go`（配置注入）。
> 目标：消除「公网新连接 → 服务端下发 link → 客户端建流」这一个公网 RTT。
> 参考实现：NodePass 的「逆向双端池」（`NodePassProject/nodepass`，BSD-3-Clause）。

---

## 0. 结论先行

| 项 | 结论 |
|---|---|
| 客户端要不要改 | **不用**，一行都不用 |
| mux 协议要不要改 | **不用**，不新增任何消息类型 |
| 改动范围 | 服务端两处：`lib/natpunch_mux` 加批量建流 + 池；`bridge` 取流时先查池 |
| 兼容性 | 新服务端 + 老客户端天然可用；配置置 0 即回到旧行为 |
| 预估工时 | 4 天（含测试） |

---

## 1. 现状链路（真实代码）

服务端收到公网连接后：

```
proxy.ProcessTunnel / ProcessHttp
  └─ BaseServer.DealClient                 server/proxy/base.go:134
      └─ Bridge.SendLinkInfo               bridge/bridge.go:498
          ├─ tunnel.NewConn()              ← 一次公网往返，等对端 ack
          └─ sendLinkInfo(target, link)    bridge/bridge.go:517
```

`NewConn` 的实现（`lib/natpunch_mux/mux.go:115`）：

```go
func (s *Mux) NewConn() (*conn, error) {
	conn := NewConn(s.getId(), s)
	s.connMap.Set(conn.connId, conn)
	s.sendInfo(muxNewConn, conn.connId, nil)   // ① 发出建流请求
	timer := time.NewTimer(time.Minute * 2)
	select {
	case <-conn.connStatusOkCh:   return conn, nil   // ② 等对端 ack
	case <-conn.connStatusFailCh: ...
	case <-timer.C:               ...
	}
}
```

客户端侧（`client/client.go`）：

```go
src, err := tunnel.Accept()        // 从 newConnCh 取出对端刚建的流
go s.handleChan(src)               // → GetLinkInfo() 阻塞读第一个数据包
```

**关键观察**：客户端 Accept 之后立刻阻塞在 `GetLinkInfo` 等 link。
所以**服务端提前把流建好、暂时不写 link，客户端就会安静地站在那里等** —— 这本身就是一个现成的池位。池化不需要任何新协议。

---

## 2. 协议层改动：只加 API，不加消息

### 2.1 新增两个方法（`lib/natpunch_mux/mux.go`）

```go
// NewConnAsync 只发送 muxNewConn，不等待对端 ack。
// 调用方负责后续 WaitConnReady 或 Close。
func (s *Mux) NewConnAsync() (*conn, error) {
	if s.isClose.Load() {
		return nil, errors.New("the mux has closed")
	}
	c := NewConn(s.getId(), s)
	s.connMap.Set(c.connId, c)
	s.sendInfo(muxNewConn, c.connId, nil)
	return c, nil
}

// WaitConnReady 等待某条流被对端确认（复用 conn 上已有的两个 chan）。
func (s *Mux) WaitConnReady(c *conn, deadline time.Time) error {
	t := time.NewTimer(time.Until(deadline))
	defer t.Stop()
	select {
	case <-c.connStatusOkCh:   return nil
	case <-c.connStatusFailCh: return errors.New("peer refused the stream")
	case <-t.C:                return errors.New("wait stream ack timeout")
	case <-s.done:             return errors.New("mux closed")
	}
}
```

### 2.2 批量建流：把 N 次往返压成 1 次

```go
// NewConnBatch 一次请求 n 条流：先连发 n 个 muxNewConn，再统一等 ack。
// 这 n 个包在 writeQueue 里连续出队，共用一次网络往返。
func (s *Mux) NewConnBatch(n int, timeout time.Duration) ([]net.Conn, error)
```

实现要点：

1. `n` 上限 **32**（防止一次把 writeQueue 打满，见 `mux_write_queue_max`）
2. 先循环 `NewConnAsync` 全部发出，再逐个 `WaitConnReady`
3. 部分失败：成功的进返回列表，失败的 `c.Close()`（会发 `muxConnClose` 并从 `connMap` 删除）
4. 全部失败返回 `nil, err`，调用方退化为按需 `NewConn`
5. **不做**：不新增 `muxPoolOpen` 之类的消息。新增消息意味着客户端要同步升级，违背「客户端零改动」

---

## 3. 池管理器

放在 **`lib/natpunch_mux/pool.go`**（而不是 bridge 包），原因是 `conn` 是包内未导出类型，池需要持有它；对外只暴露 `net.Conn`。

```go
type pooledConn struct {
	conn net.Conn   // 实际是 *conn
	at   time.Time
}

type StreamPool struct {
	mux   *Mux
	idle  chan pooledConn   // 有界，容量 = size
	size  int
	low   int
	ttl   time.Duration

	refillCh chan struct{}  // 非阻塞唤醒 filler
	done     chan struct{}
	wg       sync.WaitGroup

	hit, miss, fill, expire atomic.Uint64
}

func NewStreamPool(mux *Mux, size, low int, ttl time.Duration) *StreamPool // size<=0 → nil
func (p *StreamPool) Start()
func (p *StreamPool) Lease() (net.Conn, bool)   // 非阻塞：取到即 hit
func (p *StreamPool) Close()                     // 停 filler → 关所有 idle → 等 wg
```

### 3.1 状态机

```
          Start()
  Init ──────────→ Filling ⇄ Ready
                     │          │
                     │          └─ Lease() 命中 → (流离开池) → 触发补池
                     │
                     └─ Close() → Draining → Closed
```

单条流：

```
New ──muxNewConn──→ Pending ──ack──→ Idle ──Lease──→ Leased ──写 link──→ Active ──→ Closed
                       │                 │
                       └─fail/timeout───→ Closed
                                         │
                                    TTL 到期 → Closed
```

### 3.2 filler（单 goroutine）

```
for {
    缺口 := size - len(idle)
    if 缺口 == 0 { 等 refillCh 或 done; continue }
    n := min(缺口, 8)
    conns, err := mux.NewConnBatch(n, 10*time.Second)
    for _, c := range conns {
        select { case idle <- pooledConn{c, now}: default: c.Close() }   // 池满则丢弃
    }
    if err != nil { 记 fill_errors；退避 2s 后重试，避免 mux 异常时空转 }
}
```

**串行补池**是刻意的：并发补池会在毫秒级打出几十个 `muxNewConn`，正是 `writeQueue` 溢出关 mux 的触发条件。

### 3.3 reaper（单 goroutine）

每 30 秒扫一遍 idle 队列：`now - at > ttl` 的流直接 `Close()` 并计入 `expire`。
目的：中间设备把半开连接回收后，池里不会留着“看起来能用、写进去没反应”的僵尸流。

> 取出扫描需要遍历 channel，实现上用切片镜像或 `select` 轮转，避免阻塞 `Lease`。

### 3.4 Lease 语义

- 非阻塞：`select { case pc := <-idle: return pc.conn, true; default: miss++; refill(); return nil, false }`
- **不归还**：流被消费后就是一条正常连接，由原有的 `conn.CopyWaitGroup` 生命周期管理，池靠补池恢复水位
- `Close()` 之后 `Lease()` 一律返回 false

---

## 4. 接入点（改动最小化）

### 4.1 `bridge/bridge.go` 取流

```go
if v, ok := s.Client.Load(clientId); ok {
	c := v.(*Client)
	var target net.Conn
	if c.pool != nil {
		if pc, hit := c.pool.Lease(); hit {
			target = pc                 // 命中：对端早就在等 link
		}
	}
	if target == nil {
		target, err = c.tunnel.NewConn()  // 未命中：老路径，行为不变
		if err != nil { ... }
	}
	// 原有 sendLinkInfo(target, link) 不动
```

### 4.2 生命周期

`bridge/bridge.go` 的 `WORK_CHAN` 分支（`bridge.go:459`）：

```go
muxConn := natpunch_mux.NewMux(c.Conn, ...)
pool := natpunch_mux.NewStreamPool(muxConn, PoolSize, PoolLow, PoolTTL)
if pool != nil { pool.Start() }
// 存进 Client；替换 oldTunnel 时：
old.pool.Close()      // 先停池，再关 mux，避免 filler 往已关的 mux 写
oldTunnel.Close()
```

### 4.3 失败退化

`Lease` 命中的流可能已经在客户端侧被回收（比如客户端刚重启）。`sendLinkInfo` 返回错误时：

- 记一次 `pool_write_error`
- **不重试**当前连接（重试会放大延迟），直接走现有错误路径关掉公网连接
- 下一次请求自然会 miss 并走新流

---

## 5. 配置项

| 键 | 默认 | 说明 |
|---|---|---|
| `stream_pool_size` | `8` | 每客户端预建流数；`0` = 关闭池化，完全回到旧行为 |
| `stream_pool_low` | `3` | 低水位：池内少于它时主动补 |
| `stream_pool_ttl` | `300` | idle 流存活秒数，超时回收 |

注入位置照 `mux_write_queue_max` 的写法（`cmd/natpunch/natpunch.go:92`）：

```go
bridge.PoolSize = beego.AppConfig.DefaultInt("stream_pool_size", 8)
bridge.PoolLow  = beego.AppConfig.DefaultInt("stream_pool_low", 3)
bridge.PoolTTL  = beego.AppConfig.DefaultInt("stream_pool_ttl", 300)
```

按 AGENTS.md 第 5 条：**配置缺失不能让功能静默停用**，所以默认 8（启用），而不是 0。

---

## 6. 观测

接入即将做的 `/metrics` 后暴露：

| 指标 | 类型 | 用途 |
|---|---|---|
| `natpunch_pool_idle` | Gauge | 当前空闲流数 |
| `natpunch_pool_hit_total` | Counter | 命中次数 |
| `natpunch_pool_miss_total` | Counter | 未命中次数 |
| `natpunch_pool_fill_total` | Counter | 补池成功条数 |
| `natpunch_pool_fill_errors_total` | Counter | 补池失败次数 |
| `natpunch_pool_expire_total` | Counter | TTL 回收条数 |
| `natpunch_pool_lease_seconds` | Histogram | Lease 到写 link 的耗时 |

日志：只在「首次填充完成」「连续 3 次补池失败」时打 warn，常规路径零日志（避免每条连接刷屏）。

**判断标准**：`hit / (hit+miss)` 长期应 > 0.9；若命中率高但延迟没降，说明瓶颈在别处（mux 队头阻塞），届时再评估 NodePass 式的旁路方案。

---

## 7. 兼容性矩阵

| 组合 | 结果 |
|---|---|
| 新服务端 + 老客户端 | ✅ 无新消息；老客户端照常 Accept 并阻塞在 `GetLinkInfo` |
| 新服务端 + 新客户端 | ✅ 客户端无改动，无差异 |
| 老服务端 + 新客户端 | ✅ 客户端代码完全没动 |
| 回滚 | `stream_pool_size=0` 立刻回到旧行为，无需降级二进制 |
| 升级中途 CHAN 重连 | 旧 mux 的池随 `oldTunnel.Close()` 一起释放，新 mux 重建池 |

---

## 8. 风险与对策

| 风险 | 对策 |
|---|---|
| 半开流被 NAT / 防火墙回收 | TTL 300s + mux 已有 5s 心跳保活；写入失败走 miss 退化 |
| 批量预开打满 writeQueue | 每批 ≤8，总量 ≤32；补池串行 + 失败退避 |
| 客户端 goroutine 增长 | 每条 idle 流复用既有 Accept 路径（1 goroutine + 缓冲），size 可调；8 条约 64KB |
| 池被瞬时并发打空 | `Lease` 非阻塞，miss 直接走老路径，不排队等池 |
| 关闭竞态（`Accept` 里 close/send 并发的旧教训） | 池内 Close 一律走 `conn.Close()`，不直接操作 channel；`Close()` 先停 filler 再 drain |
| 流 id 回绕 | 池 size 小（默认 8），不触碰 `getId()` 回绕边界 |

---

## 9. 测试计划

### 单元测试（`lib/natpunch_mux`）

1. `TestNewConnBatch_Success`：mock 对端回 n 个 ack，返回 n 条
2. `TestNewConnBatch_PartialFail`：1 条回 fail → 返回 n-1，失败的流不在 `connMap` 残留
3. `TestNewConnBatch_Timeout`：对端不响应 → 超时后 `connMap` 清空、goroutine 数回落
4. `TestStreamPool_TTL`：构造过期 `at`，reaper 回收并计数
5. `TestStreamPool_LeaseMiss`：`size=0` 时永远 miss
6. `TestStreamPool_Close`：`Close()` 后 `Lease()` 返回 false，重复 `Close()` 不 panic

### 集成测试（隔离实例）

7. `stream_pool_size=8`，连续 100 次请求：`hit_ratio` ≥ 0.9，无连接失败
8. `stream_pool_size=0`：与当前版本行为一致（回归基线）
9. 客户端重启：池内流全部失效 → 下一次请求 miss 并自愈，不出现挂死

### 并发门禁

```shell
go vet ./...
go test ./...
go test -race ./...
```

### 性能对比

同一台机器、同一条隧道，各跑 50 次：

```shell
curl -o /dev/null -s -w '%{time_starttransfer}\n' https://<隧道地址>/
```

取中位数与 P95，池开 vs 池关各一组，写进 CHANGELOG 的验收结论。

---

## 10. 工作量拆分（建议按提交切开）

| 提交 | 内容 | 工时 |
|---|---|---|
| ① | `NewConnAsync` / `WaitConnReady` / `NewConnBatch` + 单测 | 1 天 |
| ② | `StreamPool` + 单测（含 TTL、Close、泄漏） | 1.5 天 |
| ③ | 接入 `bridge.SendLinkInfo` + 配置注入 + 文档 | 0.5 天 |
| ④ | 集成测试 + 压测数据 + CHANGELOG | 1 天 |

---

## 11. 明确不做

- 不新增 mux 消息类型，不改客户端
- 不做 NodePass 式「旁路 mux 的裸连接池」（B 方案）——先用本方案的 hit/miss 和延迟数据判断是否必要
- 不在本批引入 QUIC / 负载均衡组 / 热重载（各自独立评估）
