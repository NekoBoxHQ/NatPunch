# Changelog

本项目为 GPLv3 许可的内网穿透项目，派生关系与上游差异见 NOTICE。

## v2026.12.11

### 变更

- **客户端与隧道 / 代理列表的行高统一为 44px，与表头一致。** 公共布局
  `web/views/public/layout.html` 把 bootstrap-table 的 `th` 和 `tbody td` 固定为
  `height: 44px`，数据行上下内边距改为 1px；行内 `.btn` 上下内边距统一为 5px。
  实测表头、数据行和单元格从原来的 43.56px / 55.5px 统一为 44px，状态框与按钮
  均为 31.5px。客户端列表、隧道管理、HTTP 代理、SOCKS 代理、Shadowsocks 列表
  共用这套样式；SSH 终端页不是表格，不在本次调整范围内。

## v2026.12.10

### 变更

- **隧道管理列表的默认顺序改为跟随客户端列表的手动顺序。** 排序键：`Client.Sort` 升序 →
  `Client.Id` 升序 → 隧道 `Id` 升序（原来是按 `Client.Id`）。在客户端列表拖动调整后，
  隧道管理里各客户端的隧道分组顺序跟着变。按列头排序时仍按该列。
- **去掉隧道管理列表的行展开（`detailView`）。** 第一列的「+」展开格、`onExpandRow`、
  `onLoadSuccess`（detail-view 语言处理）和 `detailFormatter` 整段删除，复选框成为第一列。

## v2026.12.09

### 新增

- **客户端列表支持上下拖动调整顺序。** 每行最左列（原「+」展开列）改成 `⋮⋮` 拖动把手：
  按住上下拖，行实时换位；松手后 `POST /client/saveorder` 把新顺序写到服务端
  `Clients[].Sort` 并持久化（`clients.json`），刷新 / 重新登录后顺序保持。鼠标、触屏都可用；
  仅管理员可用；按其它列排序时把手变淡并提示先取消列排序。
- `file.Client` 新增 `Sort` 字段：默认排序 = Sort 升序、同值按 Id（存量记录 Sort=0，和以前
  按 Id 排一致）；客户端上报配置（NEW_CONF）时保留 Sort，不会被冲掉。

### 变更

- **移除客户端列表的行展开（`detailView`）。** 原来的第一列「+」展开按钮、`onExpandRow`、
  `detailFormatter` 整段删除——该列的位置改成了拖动排序把手。

## v2026.12.08

### 新增

- **同域名多隧道 Cookie 隔离（`tunnel_cookie_isolation`，默认 `false`）。**
  同一域名不同端口访问多个 `tcp+udp` 且 `Https=true` 的隧道时，浏览器 Cookie 不按端口隔离
  （RFC 6265）：在 A 登录后切到 B 再切回 A，B 写的同名会话 Cookie 已把 A 的覆盖，只能重新登录。
  开启后服务端在 TLS 终止后做 Cookie 命名空间隔离：响应 `Set-Cookie` 的 Cookie 名加
  `npiso<端口>_` 前缀，请求 `Cookie` 只保留本隧道前缀、去掉前缀再转发给内网（其它前缀/无前缀的丢弃）。
  地址、端口、证书都不变，也不需要子域名。
- 只按 HTTP/1.1 解析（keep-alive 多请求、chunked、HEAD、1xx、100-continue、101 Upgrade 后透传）；
  首包嗅探不是 HTTP 的流量原样透传。客户端启用了 IP 白名单的隧道不走此路径（回退原转发）。
  流量照旧计入客户端/隧道流量。

### 升级注意

- 打开 `tunnel_cookie_isolation=true` 后，浏览器里原来无前缀的旧会话 Cookie 会被丢弃，
  各个站点需要重新登录一次；之后再切换不再互相顶掉。

## v2026.12.07

### 修复

- **客户端离线时「隧道」按钮仍然显示绿色。** `npMarkTunnelButtons()` 之前只看
  `tunnelCounts[id] > 0`（名下有隧道就上绿色 `np-btn-online`），没看该客户端是否在线：
  离线客户端的「连接」列已经是灰色，但名下的隧道还留在库里，按钮照旧发绿。
  现在 `responseHandler` 同时从 `res.rows[].IsConnect` 记下在线表 `window.npClientOnline`，
  上色条件改为 `counts[id] > 0 && online[id]`：**在线且有隧道才绿**，离线回退默认深色。

## v2026.12.06

### 新增

- **快捷命令可以上下拖动换位置。** 每行左侧新增 `⋮⋮` 把手（Pointer Events，鼠标和触屏都能用）：
  按住上下拖，行实时换位；松手后把新顺序写回 `SERVER_CMDS.customs` 并保存
  （`conf/quick_cmds.json`，所有设备生效）。只重排可见命令，被 `hidden` 命中的条目保持原位。

### 变更

- v2026.12.05 里的「抽屉高度拖动把手」不是这次想要的拖动（把「上下拉动」理解成了调抽屉高度），
  本版移除把手与相关代码；**底部抽屉（不盖终端输出）和竖屏主机名限宽保留**。

## v2026.12.05

### 新增

- **终端页（手机 / 竖屏）：快捷命令改成底部抽屉，不再盖住终端输出。** ≤768px 或竖屏 ≤1024px 时，
  抽屉与终端同在 `.tp-main` 的纵向 flex 里，占自己的高度；终端区相应变矮并自动重新 fit
  （行数变少，但输出不被遮）。点一条命令后抽屉自动收起，终端恢复全高。
- **抽屉高度可上下拖动。** 顶部 20px 把手（Pointer Events，触屏可用）：上拖变高、下拖变矮
  （64px ~ 终端区高度的 72%），拖动时实时 `sendResize()`；高度存在
  `localStorage.np_term_cmds_h`。桌面端仍是固定宽度的右侧栏，不受影响。

### 变更

- **竖屏手机顶栏的主机名不再把顶栏撑开。** 主机名 chip 限宽 30vw（≤480px 为 26vw），
  名字单行省略；≤480px 时隐藏「终端」标题把宽度让给主机名。
- 抽屉是全宽的，恢复此前 25vw 窄栏里隐藏的编辑 / 删除按钮，命令文本恢复单行显示。

## v2026.12.04

### 变更

- **`stream_pool_ttl` 默认 300 → 1800 秒。** 半个月实测（397 份小时采样、5 个客户端）：命中率
  100%（`miss_total` 全程 0）、`idle` 恒为 16；但空闲期每小时约有 880 条 idle 流被 TTL
  整批回收再重建，其中约 95% 从未被使用（末份快照 `expire_total` 44,058 / `fill_total` 45,260）。
  mux 自身已有 5s 心跳保活，idle 流只是同一条 mux 里的逻辑流，300s 的 TTL 过于保守；
  1800s 把 churn 降到约 1/6，池命中收益不变。这只是默认值变化，逻辑未改；
  想回到旧行为在 conf 里设 `stream_pool_ttl=300` 即可（配置项，不用降级二进制）。

### 修复

- **依赖与工具链：`golang.org/x/net` 0.59.0 → 0.64.0，CI Go 1.26.11 → 1.26.12。**
  发布前 `govulncheck` 报了 6 个标准库漏洞（GO-2026-7037 / 7038 / 7039 / 7049 / 7051 / 7052，
  修在 Go 1.27.5 / 1.26.12）以及 `golang.org/x/net` 的 7051 / 7052（修在 v0.64.0）；
  同时把 x/crypto / x/sys / x/text / x/sync 带到对应版本。换 Go 版本会改变
  `minisign-check` 的构建产物哈希，三个安装脚本里的 `MSC_SHA256_*` 信任锚已同步更新。

## v2026.12.03

### 变更

- **`/metrics` 默认关闭，需要显式 `metrics_enable=true`。** 之前只要来源是本机/内网就能读；
  而“来源是内网”依赖反向代理的回源地址——当前部署回源写的是公网 IP，所以拦得住；
  哪天改成 `proxy_pass http://127.0.0.1:8080` 或加一层同机 nginx，就会静默变成公网可读。
  现在默认返回 404，开启后仍保留第二道来源校验（公网一律 403）。
  **升级后需要在 conf 里加 `metrics_enable=true` 才能继续看池计数。**
- **服务端发布包不再包含运行时数据文件。** 之前 `cp -r conf` 会把 0 字节的
  `clients.json` / `tasks.json` / `hosts.json` / `global.json` 打进包，整包解压到
  `/opt/natpunch` 会清空线上客户端与隧道（已真实发生一次：5 台客户端变 1 台）。
  现在只带 `conf/natpunch.conf` 与 `conf/multi_account.conf`，并在出包时校验这四个文件
  不得出现，出现即构建失败。
  > 注意：`conf/natpunch.conf` 仍是模板，整包解压依然会覆盖线上配置——
  > “升级只取 `./natpunch`”这条纪律继续保留，本次只是堵掉“整包解压会清空数据”这个不可逆的坑。

## v2026.12.02

### 新增

- **客户端列表的「隧道」按钮按有无隧道着色。** 该客户端名下有隧道时，按钮用与「在线」徽章
  完全相同的绿底白字（`#22C55E`）；没有隧道时保持原来的深色。列表接口
  （`/client/list`）随之多返回一个 `tunnelCounts` 字段（`{"客户端id": 条数}`），
  前端在行渲染完成后统一加 `np-btn-online` class。翻页、搜索、刷新都会重新计算。

### 修复

- **`TunnelCountByClient` 读 `Tunnel.Client` 时补读锁。** 面板「编辑隧道」会持
  `t.Lock()` 改写 `t.Client`，原来直接读指针和 `Id` 构成数据竞争。按
  `GetTaskCountByClient` 的既有约定改成 `t.RLock()` 取指针、`cl.RLock()` 取 Id，
  并新增一个与写侧并发的 `-race` 回归用例（修前必 FAIL）。

## v2026.12.01

### 新增

- **流池：预建 idle 流，省掉「下发建流 → 等 ack」那一次公网往返。** 服务端为每个客户端预建
  `stream_pool_size` 条「已 ack、还没写 link」的 mux 流，新连接直接取池位。客户端零改动：它
  Accept 后本来就在 `GetLinkInfo` 等 link，池位与普通流对客户端完全同构。池空时退回 `NewConn()`，
  最坏延迟与旧路径一致；`stream_pool_size=0` 立即回到旧行为，回滚不需要降级二进制。
  补池串行、单批最多 32 条（避免打满 writeQueue —— 队列满会关闭整条 mux）。
- **`GET /metrics`（Prometheus 文本）**，7 个按 client 打标签的计数器：`pool_idle` / `pool_size` /
  `pool_hit_total` / `pool_miss_total` / `pool_fill_total` / `pool_fill_errors_total` / `pool_expire_total`。
  仅本机与内网来源可访问，其余返回 403。

### 变更

- **`stream_pool_size` 默认 8 → 16。** 20 并发实测：8 条命中率仅 48%~68%，第 4 组 P95（87.7ms）
  比关闭池化（81.1ms）还差；16 条命中率 100%、P95 60.9ms。并发更高的部署按「≥ 2× 同时访问数」上调。
- **补池批量由固定 8 条改为 `min(缺口, 32)`。** 固定 8 条在并发下追不上消耗，是命中率低的主因。
- **移除 `stream_pool_low`。** 该参数未随任何版本发布，无需迁移；补池一律补到 `stream_pool_size`。

### 修复

- **`pool_fill_errors_total` 改为按条计数。** 原来只在「整批建流全部失败」时 +1；`NewConnBatch`
  只要一条 ack 成功就返回 nil，部分超时的流被静默关闭，指标因此恒为 0。现在按 `n - len(conns)` 累加。
- **TTL 回收后立即补池。** 过去只在剩余空闲流低于低水位时才唤醒补池，部分过期时池会停在
  `stream_pool_size` 以下，直到下一条真实连接到来。现在回收后无条件唤醒，缺口由补池循环自行计算。
- **依赖：`gorilla/websocket` 升到修复 GO-2026-6278 的版本。**

### 实测

.111 → iStoreOS（隧道 21001 → 127.0.0.1:80），每组 200 请求 / `-P 20`：

| 池大小 | 中位 | P95 | 命中 | 未命中 | 命中率 | 非 200 |
|---|---|---|---|---|---|---|
| 8 | 48.6 ms | 84.8 ms | 144 | 57 | 71.6% | 0 |
| 16 | 42.4 ms | 60.6 ms | 201 | 0 | 100% | 0 |

串行单发（50 次/组）两组差值稳定在 44.6~48.3ms，等于该链路一个公网往返 —— 省掉的就是建流 ack 那次往返。

覆盖边界：单客户端、单隧道、HTTP 短连接、amd64 服务端、20 并发。未覆盖：多客户端、UDP、
HTTPS 终止、arm/mips 平台、长时间 TTL 回收。

### 行为变更

- 服务端默认开始为每个客户端连接预建 16 条 idle 流。老客户端（v2026.11.03 / v2026.11.05）零感知。
- `/metrics` 不要求登录，只限制来源为本机/内网。若面板挂在同机反代、且反代回源写的是
  `127.0.0.1`，该限制会失效（当前部署回源写的是公网 IP，不受影响）。

## v2026.11.05

### 修复

- **前台安装路径补上连通性校验。** 首次安装（或客户端原本停着）走的是前台分支，过去成功判据只有
  「进程活着 + 自启已注册」——指纹写错时客户端每 5 秒重试、进程稳稳活着，脚本照样打印
  「安装成功 ✓」，运维在 NAT 机上只能靠猜。现在复用脱离会话路径的 `svc_connected`
  （6 次采样、至少 4 次采到 ESTAB），未连上时明确报错并 `exit 4`，同时列出三类常见原因
  （指纹不匹配 / vkey 错误 / 端口不可达）。
- **安装摘要的地址口径修正。** 面板是明文 HTTP（TLS 由外层反代终止）时，域名通常解析到反代，
  贴 `http://域名:端口` 点不开；现在只有面板自身 HTTPS 才用域名，否则回退公网 IP。
  `panel_url()` 同步修正，启动 / 重启 / 状态 / 升级的输出一致。
- **安装摘要与状态页新增「客户端连接」地址。** 按 `tls_enable` 输出
  `https://域名:桥接TLS端口` 或 `http://公网IP:明文桥接端口`，装完就能看到客户端该连哪，
  不用去翻配置。

### 变更

- Release 正文新增「升级前请留意」小节，指向 CHANGELOG 并提示「行为变更」会单列。

## v2026.11.04

### 修复

- **单条流的 panic 不再带走整个客户端进程（含子 goroutine）。** 客户端过去对每条 mux 流的处理
  goroutine 没有 `recover`：任意一条流（例如面板终端）panic 都会让进程退出，同机所有隧道一起断，
  现场只留下「进程消失」而没有栈。现在 `handleChan` 外层兜住 panic，记录完整栈到客户端日志、
  只关闭这条流；`recover` 只对所在 goroutine 生效，所以 shell 的 `io.Copy`、http 的
  `CopyBuffer` 这两个子 goroutine 也改为经 `SafeGo` 启动 —— 它们写的正是 snappy/加密包装，
  是最容易出问题的落点。`main` 的 vkey 重连循环同样加了隔离，panic 后走 5 秒重连而不是退出，
  且与「正常断线」分两行日志，避免排查时误读。
- **面板终端的关闭路径改为幂等。** 主流程与 `io.Copy` goroutine 会并发对同一个
  `srcConn` 调 `Close()`，而该连接在 `Compress/Crypt` 生效时是 snappy / 加密包装，
  `Close` 不是并发安全的。现在两条路径共用 `onceClose`，只真正关闭一次。

### 行为变更

- **配置模式（`--conf_path`）下 `auto_reconnection` 缺省由 `false` 改为 `true`。** 旧实现缺键即
  `false`，而配置模式的进程由 `main` 的 `select{}` 常驻：首次掉线后 `StartFromFile` 直接 return，
  既不重连也不会被 supervisor 拉起，表现为「面板显示离线、设备再也不回来」，只能人工重启。
  显式写 `auto_reconnection=false` 仍然生效。`docs/config-reference.md` 已同步说明。

## v2026.11.03

### 修复

- **accept 循环遇临时错误不再空转。** `lib/conn` 的 accept 循环过去只识别两条「已关闭」错误串，
  其余错误（典型是 `EMFILE/ENFILE`，即 fd 耗尽）会零延迟重试：CPU 打满、日志刷屏，
  期间新连接一律进不来，且无法自愈。现在按 `net.ErrClosed` 与三条历史错误串判定终止，
  临时错误按 100ms→1s 指数退避；KCP 的 accept 路径同样处理。
- **端口复用的唯一监听入口不再因一次临时错误永久消失。** `lib/pmux` 的 accept 循环原来遇错
  直接 `return`，端口复用模式下这是 web/桥接共用的唯一入口，一次 `EMFILE` 就会让面板与桥接
  全部拒绝连接、只能重启。现在与 `lib/conn` 共用同一套退避与终止判定。
- **发送 link 失败时不再泄漏 mux 流。** `bridge.SendLinkInfo` 在写 link 失败时只 `return`，
  没关闭刚建立的 mux 流：客户端已 Accept 到这条流、正阻塞在读 link，要等整个 mux 关闭才释放，
  每次失败漏一条流加一个协程。现在失败即关闭该流。
- **ping 清理客户端前校验快照身份，避免误杀刚重连的连接。** ping 巡检是「先快照、后删」，
  而客户端重连是 MAIN 先到、CHAN 后到；旧实现只比快照里的 tunnel，会在「新 MAIN 已上、
  新 CHAN 未到」的间隙放行删除，把刚建立的 MAIN 关掉（表现为偶发连续掉两次）。
  现在 tunnel 与 signal 两者都要与快照一致才删。
- **TLS 桥接下 MAIN 的 keepalive 真正生效。** 旧实现对 `*net.TCPConn` 直接断言，TLS 桥接时
  `c.Conn` 是 `*tls.Conn`，断言失败导致信号通道的 keepalive 从未设置，半开连接只能等内核
  默认探测周期（7200s 起）才回收。现在先直接断言、再经 `tls.Conn.NetConn()` 取底层 TCP 连接。

### 行为变更

- **`disconnect_timeout` 的语义由「心跳次数」改为「秒」。** 旧实现把它直接当作 mux 心跳的
  判定次数（每 5 秒一次），配置 60 实际要 **60 × 5s ≈ 300 秒** 才判死；链路半开（手机切网、
  公网 IP 变化、NAT 表项回收等没有 RST 的场景）时，面板仍显示在线、公网请求全部挂住，
  最长要等 5 分钟才重连。现在按秒解释：配 60 就是 60 秒，未配置同样按 60 秒；TCP 与 KCP
  使用同一套换算，不足 15 秒的配置按 3 个心跳处理，避免抖动导致误判。
  高低版本混跑是安全的：阈值只在各自进程内使用，不参与协议握手，老客户端仍按旧语义判死，
  互不影响，不需要强制同步升级。

## v2026.11.02

### 修复

- **安装/升级脚本在 OpenWrt（busybox）上下载失败。** `install.sh` / `uninstall_client.sh` /
  `install_server.sh` 里的 wget 调用带了 GNU 专有的 `--timeout` / `--tries`；busybox 的 wget
  不认这两个参数，会直接失败但看起来像"下载了空内容"，于是版本号读不到、自建源的 `dl` 根目录
  被误当成版本目录（去下 `.../dl/linux_amd64_client.tar.gz` 而 404）。
  现在统一为：优先 `uclient-fetch`（OpenWrt 原生），其次 `curl`，最后 `wget -T/-t`。
- **回归测试**：`test/upgrade_logic_test.sh` 增加下载器参数可移植性检查——三个脚本都不许出现
  GNU 专有的 wget 参数，且必须带 `uclient-fetch` 分支。

