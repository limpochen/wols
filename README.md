# wols

Wake-On-LAN tool for the local network. It relays WOL magic packets and serves a small web page for sending them.

Run it on an always-on host in the same broadcast domain as the machines to wake. It takes magic packets on UDP `WolsPort` and re-broadcasts them locally; the web page is the other way to send one.

[中文说明](docs/README.zh-CN.md)

## Usage

```
wols [options]
```

| Option | Description |
| --- | --- |
| `-hwaddr <mac>` | Send one magic packet to `<mac>` and exit. |
| `-home <dir>` | Directory for the config, log and recents files. Default: the executable's directory. Created if missing. |
| `-nobrowser` | Do not open the web page in a browser on startup. |

`<mac>` accepts `AA-BB-CC-DD-EE-FF`, `AA:BB:CC:DD:EE:FF` or 12 hex digits.

```
wols
wols -home D:\wols
wols -hwaddr AA-BB-CC-DD-EE-FF
```

On first run wols writes `<home>/<program name>.toml` from a built-in sample, then starts with it. Edit the file and restart to apply changes.

## Configuration

| Key | Default | Description |
| --- | --- | --- |
| `BroadcastPort` | 7 | UDP port the magic packets are sent to. |
| `BroadcastCycle` | 3 | Packets sent per interface per broadcast. |
| `RecentsFile` | `<home>/<program name>.recent` | Storage of the recent list. |
| `[Auth] Authentication` | false | Require HTTP Basic Auth. |
| `[Auth] Username` / `Password` | – | Credentials. A plaintext password is replaced by its bcrypt hash when loaded. |
| `[Llog] EnableLog` | true | Write logs to file. Console output is not affected. |
| `[Llog] LogFile` | `<home>/<program name>.log` | Log file path. |
| `[Llog] LogLevel` | 2 | 1 debug, 2 info, 3 warn, 4 error. |
| `[Wols] EnableWols` | true | Enable the WOL relay. |
| `[Wols] WolsPort` | 12307 | UDP port the relay listens on. |
| `[Webs] EnableWebs` | true | Enable the web service. |
| `[Webs] WebsAddr` | 127.0.0.1 | Address the web service binds to. Use `0.0.0.0` to listen on all interfaces. |
| `[Webs] WebsPort` | 7077 | TCP port the web service listens on. |

Paths may use `/` or `\\`. The generated sample enables authentication with `admin` / `admin`; the password is hashed on first load.

## Services

**WOL relay** — listens on `WolsPort`. An incoming magic packet is re-broadcast through every IPv4 interface to `BroadcastPort`, `BroadcastCycle` times. The same MAC within 500 ms is ignored.

**Web service** — open `http://127.0.0.1:<WebsPort>/`. Set `WebsAddr` to `0.0.0.0` to reach it from other devices. Type a MAC and press Send to wake the machine. The last 255 addresses are kept with send count and description.

**HTTP API** — all paths require Basic Auth when enabled.

| Request | Form fields | Action |
| --- | --- | --- |
| `GET /recents` | – | Recent list as JSON. |
| `POST /opt/broadcast` | `mac`, `desc` | Send a magic packet and add it to the list. |
| `POST /opt/modify` | `mac`, `desc` | Change the description of an entry. |
| `POST /opt/remove` | `mac` | Remove an entry. |

## Notes

- At least one of `EnableWols` and `EnableWebs` must be true, otherwise wols exits.
- With authentication enabled, both username and password must be non-empty.
- The WOL relay listens on all interfaces; the web service binds to `[Webs] WebsAddr` (loopback by default). Because Basic Auth goes over plain HTTP, keep wols inside a trusted network and replace the default `admin` / `admin`.
