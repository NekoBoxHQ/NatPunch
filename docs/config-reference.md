# NatPunch 配置参考

> 覆盖服务端 `conf/natpunch.conf` 全量配置项（阶段四 F4-4）。客户端配置见文末。

## 服务端 `conf/natpunch.conf`

首次启动（配置文件不存在时）会生成随机 `web_password` 与 `public_vkey`；配置文件已存在则**不做任何改写**（升级安全）。

### HTTP(S) 代理

| 配置项 | 默认 | 说明 |
|---|---|---|
| `http_proxy_ip` | `0.0.0.0` | HTTP 代理监听地址；留空则不启动 |
| `http_proxy_port` | `80` | HTTP 代理端口 |
| `https_proxy_port` | `443` | HTTPS 代理端口 |
| `show_http_proxy_port` | `true` | 面板是否展示非 80 端口 |

### 桥接（bridge）

| 配置项 | 默认 | 说明 |
|---|---|---|
| `bridge_type` | `tcp` | 客户端注册通道类型：`tcp` 或 `kcp` |
| `bridge_port` | `8024` | 桥接监听端口（客户端连接此端口注册） |
| `bridge_ip` | `0.0.0.0` | 桥接监听地址 |

### 客户端注册

| 配置项 | 默认 | 说明 |
|---|---|---|
| `public_vkey` | 注释（禁用） | 公共密钥：多个客户端共用同一 vkey 注册；**自用版默认禁用**。启用时建议强随机值（首次生成路径已随机化 16 字符） |

### 上限（阶段一 F1-8 / 阶段三 #4）

| 配置项 | 默认 | 说明 |
|---|---|---|
| `max_clients` | `0` | 客户端注册数量上限；`0` = 不限（存量语义）。推荐 `100` |
| `max_tunnels_per_client` | `0` | 每客户端隧道数量上限；`0` = 不限。推荐 `20` |
| `max_global_conn` | `0` | 全局并发连接上限（TCP/代理等走配额校验的入站；UDP 数据面经独立工作池限流，不纳入本配额）；`0` = 不限 |

### 流池（降低建连延迟）

| 配置项 | 默认 | 说明 |
|---|---|---|
| `stream_pool_size` | `16` | 每个客户端预建的 idle mux 流数量。公网连接到来时直接取一条已就绪的流，省掉「下发建流 → 等 ack」这一次公网往返；`0` = 关闭池化（回到旧行为） |
| `stream_pool_ttl` | `1800` | idle 流存活秒数，超时回收（防止中间设备已掐断的半开连接留在池里）。半个月实测：300s 时空闲客户端的 16 条流每 5.5 分钟被整批回收重建（~880 条/时，95% 从未被使用）；mux 有 5s 心跳，1800s 足够安全 |
| `metrics_enable` | `false` | 是否开放 `GET /metrics`（流池计数器，Prometheus 文本）。**默认关闭**；开启后仍只允许回源地址为本机/内网，公网一律 403 |

> 池化只在服务端生效，**客户端无需升级**：客户端 Accept 之后本来就会阻塞在 `GetLinkInfo` 等 link，
> 提前建好、暂不写 link 的流本身就是现成的池位。设计见 [stream-pool.md](stream-pool.md)。
>
> 开启后每个客户端会多占 `stream_pool_size` 条流的资源（每条在客户端侧对应一个等待中的 goroutine）。
> 客户端数量多、内存紧张时可以调小；出问题把 `stream_pool_size` 设为 `0` 即可立即回退，无需降级二进制。
>
> **并发高时要调大**：实测 20 并发下 `size=8` 命中率只有 48%~68%、P95 甚至比关闭池化更差；
> `size=32` 时命中率 91%、P95 从 88ms 降到 55ms。经验值：`size ≥ 2 × 该客户端同时被访问的连接数`。
>
> 观测：`GET /metrics` 需要先在 conf 里显式 `metrics_enable=true`（默认关，未开启时返回 404），
> 输出 `natpunch_pool_hit_total`、`natpunch_pool_miss_total`、`natpunch_pool_fill_errors_total`、
> `natpunch_pool_idle` 等指标；来源不是本机/内网时返回 403。

### 流量与日志

| 配置项 | 默认 | 说明 |
|---|---|---|
| `flow_store_interval` | `1` | 流量数据持久化间隔（分钟）；留空 = 不持久化 |
| `log_level` | `6` | 日志级别：0 Emergency … 6 Informational … 7 Debug |
| `log_path` | `natpunch.log` | 日志文件路径 |

### IP 限制