## v2026.11.01

### 修复

- **快捷命令保存失败（请求体 64KB 上限）。** 终端页保存快捷命令的接口把请求体限制在 64KB，
  命令较多或较长时（例如把整段安装脚本嵌进命令里），整个列表早已接近上限；再加一条就会被
  `io.LimitReader` 截断，`json.Unmarshal` 失败后接口返回 `bad request`，前端表现为「加了没保存」。
  上限改为 1MB，正常使用规模下不会再触发。

### 构建

- **Go 工具链 1.26.10 → 1.26.11**（修 `net/http` 的 GO-2026-6859，否则 govulncheck 直接失败）。
  工具链变更会改变 `minisign-check` 产物哈希，四个架构的 `MSC_SHA256_*` 信任锚已在
  `install.sh` / `install_server.sh` / `uninstall_client.sh` 中同步更新。

## v26.10.82

### 修复

- **客户端编辑保存时自锁。** `v26.10.81` 在持有客户端写锁后调用 vkey 唯一性校验，
  校验遍历到当前客户端时再次请求同一把读锁，导致编辑用户名等保存操作永久卡住。
  现在所有跨客户端校验都在加锁前完成，写锁只保护最终字段更新，并增加回归测试
  防止锁顺序再次退化。

## v26.10.81

### 安全

- **客户端配置注册不能再覆盖服务端管理字段。** 已有客户端重连时，状态、流量/带宽/连接/隧道限额、到期时间、黑白名单、面板凭据、vkey 和压缩/加密策略均以服务端记录为准，避免设备用本地配置清除管理员配额。
- **代理链路上的 TLS 不再静默失效。** `proxy_url` 拨号成功后会在最终连接上执行 TLS 与指纹校验；`tls_enable` 与 KCP 的无效组合改为启动失败。
- **SOCKS5 / WebSocket 半配置认证修复。** 用户名或密码任一非空即要求认证，避免空密码配置退化成开放代理。
- **GitHub OAuth 改用不可变数字 ID。** 新配置键为 `github_admin_ids`；旧 `github_admin_login` 不再授权，未补数字 ID 时 OAuth fail-closed。
- **日志和数据面脱敏。** 移除 vkey、面板密码、IP 白名单密码的明文日志；UDP 流量上限改用加锁快照读取。

### 修复

- HTTPS 管理面板和 HTTPS 隧道代理补齐 TLS 握手、请求头与空闲超时，降低慢连接占用。
- Mux 对端拒绝或提前关闭时立即唤醒 `NewConn`，并在失败路径回收流，不再固定等待两分钟。
- 客户端/隧道注册上限改为同临界区检查，`UpdateClient` 统一立即持久化。
- 启停/删除等带副作用的面板接口只接受 POST。
- 修正配置值含 `=` 时被截断、IPv6 来源地址处理、公网 IP 判断和极端 CPU 数据下的仪表盘显示。

## v26.10.57

### 变更

- **SSH 终端页重做：整页铺满视口的深色工作区，顶栏放状态，快捷命令收进侧栏。**

  旧版是三块互不相干的元素压在壁纸背景上 —— 一块纯黑方块、下面悬空的透明输入框、
  右边不带容器的裸文字列表；终端只占 `66vh`，底下空出一截壁纸和页脚，
  而 WebSocket 断了、客户端掉线了，界面上都是一片黑，只能靠「敲一下没反应」去猜。

  现在整页是一块从导航栏铺到窗口底的工作区，顶栏 / 输入条 / 快捷命令栏都是这块面上的部件：

  - **顶栏**：连接状态圆点、`#ID 备注` 客户端 chip、状态文字（连接中 / 已连接 / 断开后可点重连）、
    `A−/A+` 字号（存 `localStorage: np_term_font`）、清屏、快捷命令开关、关闭
  - **输入条**并入同一块深色面（`$` 提示符 + 输入框 + 发送），不再浮在壁纸上
  - **快捷命令**改成带表头与条数的右侧栏：行 hover 才出现编辑/删除，底部「+ 新建命令」，
    空列表有引导文案；窄屏仍是浮层
  - **xterm 换低饱和深色主题**（原来只有 `background:#000` 配默认高饱和 ANSI 色），
    并去掉写死的 `rendererType:'dom'`，回到默认 canvas 渲染（字形更锐）
  - **URL 不带 `client_id` 时顶栏出现客户端下拉**，选完直接连（原来是一块永远空着的黑屏）

  行为未变：原 DOM id、快捷命令增删改（按下标定位、hidden 恢复）、ws 二进制帧 + resize 控制帧、
  复制/粘贴（HTTP 下 `execCommand` 回退）、桌面默认展开面板 / 窄屏默认收起。
  页面高度改为按视口计算（`layout()`），窗口缩放、旋屏、侧边栏折叠都会重排并重发 resize 帧。

## v26.10.56

### 变更

- **终端页的「快捷命令」面板默认展开（电脑浏览器）**。

  之前默认折叠、SSH 区域占满。现在桌面浏览器打开终端即展开；**窄屏（≤768px）保持折叠** ——
  窄屏下这个面板是浮层，展开会盖住终端。折叠/展开按钮、面板宽度与其它行为均不变。

### 构建

- **Go 工具链 1.26.9 → 1.26.10**（修 `crypto/x509` 的 GO-2026-6809，govulncheck 否则直接失败）。
  工具链变更会改变 `minisign-check` 产物哈希，四个架构的 `MSC_SHA256_*` 信任锚已同步更新。

## v26.10.55

### 修复

- **隧道「编辑」不生效：改目标地址永远不保存，只能删除重建。**

  `IndexController.Edit()` 更新了备注、端口、模式、账号密码……却**唯独漏了
  `Target.TargetStr`**：编辑页明明提交了 `target`，后端只更新了 `Target.LocalProxy`。
  于是改完目标，库里还是旧值、隧道起来仍连旧目标 —— 表现就是"编辑没用"。

  现在补上 `Target.TargetStr` 的更新，并**同时清空 `TargetArr` 缓存**：
  `GetRandomTarget()` 首次调用会把 `TargetStr` 拆进 `TargetArr` 并缓存，
  只改字符串不清缓存的话，重启后仍会用旧目标（负载均衡列表尤其明显）。

- **编辑保存后「重启失败」不再静默。**

  原来是 `UpdateTask` 之后 `server.StopServer` + `server.StartTask`、**错误被忽略** ——
  新配置起不来（端口被占、目标参数不合法等）时界面照样弹 "modified success"，
  而隧道其实是停的。现在两处错误都会回给前端并带上原因。

  顺带审计了客户端编辑页的 19 个字段，后端均有对应处理，无同类漏项。

## v26.10.54

### 变更

- **登录页重做：深色玻璃卡片 + 背景轻压暗。**

  原来是"表单（输入框 / 按钮）直接浮在背景图上"：透明输入框 + 细边框，背景一亮就糊成一片。
  现在改成**居中的毛玻璃卡片**，配色仍取自面板主题（`#1ab394` / `#23c6c8`）：

  - 卡片 `rgba(18,26,34,.58)` + `blur(20px)`；GitHub 按钮保持纯白（深色卡片上一块干净的白，识别度最高）
  - 文字 / 输入框 / 占位符 / 图标 / 分隔线 / 页脚整体翻浅色；**自动填充**用深色内阴影盖掉
    （否则浏览器会把输入框涂成黄白，深色卡片上很突兀）
  - 输入框 46px + 左侧图标 + 聚焦主题色描边；登录按钮主题青渐变
  - 右上角语言切换从大按钮改成半透明小胶囊；窄屏适配（卡片贴边、语言按钮不压卡片）
  - 背景只压 26%~46%（比原来轻），壁纸本身更明显；不支持 `backdrop-filter` 时退成 94% 深色实底
  - 顺带修：原文件把 `<script>` 放在 `</html>` 之后 → 挪回 body 内

  功能一律未动：`login()`、字段名 `username`/`password`、captcha 块、register 块、
  `#oauthError` 那段反社会工程提示、6 个 `langtag`、背景图路径 `static/img/login_bg.jpg`
  （用户自己换过的图继续生效）。

  ⚠️ 注意 **views 是编译进二进制的**（`web/embed.go` 的 `ViewsHTTPFS()` 只挂内嵌 FS，
  注释写着 "Disk web/ directories are never used"）—— 登录页改版必须随版本发布；
  而 `static/` 是磁盘优先的（`diskFirstFS`），**换壁纸仍然可以直接往 `web/static/img/` 放文件**。

## v26.10.53

### 顺带（脚本改动，随 master 即时生效，不需要发版）

- **客户端升级脚本加了一条不依赖 GitHub API 的备路**（`uninstall_client.sh`）。

  现象：在路由器上跑更新命令时告警 `无法确定最高版本号，回退到 releases/latest（可能不是最新版）`。
  原因：脚本刻意不用 `/releases/latest`（那是"按发布时间最新"，给旧分支补发一个 patch 就会
  指向旧版 → 升级变降级），而是查 `api.github.com` 取"版本号最高的 tag"；而匿名 API 每小时
  只有 60 次/IP，**路由器出口 IP 常是共享的**，被限流时拿到的是 403 的 JSON 错误体、挑不出版本号。

  现在加一条 `releases.atom` 备路（普通 HTTPS 页面、不吃 API 配额）：把 `<title>vX.Y.Z</title>`
  转成 `tag_name` 形式后，复用同一套"版本号最高"比较。两条都失败才退回 latest + 告警。

  顺带说明：拿不到版本号时会**跳过"已是最新就别动"的判断**，于是白升一次、白断一次隧道 ——
  这也是为什么要给 API 限流留条备路。



### 修复

- **终端「快捷命令」：命令一旦进了 `hidden` 就永久隐身，而界面没有任何恢复入口。**

  `conf/quick_cmds.json` 里的 `hidden` 是旧版面板按**命令文本**匹配的机制，而当前版本
  的前后端**都没有任何地方再写它**（只有读）。于是旧残留会把后来新增的同名命令一起滤掉：
  实测那台服务器上 `"hidden":["ip a"]`，用户新增的两条 `cmd:"ip a"`（名字分别叫
  "IP" 和 "666"）**确实存进了文件**，但列表里永远看不见 —— 表现为"怎么都不让我存"。

  现在：
  1. 显式保存/编辑一条命令时，自动把该命令文本从 `hidden` 中移除（"我要它出现"）；
  2. 列表底部在 `hidden` 非空时显示「有 N 条命令被隐藏 · 全部恢复」，一键清空。

  另外**刻意没改**的地方：命令框里回车仍是换行、保存仍是 `Ctrl+回车` —— 多行命令
  （实测有 `cp ... \nchmod 600 ...` 这种）需要回车换行，不能改成"回车即存"。

## v26.10.52

### 修复（承接 v26.10.51 的同一处逻辑）

- **软路由上「内网」可能仍选中 WAN 口：当"桥"与"物理口"同为 192.168.x 时**。

  v26.10.51 靠"排除承载服务端连接的接口（WAN 腿）"来挑 LAN。但如果客户端的连接**被代理
  走了 TUN**（iStoreOS 上装了 Clash Meta 之类就是这种，实测那台机器有 `Meta 198.18.0.1`），
  路径地址会变成 `198.18.x`——它不属于 RFC1918、按公网丢弃，于是"排除 WAN 腿"这一步失效，
  剩下的 `eth0(192.168.1.4, WAN)` 与 `br-lan(192.168.100.1, LAN)` 落在同一优先级、
  按网卡顺序选中了 WAN。

  现在给**网桥**（`br-xxx` / `brN`，即 OpenWrt/iStoreOS 的 LAN）加权：排除 WAN 腿失效时也能
  选中 `br-lan`。只认 `br-`/`brN` 两种写法，不会误伤 Windows 上以 "br" 开头的物理网卡名。

  单测相应扩到 13 个场景，含该机器的真实网卡表（`eth0 / br-lan / Meta / docker0`）
  在"直连"、“走 TUN 代理”、“PPPoE”三种情形下的结果。

## v26.10.51

### 修复

- **软路由 WAN 用 DHCP 时，面板上显示的「内网」是 WAN 口的地址**（PPPoE / WAN 静态公网模式不受影响）。

  客户端上报"内网地址"用的是 `lib/common/util.go` 的 `GetLocalIPs()`。它原来的第一步是
  "取连接服务端的本地地址，**只要不是公网 IP 就直接上报**"。这个假设在 PC 直连场景成立，
  但**软路由 WAN 上联光猫/上级路由时，WAN 口自己就是私网地址**（实测：WAN `192.168.1.4`、
  LAN `192.168.100.1`，面板报的是前者）——WAN 口于是被当成了内网。PPPoE 与静态公网模式
  之所以正常，是因为那时 WAN 口是公网地址、恰好被这一步跳过了。

  现在改为：先把"承载通往服务端那条连接的接口"标成 WAN 腿并**排除**，再从其余接口里挑
  RFC1918 地址（跳过 docker / veth / vEthernet 等虚拟网卡，优先级 `192.168.0.0/16` >
  `10.0.0.0/8` > `172.16.0.0/12`）；**没有独立 LAN 时（PC 直连、单网卡）回落到原来的行为**，
  所以 PC 场景与升级前一致。新增 `lib/common/util_localip_test.go`，10 个场景覆盖这次的回归
  场景、PC 直连、docker/vEthernet 干扰、PPPoE 以及优先级的取舍。

  ⚠️ 这是**客户端**侧逻辑：软路由上的 `natpunch-client` 需要升级到本版，面板上的「内网」才会变准。

## v26.10.50（已发布）

> **关于版本号跳跃**：v26.10.48（logo 换图改名）与 v26.10.49（工具链钉到 Go 1.26.9）
> 两次打 tag 的 CI 都在 `release` 阶段失败（48：govulncheck 命中 12 条标准库漏洞；
> 49：内置校验器的信任锚与换工具链后的新产物不符），**两次都没有产出 Release**，
> 对应的两个 tag 随后已删除（避免留下指向未发布内容的引用）。正式发布的是本版 v26.10.50，
> 内容包含前两次的全部改动。

### 变更

- **面板 logo 换图并改名**：`web/static/img/nekobox.png` → `web/static/img/natpunch-logo.png`。

  `nekobox` 是沿用上游时期的旧文件名，而面板现在叫 NatPunch。新图 1024×1024 RGBA、
  四角透明、19.6KB（旧图 512×512 / 218KB），4 处引用同步更新（登录页的 `rel=icon` 与
  页面中间 64×64 图标、注册页 `rel=icon`、面板 `rel=icon`）。`test/config_keys_test.sh`
  的静态资源对账能兜住这类改漏（引用改名而文件没跟上会直接失败）。

  改名顺带解决了另一个问题：**同名替换的图片会被浏览器/CDN 按 URL 缓存**，favicon 尤其
  顽固（GitHub 的 camo 同理会缓存自述里的图）。换成新文件名后 URL 变了，缓存自然失效。

  升级到本版后 `web/` 目录会被整体替换（`install_server.sh` 的升级分支是 `rm -rf` 后
  重新拷贝），logo 随包更新、无需手工操作；反之，在服务器上手工放的同名文件在升级后
  会被包内版本覆盖。

### 构建

- **CI 工具链钉到 Go 1.26.9**（原来是 `go-version: '1.26'`，实际解析到 1.26.8）。

  1.26.8 命中了漏洞库新公布的 **12 条标准库漏洞**（GO-2026-6599 / GO-2026-6600 等
  `html/template` 相关问题），`govulncheck` 直接以退出码 3 失败、release 因此不产出。
  修复版本是 **1.26.9**，所以把三处 `go-version` 都钉到 `1.26.9`。

  钉住补丁号是有意的（与仓库里其它依赖固定版本的做法一致）：发版产物就是用这个工具链
  编译的，所以这不只是"让扫描变绿"，升上去的二进制才真正不含这些标准库漏洞。以后
  再遇到同类失败，照这个办法把补丁号往前推一格即可。
- **同步更新安装脚本里的校验器信任锚**：`MSC_SHA256_{amd64,arm64,arm,mipsle}`，涉及
  `install.sh` / `install_server.sh` / `uninstall_client.sh`。

  这三个脚本会在目标机上校验下载到的静态签名校验器 `minisign-check`，比对的就是脚本内嵌
  的哈希锚（防镜像替换校验器）。换了工具链，校验器二进制的哈希随之改变，仓库自带的守卫
  随即在 `release` 阶段失败（v26.10.49 就是卡在这里）—— 这正是它存在的意义：宁可让发布
  失败，也不发出一个锚点对不上的版本。四个架构的新锚点取自 CI 构建产物，并已在本机用同一
  Go 1.26.9 复现核对一致（校验器构建带 `-buildvcs=false -trimpath`，产物可复现）。

  另补上 **`test/checker_anchors_test.sh`**（本版发布后合入 master）：用与发布矩阵相同的
  构建参数现场编出四个校验器、和三个脚本里的锚点逐一比对，挂在普通推送就会跑的 `check`
  里。此前这类"工具链变了、锚点没跟上"只会在打完 tag、8 组构建跑完后的 release 守卫里
  暴露 —— 白烧一轮 CI，而且错误出现在发布环节，容易被误读成包有问题。

## v26.10.47（已发布）

### 修复

- **登录页的 GitHub 登录失败提示不再回显 URL 上的任意文本**（v26.10.46 引入的问题）。

  v26.10.46 把失败原因直接放进回跳地址（`/login/index?oauth_error=<文案>`），再由登录页 JS
  `alert` 出来。虽然只是纯文本（不进 DOM、无 XSS），但任何人构造
  `https://<面板>/login/index?oauth_error=账号已停用，请联系管理员`，都能在**真登录页**上弹出
  他想要的文字 —— 一个能在真域名登录页上弹自定义提示的入口，就是社会工程载荷。

  现在跳转只带**错误码**（`state` / `denied` / `nocode` / `token` / `user` / `notadmin` /
  `rate` / `init`），文案由服务端 `githubOAuthErrorText` 按码查表得出、渲染进 `#oauthError`
  的 `data-msg`；表里没有的码一律得到空串，该元素整个不渲染，也就什么都弹不出来。
  `web/controllers/oauth_test.go` 里钉住了「表外输入必须产出空串」。

### 优化

- **登录按钮加上 GitHub 图标**（官方 octicon `mark-github-16`，内联 SVG），对齐官方按钮样式。
  走内联而不是字体图标：本项目只带了 Font Awesome 的 solid 字体（没有 brands），`fa-github`
  用不了，而为此再引一套字体/图标库是不必要的外部依赖。
  另外 `langtag` 必须留在内层 `<span>` 上 —— `language.js` 是用 `.text()` 覆盖 langtag 元素的
  全部内容，挂在 `<a>` 上会把图标一起抹掉。
- **`githubRequestScheme` 改为以 `web_open_ssl` 为准，再回退 `X-Forwarded-Proto`**。
  请求头是客户端可控的，不该让它把已经确定的 https 降级成 http（那样 state Cookie 会丢掉
  `Secure` 标记）。反代终结 TLS、面板自身不开 TLS 的场景行为不变。

### 变更

- 本版由 `feature/github-oauth-login` 合并进 master 后发布（v26.10.46 是从分支直接打的 tag），
  GitHub 登录功能自本版起以 master 为基线。

## v26.10.46（已发布）

### 新增

