# wols

局域网 Wake-On-LAN 工具。转发 WOL 魔术包，并提供一个小网页用于发送唤醒包。

把它跑在一台常开、且与目标机处于同一广播域的机器上。它从 UDP `WolsPort` 收取魔术包并在本地重新广播；网页是发送魔术包的另一种方式。

[English](../README.md)

## 用法

```
wols [选项]
```

| 选项 | 说明 |
| --- | --- |
| `-hwaddr <mac>` | 向 `<mac>` 发送一次魔术包后退出。 |
| `-home <dir>` | 配置文件、日志和最近记录的存放目录。默认是程序所在目录；不存在时自动创建。 |
| `-nobrowser` | 启动后不打开浏览器。 |

`<mac>` 支持 `AA-BB-CC-DD-EE-FF`、`AA:BB:CC:DD:EE:FF` 或 12 位十六进制。

```
wols
wols -home D:\wols
wols -hwaddr AA-BB-CC-DD-EE-FF
```

首次运行时，wols 会根据内置样例生成 `<home>/<程序名>.toml` 并直接使用。修改配置后重启生效。

## 配置

| 键 | 默认值 | 说明 |
| --- | --- | --- |
| `BroadcastPort` | 7 | 魔术包发往的 UDP 端口。 |
| `BroadcastCycle` | 3 | 每个网卡每次广播发送的包数。 |
| `RecentsFile` | `<home>/<程序名>.recent` | 最近列表的存储路径。 |
| `[Auth] Authentication` | false | 是否启用 HTTP Basic 认证。 |
| `[Auth] Username` / `Password` | – | 用户名和密码。明文密码会在加载时自动替换为 bcrypt 哈希。 |
| `[Llog] EnableLog` | true | 是否写日志文件，不影响控制台输出。 |
| `[Llog] LogFile` | `<home>/<程序名>.log` | 日志文件路径。 |
| `[Llog] LogLevel` | 2 | 1 调试，2 信息，3 警告，4 错误。 |
| `[Wols] EnableWols` | true | 启用 WOL 转发服务。 |
| `[Wols] WolsPort` | 12307 | WOL 转发服务监听的 UDP 端口。 |
| `[Webs] EnableWebs` | true | 启用网页服务。 |
| `[Webs] WebsAddr` | 127.0.0.1 | 网页服务监听的地址。设为 `0.0.0.0` 可监听所有网卡。 |
| `[Webs] WebsPort` | 7077 | 网页服务监听的 TCP 端口。 |

路径分隔符可用 `/` 或 `\\`。生成的样例默认开启认证，用户名为 `admin`，密码为 `admin`，首次加载时会转为哈希。

## 服务

**WOL 转发** — 监听 `WolsPort`。收到魔术包后，通过每个 IPv4 网卡向 `BroadcastPort` 广播 `BroadcastCycle` 次。500 毫秒内重复的同一 MAC 会被忽略。

**网页服务** — 打开 `http://127.0.0.1:<WebsPort>/`；如需其他设备访问，把 `WebsAddr` 设为 `0.0.0.0`。输入 MAC 点 Send 即可唤醒。最近列表保留 255 个地址，带发送次数和备注。

**HTTP API** — 启用认证后所有路径都需要 Basic Auth。

| 请求 | 表单字段 | 作用 |
| --- | --- | --- |
| `GET /recents` | – | 以 JSON 返回最近列表。 |
| `POST /opt/broadcast` | `mac`、`desc` | 发送魔术包并加入最近列表。 |
| `POST /opt/modify` | `mac`、`desc` | 修改某条记录的备注。 |
| `POST /opt/remove` | `mac` | 删除某条记录。 |

## 说明

- `EnableWols` 和 `EnableWebs` 至少要启用一个，否则 wols 直接退出。
- 启用认证时，用户名和密码都必须非空。
- WOL 转发服务监听所有网卡；网页服务绑定到 `[Webs] WebsAddr`（默认本机回环）。Basic Auth 走明文 HTTP，应只部署在可信网络内，并替换默认的 `admin` / `admin`。