| 配置项 | 默认 | 说明 |
|---|---|---|
| `ip_limit` | 注释 | `true/false` 限制注册来源 IP（配合面板 IP 白名单） |

### Web 管理面板

| 配置项 | 默认 | 说明 |
|---|---|---|
| `web_host` | `a.o.com` | 面板 Host 绑定（反代场景） |
| `web_username` | `admin` | 管理员用户名 |
| `web_password` | 首次启动随机 | 管理员密码（bcrypt 存储；存量明文登录时在线迁移） |
| `web_port` | `8081` | 面板端口 |
| `web_ip` | `0.0.0.0` | 面板监听地址 |
| `web_base_url` | 空 | 反代子路径，如 `/natpunch` |
| `web_open_ssl` | `false` | 面板 HTTPS（证书 `web_cert_file`/`web_key_file`） |
| `web_cert_file` / `web_key_file` | `conf/server.pem` / `conf/server.key` | 面板证书（**与桥接证书 `conf/bridge.pem|key` 隔离**，见安全加固） |
| `allow_ports` | 注释 | 允许客户端开放的端口范围，如 `9001-9009,10001,11000-12000` |

### 多用户

| 配置项 | 默认 | 说明 |
|---|---|---|
| `allow_user_login` | `true` | 允许客户端账号登录面板（**安全加固建议：设为 `false`，见 security-hardening.md**） |
| `allow_user_register` | `false` | 允许自助注册 |
| `allow_user_change_username` | `true` | 允许用户改名 |

### GitHub OAuth 登录（仅管理员）

面板的**第三条**登录入口，与原有两条（`web_username`/`web_password` 管理员账号、客户端账号）并存且互不影响。
只有数字 ID 命中 `github_admin_ids` 白名单的 GitHub 账号能登录，且只能以**管理员**身份登录
（不做客户端账号映射；客户端账号仍走本地口令）。

| 配置项 | 默认 | 说明 |
|---|---|---|
| `github_oauth_enable` | `false` | 总开关 |
| `github_client_id` | 空 | OAuth App 的 Client ID |
| `github_client_secret` | 空 | OAuth App 的 Client Secret。**明文保存在 `conf/natpunch.conf` 里，注意文件权限与备份** |
| `github_callback_url` | 空 | 回调地址，必须与 OAuth App 登记的 Authorization callback URL 完全一致；留空则按当前请求推导（跳转时日志会打印推导结果） |
| `github_admin_ids` | 空 | 允许登录的 GitHub 数字用户 ID，逗号分隔。不要使用可变用户名 |

**四个键缺任意一个都视为未启用**：登录页不出现按钮，直接访问 `/login/github` 也会被弹回登录页（fail-closed）。
配置不全时宁可功能不生效，也不留"配置漏了就把陌生账号当管理员放进来"的降级路径。

> 升级兼容：旧配置中的 `github_admin_login` 不再参与授权。启用 OAuth 时必须配置
> `github_admin_ids`；只保留旧用户名配置时，OAuth 会按 fail-closed 停用。

配置步骤：

1. GitHub → Settings → Developer settings → OAuth Apps → New OAuth App。
   Authorization callback URL 填 `github_callback_url` 的值（或先留空跑一次，从面板日志里抄推导结果）。
   **必须逐字符一致** —— scheme / host / path 差一个字符，GitHub 都会在授权页直接报错。
2. 把 Client ID / Client Secret 填进 `conf/natpunch.conf`，`github_admin_ids` 填你自己的 GitHub 数字用户 ID（可通过 GitHub API `/user` 获取），`github_oauth_enable=true`。
3. 重启服务端，登录页出现「使用 GitHub 登录」。

安全说明：

- state 存**一次性 Lax Cookie**、回调时定长比对且单次有效（防 CSRF / 授权码注入）；失败计入与账号密码登录同一套 IP 限流（10 次/分钟）。
  **注意不能把 state 存进会话**：面板会话 Cookie 是 `SameSite=Strict`（F2-5a 加固），而回调是从 github.com 跨站跳回来的顶层导航，Strict 的 Cookie 在这类请求里不会被发送 —— 存会话的话回调永远读不到 state，登录会 100% 卡在"登录校验失败"。
- 身份只以 GitHub 的 `id` 判定白名单；`login` 仅用于日志展示。用户名可改名且旧名字可能被重新注册，不能作为长期授权凭据。**不读 `email`**（可能为空或未验证）。
- 只申请 `read:user` scope，不请求私有资料与邮箱。
- **建议面板开启 HTTPS**（`web_open_ssl=true` 或反代终结 TLS）：明文 HTTP 下授权码是以明文回传的。
- GitHub 登录成功同样走 `SessionRegenerateID()`（会话固定防护，与原登录路径一致）。