- **面板新增「使用 GitHub 登录」（仅管理员，默认关闭）。**

  配置全部走 `conf/natpunch.conf`：`github_oauth_enable` / `github_client_id` /
  `github_client_secret` / `github_admin_login`。**四个键缺任意一个即视为未启用**
  （fail-closed）：登录页不出现按钮，直接访问 `/login/github` 也会被弹回登录页 ——
  宁可功能不生效，也不留「配置漏填就把陌生账号当管理员放进来」的降级路径。
  原有两条登录路径（`web_username`/`web_password` 管理员账号、客户端账号）行为不变；
  本功能关闭时没有任何外发请求、没有会话写入。配置步骤见 `docs/config-reference.md`。

  实现上值得记一笔的地方：

  - **state 用一次性 `SameSite=Lax` Cookie，不能存会话。** 面板会话 Cookie 被 F2-5a
    加固成了 `SameSite=Strict`（`server/proxy/samesite.go` 的 `fixCookies`），而
    GitHub 回调是从 github.com **跨站跳回来**的顶层导航 —— Strict 的 Cookie 在这类
    请求里浏览器根本不会发送。要是把 state 存进会话，回调读出来永远是空串，登录会
    100% 卡在「登录校验失败」，而且没有任何报错线索。Lax 恰好允许顶层 GET 导航带上
    Cookie（回调收得到），又不像 None 那样对跨站子请求开口；state 是 128bit 随机数、
    只写给发起登录的那个浏览器，攻击者构造的 URL 里只能放他自己那份 state，对不上，
    CSRF / 授权码注入的防线依旧成立。
  - 会话写入与账号密码登录**共用** `establishAdminSession` / `finishLogin`（含 F2-5a
    会话重建），避免两条登录路径的权限判定将来各自漂移。
  - 白名单精确匹配（大小写、首尾空白归一，**不做**前缀/包含匹配）；身份以 GitHub 的
    `id` 为准，不读 `email`（可能为空或未验证）；只申请 `read:user`。
  - 登录失败计入与账号密码登录同一套 IP 限流（10 次/分钟），不另开一条绕过限流的入口。
  - `doLogin` 只做等价抽取：语句级核对，改前的 68 条语句逐条原样保留，仅 2 条等价
    改写（提前 return），未增删任何逻辑，原有登录行为不变。

  新增 `web/controllers/oauth_test.go`，钉住白名单匹配（前缀/后缀不得命中、空名单
  不得放行）与 state 的随机性。

## v26.10.45（已发布）

### 修复

- **客户端的「网速」改成与服务端同一口径：每 2 秒从累计字节算出速率，TCP 和 UDP 都算。**

  原来网速(`Rate.NowRate`)是数 rateConn 的 `consumed` 计数 —— 而那个计数**只在 TCP 的
  流式拷贝时累加**，UDP 路径（`udp.go` / `shadowsocks.go` 的 UDP）根本不经过 rateConn，
  只直接 `Flow.Add`。所以网速列漏掉了所有 UDP 流量（QUIC / HTTP3，以及一大票代理流量）。

  现在改成跟服务端 `tool.collectIORate` 一样：`Rate` 里加一个 `SetFlowSource` 回调，
  指向 `Client.Flow` 的 Inlet+Export 之和，采样 goroutine 每 2 秒读一次增量、除以时间
  间隔得到字节/秒。`Client.Flow` 已经验证过逐字节准、且 TCP+UDP 都记，所以速率终于全了。
  （限速器本身的 `limiter.WaitN` 限速逻辑不动；`consumed` 只服务于网速显示，删掉。）

  统一收口：新增 `file.NewClientRate(c)`（含 `rateLimitAddSize` 换算），
  四个创建限速器的地方（`syncClientRate` / `UpdateClient` / `LoadClientFromJsonFile` /
  面板编辑）都改走它，不再各写一份 Mbps→字节/秒 的换算。

## v26.10.44（已发布）

### 修复

- **仪表盘七张图全空**（根因：`setchartlang` 崩溃）。

  v26.10.42 给 `bandwidth` 词条改文案时，把它的结构从 `<series>` **错换成了
  `<legend>`** —— 而 `chartdatas['bandwidth']` 里**没有** `legend` 键。`setchartlang`
  递归到那一步拿 `undefined.hasOwnProperty(...)`，抛 TypeError，把同一个 `setLang`
  里**后面真正画图的那段循环**一起带走，于是七张图全空白、控制台也只有一个不起眼的报错。

  修法：`bandwidth` 词条恢复成 `<series>` 结构，只改里面的文案（入口→下载、出口→上传）。

- **协议类型饼图第 4 块（Shadowsocks）没名字**：加 Shadowsocks 时词条里的
  `<series><data>` 只补到 3 个（双端/HTTP/SOCKS），第 4 块一直显示 N/A —— 补上第 4 条。

### 变更（续 v26.10.43，已上线的那几条）

- 标签统一「上传带宽 / 下载带宽」、带宽曲线与流量饼图图例「上传 / 下载」；
- 「已建立连接」那行从 `{{.data.tcp}}`（键不存在，一直是空）改成 `{{.data.tcpCount}}`。

## v26.10.43（已发布）

### 修复

- **撤掉 v26.10.42 引入的自动刷新**（客户端列表、隧道列表、仪表盘轮询）。

  那版想解决"数字是死的"，但做法是错的：列表每 3 秒整表重绘会打断使用，仪表盘那个
  原地刷新拿到的数据不全，结果是**七张图全空、负载那一行把原始 JSON 打了出来**。
  现在全部改回"打开页面时取一次"的原样，一行刷新都不留（`/index/dashboarddata`
  这个接口也一起删掉了，没人用就不留）。

  顺带修掉原模板里一个真 bug：`{{.data.tcp}}` 这个键根本不存在（后端给的是
  `tcpCount`），所以「已建立连接」那一行一直是空的。

  保留 v26.10.42 里对的部分：`load` 那行本来就是 `JSON.parse`（后端给的确实是 JSON），
  恢复原样；标签统一成「上传 / 下载」的两处改名也保留。

## v26.10.42（已发布）

### 修复

- **列表自动刷新不再弹「正在加载数据中 请稍后」的遮罩**：`bootstrapTable('refresh')`
  默认每次都显示 loading 遮罩，每 3 秒弹一次没法用 —— 加上 `silent: true`。

- **仪表盘改成原地实时刷新**（原来整页数字和七张图都是"打开页面那一刻"的快照）：
  新增 `GET /index/dashboarddata`（`GetDashboardData()` 的 JSON 版），
  页面每 3 秒拉一次，**原地**更新概览数字与七张图 —— 不整页重载，所以滚动位置和
  图表动画都不会跳。路由不用注册，AutoRouter 把 URL 段当动作名。

  顺带修掉同一段脚本里的两个雷：
  - `JSON.parse({{.data.load}})` —— `load` 是 `"0.52 0.58 0.59"` 这种**不是 JSON**
    的字符串，这一句会抛 SyntaxError，把同一个 `<script>` 里**后面全部**
    （包括 `chartdatas` 的定义）一起带走，仪表盘会整片空白。改成按空格拆。
  - `{{.data.tcp}}` 这个键根本不存在（后端给的是 `tcpCount`），
    「已建立连接」一直渲染成空。

### 变更

- **标签统一到「上传 / 下载」**（与客户端列表两列同名）：
  - 系统信息：`流出带宽` → **上传带宽**，`流入带宽` → **下载带宽**；
  - 带宽曲线图例：`入口/出口` → **下载/上传**（与图里 series 顺序 io_recv/io_send 一致）；
  - 流量统计饼图：`入口/出口` → **上传/下载**（legend 顺序原来还跟切片是反的，一并顺过来）。

## v26.10.41（已发布）

### 修复

- **客户端 / 隧道列表自动刷新（流量与网速以前是"打开页面那一刻"的死数）**。

  现象：面板上"跑了十几个 G，客户端那行才 66.52MB / 0.12GB""流量显示不是持续的"。

  查证：走 SS 代理实际下载 **200,000,000 字节**，服务端 `task` 与 `client` **各 +200,726,378**
  （多出来的是 TLS + HTTP 头），两边逐字节一致 —— **记账本身没有问题**。

  真正的原因：**两张表从来不自动刷新**。流量两列永远停在打开页面时的累计值（跑完几个 G
  再看，还是那么点）；网速那一列是 1 秒的瞬时采样，静止的页面里几乎永远是 0。
  隧道那边之所以看着"准"，是因为往往是跑完刷新一次再看。

  - `client/list.html`：每 3 秒 `refresh` 一次（页面在后台就不刷）。
  - `index/list.html`：同上，但**展开了某一行就不刷** —— 那行的展开区里正是流量数字，
    整表重绘会把它收起来。
  - `lib/rate`：`NowRate` 改成按 **5 秒窗口平滑**（新值占 1/5）。一次采样只是"刚刚那一秒"
    的瞬时值，直接显示会在 0 和满格之间来回跳。

### 变更

- **HTTP / SOCKS 的导出链接也带上名称**（取隧道备注，隧道备注为空才退回客户端备注），
  与 `ss://` 一条规则：`socks5://user:pass@host:port#备注`、`http://user:pass@host:port#备注`。
  同一客户端下挂多条隧道时，用客户端备注会把它们导成同一个名字。

### 说明（不是代码改动）

- 仪表盘（带宽曲线、饼图）目前仍是**打开页面时的快照**，不做自动刷新；
  它显示的是服务器网卡速率与各隧道流量汇总，与上面两张表的口径不同。

## v26.10.40（已发布）

### 修复

- **网速（客户端列表那一列的 `Rate.NowRate`）**，两处：

  1. `Rate.Start()` **不幂等**：客户端**每次上报配置**都会走 `NewClient` → `Rate.Start()`，
     而原来那里无条件 `go func()` —— 每调一次就多一个**永不退出**的每秒采样 goroutine。
     现在幂等；`Stop` 之后仍能再 `Start`（面板改限速、更新隧道都依赖"停了还能起"）。
     实测（新用例在旧写法下）：调 50 次 Start，goroutine 从 2 涨到 52。

  2. `NewClient` **无条件换掉 `c.Rate`**：连接是在 `GetConn` 那一刻把 `*Rate` 指针抓走的，
     换掉之后**已经在跑**的连接继续往旧对象里记数，而面板读的是新对象 ——
     表现就是"网速一直是 0，可明明在跑"；旧对象的 ticker 也永远不停（见上一条）。
     现在与 `UpdateClient` 同一口径：库里已有这条客户端就**沿用它**（连同它的限速器）。
     顺带修掉一个潜在问题：上报的配置里**没有 `RateLimit` 这一项**（是服务端在面板上设的），
     原来会被当成 0 冲掉 —— 也就是"设了限速，客户端一重连就失效"。

- **带宽图的 Y 轴刻度补上 `/s`**：`io_recv` / `io_send` 都是字节/秒，经 `changeunitBit`
  （×8）已经是比特了，但刻度只写了数值、没写 `/s`，读起来像容量。tooltip 一直是对的。
  顺带核对了一遍全部单位口径（无需改动）：速率一律走 `changeunitBit`（Kb/Mb/Gb + `/s`），
  容量一律走 `changeunit`（KB/MB/GB），两套没混。

### 说明（不是代码改动）

- 上传 / 下载两列本身已经准了：v26.10.39 之后实测过 —— 走 SS 代理下载 2MB、
  上传 200KB，**隧道与客户端各 +2,014,149 / +201,332，两边逐字节一致**。
  面板上之所以"看着代理商不准、隧道准"，是**修复前的历史累计**：v26.10.38 之前
  SS/SOCKS5/transport 只记隧道不记客户端，那几条隧道里躺着一截"没进客户端"的老账，
  于是客户端总数反而**小于**它自己的隧道；而 tcp+udp 那几条一直两边都记，
  客户端 ≈ 隧道之和，看着就"准"。
- 要让面板从一开始就自洽，可以把**客户端与隧道的流量计数清零**（一次性动作）。

### 测试

- `lib/rate`：Start 幂等（旧写法下实测 goroutine 2→52）、Stop→Start 可重来、Stop 幂等。
- `lib/file`：`syncClientRate` 不许换掉限速器、不许冲掉面板设的限速值。

## v26.10.39（已发布）

### 修复 / 变更

- **流量方向统一成「下载就是下载、上传就是上传」**，面板字段也改成明说的
  **下载流量 / 上传流量**（原：出口流量 / 入口流量）。

  之前四条路径里**三条是同一个口径，只有隧道 TCP 那条是反的**：
  `udp.go` / `http.go` 的手工记账和 host 路径都是「用户发出的=入口(上传)、交给用户的=出口(下载)」，
  而 `copyConns` 里那两个方向常量标反了 —— 结果是**同一条 tcp+udp 隧道的 TCP 半边和
  UDP 半边方向互相矛盾**，而且面板上的「入口流量」其实一直是**下载量**（广东DT 那 23.8GB
  就是下载）。

  改法：
  - 两个方向常量改成按 **dst 是哪一端** 命名（`DirToPublic` = 交给用户 = 下载 = `ExportFlow`；
    `DirToTunnel` = 送进内网 = 上传 = `InletFlow`），每个调用点看一眼 dst 就知道该传哪个，
    不会再出现"同一个下载记到两个桶里"。
  - `copyConns` 两个调用点按上面重标（**这是这次唯一改变了行为的代码**）——
    它修好之后 TCP 半边和 UDP 半边口径一致了。
  - `udp.go` / `http.go` / `socks5.go` / `shadowsocks.go` 里那几处手工记账方向本来就是对的，
    只把注释里的「入口/出口」改成「上传/下载」，免得再被绕进去。

  ⚠️ 存量数字：计数是从隧道创建起累加的，方向是这次才统一的，所以**历史累计值
  前后含义不同**（比如广东DT 那 23.8GB 在新口径下会显示在「下载流量」里）。

### 测试

- 新增 `TestShadowsocksFlowDirection`：上 5 字节、下 21 字节（**故意不一样**，
  两边一样的话方向写反了也照样绿），断言上传进 `InletFlow`、下载进 `ExportFlow`。
  已验证它在旧的两个方向常量下**失败**并报出 `inlet=21 export=5` —— 正是现场那个反的形态。

## v26.10.38（已发布）

### 修复

- **Shadowsocks / SOCKS5 / transport 隧道的流量不计入客户端**（客户端列表里永远是 0，
  客户端的流量上限也因此从不生效）。

  根因：`BaseServer.DealClient` 的记账对象是**调用方传进来的** `flow` 参数 ——
  `tcp+udp` 隧道传的是 `task.Client.Flow`（两边都记），而 `socks5` / `transport` /
  `shadowsocks` 传的是 `task.Flow`（只记隧道自己）。于是这几种模式下客户端那份一直是 0。

  改法不是逐个调用点补一个参数（下次照样会忘），而是把这个不变量收到一处：
  记账对象**固定是这条连接所属客户端的 Flow**，`flow` 参数整个删掉；
  隧道自己那一份由 `CopyBuffer` 用已有的 `task` 参数一并记（它内部判 `task.Flow != flow`
  再记一次，两边都涨、不会重复）。六个调用点里 `tcp.go` / `https.go` 行为不变。

- **Shadowsocks 的 UDP 半边原来完全没记账**（tcp 半边修完也只是记在隧道上）：
  现在两个方向都按 `udp.go` 的口径记 —— 公网→隧道 = 入口、隧道→公网 = 出口，
  并且补上了数据面复查流量上限（`flowExceeded`）。
  顺带修掉一处 **use-after-release**：`common.NewUDPDatagram` 不拷贝载荷，
  原来先 `b.Release()` 再把 `d.Write(target)`，等于把池里的缓冲区还回去之后接着读。

- **SOCKS5 的 UDP ASSOCIATE 也没记账**（它不走 `DealClient`），两个方向一并补上。

### 测试

- `TestShadowsocksEndToEndTCP` / `...UDP` / `...UDPPort53Padding` 增加断言：
  客户端那份流量两个方向都必须 > 0。**已验证这三条在改之前全部失败**（各耗时 3 秒，
  就是断言里的重试窗口），不是摆设。

## v26.10.37（已发布）

### 变更

- **`ss://` 链接里的名称取隧道自己的备注**（导入到客户端后就是节点名），
  不再用客户端备注。同一条客户端下挂多条隧道时，客户端备注会把它们导成同一个名字。
  隧道备注为空时才退回客户端备注 —— 只为不出现空名称。

### 说明（不是代码改动）

- 关于密钥那一段：mihomo / sing-shadowsocks 的解析是 `password` **按 `:` 拆成多把密钥**，
  **超过一把就走 EIH（identity header）**。那第二把是多用户 2022 才有的东西
  （第一把 = 服务端主密钥，第二把 = 该用户的密钥，s-ui 那种多用户面板就是这么给的）。
  本面板的 SS 是**单用户**，服务端用的是单密钥 `Service`，所以链接里只能是一段。
  实测过：`psk:psk` 这种两段式打上来，服务端直接
  `cipher: message authentication failed`（单段式同一时刻是通的，出口 IP 正确）。
  mihomo 自己的文档里单用户 2022 也是单段：`ss://2022-blake3-aes-256-gcm:<psk>@host:port`。
  要改成两段式，得把服务端换成多用户 2022（`NewMultiService` + 用户表），那是另一档复杂度。

## v26.10.36（已发布）

### 修复

- **一次 Shadowsocks 的 UDP 查询就把整个服务端打崩（进程级 panic + systemd 重启）。**

  `panic: buffer overflow: capacity …,start 128, need 648`，出在回程构造时调用
  `serverPacketWriter.WritePacket` → `ExtendHeader`。

  原因：SS2022 发回包时，**目的端口是 53 的报文会加随机填充**（上限
  `MaxPaddingLength = 900`），回程头最长可达
  `PacketNonceSize 24 + packet header 16 + header type 1 + timestamp 8 + session id 8
  + padding length 2 + MaxPaddingLength 900 + MaxSocksaddrLength 259 = 1218` 字节，
  而当时只预留了 128。

  现在按库里的导出常量算出上限（`ssUDPFrontHeadroom`），上游改了上限也跟着走；
  尾部按 `shadowaead.Overhead` 预留 AEAD tag。**新增回归用例**
  `TestShadowsocksEndToEndUDPPort53Padding`：伪造"回包来自 1.1.1.1:53"的形态。
  已验证它在旧预留下会精确复现同一个 panic、在新预留下通过。

  复盘：原来那条 UDP 用例的回声端口是随机高端口，**碰不到填充**，所以它当初是绿的。
  端口 53 这一条，只有真的拿 DNS 去打才会碰上 —— 而 DNS 恰恰是 mihomo 默认会走代理的东西。

- **`ss://` 链接生成格式改成 SIP002 的标准形态**：整个 userinfo（`method:password`）
  做 **websafe-base64（去填充）** 当用户名，即
  `ss://<base64url(method:psk)>@host:port#<urlencode(备注)>`，和 s-ui / sing-box / mihomo
  导出的那份完全一致。以前发的是 `encodeURIComponent('method:psk')`，链接里留着明文的
  算法名和 `:`，别的面板一眼看出格式不对。
  （面板里的密钥框本来就一直吃 `%2B` / `%3D` 这种转义形态，导入那侧不受影响。）

## v26.10.35（已发布）

### 修复

- **Shadowsocks 隧道建出来却起不来**（服务端日志 `decode psk: illegal base64 data`，
  面板上只看到一条 `RunStatus=false` 的记录，看不出是密钥的事）。

  原因是面板那个「密码」框里的东西被**原样**当成 PSK 存了下去：填一句口令、或者把
  `ss://` 链接里带着 `%2B` / `%3D` 转义的那串整个粘进来，都不满足
  `2022-blake3-aes-128-gcm` 要求的「16 字节 base64」，服务启动时就解不出来。

  现在这个框**填什么都能用**（`lib/crypt.NormalizeShadowsocksPSK`）：

  - **留空** → 随机生成 16 字节；
  - **本来就是 16 字节 base64** → 原样用（标准 / 无填充 / URL-safe 四种变体都认）；
  - **从 `ss://` 链接里连着转义一起粘过来的** → 先还原再认，拿到的是**同一个**密钥，
    不会另派一个（那样用户手里的密钥就全对不上了）；
  - **别的**（随手输的口令）→ 按它派生出一条密钥。代价说清楚：派生出来的强度上限
    就是那句口令，别拿它当随机密钥用。

  归一化是**幂等**的（有测试钉着）：`AddTask` 每次启动隧道都会跑一遍，不幂等的话
  每重启一次密钥就会变一次，之前发出的链接全部作废。

- **存量记录自愈**：`AddTask` 是启动隧道的唯一漏斗（开机自启动 / 面板 / 桥下发的
  start 全走它），归一化在这一层也做一次并立刻落盘 —— 线上那条已经建坏的记录
  会在服务端重启后自己好起来，不用手动进编辑页点保存。

### 变更

- 菜单 / 列表标题 / 仪表盘图例里的「Shadowsocks代理」改成「**Shadowsocks**」，
  跟「SOCKS代理」的写法对齐；「使用场景」那句也顺过来（写明 TCP + UDP）。

## v26.10.34（已发布）

### 新增

- **第四种隧道模式：Shadowsocks 代理**（导航菜单里排在「SOCKS代理」下面）。

  它跟 HTTP / SOCKS 代理是同一件事的第三种入口：公网服务器的这个端口收下
  Shadowsocks 流量，解密之后照常交给隧道送给客户端。**客户端侧一个字节都没改** ——
  转发直接复用 `BaseServer.DealClient`。手机 / 电脑上已经装了 mihomo、sing-box 的，
  不用再配代理，把列表里复制出来的 `ss://` 链接粘进去就能用。

  - **只支持一种加密**：`2022-blake3-aes-128-gcm`。面板上不给「加密方式」这个选项，
    就是为了少一类「配错了连不上、还看不出哪里错」的故障。
  - **TCP 和 UDP 都支持**（同一个端口，跟双端隧道一样两个监听一起开）。
  - **密钥留空自动生成**：新建时什么都不用填，面板会生成 16 字节的 PSK；
    想自己掌控就填 16 字节的 base64（`openssl rand -base64 16`）。
    **编辑时留空表示不改动原密钥** —— 否则改个备注就会把密钥抹掉、客户端全部失联。
  - 列表页选项列多一个「复制 ss:// 链接」按钮，格式是 SIP002 的 URL 编码写法，
    跟 mihomo 自己导出的那份一致。
  - 仪表盘的协议类型饼图多一块；隧道 / 客户端列表里 Username、Password 两列对
    Shadowsocks 隐藏（它没有用户名，密钥走 `ss://` 链接）。

  实现用 `github.com/sagernet/sing-shadowsocks`（sing-box 在用的参考实现，GPLv3 兼容，
  署名见 NOTICE），**没有自己写 AEAD-2022** —— SS2022 的 TCP / UDP 是两套 nonce 与
  子密钥派生，还强制 salt 重放保护，手写出错点太密。服务端二进制因此大约 +450KB
  （17.9MB → 18.4MB）。

  ⚠️ 实现是照着 `socks5.handleUDP` 写的，但有三个坑**只有真跑起来才暴露**，
  现在都钉进测试了：① `Start()` 里的 TCP accept 是阻塞的，照抄
  `conn.NewTcpListenerAndProcess` 会让后面的 UDP 监听永远建不起来（TCP 通、UDP 静默不通）；
  ② `udp5` 链路两边的报文格式**不对称**（客户端 → 服务端带 4 字节小端长度前缀，
  服务端 → 客户端不带），回程直接 `common.ReadUDPDatagram` 会卡死在 `io.ReadAll` 上；
  ③ 交给 SS 层的 buffer 必须**两头**预留空间，否则它 `ExtendHeader` / `Extend`
  直接 panic("buffer overflow")。

  ④ 还有一处 `go test -race` 才炸的数据竞争：`sing-shadowsocks` v0.2.9 的
  `serverConn.Write` 首次调用会在锁里给 `c.writer` 赋值，而 `serverConn.Close`
  **不加锁**地读它 —— 我们两个方向各跑一个拷贝 goroutine，一边出错就 Close，
  正好可能撞上另一边在做首次 Write。库已经是最新版（v0.2.9），所以用
  `ssConnGuard` 在这边绕开：Write 与 Close 用同一把锁串起来，Close 先无锁关掉
  底层 TCP 把可能卡住的 Write 解开，避免关闭死锁。

  新增 `server/proxy/shadowsocks_test.go`：PSK 生成 / 坏密钥拒绝 / 地址往返转换，
  外加两条**真的端到端**（真 SS 客户端 ↔ 真 SS 服务端 ↔ 假 NatPunch 客户端 ↔ 真 echo
  服务，TCP 与 UDP 各一条）。

## v26.10.33（已发布）

### 变更

- **列表默认不勾选「ID」和「唯一验证密钥」两列**（隧道列表 + 客户端列表各一处）。

  `showColumns` 是开着的，随时能在勾选栏里打开 —— 只是不再默认占位置：

  - **ID**：隧道列表那一列显示的其实是**行号**（formatter 算的是
    `(页码-1)*每页 + 行序`），不是真实 Id，平时没什么用。
  - **唯一验证密钥**：平时不用盯着看，敞开在列表里还容易被旁边的人扫到。
    要用的时候，客户端列表的展开行里本来就有完整命令。

## v26.10.32（已发布）

### 修复

- **快捷命令的「编辑 / 删除」对一部分命令完全失效：点哪条删不掉、改不了。**

  两个原因叠在一起：

  1. **jQuery `.data()` 会把纯数字的字符串转成 Number。** 按钮上带的是
     `data-cmd="<命令文本>"`，读的时候用 `$(btn).data('cmd')` —— 命令是 `1`
     就取回数字 `1`，而数组里存的是字符串 `"1"`，`"1" === 1` 为 false。
     于是删除时「找不到这条」（`splice` 不执行）、编辑时也「找不到」
     （走成新增，越点越多）。

     ⇒ 这正是「以前已经保存的命令正常、新添加的不正常」：新加的是随手输的 `1`，
     老命令都是带空格的字符串。`conf/quick_cmds.json` 里确实躺着两条
     `cmd: "1"`，就是那么攒出来的。

  2. **靠命令文本认条目。** 命令是自由文本，完全可能存两条一样的，按文本比对
     只能命中第一条 —— 点第二行会删掉 / 改掉第一行。改成用**下标**（`data-idx`）
     定位，两个问题一起没有。读属性一律改用 `.attr()`（不做类型转换）。

  顺带修掉两处耦合：

  - 编辑 / 删除按钮上既有内联 `onclick`，又挂了一层
    `$(document).on('click', '.cmd-edit' / '.cmd-del')` 委托 —— 一次点击跑两遍。
    以前按文本操作是幂等的，**改成按下标之后第二遍会作用在「删掉一条之后的下标」上，
    会误删 / 误改别的行**，所以把委托那层去掉了（`.cmd-run` 的委托保留）。
  - 删除时会把命令文本塞进 `hidden`（本意是隐藏内置命令），但内置命令列表早已不存在，
    `renderCmdPanel` 也只渲染 `customs` —— 这个 push 的唯一实际效果是
    「删掉再重新添加同一条命令，它会因为被 hidden 过滤而不显示」。连同它一起去掉。

## v26.10.31（已发布）

### 变更

- **终端页「顶到边框」的规则改成所有宽度生效 —— 电脑上也靠边。**

  v26.10.30 只在窄屏（`max-width: 768px`）下收掉外围留白；桌面上左边（贴侧边栏）
  和上边（贴顶栏）同样白占着 15～30px。现在把 `#page-wrapper` / `.wrapper-content` /
  `.col-lg-12` / `.ibox` / `.ibox-content` / `#term_wrap` 的 padding / margin 在
  **所有宽度**下归零，终端盒子去掉圆角，高度 `66vh`（窄屏 `62vh`）。
  只剩「窄屏下快捷命令面板改浮层」那条留在 media query 里。

  规则仍然只写在 `web/views/terminal/index.html` 自己的 `<style>` 里，
  列表 / 表单页不受影响。

  v26.10.30 **没有单独上线**：它的内容被这一版覆盖，服务端直接从 v26.10.29 升到 v26.10.31。

## v26.10.30（已发布）

### 变更

- **手机竖屏下 SSH 终端顶到边框：把外围留白全收掉。**

  终端页原本继承了面板各层的默认留白 —— `#page-wrapper` 15px、Bootstrap 的
  `.col-lg-12` 15px、`.ibox-content` 20px、`.wrapper-content` 15px…… 加起来在
  390px 宽的屏上差不多六七十像素，换算成终端列数就是十几列。

  现在这一页在 `max-width: 768px` 下把这些 padding / margin 全部归零，
  终端盒子圆角也去掉，直接顶到边框；终端高度 58vh → 66vh。
  注意 `.row` 在 Bootstrap 里是负外边距，父容器 padding 归零后必须一起归零，
  否则内容会溢出视口、能横向拖动。

  **这些规则写在 `web/views/terminal/index.html` 自己的 `<style>` 里**，
  只影响这一页，列表 / 表单等页面不受影响。

## v26.10.29（已发布）

### 修复

- **手机竖屏下 SSH 终端整屏折行错乱。**

  `web/views/terminal/index.html` 里有一句故意的「80 列下限」：

  ```js
  fitAddon.fit();
  if (term.cols < 80) { term.resize(80, term.rows); }
  ```

  注释写的是「窄容器下 banner 不折行错乱」，**实际效果正好相反**：手机竖屏时容器
  只放得下 ~45 列，强行按 80 列渲染，于是每一行都溢出再折回来，整屏变成一团
  （开机那张 iStoreOS / OpenWRT banner 尤其明显）。宽屏上容器本来就 ≥80 列，
  所以这个副作用一直没暴露。

  改动：

  - 删掉那行 80 列下限，让 xterm 按容器真实宽度定列数；真实列数经 `sendResize()`
    的 resize 控制帧发给客户端 PTY，`ls` / `top` / `vim` 才会按手机的宽度排版。
  - 窄屏（`max-width: 768px`）下把快捷命令面板改成**浮层**（`position:absolute`
    叠在终端右侧）。它固定宽 192px，在 390px 的屏上直接吃掉一半宽度。
  - 窄屏字号 14 → 12，终端高度由固定 500px 改成 `58vh`。
  - 补 `orientationchange` 监听：部分移动端旋屏只发这个事件，且视口尺寸是异步更新的，
    延 300ms 再 fit。

  **仍然不完美的**：开机那张 ASCII banner 本身是按 80 列画的，手机竖屏横过来也就
  55～60 列，它必然折 —— 除非把终端锁死 80 列再套横向滚动条（那样交互就没法用了）。
  它只在会话开头出现一次，`clear` 就没了。

## v26.10.28（已发布）

### 修复

- **隧道编辑页的「客户端」改成固定的，不再给下拉。**

  隧道编辑是从某个客户端进来的，放开选等于允许把隧道搬到别的客户端去 —— 那是
  另一回事；而且下拉里只有备注名，选错了也未必看得出来。改成「禁用输入框显示备注名
  + 隐藏域照旧提交 `client_id`」，服务端 `Edit` 的归属校验仍旧拿得到它。

  隧道管理 / HTTP代理 / SOCKS代理 三个入口的编辑**共用同一个 `edit.html`**
  （三个控制器都 `display("index/list")`，列表的编辑按钮统一指向 `/index/edit?id=N`，
  而 `IndexController` 只有一个 `Edit` 动作），所以一处改动三个模式都生效。

  **新增页保留下拉**：从「隧道管理 / HTTP代理 / SOCKS代理」这三个入口进来时
  `client_id` 是空的，必须让人选；只有从客户端进去才是预选的。

  顺带清掉编辑页里只为那个下拉存在的 `getClientList()`（`/client/list` 那次 AJAX）
  和一句指向不存在元素的 `$('#use_client').on('change')`。

## v26.10.27（已发布）

### 变更

- **客户端二进制瘦身 3.47MB（−21%）：不再把整个面板编进去。**

  `lib/goroutine` 里那段「IP 白名单授权页」原来是直接 `import web` 读
  `web/static/page/auth.html`；而 `web` 包用 `go:embed` 把 static + views
  （jQuery / bootstrap / echarts / 字体 / 全部视图，约 3.6MB）编进二进制。
  但那段代码**只可能在服务端走到** —— `lib/conn.CopyWaitGroup` 在服务端由
  `server/proxy/base.go` 传 `task`，客户端 `client/client.go` 恒传 `nil`。

  改成**服务端注入**（新增 `server/proxy/authpage.go`，在 `init()` 里给
  `goroutine.AuthPageHTML` 赋值），客户端里那个钩子保持 `nil`。
  linux/amd64 客户端 **16351392 → 12886176 字节**。升级是走隧道传的，这个直接省在升级上。
  新增 `server/proxy/authpage_test.go` 钉住服务端这侧的接线。

- **`web/static/page/languages.xml` 清掉 59 条零引用词条**（221 → 162），另补齐 2 条。

### 修复

- **`error()` 从不生效，`web/views/public/error.html` 一直是死模板。**

  `error()` 只设 `TplName`、不中断请求，4 个调用点后面全都紧跟 `display()` 或
  `AjaxOk` 把它盖掉 —— id 不存在时实际渲染的是 `index/edit.html` / `client/edit.html`，
  一片空字段，看着像"隧道 / 客户端数据全丢了"。GET 分支补 `return`；
  `index.go` 的 POST 分支改成 `AjaxErr`（原来 id 不存在反而回 `"modified success"`）；
  `client.go` 的 POST 分支删掉那句被 `AjaxErr` 完全覆盖的空转。

- **reply 词条大小写错配**：`Thenumberoftunnelsexceedsthelimit` 带大写 `T`，
  而 `language.js` 查表前会 `toLowerCase()` —— 「隧道数量超过限制」一直显示英文原文。

- **补上两条 reply 词条**（`client ID not found` / `task ID not found`）：此前没有对应
  `<lang id>`，`language.js` 查不到就把英文原样丢进弹窗。

### 清理

面板与引擎里**确认没有任何调用路径**的部分：

- 删除 `server/proxy/tcp_natpunchgui.go`、`transport_natpunchgui.go`：
  `natpunchgui` 构建标签没有任何构建会设置（Makefile / CI / 脚本里都没有），
  它们存在的理由是 `client/local.go` 要 `import server/proxy` —— 那个文件早已删除，
  现在 `go list -deps ./client` 里也没有 `server/proxy`。
  `tcp.go` / `transport.go` 上的 `//go:build !natpunchgui` 一并去掉。
- TCP隧道 / UDP隧道 弃用后的残留：`NewMode` 的 `case "tcp"` / `case "udp"`
  （双端隧道内部构造子模式副本时**不走** `NewMode`）、`GetTunnel` 的 tcp/udp 容错、
  `GetDashboardData` 的 `udpCount`（算了但从没被任何页面读）、`caseKeyForTunnelMode`
  的 tcp/udp 分支、编辑页的 `arr["tcp"] / ["udp"]` 与 KNOWN_MODES。
- 其它零引用函数 / 字段：`NewBaseServer`、`FlowAdd`、`FlowAddHost`、
  `SetReadDeadlineBySecond`、`WriteMain / WriteConfig / WriteChan`、
  `BufPool / BufPoolSmall / PutBufPoolCopy / GetBufPoolCopy / PutBufPoolUdp`、
  `NetPackager`、`GetPortByAddr`、`Base64Decoding` + `joinQuickCmd`、`LinkTimeout`、
  `SaveGlobal`、`MkidrDirAll`、`ReturnBucket`、`stopDocker`、`JsonDb.HostsTmp`、
  `connQueue.starving`。
- 全仓 `gofmt`：13 个文件此前不合规（都是 import 分组顺序），现在 `gofmt -l` 输出为空。

### 明确保留（不是死代码）

`lib/natpunch_mux/tc.go` 与 `rate.go` 的 `Rate`（只被 `//go:build integration` 的测试用，
删了等于砍测试）、`lib/config`（`status` 子命令可达）、`lib/install`（`update` 子命令可达）、
`tcpTrans`（客户端配置文件 `mode=tcpTrans` 可为）、`cmd/natpunch-client/sdk.go`
（`natpunchsdk` 构建）、`lib/cache`（HTTP 代理缓存只 `New` / `Get`、从不 `Add`，
实际永远是空的 —— 转发路径早在改写成裸字节透传时就没有解析响应那一步了。
`http_cache` 默认 `false`，不命中的分支不会被求值，运行期零成本。属功能问题不是死代码）。

⚠️ 两个 `staticcheck U1000` 的误报源，改这块时注意：

- **U1000 看不见被 build tag 排除的文件**。它会把 `lib/natpunch_mux/tc.go` 里只被
  `mux_test.go`（`//go:build integration`）调用的 `bandwidth` / `createNetwork` /
  `deleteNetwork` / `runDocker` 报成 unused —— 照删会让 `make integration` 编译不过。
  判据要补一条 `go vet -tags integration ./...`。
- `lib/common/logs.go` 的 `StoreMsg.Destroy` 是 beego `logs.Logger` 的接口方法，
  删了 `*StoreMsg` 就不再实现该接口，编译直接失败。

## v26.10.26（已发布）

### 修复
- **「使用场景」那行还是空的 —— 第三个原因：列表页那个「新增」链接传过来的 `type` 是空串。**

  `index/list.html` 的链接是 `index/add?type={{.type}}&client_id={{.client_id}}`，
  而在列表页上这两个变量没有值 —— 实际渲染出来就是 `index/add?type=&client_id=`。
  空串拼出来的选择器是 `#case`，什么都匹配不到，那行就永远空着。
  （旧代码是 `<select>`，空值会回退到第一个选项，正好是 tcp+udp，所以以前看着正常。）

  **这一行改成服务端决定**：控制器按模式算出词条 id（`case_key`），模板只渲染一个
  `<span id="usecase" langtag="{{.case_key}}">`，前端不再按模式 show/hide。
  这样既不吃"模式值一定能匹配到某个 span"这个前提，也不受模板把 `+` 转义成 `&#43;`
  的影响 —— 前两版分别栽在这两件事上。

  前端保留的部分：值只从隐藏域的 `value` 属性读（浏览器会还原实体）+ `KNOWN_MODES`
  白名单归一化。它决定显示哪些字段、以及提交上去存成什么 Mode。

## v26.10.25（已发布）

### 修复
- **上一版没修好「使用场景」不显示 —— 真正的根因是模板把 `+` 转义成了 `&#43;`。**

  Go 的 `html/template` 会把属性值里的 `+` 转义：隐藏域渲染出来是
  `value="tcp&#43;udp"`。**属性里的实体浏览器会还原成 `+`**，所以光看表单提交没问题；
  但两处 JS 从模板拿值 —— `$("#type").val('{{.t.Mode}}')` —— **`<script>` 里不还原实体**，
  拿到的是字面量 `"tcp&#43;udp"`。接着 `$('#case' + o)` 拼出 `#casetcp&#43;udp`，
  **jQuery 的选择器直接抛异常**，于是 `resetForm()` 从那一行往后全都执行不到 ——
  不光「使用场景」空白，连上一版加的兜底也被一起跳过（这就是"改了还是一样"的原因）。

  改法：
  - **不再从模板往 `<script>` 里塞值**：值只从隐藏域的 `value` 属性读（浏览器已还原实体）。
  - `resetForm()` 里加 `KNOWN_MODES` 白名单，并且把 `&#43;` / 空格都归一化回 `+`；
    认不出来就落回 `tcp+udp`。**不拿任意字符串去拼选择器**，也不会让它变成一条坏 Mode。
  - 服务端 `normalizeTunnelMode()`（v26.10.24 加的）继续兜住查询串里 `+`→空格的解码问题。