### 扩展限制

| 配置项 | 默认 | 说明 |
|---|---|---|
| `allow_flow_limit` | `true` | 启用隧道流量上限（客户端设置 FlowLimit 后生效） |
| `allow_rate_limit` | `true` | 启用带宽限制 |
| `allow_tunnel_num_limit` | `true` | 启用客户端隧道数限制 |
| `allow_local_proxy` | `false` | 允许本地代理 |
| `allow_connection_num_limit` | `true` | 启用客户端连接数限制 |
| `allow_multi_ip` | `true` | 每个隧道监听不同服务端端口 |
| `system_info_display` | `true` | 面板展示系统资源信息 |

### HTTP 转发 / 缓存

| 配置项 | 默认 | 说明 |
|---|---|---|
| `http_add_origin_header` | `true` | 代理请求添加来源头（取真实 IP） |
| `http_cache` | `false` | HTTP 缓存开关 |
| `http_cache_length` | `100` | 缓存条目上限 |

### 同域名多隧道 Cookie 隔离

| 配置项 | 默认 | 说明 |
|---|---|---|
| `tunnel_cookie_isolation` | `false` | 开启后，对 `tcp+udp` 且隧道勾了 HTTPS 的隧道，在服务端 TLS 终止后做 HTTP/1.1 的 Cookie 命名空间隔离：响应的 `Set-Cookie` 名加 `npiso<端口>_` 前缀，请求的 `Cookie` 只保留本隧道前缀并去掉前缀再转发（别的前缀/无前缀的丢弃）。解决同一域名不同端口（`https://host:20000`、`:20010`）Cookie 互相覆盖导致的多站点掉登录问题——不用子域名，不用改端口/证书。只解析 HTTP/1.1；嗅探不是 HTTP 的流量原样透传；客户端开了 IP 白名单的隧道不走这条路，回退原转发 |

### 调试 / 连接

| 配置项 | 默认 | 说明 |
|---|---|---|
| `pprof_ip` / `pprof_port` | 注释 | pprof 调试。**阶段三起强制回环**：配置 `0.0.0.0`/`::`/空 一律绑定 `127.0.0.1:6060`，禁止公网暴露 |
| `disconnect_timeout` | `60` | 客户端断连判定超时（秒） |
| `open_captcha` | `false` | 面板登录验证码（**安全加固建议：设为 `true`**） |

### 隧道 TLS（阶段二 F2-2）

| 配置项 | 默认 | 说明 |
|---|---|---|
| `tls_enable` | `true` | 桥接隧道 TLS 开关 |
| `tls_bridge_port` | `8025` | TLS 桥接端口 |

## 客户端配置

客户端通过 `-conf_path` 指定配置目录（如 `/etc/natpunch-client/conf/natpunch.conf`），常用项：

| 配置项 | 说明 |
|---|---|
| `server` | 服务端地址 `host:port`（TLS 桥接用 `tls_bridge_port`） |
| `vkey` | 客户端密钥（面板生成；128bit） |
| `bridge_type` | `tcp` / `kcp` |
| `tls_enable` | 是否启用 TLS 桥接 |
| `tls_fingerprint` | 期望的服务端桥接证书 SHA-256 指纹（hex）。空 = 沿用旧行为并打印告警；非空 = 严格比对，不匹配即握手失败 |
| `tls_strict` | `true` 时强制要求 `tls_fingerprint` 非空，否则拒绝启动 |
| `auto_reconnection` | 断线自动重连。**缺省 `true`**（v2026.11.04 起；此前缺省为 `false`）。配置模式下客户端进程常驻，若显式写成 `false`，首次掉线后不会重连、也不会被守护进程拉起，只能人工重启 |
| `proxy_url` | 客户端出口代理（可选） |
| `disconnect_timeout` | 断连判定超时 |

`proxy_url` 使用 SOCKS5/HTTP 代理时，TLS 会包在最终代理连接之后执行，`tls_enable`、
`tls_fingerprint` 与 `tls_strict` 仍然生效。`tls_enable=true` 仅支持 TCP 桥接；
KCP 模式请关闭 TLS。

## 新增配置项的兼容性说明

- `max_clients` / `max_tunnels_per_client` / `max_global_conn` 均为 **0 = 不限**，存量部署升级后行为不变，不会打断既有隧道。
- `tls_fingerprint` / `tls_strict` 缺省时行为与旧版完全一致（仅打印一次启动告警），升级不断连。