## v26.10.24（已发布）

### 修复
- **新增/编辑隧道页的「使用场景」显示不出来，而且模式值有被写坏的风险。**

  根因是**查询串里的 `+` 会被解码成空格**：新增入口的链接是 `?type=tcp+udp`，
  到后端手里已经变成 `"tcp udp"`。以前页面上是个 `<select>`，值对不上任何选项时会
  回退到第一项（正好是 tcp+udp），所以**一直没暴露**；v26.10.19 把下拉换成隐藏域之后
  没有这个回退，于是不仅「使用场景」那行空白，这个值还会随表单提交上去、把隧道的 Mode
  存成 `"tcp udp"` —— 服务端按 mode 起监听时认不出来，**那条隧道等于没建起来**。

  收口在三处：
  - `web/controllers/index.go` 新增 `normalizeTunnelMode()`：**四个**读 `type` 的地方
    （列表筛选 / 新增 GET / 新增 POST / 编辑 POST）全部走它，把空格归一化回 `+`。
  - 两个页面的 `resetForm()` 里同样归一化，并且**把干净的值写回表单**。
  - 认不出来的模式兜底成 `tcp+udp`。这同时修掉另一个隐患：`arr[o]` 原先在模式认不出来时
    是 `undefined`，`arr[o].length` 会抛异常，**整张表单的字段（端口 / 目标 …）都不显示**。

## v26.10.23（已发布）

### 变更
- **HTTP代理 的「使用场景」里端口写的是 8004，改成 8002。**
  三个入口的示例端口现在统一成：**双端隧道 8001 / HTTP代理 8002 / SOCKS代理 8003**。

## v26.10.22（已发布）

### 变更
- **双端隧道的「使用场景」那句跟另外两条对齐。**
  `info-casetcpudp` 原来是「同一端口同时监听 TCP 和 UDP，一条隧道打通两种协议」——
  跟 HTTP代理（「将公网服务器1.1.1.1的8004端口作为HTTP代理，访问内网网站。」）/
  SOCKS代理 那两条不是一个句式。改成：

  > 将公网服务器1.1.1.1的8001端口作为双端隧道，和客户端交互。

  （原来那句里的技术事实没丢：双端隧道就是同一个端口同时监听 TCP 和 UDP，
  见 `server/server.go` 的 `case "tcp+udp"`。）

## v26.10.21（已发布）

### 变更
- **编辑隧道页的「模式」也不再是下拉，改成固定显示。**
  上面那行「使用场景」已经把这条隧道是什么类型写清楚了；隧道是从哪个入口建的就在哪个入口用，
  编辑时不该再让人换类型。下拉换成隐藏域带 `type`（表单是 `$('form').serializeArray()` 提交的，
  少了它保存之后类型会丢），取值和提交逻辑没动。

  顺带把下拉里冒出来的 `TCP隧道` / `UDP隧道` 两个选项消掉了 —— 那两个模式早弃用了：
  **双端隧道本身就是同一个端口同时监听 TCP 和 UDP**
  （`server/server.go` 的 `case "tcp+udp"`；建隧道时也是单条 `createOne(mode, ...)`，
  服务端一次起两个监听）。后端仍然认得 `tcp` / `udp`，老配置不会因为这次改动失效。

## v26.10.20（已发布）

### 变更
- **编辑隧道页的客户端标签 / 下拉跟新增页对齐**：「客户端 ID」→「客户端」，
  下拉从 `1-广东DT` 改成只显示备注名（`option` 取值仍是 Id）。
  上一版只改了新增页，同一个字段两处显示不一样太扎眼。

  编辑页的「模式」下拉**保留**：新增页删掉是因为从哪个入口进来模式就已经定了；
  编辑页那个是在改一条已有隧道的类型，删掉就没法改了。

## v26.10.19（已发布）

### 变更
- **新增隧道 / 新增HTTP代理 / 新增SOCKD代理 三个页面：去掉「模式」下拉。**
  从哪个入口进来，模式就已经定了，再让人选一次是多余的。
  下拉换成隐藏域把 `type` 带上（`$('form').serializeArray()` 提交，少了它建出来的隧道会没有类型），
  取值和提交逻辑一个字没动。
- **同一页面的「客户端 ID」改叫「客户端」**（复用 `word-client` 词条）。
- **客户端下拉只显示备注名**：原来 `1-广东DT`，现在 `广东DT`。
  `option` 的**取值仍是 Id**，只是显示文本换成备注。

## v26.10.18（已发布）

### 变更
- **面板里的「逆向隧道」改叫「双端隧道」**（同一个端口同时吃 TCP 和 UDP，两套协议一个口），
  英文对应 `Reverse` → `Dual-end`。

  改的是显示词条，共 4 处：`scheme-tcpudp`（隧道类型名）、`info-feature1`（登录页那句特性说明）、
  统计图例两处。**取值和逻辑一个字没动。**

  文件是 `web/static/page/languages.xml`。它同时被 `//go:embed static` 编进二进制，
  而 `StaticHTTPFS` 的 `diskFirstFS` 又是**磁盘优先**（先找 `<工作目录>/web/static/`，
  找不到才用 embed 的）—— 也就是说：只往磁盘丢一个文件就能立刻生效、不用发版，
  但那份**会被下一次 `install_server.sh upgrade` 用发布包里的 `web/` 覆盖掉**，
  重装服务端更等于没改。所以还是得发一版把它焊进二进制。
  （对照：`web/views/` 下的模板**没有** disk-first，改模板必须发版，热更无效。）

## v26.10.17（已发布）

### 变更
- **面板「隧道管理」列表里，客户端那一列只显示名字。**
  - 表头：`客户端 ID` → `客户端`（复用已有的 `word-client` 词条，中英都对）。
  - 单元格：原来渲染成 `1-广东DT` 这种 `Id-备注`，现在直接显示备注 `广东DT`。
  - **只改显示**：`field` 仍是 `ClientId`，排序和筛选用的取值一个字没动。
  - 注意 views 是 `go:embed` 进去的（`web/embed.go` 的 `InitBeegoAssets` 明确写了
    "磁盘 web/ 目录不参与渲染"），所以这个改动必须重建二进制才生效。

## v26.10.16（已发布）

### 修复
- **客户端断一次线就永久失联**（服务端把它的「身份」删了）—— 这条最要紧。

  服务端在客户端连接断开时会走 `server.go` 的 `CloseClient` 分支，
  里面有一段：**如果这个客户端是 `NoStore`，就把它从库里删掉**。

  但那条库记录就是客户端的**身份** —— `GetIdByVerifyKey` 正是靠库里这条记录认 vkey 的。
  而验证发生在「客户端上报配置」**之前**，所以条目一没，客户端每次重连都卡在
  `Validation key ... incorrect`，**自己没有任何机会把条目重建回来**。结果就是
  **断一次线就永久失联**，只能跑到服务端手工补一条才恢复 —— 对一个专门管
  「无公网设备」的工具来说，这是最不能有的一种故障。

  `NoStore` 的语义本来就只是「不落盘」，不需要用删除来保证重启后不留垃圾：
  进程一起一落，内存里的临时条目自然就没了。连接断开只是暂时状态，不该毁身份。

  **2026-10-06 在 sg 上真机复现**：clientId 3 一断开就被删，之后一直
  `Validation key 41d6370f... incorrect`，在服务端补回一条正式条目才恢复。

- **自报配置注册进来的客户端不落盘**（同上一条的另一半）。
  `GetConfigInfo()` 会把这条路上来的客户端标成 `NoStore` —— 就算身份不再被删，
  不落盘也意味着**服务端一重启它就没了**，仍然回不来。
  现在这类客户端按普通客户端处理（落盘、出现在面板里）；
  `public_vkey` 那条合成条目不走这条路，仍然是 `NoStore`。

- **`install.sh` 覆盖安装会把承载自己的那条隧道切断**（从隧道进来的 SSH 上重装 = 白做）。

  原来的顺序是 `停止客户端 → 换二进制 → 写配置 → 注册自启 → 启动`，而且整个脚本
  `grep -cE 'setsid|systemd-run|nohup'` 是 **0** —— 没有任何脱离会话的手段。维护者的 SSH
  常常是「服务端 → 客户端隧道 → 目标机」进来的，第一句 `killall` 一执行隧道就断，
  脚本被 SIGHUP 带走，**写配置 / 注册 / 启动一步都执行不到**，重连回去还是旧配置旧版本。
  （真机实测：守护会把客户端拉回来 —— systemd 6 秒、procd 8 秒 —— 所以不会失联，
  但那次安装是白做的。）

  现在：
  - **顺序重排**：换二进制 → 写配置 → 写 unit / init.d + enable + daemon-reload → 才开始动 stop。
    前面几步都不碰运行中的进程：配置只在启动时读一次；`mv -f` 换的是目录项，跑着的进程
    还握着旧 inode。**就算脚本在这儿被带走，新版也已经躺在磁盘上了** —— systemd 用
    `EnvironmentFile`，任何一次重启都会读到新配置。
  - 二进制改成「先写 `$BIN.new.$$` 再 rename」：直接 `cp -f` 覆盖运行中的二进制会
    `ETXTBSY`（文本忙），rename 不受影响 —— 这正是它能被提到停服务之前的原因。
  - **只要客户端在跑就脱离**：把「停旧 + 起新 + 自检 + 回滚」写成
    `/tmp/natpunch_install_run.$$`，交给 `systemd-run --unit=... --collect`（无 systemd 退
    `setsid`，再退 `nohup`）执行，日志 `/tmp/natpunch-install.log`；改完**父进程等收尾脚本
    给结论、并照它的结果设退出码** —— 会话没被切断时结论直接打在终端上，被切断了也不影响
    脚本继续跑完。没有客户端在跑（全新安装）时照旧走前台，输出不变。
  - **这里故意不判断「SSH 是不是从隧道进来的」。** 一开始做的是这套（看 `SSH_CONNECTION`
    的对端是不是本机地址），但那个判断要靠推断 sshd 眼里的对端长什么样，而「SSH 真从隧道
    进来」这件事在测试机上**造不出来** —— 留下的是一个永远验不到的判断，判错的后果还是静默的。
    现在「客户端在跑」就是唯一条件（面板网页终端那条 PTY 也是客户端自己 fork 的，杀客户端
    一样会断），等于把「判错」这个可能整个消掉。

- **起不来自动回滚**。换二进制前留一份旧的、写配置前留一份旧的，自检不过就把两份换回去
  再起一次。NAT 机上「装坏了」等于盒子变黑、只能跑现场，这一步是必须的。

- **procd 的 respawn 不会重读配置** —— OpenWrt 的 instance 也包了一层 `sh -c`。
  原先 `procd_set_param command` 写的是**展开好的 flag**（真机 `ubus call service list`
  里能看到 `-server=... -vkey=... -tls_enable=true -tls_fingerprint=...` 这种字面量），
  而 **procd 的 respawn 是直接 exec 存下来的那份 argv、不会重跑 `start_service`** ——
  改了 `/etc/natpunch.conf` 之后，光让守护把进程拉回来，跑的还是旧 flag。
  这和 `needs_detach` 漏判叠在一起就是个**不收敛**的坑：前台路径在 `killall` 那里被会话
  带走，procd 却拿旧 argv 把进程拉回来 —— 再跑多少次都换不掉 flag。

  改成 `procd_set_param command /bin/sh -c '. /etc/natpunch.conf; exec /usr/bin/natpunch-client ...'`
  —— 单引号让 `$SERVER` / `$VKEY` / `$TLS_FLAG` 保持字面量存进去、由**每次 respawn 现读现展开**；
  `exec` 让 procd 眼里的主进程就是客户端本体（否则 stop / killall 只杀壳，真正的客户端
  活下来被 init 收养，下次启动就多一个同 vkey 的客户端）。和 systemd 那条
  `ExecStart=/bin/sh -c 'exec ...'` 是同一个形态，理由不同。

  真机验证：把配置里的指纹去掉 → `killall natpunch-client` → 让 procd 自己拉起 →
  `/proc/<pid>/cmdline` 里**确实没有指纹了**；加回去再 respawn，指纹也回来了。

- **自检必须验到「连上服务端」这一层 —— 否则它证明不了指纹生效。**
  「进程活着」和「真的连上了」是两件事：指纹不匹配时客户端**进程会稳稳地活着**
  （连不上就每 5 秒重试一次），只看活着会把一台实际上连不上的机器报成"安装成功"。
  现在收尾脚本会等它真正连上：验不到就明确报
  `client is RUNNING but never reached the server` 并让退出码非 0（**不自动回滚** ——
  连不上可能只是这台此刻网络不通，回滚会把"新版本已经装好"这个好消息一起撤掉）。

  这条判据本身在两个坑里各栽过一次，都是真机跑出来的：
  1. **先翻日志。** 只看日志尾部的话，上一轮成功过的那条 `Successful connection` 还在里面 →
     这一轮没连上也被判成功。改成以本轮的 `start vkey:` 为界之后，又在 OpenWrt 上翻车：
     **logread 的缓冲区整块停在几十分钟前**，等于一直在读旧记录。
     最终改成**看 socket**：连上就有一条指向桥端口的 ESTABLISHED，不吃日志也不受缓冲区影响。
  2. **看 socket 也不能采样一次。** 指纹不匹配时 TCP 是能连上的（pin 在握手过程中才失败），
     那一刻 socket 恰好是 ESTABLISHED —— 单次采样可能撞上这几十毫秒的窗口。
     改成 **6 次跨 9 秒、至少 4 次在**才算连上；客户端 5 秒才重试一次，握手失败的基本采不到。
     另外 ss 和 netstat 的列序相反（ss 状态在前、netstat 在后），
     顺手记一笔：别写成 `ESTAB.*:端口`，那在 netstat 上永远匹配不到。

  （顺带确认：**指纹是真的在生效** —— 用错指纹时服务端日志里是
  `connect error remote error: tls: bad certificate`，客户端握手就失败了。）

- **自检不能用 `systemctl is-active` 判活着。** `Restart=always` 的崩溃循环里进程每隔
  `RestartSec` 秒活一下，采样恰好落在那一下就会返回 `active`。真机上验过：一个
  `tls_strict=true` 却没有指纹的坏配置，`NRestarts` 已经涨到 10，自检却报
  "restarted with the new build" —— **在 NAT 机上这个假 OK 等于把黑盒子说成好的**。
  改成**隔 4 秒连采两次 PID，一样才算稳**（崩溃循环里每次采样都是新 PID），
  同一个坏配置随即被正确判出并回滚。

- **回滚备份泄漏**。每份 `natpunch-bin.old.*` 是 15MB。前台路径没人清、回滚成功后也没清
  —— 真机上跑两趟就攒了四份。现在：前台路径归 `install.sh` 的 EXIT 陷阱，脱离路径移交给
  收尾脚本（成功时删，**回滚也失败才留**），另外按**年龄**清历史遗留（不看 PID ——
  文件名里的 PID 是当时那个脚本的 `$$`，按它判断会删掉正在被收尾脚本使用的备份）。

### 测试
- `test/upgrade_logic_test.sh` 第 8 节新增两条：install.sh 的 procd `command` 必须是
  `sh -c '. /etc/natpunch.conf; exec ...'` 形态，且不许再出现写死 argv 的旧形态。
- `test/upgrade_logic_test.sh` 第 11 节新增 15 条断言：顺序（换二进制 / 写配置的行号必须早于
  重启段）、二进制走临时名 + rename（不许裸 `cp` 覆盖运行中的）、注册段不许夹启动动作、
  内嵌脚本 `sh -n` 干净、用位置参数取值（引号 heredoc 会挡展开）、自删同步、
  **不许用 `is-active` 判活着**、两次采样 PID、回滚存在、备份有主。
- 真机验证矩阵（每条都跑过，不是推演）：

  | 分支 | 机器 | 结果 |
  |---|---|---|
  | 前台（无客户端在跑） | sg / systemd | ✓ RC=0，输出完整，无残留 |
  | 脱离 · `systemd-run --collect` | sg / systemd | ✓ 独立单元，`--collect` 收干净 |
  | 脱离 · `setsid` | iStoreOS-DT / procd | ✓ 停+起，自删同步 |
  | 脱离 · `nohup`（把 `setsid` 挪走逼出来） | iStoreOS-DT / procd | ✓ 同上 |
  | 覆盖安装的结论与退出码 | sg + iStoreOS-DT | ✓ 成功 RC=0 / 回滚 RC=0，都打结论 |
  | 坏配置（`tls_strict` 无指纹） | sg / systemd | ✓ 判出崩溃循环 → 回滚 → 重连成功 → 备份收掉 |
  | procd respawn 重读配置 | iStoreOS-DT / procd | ✓ 改配置 + `killall` 后 `/proc/<pid>/cmdline` 跟着变 |

  过程中真机抓到的两个"静态看着都对"的错：自检用 `systemctl is-active` 会误报成功；
  父进程判成功时 grep 的字符串比收尾脚本打印的少了 `client` 一词，成功也 exit 1。
  两条都补了断言。

## v26.10.15（已发布）

### 修复
- **开了 TLS 却没配指纹的「半配置」，两条路径都会喊出来了。**

  v26.10.14 修的是「合成部署命令」那段代码，**救不到已经装好的客户端**：`update` 是保留配置的，
  `TLS_FLAG` 是安装那一刻写进 `/etc/natpunch.conf` 的，之后不会被重写。所以那些在
  v26.10.8 ~ v26.10.14 之间用面板按钮装出来的客户端，会一直带着 `TLS_FLAG='-tls_enable=true'`
  跑下去 —— **不掉线**，但桥接证书永远不被固定，日志一直刷那条警告。

  现在：
  - `install.sh`：TLS_FLAG 里开了 TLS 却没有 `-tls_fingerprint=` → 明确告警，并给出从服务端
    取指纹的命令。不做「没指纹就拒绝」（有人确实只想加密、不固定），但必须喊一声。
  - `uninstall_client.sh update`：**体检存量配置**。这段放在**版本比对之前** —— 受影响的机器
    多半已经是「最新版」，会从「已是最新版本，无需更新」那一步直接 return，放在后面就永远看不到。

### 测试
- `test/upgrade_logic_test.sh` 第 8 节新增三条断言：两个脚本都要有这段体检，且 update 那条必须
  落在版本比对之前。逻辑本身在真机上喂了四种输入验过：开了 TLS 没指纹 → 告警；
  两个都给 / 只给指纹 / 都没开 → 安静。

## v26.10.14（已发布）

### 修复
- **面板「OpenWrt 部署 / Linux 部署」给出的命令仍然不带证书指纹** —— v26.10.8 只修了一半。

  v26.10.8 把指纹写进了命令字符串，但**没有加引号**：

      ... | sh -s -- '<vkey>' <host> <port> -tls_enable=true -tls_fingerprint=<fp>

  而 `install.sh` 取的是 `TLS_FLAG="${4:-}"` —— 带空格的值会被 shell **拆成两个参数**，
  只有 `-tls_enable=true` 落进 `$4`，指纹成了 `$5` 被丢掉。**所以拿这两个按钮装的客户端，
  桥接证书从来没有被固定过**，日志一直照刷 `TLS 已启用但未配置 tls_fingerprint`。

  真机复现（sg.s-ui.com，照面板那条命令原样安装）：`/etc/natpunch.conf` 里
  `TLS_FLAG='-tls_enable=true'`，客户端日志 4 条指纹警告。

  修法：两条部署命令都给 `tlsFlag` 加单引号。

### 测试
- `test/upgrade_logic_test.sh` 第 8 节新增一条断言：**光「命令里带了 `-tls_fingerprint`」不够，
  还必须用单引号括起来**。只查"带没带"会漏掉这个 bug —— v26.10.8 就是这么漏过去的。

## v26.10.13（已发布）

### 修复
- **`lib/natpunch_mux/mux.go` 的无效 `break`（SA4011，隧道核心的 ping goroutine）**

      case <-s.closeChan:
          break          // 只跳出 select，循环会继续

  `break` 只跳出 `select`，循环会继续，拿着已经失效的 `data` 再跑一轮（`UnmarshalText` 失败、
  `latency` 变成一个巨大的垃圾值写进统计）。当前恰好被 `Close()` 的先后顺序掩盖着
  （先 `isClose.Store(true)` 再往 `closeChan` 发信号，下一轮开头就 `break` 了），但那是巧合不是
  约束 —— 顺序一换，`select` 会因 `closeChan` 常驻就绪而**空转烧 CPU**。改成 `return`。

### 清理（多余代码）
删掉一批确认无用的声明（删除前逐个读过上下文）：
- `server/proxy/websocket.go`：`flowIn` / `flowOut` / `once` 三个字段从没被写过，唯一的回写还被
  注释掉了（`//c.once.Do(func(){ c.host.Flow.Add(...) })`）。**注意：websocket 的流量统计本身是正常的**
  —— 它走的是 `goroutine.CopyBuffer(to, from, host.Client.Flow, ...)`，记账在 `lib/goroutine/pool.go`
  的 144~173 行。这三个字段只是早期那套设计的废弃残留，删掉不改变任何行为。

  > 更正：本条最初的说明写成「websocket 隧道的流量统计从来没接上」，**那是错的**。当时只查了这三个
  > 字段有没有被写，没去查这个功能有没有别的实现路径 —— 又是「用局部证据代替全链路」，
  > 和按关键词删 echarts 是同一个毛病。
- `server/proxy/https.go`：`handleHttps`（旧实现，唯一「引用」在被注释掉的旧代码里，现役走
  `handleHttps2` / `cert`）
- `server/proxy/socks5.go`：`maxUDPPacketSize` 常量
- `server/proxy/base.go`：`BaseServer.id` 字段
- `cmd/natpunch-client/main.go`：`-log` flag（help 写着 `stdout|file`，实际从没被读过；文件模式由
  `-log_path` 控制）—— 一个说了不做的 flag 比没有更坏
- `cmd/natpunch/natpunch.go`：`-server` flag（从没被读，安装脚本也不传）

### 明确保留（linter 说 unused，但删了才是 bug）
- `lib/common/pidfile.go` 的 `heldPidFile`：只赋值不读**正是它的作用** —— 让 `*os.File` 保持可达、
  不被 GC 回收（回收会 finalize 掉 fd，`flock` 随之释放，**单实例保护静默失效**）
- `cmd/natpunch/natpunch.go` 的 `confPath`：flag 包需要它注册，否则 `-conf_path=` 会让 `Parse` 报错；
  值由后面的 argv 手工扫描取
- `lib/natpunch_mux` 的 6 条（`TrafficControl` / `createNetwork` / `runDocker` / …）：被
  `mux_test.go`（`//go:build integration`）使用，而那个文件默认不编译，所以分析器看不见

这三类说明：**「unused」清单里有一半是假阳性，而且假阳性都出现在代码故意做某件不显眼的事的地方** ——
和当初按「搜不到关键词」删掉 echarts 是同一个坑。

### 说明
`:golangci.yml` 主动关掉了 `unused` / `gosimple` / `errcheck`（理由写的是「上游存量风格债（百级噪音）」），
所以这些检查从没跑过。本次用 staticcheck 过了一遍：**110 条 → 96 条**，`U1000` 16 → 8、`SA4011` 1 → 0，
剩下 8 条即上面「明确保留」的三类；其余 ~70 条是风格（`S1023` 多余 return、`ST1005` 错误串大小写等）。

## v26.10.12（已发布）

### 修复
- **客户端建连路径上没有超时** —— 链路一丢包就卡住两分多钟，而这正是这个工具要面对的常态。

  客户端连服务端用的是**不带超时**的 `net.Dial` / `tls.Dial`；内核要耗完 SYN 重传才返回，
  Linux 上能卡 **130 秒以上**。而外层重连是

      for { Start(); sleep 5 }

  结构 —— `Start()` 卡在拨号里，整个重连就停摆：不重试、也不理会 `closeClient`。链路抖动下这等于失联。

  **改动**
  - 新增 `connectTimeout = 10s` 与 `bridgeDialer`（同时显式设 `KeepAlive 15s`，让**半开**的连接
    被内核探出来，而不是干等 mux 的 60 秒 `disconnect_timeout`）
  - **明文 / TLS / SOCKS5 / HTTP 代理**四条拨号路径全部收口到它：`tls.Dial` → `tls.DialWithDialer`、
    `net.Dial` → `bridgeDialer.Dial`、`proxy.FromURL` 的 forward dialer 也一并换掉
  - 服务端 bridge 的 **LocalProxy** 分支同样是裸 `net.Dial("tcp", link.Host)`，改用
    `net.DialTimeout` + `link.Option.Timeout`，与「转发到目标」那条路径保持同一口径
  - 10 秒的取舍：跨运营商 / 3G 握手上限通常 1~3 秒，10 秒够用；真连不上时又能较快回到重试

### 清理（多余代码）
- `client/control.go`：删掉 `NewConn` 里 20 行注释掉的 proxyproto 实验代码
- `server/proxy/https.go`：删掉 `HttpsServer.Start()` 里 **54 行被取代的旧实现**（上游那套
  `https_just_proxy` / `httpsListenerMap` / 默认证书选择），功能已由上面 40~89 行的
  SNI → 查 host → 选证书 → `handleHttps2` / `cert` 取代

## v26.10.11（已发布）

### 修复
- **Go 那条 `update` 路径换完二进制后不重启**（`natpunch update` / `natpunch-client update`）。
  这两个子命令是一次性进程：只把磁盘上的二进制换掉就退出，**正在跑的服务内存里还是旧代码**，
  结尾只打印一句「更新成功，请重启服务」。在典型场景下这是致命的 —— 这两个命令经常是从
  「服务端 → 客户端隧道 → 目标机」的 SSH 上敲的，照它说的去重启，客户端一停、承载这次 SSH
  的隧道就断了，等于让你把自己踢下线，服务停在「已停止」再没人拉起来。
  shell 那条路（`uninstall_client.sh update`）早就有「脱离会话 + 看门狗」，Go 这条一直缺。

  现在：替换成功后生成 `/tmp/natpunch_restart.<pid>`，交给一个**脱离当前会话与 cgroup** 的
  进程执行 —— 有 systemd 就用 `systemd-run --unit=... --collect` 起独立单元（本次 SSH 会话随
  隧道断开被清场也带不走它），否则用 setsid。两个设计点：
  - **只在服务本来就是运行中时才重启** —— 有人可能是故意停掉的，换个二进制顺手把它拉起来
    属于改变别人机器的运行状态，不是升级该干的事
  - **拿不到脱离手段时不硬来** —— 原地重启比不重启更糟（会切断调用方会话、服务停在半路）

- **客户端 `udp5` 分支漏了 `return`**，每小时刷 20 多条误导性告警：
  `[W] connect to 127.0.0.1 error dial udp5: unknown network udp5`。
  `handleChan` 是个 if 链（http / udp5 / shellresize / shell → 最后落到 `net.DialTimeout`），
  **只有 udp5 那条没有 return**；`udp5` 是项目自己的哨兵值（UDP over SOCKS5），不是合法的 Go
  网络类型，那一跳必然失败，还会对已经关闭的连接再 Close 一次。真机上 6 小时 21 条，
  且长得极像「连接失败」，排查时会被它带偏。补上 return，与三个兄弟分支对齐。

### 文档
- `server/proxy/transport.go`：给 `tcpTrans` 补上「为什么保留」的说明 —— 面板上建不出这种隧道，
  但客户端 `-local_type=tcpTrans` / 配置文件 `mode=tcpTrans` 依然能建出来，属于「配置 / CLI 可达」，
  与 file / secret / p2p 同一标准。写明这一点，免得下次按「界面里没入口」当死代码删掉。

### 测试
- 新增 `lib/install/restart_test.go`：重启脚本必须 `sh -n` 干净、自删必须**同步**且限定
  `/tmp/natpunch_restart.*` 形态、必须只在服务运行时才重启（含反向断言：不许再出现「请重启服务」老文案）。

### 真机验证
- 重启脚本在 sg 上用 `systemd-run --collect`（与真实路径同机制）跑过两个分支：
  服务没在跑 → 日志「未在运行，不自动重启」+ 同步自删 + 无残留单元；
  服务在跑（拿 cron 当靶子）→ 真重启成功，前后都是 `active`。
- 服务端升级到 v26.10.10 后 6 小时内 **0 条崩溃日志、0 条 `/terminal/ws`**（终端 panic 的闸门守住了）。

## v26.10.10（已发布）

### 修复
- **面板首页（仪表盘）的七张图全成了空白框** —— 负载 / 核心(CPU) / 内存 / 连接数 / 带宽 /
  流量统计 / 连接类型，标题在、图没了（"图形界面没有了"）。真机实测
  `https://<面板>/static/js/echarts.min.js` → **HTTP 404**，而 `style.css` 是 200（203920 字节），
  其它静态资源也都正常，只有这一个 404。

  根因是 `76fe94e`「按面板实际入口清理不可达的页面与接口」里的一条判断写错了：

  > `static/js/echarts.min.js`：面板没有任何图表用它（仪表盘是数字条 + CSS），
  > 却每个页面都在加载，从内嵌资源里去掉。

  `views/index/index.html` 里确实搜不到 "echarts" 字样 —— 但那只说明**关键词搜索判断不出
  这个库有没有被用**：那张模板只负责往
  `chartdatas['load'|'cpu'|'memory'|'connections'|'bandwidth'|'flow'|'counts']` 里塞配置，
  真正的 `echarts.init` 在 `static/js/language.js` 的 `setLang` 里用**一个通用循环**统一调用：

  ```js
  charts[key] = echarts.init(document.getElementById(key));
  charts[key].setOption(chartdatas[key], true);
  ```

  仪表盘上那 7 个 `style="height:300px"` 的 div 就是给它们准备的。
  「搜不到关键词」只是因为这个库被一个通用循环用掉了，不等于没人用。
  而且 `setLang` 是「翻译整页 `langtag`」和「画图表」**共用的同一个函数**，
  异常抛在它中间，页面上其它依赖它的处理会一起断掉 —— 影响面比"少几张图"更大。

  **改动**
  - 恢复 `web/static/js/echarts.min.js`（383139 字节，取自 `76fe94e^`）
  - `layout.html` 加回 `<script src=".../static/js/echarts.min.js?v=...">`，
    并在旁边注明"模板里搜不到 echarts 不等于没人用"，防止再被误删
  - `language.js`：画图前显式判 `typeof echarts`，缺失时跳过并在控制台点名，
    不再让一个缺失的静态资源把整段翻译流程一起带崩；顺带把 `chartdatas[key]` 非 object 时
    会撞上的 `charts[key].setOption`（原文缺花括号，`charts[key]` 还是 undefined）改成跳过

### 测试
- `test/config_keys_test.sh` 新增第 4 节「面板静态资源对账」——**机器核对，不靠关键词猜**：
  - 模板里引用的每个 `/static/...` 路径，文件必须存在（这一条能直接抓住本例）
  - 有模板填 `chartdatas` 时，`layout.html` 必须加载 echarts、文件必须存在、
    `language.js` 必须真的调 `echarts.init`
  - 两种失败形态都实测会红：删掉文件 / 只删 `layout.html` 里那行 `<script>`

## v26.10.9（已发布）

### 修复
- **升级流程会在 `/tmp` 里攒 `natpunch_apply.<pid>`，只增不减**（真机审计发现：sg 上 4 份，
  其中 16:31 / 16:39 / 16:44 是三次**成功**升级各留一份；路由器上另有 2 份老版本留下的
  `natpunch_update.*` 目录 —— 那台 `/tmp` 是 tmpfs，占的是内存）。

  根因：update 的 apply 挂在 `systemd-run --unit=... --collect` 的独立单元里跑，而它的自删
  写成 `( sleep 1; rm -f "$0" ) &` —— 主进程一退，systemd 立刻按 cgroup 清场，那个还在 sleep
  的子 shell 被一起 SIGTERM，`rm` 永远执行不到。同机上的看门狗 GUARD 用的是同步 `rm -f "$0"`，
  一份都没剩，正好是这组对照。已在 sg 上用真实机制做 A/B：同样交给 `systemd-run --collect`，
  旧写法 4 秒后文件还在，EXIT 陷阱写法当场就没了。

  另外自删原先只写在文件末尾，`BIN_SRC`/`TMP_DIR` 无效、写二进制失败、启动失败这三条
  **快速退出路径**都是直接 `exit` 走的，一样会留。

  改法：挂到 EXIT 陷阱的 `cleanup()` —— 清 `TMP_DIR` + 只删 `/tmp/natpunch_apply.*` 形态的
  `$0`（不做无条件 `rm -f "$0"`，免得被别的形态调起来时删错东西）。不挂 `INT/TERM`：
  那两个信号下陷阱跑完 shell 还会继续往下执行，半路把正在读的脚本删掉更危险。

- `do_update` 里顺带扫掉历史遗留的 apply / guard / update 临时物。判据用**年龄**
  （`find -mmin +60`），**不是**「那个 PID 还在不在」：文件名里的 PID 是**主脚本**的 `$$`，
  而 apply / guard 是主脚本 fork 出去、早就换了 PID 的另外两个进程 —— 主脚本一退那个 PID
  就是死的，按它判断会把**正在跑**的看门狗当遗留物删掉，而 `sh` 是边读边执行脚本文件的，
  删了后半段就读不到，那条保险丝会在最需要它的那 90 秒里悄没声地失效。后缀另要求纯数字，
  否则 `natpunch_update.*` 会连本次要写的 `natpunch_update.log` 一起匹配上。
  已在 busybox（路由器）和 GNU find（sg）上实测：老目录被扫掉，新目录和日志都留着。

### 测试
- `test/upgrade_logic_test.sh` 新增第 10 节：APPLY 必须有 EXIT 陷阱、`rm -f "$0"` 只能有一处
  且不带后台子 shell、清扫判据必须是年龄而不是 PID 存活（含反向断言）。

## v26.10.8（已发布）

### 修复
- **面板「OpenWrt 部署 / Linux 部署」按钮没下发证书指纹**（真机上发现：客户端日志 24 小时
  刷了 136 条 `TLS 已启用但未配置 tls_fingerprint：仅防被动窃听，不防中间人`）。
  同一个页面上手工那条「TLS 命令」早就带了 `-tls_fingerprint=`，两个部署按钮一直漏着 ——
  拿它们装的客户端，桥接证书不会被固定。

  补这条时踩到两个连在一起的坑：
  - `install.sh` 原来把第 4 个参数 `TLS_FLAG` 当**单段**校验，带空格的
    `'-tls_enable=true -tls_fingerprint=xxx'` 会被直接 die 掉。现在逐段校验
    （每段必须 `-` 开头、字符集限定 `A-Za-z0-9._=-`），空格作为分隔符本身。
  - **systemd 不按空格拆分变量**：`ExecStart=... ${TLS_FLAG}` 配两段值，会把两个 flag 当成
    **一个参数**传进去（在真机上用一次性 unit 实测确认）。所以 unit 的 ExecStart 改成
    `/bin/sh -c 'exec <客户端> ... ${TLS_FLAG}'` —— `exec` 保证 systemd 的主进程就是客户端
    （配合 `KillMode=process` 才杀得干净，v26.10.5 那条），保留 shell 又保证多 flag 能展开。
    **两者缺一不可**：不 exec 会漏杀客户端；没有 shell 则带指纹的部署命令会被悄悄弄坏。
  - 更新路径的单元迁移同步改成这个形态；替换行改从 heredoc 写的**文件**里读，不再用
    `awk -v` 传值（awk -v 会处理反斜杠转义 —— mawk 不折 `\/` 那次就是这么中的）。
    已在装 mawk 的机器上实测：两种旧形态都能正确迁移、不产生反斜杠、行仍在 `[Service]` 里。
- `test/upgrade_logic_test.sh` 第 8 节改成钉新形态，并新增两条断言：`install.sh` 必须逐段校验
  `TLS_FLAG`、面板部署按钮必须下发 `-tls_fingerprint`。

## v26.10.7（已发布）

### 工程化
- **三个脚本统一用 `pick_highest_version` 挑版本，不再用 `sort -V`**。busybox 的 sort 直到
  1.32 才支持 `-V`，更老的 OpenWrt 上会静默退化成字典序，于是 `v26.9.9` 排在 `v26.9.111`
  后面 —— 「升级」反而降级。`uninstall_client.sh` 早就有这份 busybox 安全的实现，
  `install.sh` / `install_server.sh` 一直没跟上。三个脚本各自独立下发（raw 一行 `wget|sh`）、
  没法共享文件，所以是三份复制 —— 自检里加了一条**比对三份代码体的 md5**，只改一处就会红，
  另加一条禁止任何脚本再出现非注释的 `sort -V`。
- 新增 `web/controllers/terminal_test.go`：把「面板终端 panic 的闸门」钉住 —— 同一个不存在的
  模板名，`EnableRender=true` 必须 panic、`false` 必须安静返回 nil。它验证的是 beego 的
  `Render()` 在闸门关闭时确实不再去渲染（也就不会再 panic），已在本机用真 beego 跑通。
  配套的自检第 9 节再钉「`Ws()` 有没有用这个闸门」（直接从源码里取 `Ws()` 的函数体看）。

## v26.10.6（已发布）

### 修复
- **v26.10.5 的 ExecStart 改写会在 Debian 上写出坏单元**（当天自己踩的，当天修）。
  那条改写用了 awk 正则字面量 + 替换串里写 `\/`：

  ```awk
  /^ExecStart=\/bin\/sh -c /{ print "ExecStart=\/usr\/bin\/..." }
  ```

  GNU awk 把字符串里的 `\/` 折成 `/`，**mawk 不折** —— 它原样写进文件，于是单元变成
  `ExecStart=\/usr\/bin\/natpunch-client ...`，systemd 直接起不来（客户端只能靠
  `uninstall_client.sh` 里"直接后台跑二进制"那条兜底活着，自启与崩溃拉起都没了）。
  实机上就是这么中的：`which awk` → `/usr/bin/mawk`。

  改成 `-v new='...'` 传新行 + `$0 ~ "^ExecStart=/bin/sh -c "` 字符串匹配，
  全程不出现反斜杠，mawk / gawk / busybox awk 行为一致。已在装 mawk 的机器上实测通过。

- **改写失败必须回滚**。原先只打印一句警告就留着 —— 于是"报警告"和"单元已坏"可以同时成立。
  现在校验不过就把刚做的备份 `cp` 回去：宁可维持现状（客户端会漏杀，但不影响启动与连接），
  绝不留一个起不来的单元。这条是直接从上面那次事故里学来的。

## v26.10.5（已发布）

### 修复
- **systemd 客户端 stop / restart 之后会漏杀客户端本体**（真机上抓到，systemd 独有）。
  单元里 `ExecStart=/bin/sh -c '...'` 包了一层，systemd 眼里的「主进程」是那个 shell；
  而同一份单元里为了「stop 时别连带杀掉面板 SSH 场景下的更新子脚本」写了 `KillMode=process`
  —— 它只杀主进程，于是真正的 `natpunch-client` 活下来、被 init 收养（PPID=1），
  下一次启动就多一个**同 vkey 的客户端**，一起连服务端、抢同一条隧道。

  实测现场（sg.s-ui.com，一次 `update` 之后）：

  ```
  2467131  PPID=1        29:18  /usr/bin/natpunch-client ...          ← 上上个，还在连服务端
  2481249  PPID=1        01:15  /bin/sh -c /usr/bin/natpunch-client … ← 单元的 MainPID（只是壳）
  2481251  PPID=2481249         /usr/bin/natpunch-client ...          ← 当前这个
  ```

  systemd 只能记一句 `Unit process <pid> (natpunch-client) remains running after unit stopped.`
  日志里两个 PID 同时打 `Successful connection with server`。

  两处一起改：
  - `install.sh`：`ExecStart` 改为**直接 exec 客户端本体**（不再包 `sh -c`），变量展开交给
    systemd 自己做。这样 `KillMode=process` 杀的就是客户端本身，同时仍然不碰面板 shell。
  - `uninstall_client.sh`：`ensure_killmode_process` 顺带把存量单元里的 `sh -c` 包裹改回直接
    exec（它本来就在改单元，只是以前只补 `KillMode`）；并在 stop 之后补一次
    `kill_client_pids` 清扫 —— 存量机器第一次走新流程时正在跑的还是旧单元，那一次仍会漏杀，
    靠这一句兜住。

  **procd（OpenWrt）没有这个问题**：procd 按进程组清场，实机上路由器始终只有一个客户端。

- `test/upgrade_logic_test.sh` 加第 8 节守住这三条（单元里不能出现 `sh -c` 包裹的 ExecStart、
  必须是直接 exec、更新路径必须能改存量单元）。已验证对修复前的文件全部失败。

## v26.10.4（已发布）

### 修复
- **升级流程从不刷新自启单元**（`install_server.sh`）。`register_autostart` 只在 `install` 分支里被调用，
  `upgrade()` 完全不碰 unit —— 于是**单元文件里的加固改动永远到不了已安装的机器**。
  真机上就是这么积下来的：服务端的 unit 从装完那天（10-01）起就没刷新过，procd 的 `retry` 一直停在
  5、systemd 一直缺 `StartLimitIntervalSec=0` —— 而这两个值正是 v26.10.3 刚改对的。
  现在 `upgrade()` 在 `start` 之前调一次 `register_autostart`
  （必须在 start 之前：它带 `daemon-reload`，写晚了 systemd 还是按旧单元起进程）。
- `test/upgrade_logic_test.sh` 加第 7 节守住这条：`upgrade()` 里必须出现 `register_autostart`。

### 已知未修（留待单独设计）
- **客户端那条链路有同样的问题**：unit 是 `install.sh` 写的，而升级走的是 `uninstall_client.sh`，
  两者互不知道对方写不写单元（后者只引用单元路径做 start/stop）。没在本版一并改，是因为那段代码
  跑在"停掉客户端再拉起来"的分离进程里 —— **单元写坏 = 客户端起不来 = 失联**，
  风险等级和服务端这一行不一样，得单独设计（先备份旧单元 + 起不来就回滚）。

## v26.10.3（已发布）

> 本版是拿两台真机（Debian 12 + systemd 的服务端、iStoreOS + procd 的客户端）逐项比对之后改的。

### 修复
- **面板终端每开一次，服务端就 panic 一次**。beego 在 action 返回后有这么一段判断：

  ```go
  if !context.ResponseWriter.Started && context.Output.Status == 0 {
      if BConfig.WebConfig.AutoRender { execController.Render() }
  }
  ```

  而 WebSocket 的 hijack 不经过 beego 的 `Write` / `WriteHeader` —— `Started` 一直是 false、
  `Status` 也还是 0，于是它认定"这个响应还没写过"，按 `控制器名/动作名` 去渲染
  `views/terminalcontroller/ws.tpl`。那个模板不存在 → `template.go:75` panic →
  被 beego 的 recover 抓住，打一整串 `[C]` 级别堆栈。

  **成功的终端会话结束时也会走一遍这个判断**，所以是"每开一次终端 panic 一次"。
  功能不受影响（连接已经 hijack 走了，用户无感），但日志被灌满 `[C]` 堆栈。
  实测：当天 24 条 `[C]` 全部来自 `/terminal/ws`；把堆栈行拆掉之后，当天**真实的 `[E]` 错误是 0 条** ——
  也就是说这些堆栈一直在掩盖真错误，排查时第一眼就会被它带偏。

  `Ws()` 开头加 `s.EnableRender = false` 统一收口（`Render()` 的首行就是
  `if !c.EnableRender { return nil }`）。原有的两处 `SetStatus(403/400)` 之所以没这个问题，
  是因为 `Output.Status != 0` 让 beego 跳过了渲染 —— 但它们只覆盖 Upgrade 之前的路径，
  Upgrade 之后的三个 `return` 都管不到。

### 加固
- **服务端 procd `respawn` 的 retry 从 5 改成 0**（`install_server.sh`）。retry > 0 时
  procd 崩够次数就**永久放手**；客户端那份（`install.sh`）早就改成 0 了，服务端一直漏着。
  服务端被守护放弃 = **所有客户端同时掉线且不会自愈**，只能人工上机把服务拉起来，
  比客户端那边严重。
- **服务端 systemd 单元补 `StartLimitIntervalSec=0`**（`install_server.sh`）。此前靠
  `RestartSec=3` 恰好不踩默认的 `10s / Burst=5`，但那是巧合不是设计 —— 谁把 `RestartSec`
  调到 2 秒以内就会被 systemd 打成 failed 并永久停止重启。
- **升级看门狗自删**（`uninstall_client.sh`）。`/tmp/natpunch_guard.<pid>` 原先**没有任何地方
  删它**，每升级一次就留一份（真机上已经攒了 3 份）。现在两条退出路径都会删掉自己。

### 工程化
- `test/upgrade_logic_test.sh` 第 4 节从"只查 `install.sh`"扩成**两个脚本都查**，并加了
  反向断言：任何 `retry>0` 的 `respawn` 写法都算失败。上一版就是因为只查客户端，服务端那句
  `procd_set_param respawn 3600 5 5` 才一路漏到真机上、要靠人工看 `ubus` 才发现。
  已验证新断言对修复前的 `install_server.sh` **全部失败**（不是写完就算数的摆设）。

## v26.10.2（已发布）

### 修复
- **面板终端的提示符与电脑 SSH 不一致**。面板起 shell 时用 `os.UserHomeDir()` 取家目录，
  而它读的是**客户端进程**的 `$HOME` —— `natpunch-client` 由 procd / systemd 拉起，
  那里 `HOME` 就是 `/`。于是 shell 以 `/` 为家，而 bash 在 `HOME="/"` 时不做 `~` 替换，
  提示符显示成 `root@host:/#`；同一台机器用电脑 SSH 登进去却是 `root@host:~#`。
  现改为优先查 `/etc/passwd` 里该用户的真实家目录（`CGO_ENABLED=0` 下 `os/user` 走纯 Go
  解析 `/etc/passwd`，OpenWrt 一样可用），明确拒绝 `/`，最后兜底 `/root`。
- **面板终端右键无法复制**（`web/views/terminal/index.html`）。`contextmenu` 处理器无条件
  `e.preventDefault()`，把浏览器自带的右键菜单整个吃掉；而它接下去依赖的
  `navigator.clipboard.readText()` 只在安全上下文（HTTPS / localhost）才存在 ——
  面板通常是 `http://ip:8081`，该 API 根本不存在。
  两者叠加的结果是**右键既不能复制也不能粘贴，等于彻底失效**。
  现改为：有选中内容时放行浏览器菜单（「复制」恢复可用）；只有没选中、且剪贴板 API 确实
  存在时才当右键粘贴。另补 `Ctrl+Shift+C` / `Ctrl+Insert` 复制，走 `execCommand('copy')`
  —— 这是 HTTP 下面板唯一还能用的复制路径（`Ctrl+C` 要留给 SIGINT，不能占用）。

### 工程化
- **面板 shell 的环境不再整体继承守护进程**（新增 `client/shellenv.go`）。面板 shell 此前是
  用 `append(os.Environ(), ...)` 起的，有两个问题：
  - 环境数组里出现重复项时 `getenv` 取的是**第一个**匹配项，直接 append 的注入值会被继承
    来的旧值静默顶掉 —— 也就是说 `HOME` / `PS1` / `TERM` 三行注入**本来就是无效写法**。
  - 客户端是被 procd / systemd 拉起的，那份环境与「电脑 SSH 新登录」完全不是一回事。

  现改为 `HOME` / `PS1` / `TERM` / `HOSTNAME` 四个键先摘掉再追加，其余变量原样保留。
  `HOSTNAME` 用 `os.Hostname()`（内核真名）覆盖：bash 与 busybox ash 都只在 `$HOSTNAME`
  未设置时才用内核名补上，继承来的陈旧值会被原样留着，而任何用 `$HOSTNAME` 拼提示符的
  profile 都会显示它。
  （附一条实测确认的结论：提示符的 `\h` / `\H` 读的是**内核 hostname**，不吃 `$HOSTNAME`
  —— bash 5.x 与 busybox `libbb/lineedit.c` 的 `safe_gethostname()` 皆然。）
- 新增 `client/shellenv_test.go`：4 个单测覆盖上述行为，重点断言环境数组里**不出现重复键**
  以及 `pickHome` 拒绝 `/`。已验证该测试对修复前的实现全部失败（`pickHome(["/"]) = "/"`、
  四个键重复），不是写完就算的摆设。

## v26.10.1（已发布）

### 修复
- **v26.9.112 里服务端不会启用 TLS 桥接（严重）**。重写 `cmd/natpunch/natpunch.go` 时漏掉了
  `bridge.ServerTlsEnable = beego.AppConfig.DefaultBool("tls_enable", false)`，
  于是 `ServerTlsEnable` 恒为 false：
  - 服务端**不会在 `tls_bridge_port` 上建监听**（`bridge/bridge.go` 的 `if ServerTlsEnable`）；
  - 面板的「TLS 一键命令」永远不出现、也不下发证书指纹（`web/controllers/base.go` 的 `useTls`）。

  表现：客户端若在 unit 里带着 `-tls_enable=true`（此前通过面板 TLS 一键命令装的），
  升级服务端后就再也连不上 —— 它一直在敲 8025，而那里没有监听；
  `uninstall_client.sh update` 会保留原配置，所以**升级客户端也修不好**。
  重新走一次面板的安装命令（v26.9.112 的面板会给不带 TLS 的命令）可以立刻绕开。

  已补回该行，并新增配置键对账门禁（见下）防止同类漏读再次发生。
- 清掉 p2p / secret / file 三种已删隧道模式遗留的两处死代码
  （`bridge.SendLinkInfo` 里的 file 模式特判、`GetTaskStatus` 里的 secret 端口分支）。

### 工程化
- 新增 `test/config_keys_test.sh` 并接入 CI：`conf/natpunch.conf` 里生效的每个键、
  以及 `cmd/natpunch/natpunch.go` 里默认配置模板的每个键，代码里都必须真的有人读它；
  关键键（`tls_enable` / `bridge_*` / `log_*` / `web_*`）单独点名。
  这类"漏读一行配置"编译得过、单测与 lint 也全绿，只有真去连才会暴露 —— 本版就是踩了这个。
- `conf/natpunch.conf` 补上 `max_global_conn=0`（默认模板里有、随包配置漏了）。
- README 更正「安装/更新走 `releases/latest/download`」这个已不准确的说法：实际取的是
  **版本号最高**的发布，`/latest` 只在接口不可达时兜底。

## v26.9.112（已发布）

### 变更
- **客户端标识全面统一为 `natpunch-client`**：源码标识、构建目录、服务单元名、面板提示、日志与临时文件名里残留的旧客户端标识全部改名，与服务端 `natpunch` 对称。README / LICENSE / NOTICE 的上游归属声明按要求保持不变。
- **修复：面板给出的客户端启动命令与实际二进制名不符**。面板此前显示 `npc.exe` / `./npc`，而发布包里的可执行文件叫 `natpunch-client`，照抄命令必然「找不到文件」；现改为 `natpunch-client.exe` / `./natpunch-client`。
- **修复：菜单里的「更新客户端」必然失败**。`lib/install` 在更新包中查找的是名为 `npc` 的文件，而发布包内是 `natpunch-client`，因此 100% 报「更新包中未找到可执行文件」。改名后与 `os.Executable()` 自替换、SHA256 校验链路一致。
- **修复文档**：`docs/config-reference.md` 里客户端配置路径写成 `conf/npc.conf`，实际是 `conf/natpunch.conf`。
- 构建标签 `npcgui` / `npcsdk` 改名为 `natpunchgui` / `natpunchsdk`，构建目录 `cmd/npc/` 改为 `cmd/natpunch-client/`（入口文件 `main.go`）。

### 兼容
- 环境变量新增 `NATPUNCH_SERVER_ADDR` / `NATPUNCH_SERVER_VKEY`，同时继续识别旧的 `NPC_SERVER_ADDR` / `NPC_SERVER_VKEY` —— 容器 / 编排里既有变量若被静默丢弃，表现是「服务起来了但连不上」，属于最难排查的一类故障。
- vkey 临时文件改名为 `natpunch-client-vkey.txt`，读取时回退旧名 `npc_vkey.txt`，升级后首次启动不会因读不到而直接退出。
- **自行构建 GUI / SDK 的命令需同步改**：`go build -tags natpunchgui ...`、`go build -tags natpunchsdk ...`（CI 与 Makefile 已更新）。
- 安装脚本里对 OpenWrt `firewall.allow-npc-download` / `/opt/npc_download` 的清理**保持不变**：那是上游安装器留下的历史残留，改名会让清理失效。

### 平台与代码清理（只保留 OpenWrt / Linux）
- **删除全部 Windows 专用代码**：`lib/common/pid_windows.go`、`lib/natpunch_mux/sysGetsock_windows.go`、`server/proxy/transport_windows.go` 三个平台垫片，以及 22 处 `IsWindows()` 分支（日志/安装/临时目录路径、`.exe` 后缀、`splitStr` 的 CRLF 分叉、`tasklist` / `taskkill` 等）。其中 `pid_windows.go` 的 `IsProcessAlive` 恒返回 false，等于 Windows 上单实例保护形同虚设。
- **删除二进制自带的「服务自安装」整套**：`install` / `start` / `stop` / `restart` / `uninstall` / `status` / `reload` / `service` 子命令、两个交互式菜单（客户端 `printSlogan`/`inputCmd`/`systemService`/`systemPro`，服务端 `-server` 管理脚本）、`lib/daemon` 整个包，以及 `github.com/kardianos/service` 依赖（连带 `fatih/color`、`go-colorable`、`go-isatty`）。
  开机自启与守护从来都由 `install.sh` / `install_server.sh` 写的 procd / systemd 单元负责，这层自安装是纯冗余；它还带来一个隐患：二进制自装的服务名与脚本装的单元名不同，两者可能各跑一个实例、抢同一个 vkey。
  保留 `-version`（安装器用来比对版本）、`update`（就地替换二进制）、`register` / `nat` / `status`（诊断）。
- **客户端无参数启动不再进交互菜单**：原来找不到配置文件就打印菜单等 stdin 输入，而服务化部署下没有 stdin，表现是「进程起来了但什么都没干」。现在明确报错并以非零码退出。
- **面板展示的客户端命令改为绝对路径** `/usr/bin/natpunch-client`（`install.sh` 的安装位置）。原来的 `./natpunch-client` 只在当前工作目录恰好是二进制所在目录时才有效，而 SSH 进去默认在 `/root`。
- 合计 **−1499 / +381 行**。

### 安全修复（全面审计后）
- **跨租户越权（严重）**：`server.GetTunnel` 的 `type=tcp+udp` 分支完全没有 `clientId` 归属过滤，非管理员只要把 `type` 传成 `tcp+udp` 就能列出**全部客户端**的 tcp/udp 隧道，而返回体每一行都内嵌完整 `Client`（含明文 `VerifyKey` 与 `WebPassword` 哈希）。已补齐过滤；同时 `IndexController.GetTunnel` 在非管理员拿不到会话 `clientId` 时改为拒绝，不再退化成 0（0 在 `GetTunnel` 里表示「不限客户端」）。
- **跨租户越权（中）**：`tunnelBelongsToMe` 用 Tasks / Hosts 两套彼此独立的自增 id 做「或」判定，两者都从 1 起各自增长、必然重号 —— 自己名下有 `Host #N` 就能操作别人的 `Task #N`。`web/` 里没有任何地方操作 Host，该分支没有正当用途，已改为只查 Tasks。
- **远程 DoS（严重）**：`lib/conn/conn.go` 的 `GetHostInfo` / `GetConfigInfo` / `GetTaskInfo` 在底层读取失败时仍解引用指针（此时为 nil），任何通过 vkey 校验的客户端发一个畸形帧即可打崩服务端进程（调用点在无 `recover` 的 goroutine 里）。已改为检测错误与 nil 并返回，并上报此前被吞掉的 `json.Unmarshal` 错误（畸形配置原被当成「零值客户端」照单全收）。
- **远程 DoS（高）**：客户端对服务端下发的 `RemoteAddr` 直接 `strings.Split(...,":")[1]`，不含冒号时越界 panic —— 该 goroutine 无 `recover`，整个以 root 运行的客户端会退出。改用 `net.SplitHostPort`，解析失败时回退到真实远端地址。
- **存储型 XSS（高）**：客户端列表的 `Version` / `LocalAddr` 由客户端上报、绕过了入库时的 HTML 转义，而 bootstrap-table 默认不转义单元格 → 管理员打开列表页即执行脚本。两列已加显式转义 formatter。
- **验证码可绕过（中）**：登录校验验证码失败时只调用了 `ServeJSON`（它不终止执行）而缺 `return`，凭据正确时仍会建立会话，`open_captcha` 等于没开。
- **服务端 OOM / 任意文件读（中）**：HTTPS 监听按客户端注册 host 时上报的 `CertFilePath` / `KeyFilePath` 做无界读取（指向 `/dev/zero`、`/proc/kcore` 或大文件即可）。新增 `common.ReadCertFile`：只认普通文件、上限 1MB。
- **资源泄漏（中）**：客户端 `handleUdpMonitor` 是永不退出的 `for-select`，而每次重连都会重新 `StartLocalServer` → 每重连一次泄漏一个 goroutine + ticker，新旧实例还会一起抢 `udpConn` / `udpConnStatus`。改为由停止通道收口，`CloseLocalServer`（每次重连前都会调用）统一结束。
- **数据竞争**：SOCKS5 UDP 的 `clientAddr`（改 `atomic.Value`，用户端首包到达前丢弃下行包而非传 nil）；`UdpModeServer.removeSession` 对 `sess.target` 的无同步读（改为与 sweeper 同一口径，经 `ready` 判定）；客户端 `s.signal` / `s.tunnel`（改 `atomic.Pointer`，`handleMain` 持本地引用，消除关闭时的 nil 解引用）；`Client.IpWhiteList` 的并发读写（读侧 `RLock` 取快照，写侧 copy-on-write）；`common.in()` 不再就地排序调用方切片（改线性扫描）。
- **凭据处理**：`vkey`、SOCKS5 账密、配置模式重连 vkey 的比较改用常量时间（新增 `common.ConstantTimeStrEq`）；`IpWhiteAuth` 日志里的完整 vkey 只保留前 4 位；`GetClient` 对非管理员同时抹掉 `IpWhitePass`（此前只抹了 `VerifyKey`）；客户端 vkey 临时文件改用 `O_NOFOLLOW` 打开（`/tmp` 若可被非特权用户写入，预置同名符号链接即可让 root 客户端覆盖任意文件）。
- **更新 / 文件路径加固**：更新路径 4 处 `http.Get` 改用带 60s 超时的 client（原来走 `DefaultClient`，卡住的连接会让更新永久挂起）；`chMod` / `CopyDir` 不再吞掉 `os.Chmod` 与拷贝错误；新建文件先以 0600 落地，目录用 0755 而非 0777。

### 签名链与并发收紧（第二轮）
- **签名校验改为 fail-closed**。原来「拿不到 `SHA256SUMS.minisig` 就告警放行」是整条签名链的降级口子：SHA256 比对的 `SHA256SUMS` 与包来自同一渠道，属于自洽校验 —— 攻击者控制发布渠道时只要不提供签名文件，就能让签名这层形同虚设。现在 `lib/install` 与三个 shell 安装器（`install.sh` / `install_server.sh` / `uninstall_client.sh`）在拿不到可信签名时一律中止。
- **内置校验器哈希不符也改为中止**（原为警告后放行）。校验器与包同源下载，把请求换成乱码即可逼出「跳过签名校验」的降级路径。
- **`uninstall_client.sh` 补上内置静态校验器**。此前它只有系统 `minisign` 一条路，而 OpenWrt 上没有 minisign 包 —— 也就是说**客户端更新路径一直只做了 SHA256**，等于把「用网上下载的二进制覆盖本地 root 二进制」完全托付给 HTTPS。现在与 `install.sh` 同级：校验器哈希必须与脚本内嵌信任锚一致才执行。CI 的信任锚比对同步纳入该脚本，避免以后发版时锚点过期反而把升级卡死。
- **无签名环境留有显式逃生开关** `NATPUNCH_ALLOW_UNSIGNED=1`（默认不启用）。自建发布链等场景可显式放行，日志会明确标注「不防发布渠道被控」。
- **`server/proxy/http.go` keep-alive 换 host 的跨代复用**：转发 goroutine 原来闭包引用外层的 `connClient` / `host` / `isReset`，而这三者在换 host 时都会被重新赋值 —— 旧 goroutine 退出时的 `defer connClient.Close()` 关掉的其实是**新**连接；共享的 `isReset` 也可能被新一代替成 false，导致旧 goroutine 反过来关掉仍在使用的客户端连接。改为每一代把句柄、host、重置标记显式传进 goroutine，重置标记用独立的 `atomic.Bool`。
- 新增回归断言：`test/upgrade_logic_test.sh` 现在会检查三个脚本都走统一的签名失败收口、不存在「跳过签名校验」的放行分支、校验器哈希不符是硬失败、以及逃生开关存在。

### 已知未修（需单独决策）
- TLS 未配置 `tls_fingerprint` 时仍以 `InsecureSkipVerify` 放行（只防被动窃听，不防中间人），需 `tls_strict=true` 才拒绝启动。**这次没有改默认值**：现网客户端是以 `-tls_enable=true` 起的，把默认改成 fail-closed 会让它们升级后直接拒绝启动 —— 正是「不可以无缘无故不启动」要避免的那类故障。要收紧请在客户端显式加 `-tls_strict=true -tls_fingerprint=<服务端桥接证书指纹>`。

### 界面冗余清理（以面板实际入口为准）
逐项核对「面板上真有入口的才算功能」，删掉全部不可达的页面与接口：

- **隧道列表的 8 个无入口筛选页**：`/index/tcp`、`/index/udp`、`/index/file`、`/index/secret`、`/index/p2p`、`/index/host`、`/index/help`，以及无任何前端调用的 `/index/getonetunnel` 与 `/index/reorder`。菜单本来就只挂了 `tcpudp` / `http` / `socks5` 三个；`/index/all` 由客户端列表页的「隧道」按钮进入，保留。
  （注：表头里的 `sortable` 是 bootstrap-table 的列排序，与 reorder 接口无关，全仓库没有任何地方调用它。`server.ReorderTasks` 与 `CheckUserAuth` 里针对 reorder 的守卫分支随之删除。）
- **全局配置页** `GlobalController` + `views/global/index.html`：没有任何入口（`CheckUserAuth` 里非管理员本来就被 deny），连同路由注册一并删除。
- **`AuthController.GetTime`**：没有任何前端引用。
- **`index/list.html` 里 `row.Mode == "p2p"` / `"secret"` 的快令区块**：该模板只被 tcpudp（过滤 tcp+udp/tcp/udp）、http（httpProxy）、socks5 三个页面使用，这两个条件**恒为假**。
- **`static/js/echarts.min.js`**：面板没有任何图表用它（仪表盘是数字条 + CSS），却每个页面都在加载，从内嵌资源里去掉。
- **`conf/natpunch_client.conf`**：无人引用的上游样例配置（里面还留着原作者的本机路径与 IP），且它示范的 `file`/`secret`/`p2p` 模式已不在界面上。

**保留**（有入口或有配置 / CLI 可达）：终端（客户端列表页的 SSH 按钮进入）、注册页（`allow_user_register=true` 时登录页出现入口）、`/index/all`、`/auth/ipwhiteauth`（客户端 IP 白名单 API，不是界面功能）。

**本次未动**：`file` / `secret` / `p2p` 三种隧道模式在服务端与客户端的实现。它们在界面上确实建不出来，但客户端的配置文件与 `-local_type=` 仍能创建（随包的客户端样例里就写着 `mode=file`），属于配置 / CLI 可达，不是「界面弃用」。

### 移除 p2p / secret / file 三种隧道模式
这三种模式的面板上都没有入口，只能靠客户端配置文件或 CLI 触发；服务端的 p2p 打洞协调器在随包配置里本身就是注释掉的（`#p2p_port`），默认从未启动。按「界面没有的就是弃用的」一并删除：

- **服务端**：`server/proxy/p2p.go` 整文件（UDP 打洞协调）、`NewP2PServer` 的启动、`p2p_ip` / `p2p_port` 配置、`SecretChan` 通道及其处理分支、`bridge` 里 secret / file / p2p 三个工作分支、file 模式的隧道分发。
- **客户端**：`client/local.go` 整文件（本地监听 / p2p 打洞 / 本地文件服务）、`handleP2PUdp` 等整套打洞辅助（`client/control.go` 尾部）、`-password` / `-local_type` / `-local_port` / `-target` 四个 CLI 参数及其启动分支、`bridge.Client` 的 file mux 与 `p2pAddr` 字段。
- **协议与配置**：`WORK_SECRET` / `WORK_FILE` / `WORK_P2P*` / `NEW_UDP_CONN` 常量、`conn.Secret` 类型、`config.LocalServer` 结构及配置文件里 `[secret_*]` / `[p2p_*]` 段的解析。

客户端现在只有一条启动路径：`-server` + `-vkey`（`install.sh` 装出来的就是这条），或 `-config` 配置文件模式。

**没有动 `udp5`**：SOCKS5 的 UDP 转发与它共用这个连接类型（`server/proxy/socks5.go` 构造、`client/client.go` 的 `udp5 → handleUdp` 分支），原样保留。UDP 隧道、SOCKS5、HTTP 代理、终端均不受影响。

## v26.9.111（已发布）

### 变更
- **CI 增加 `-race` 门禁**：`check` job 新增 `go test -race ./...`。本项目修复集中于并发路径（pidfile 原子化、sourcepool 池淘汰、p2p 清扫、mux 队列、globalconn 计数），无 `-race` 时数据竞争无法被自动发现。
- **Go 自更新增加 minisign 签名校验**：`lib/install` 用 `go-minisign` + 内嵌公钥校验 `SHA256SUMS.minisig`，与 install.sh / install_server.sh 同策略（有签名强制校验、未提供则告警放行）。此前仅比对未签名的 SHA256SUMS，等价于只信任 HTTPS 传输。
- **修复「从不限速改为限速」不生效**：`UpdateClient` 改为比较旧值决定是否重建 Rate，并停掉被替换对象的 ticker（避免 goroutine 泄漏）。
- **客户端 web 密码统一哈希**：修复 bridge pub 模式注册以明文覆盖已哈希值；`NewClient` / `UpdateClient` 集中处理，`$2` 前缀不二次哈希。
- **并发修复**：`UdpModeServer.sweeper` 改用 `ready` 通道判定会话就绪，消除对 `sess.target` 的无同步读取；`sourcePoolSet` 在 `Close` 后不再被 `Submit` 复活无人清扫的池；`HttpsListener.Close` 排空 `acceptConn` 缓冲，避免最多 8 个已建立连接泄漏。
- **pid 文件改用 flock（Unix）**：锁由内核在进程退出时自动释放，消除陈旧文件与 PID 复用误判；不支持文件锁的平台退回 `O_CREATE|O_EXCL` 路径。
- `quick_cmds.json` 权限由 0644 收紧为 0600，与其余写入口一致。

### 工程化 / CI
- master 推送现在会触发 `check`（vet / test / -race / govulncheck / lint）；`build` / `minisign-check` / `release` 仅由 `v*` 标签触发，避免 master 推送误建 release。
- 新增回归测试：pidfile 四项（存活拒绝 / 陈旧接管 / 空文件保守拒绝 / 并发仅一个成功）、sourcepool 两项（Close 后拒绝提交 / 重复 Close 幂等）。

## v26.9.110（已发布）

### 变更
- **单实例 pid 文件原子化**：以 `O_CREATE|O_EXCL` 主张所有权，消除原「读文件判断存活 → 无条件覆盖」的 TOCTOU 竞态（两个进程可同时通过检查、各持内存副本互写 clients.json）。
- `web/controllers/base.go` fail-closed 加固：`isAdmin` 缺失/非法的会话不再放行动作执行。
- `CheckUserAuth` 对 `index/reorder` 一律拒绝：该动作参数为 `ids`（无 `id`），且会重写全部任务的 Sort，无法按归属校验。

## v26.9.109（已发布）
- CI release 上传加固：softprops 偶发 `other side closed` 中断上传，新增 `gh` 兜底步骤——校验资产数、对缺失项重试补传（v26.9.108 实测踩坑）。

## v26.9.108（已发布）
- 校验器信任锚更新为 CI 实测哈希（此前锚点由本地构建填入，与 CI 产物不符）。

## v26.9.107（已发布）
- 校验器产物改用 `-buildvcs=false -trimpath` 构建，使产物跨 VCS 状态可复现（Go 默认会把 git revision/modified 编进二进制，导致本地与 CI 哈希必然不同、锚点永远对不上）。
- release job 补 `actions/checkout`，使信任锚守卫真正生效（此前缺该步骤，守卫会因读不到脚本而静默走 warning 分支）。
- 守卫把本次产物的锚点值写入 job summary，便于直接粘贴。

## v26.9.106（已发布）
- **校验器信任锚内嵌脚本**：不再用同渠道下载的 SHA256SUMS 校验校验器（镜像被控时可同时替换包 / 清单 / 校验器，构成循环信任）。
- **`max_clients` 配额豁免合成条目**：`GetClientCount` 跳过 `NoStore` 客户端，修复 `max_clients=N` 实际只能注册 N-1 个。
- **p2p 条目硬上限**：`p2pMaxEntries=4096`，防「不同 key 高速发包」绕过 TTL 清扫造成内存增长。

## v26.9.105（已发布）
- 复评「发布前必修 3 项」+ 建议项 + 文档对齐：
  - 安装脚本在发布未提供 `.minisig` 时改为告警放行（原实现因内置公钥非空而恒为真，导致无签名发布的安装全部失败）。
  - 文档与代码对齐：integration 门禁、重置 VKEY 入口、安装器权限实际值、`max_global_conn` 覆盖范围等。

## v26.9.104（已发布）
- **程序级单实例保护**：直接运行服务时若已有实例则退出，根治双进程各自持内存互写 clients.json 导致 vkey 丢失。

## v26.9.103（已发布）
- 双进程互覆盖数据库根因修复——systemd 优先单进程管理。

## v26.9.102（已发布）
- **vkey 不可变防呆**（升级掉线保护）：编辑客户端留空即保持原值、手填 <8 位拒绝、查重；移除面板「重置 VKEY」入口（避免误操作导致批量掉线）。存量 40bit vkey 的手动轮换步骤见 `docs/security-hardening.md`。
- 升级前备份 conf 目录；clients.json 缺失/为空时自动从备份恢复。

## v26.9.101（已发布）
- CI integration job 移除（路径过期 + 默认 skip）；安装菜单空输入优化。

## v26.9.100（已发布）
- 版本发现改为按版本号取最高（`releases/latest` 按发布时间排序，跨分支时可能取到较低版本）。

## v26.9.99（已发布）
- **全仓库 nps/NPS 标识清零**，仅 LICENSE / NOTICE 保留法律声明。
- `lib/crypt` 移除旧版前缀快速命令的解析兼容（存量客户端用面板重新生成命令即可）。

## v26.9.98（已发布）

### 变更
- **README 完全品牌化**：README / README_zh 移除顶部与 License 章节的显著派生声明，发布说明模板同步；上游相关仅保留在 LICENSE / NOTICE（法律声明）。
- **OpenWrt 签名校验落地（静态校验器）**：新增 `cmd/minisign-check`（Go 版 go-minisign 库），CI 随发布物静态交叉编译 4 架构（`minisign-check-linux-<arch>`）；`install.sh` / `install_server.sh` 签名校验升级为三级——系统 minisign → 自动下载内置静态校验器 → 降级 SHA256 兜底。**工具可得但校验失败即终止**，仅工具完全不可得才警告跳过（OpenWrt 无 minisign 软件包场景首次获得完整签名校验能力）。
- CI 新增 shell 语法门禁（`sh -n install.sh install_server.sh`）。

## v26.9.97（已发布）

### 变更
- **项目完全 NatPunch 化**：module path 全面改为 `github.com/NekoBoxHQ/NatPunch`（go.mod + 全部 import）；`cmd` 目录改名 `cmd/natpunch`。
- 清理代码 / 配置 / 界面残留上游标识：Windows 服务名、服务安装/卸载/启停菜单、HTTP 代理 404 页、桥接证书 CN、日志路径与文件名、`/etc` 兼容路径、默认配置模板等。
- GPLv3 合规声明保留于 LICENSE / NOTICE（法律义务），`docs/comparison` 保留同类工具对比。

### 工程化 / 依赖 / 合规 / 文档
- CI 门禁：`check`（vet / go test / govulncheck / golangci-lint）→ `build`（linux amd64/arm64/armv7/mipsle × server/client 共 8 组合，产物架构自检）→ `release`（SHA256SUMS + minisign 签名 + 发布说明带 GPL 声明）。go-version 1.26。mux 集成测试（需 Docker+tc）为本地可选项（`NP_MUX_INTEGRATION=1`），不在 CI 门禁内。
- 依赖升级：x/net v0.59.0、x/crypto v0.57.0、x/text v0.42.0、x/sys v0.48.0、x/time v0.16.0、golang/snappy v1.0.0、ants/v2 v2.12.1。go.mod 升 go 1.26.0。
- kcp-go 保持 v5.4.20+incompatible（v5.6+ 需改 module path 为 /v5，列为后续项；无已知漏洞）。
- govulncheck：代码 0 漏洞，import 包 0 漏洞；残余 1 个 module 级（openpgp，未使用、无修复版，不可达）。
- 构建矩阵补 armv7/mipsle；install_server.sh / install.sh 未知架构显式报错。
- 版本号一致：`lib/version.VERSION` 默认 `(dev)`，发布由 -ldflags 注入 tag。
- 文档体系：docs/（architecture、config-reference、deploy、security-hardening、comparison）、CHANGELOG、SECURITY、CONTRIBUTING、Makefile。
- GPLv3 声明式合规：README 顶部声明派生自上游、LICENSE 补版权行、新增 NOTICE。
- README 措辞："静默管理/免凭据 SSH" 调整为"自动化运维管理/授权终端 + 审计日志"，新增 AUP 段落。
- 终端审计日志：`TERMINAL AUDIT`（操作人 / 时间 / 目标客户端 / 来源 IP）。

## v26.9.96（已发布）

### 变更
- 客户端列表页移除服务端桥接证书指纹展示条（TLS 一键命令仍自动携带指纹，功能不变）。
- install.sh：TLS_FLAG 写入 /etc/natpunch.conf 时整体加单引号——init.d 用 `. /etc/natpunch.conf` source 配置，值含空格时无引号会被拆成多条命令执行（多参数 TLS_FLAG 安装崩溃修复）。
- minisign 签名启用：CI 签名改 apt C 版 minisign（原 go-minisign `@v0.1.0` 子目录版本不存在，是未验证的死代码路径，密钥一配必炸）；发布方公钥内置 `install.sh` / `install_server.sh`（`MINISIGN_PUBKEY` 环境变量可覆盖），目标机有 minisign 工具即强制校验签名。

## 阶段三（commit 5aa65a0）稳定性
- mux 死锁修复（connStatusOkCh/FailCh 有缓冲 + select 超时）；写队列容量上限（默认 4096 chunk，超限断连并打独立日志）。
- 连接数原子 CAS + 全局连接上限 `max_global_conn`（默认 0 = 不限）。
- 客户端重连前显式关闭旧连接；包级全局状态收敛为实例字段。
- 健康检查 map 重建加锁；LRU 缓存加锁重写（Clear 复位）。
- 限速按 burst 分块；UDP/SOCKS5 数据面复查流量上限。
- pprof 强制回环；安装权限收敛（0700/0600/0640）；JSON 库文件 0600。
- daemon kill 弃用 shell 拼接（pid 解析校验 + exec 纯参数直传；Windows 保留 taskkill）。
- 库代码 os.Exit(0) 清除（返回 error；net.ListenTCP nil 陷阱规避）。
- 外部 IP 获取 HTTPS + 缓存；HTTP keep-alive 按建立时 host 记账。
- 读写返回值补齐；日志/接口 DTO 脱敏；listener 未就绪 Close 守卫等补入项。

## 阶段二（commit 9261ad5）安全基线
- 删除零调用方 AES-CBC/PKCS5 死代码；密钥生成改 crypto/rand；VKEY 提升 128bit；基础认证常量时间比较。
- 隧道 TLS 三态指纹（tls_fingerprint / tls_strict）；桥接证书持久化 `conf/bridge.pem|key` 并与面板证书隔离。
- 面板密码 bcrypt 化 + 存量明文在线迁移。
- 会话加固（SameSite=Strict / HTTPS Secure / SessionRegenerateID）。
- 终端权限收紧（管理员/本人客户端）+ WebSocket Origin 白名单 + 终端页存储型 XSS 修复。
- 升级完整性：compareVersion 按段比较；SHA256 强制校验 + minisign 分级签名；弃用 unpackit 改标准库安全解包（防路径逃逸、512MB 上限）。
- IDOR 显式 RBAC；GET=渲染 / POST=变更。

## 阶段一（commit 95bf47d）止血
- 删除 auth_key query 参数认证链路（未授权接管漏洞）；面板认证回归纯会话；isAdmin fail-closed 三路分支。
- 修复 SOCKS5 长度字段 nil 解引用远程崩溃；UDP 报文长度字段上界校验（防越界/OOM）。
- p2p map / connMap.Close 并发加锁；流量限制 nil task 防御。
- UDP/p2p goroutine 池化（按源池 + TTL 淘汰 + 4096 源上限）。
- 注册上限 max_clients / max_tunnels_per_client（默认 0 = 不限）；public_vkey 随机化；UpdateClient Rate goroutine 泄漏修复。
- 安装脚本密码强制输入；发布物 SHA256SUMS。

## 基线（commit 24cb16c）
- 上游全量导入（硬分叉基线）。
