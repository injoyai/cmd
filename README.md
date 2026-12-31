# 说明

<div align="center">

**一个自用命令行工具箱**

<p>
  <img src="https://img.shields.io/badge/Go-1.25%2B-111111?style=for-the-badge&logo=go&logoColor=white" alt="Go Version" />
  <img src="https://img.shields.io/badge/Platform-Windows%20%7C%20Linux%20%7C%20macOS-1f6feb?style=for-the-badge" alt="Platform" />
  <img src="https://img.shields.io/badge/Binary-i-2ea043?style=for-the-badge" alt="Binary" />
  <img src="https://img.shields.io/badge/Style-CLI%20Toolkit-cd5c08?style=for-the-badge" alt="Style" />
</p>

`i` 适合拿来快速做这些事：连服务、起服务、扫网络、下资源、改文本、发请求、推通知。

</div>

---

## 为什么用它

这个项目不是做单一能力的工具，而是把日常高频的小动作收成一个统一入口。

- 网络连接与服务调试：`dial`、`server`、`scan`、`forward`
- 资源下载与安装升级：`download`、`dl`、`install`、`upgrade`
- 文本与目录处理：`text`、`dir`、`base64`、`len`
- 开发辅助：`http`、`init go`、`build`、`swag`
- 本地桌面工具：`push`、`speak`、`config`、`wake`、`gui`

---

## 快速安装

### Linux/macOS - curl

```shell
sudo curl -sSL https://oss.002246.xyz/in-store/install.sh | sudo bash
```

### Linux/macOS - wget

```shell
sudo wget -qO- https://oss.002246.xyz/in-store/install.sh | sudo bash
```

### 使用 Go 安装

需要 Go 1.25 或更高版本。

```shell
go install github.com/injoyai/cmd@latest
```

运行 `go env GOBIN` 查看安装目录。若输出为空，安装目录是 `go env GOPATH` 所示路径下的 `bin` 目录。将该目录中新生成的 `cmd` 改名为 `i`（Windows 下将 `cmd.exe` 改名为 `i.exe`），并确保该目录已加入 `PATH`。

已有源码时，也可以在仓库根目录运行 `go build -o i .`（Windows 下用 `go build -o i.exe .`），再将生成的程序放到 `PATH` 中的目录。

### 安装后验证

```shell
i version
i --help
```

`i version` 显示最近 10 条版本记录，`i version all` 显示全部记录。

---

## 命令速查

| 分类 | 命令 | 作用 |
| --- | --- | --- |
| 网络连接 | `dial` | 连接 TCP、UDP、WebSocket、MQTT、SSH、Redis、串口 |
| 服务启动 | `server` | 启动 TCP、UDP、HTTP、WebSocket、WebDAV、文件服务等 |
| Windows 托盘 | `i open server` | 启动 [In Server](apps/server/README.md)，管理 UDP、HTTP 和 TDX 服务 |
| 网络扫描 | `scan` | 扫描网卡、主机、端口、SSH、RTSP、串口、进程 |
| 资源下载 | `download` / `dl` | 下载内置资源或任意 URL |
| 安装升级 | `install` / `upgrade` | 安装工具、升级当前 `i` |
| 请求调试 | `http` | 发起 HTTP 请求 |
| 文本处理 | `text` | 替换、切割、编解码、结构化数据处理 |
| 目录处理 | `dir` | 查找、替换、统计、批量处理文件 |
| 资源查看 | `resources` | 查看内置资源列表 |
| 系统工具 | `push` / `speak` / `config` / `wake` / `gui` | 通知、语音、配置、唤醒、GUI 打开网页 |

---

## 5 分钟上手

### 1. 启动本地 TCP 服务

```shell
i server tcp -p=8080
```

### 2. 在另一个终端连接 TCP 服务

```shell
i dial tcp 127.0.0.1:8080
```

### 3. 测试本地 HTTP 服务

在一个终端启动 HTTP 服务，保持它运行到第 5 步结束。

```shell
i server http -p=8081
```

在另一个终端发送请求，预期返回 `200 OK`。

```shell
i http http://127.0.0.1:8081/ping
```

### 4. 下载内置的 AGENTS.md 模板

```shell
i download agents --dir ./project
```

### 5. 将 HTTP 响应保存为文件

```shell
i dl http://127.0.0.1:8081/ping -n ping.json
```

---

## 功能分组

### 网络与调试

```text
dial       连接 TCP / UDP / WS / MQTT / SSH / Redis / Serial
server     启动 TCP / UDP / HTTP / WebSocket / WebDAV / 文件服务
scan       扫描局域网、端口、SSH、RTSP、串口、进程占用
forward    端口转发
website    快速启动静态站点
```

### 资源管理

```text
download   下载内置资源、项目模板或 URL
dl         与 download 用法相同
install    安装应用或依赖工具
upgrade    升级 i 自身
upload     上传资源到 MinIO
resources  查看内置资源列表
```

### 文本与文件

```text
text       文本替换、切割、编解码、JSON/YAML/TOML/INI 处理
dir        目录查找、替换、统计、批量操作
chart      从 CSV 生成图表
base64     Base64 编解码
len        计算长度
```

### 开发辅助与本地工具

```text
http       命令行 HTTP 客户端
build      跨平台构建 Go 程序
init go    初始化 Go 项目
swag       生成 Swagger 文档
push       推送通知 / 语音 / 弹窗
speak      文字转语音
config     管理全局配置
wake       局域网唤醒
gui        用 GUI 打开网页
```

---

## 常用示例

### 网络连接

```shell
i dial tcp 192.168.1.10:9000
i dial websocket ws://127.0.0.1:8080/ws
i dial ssh 192.168.1.10:22 -u root
```

SSH 端口写在地址后面，省略时默认使用 `22`。`-p` / `--password` 用于指定密码，省略时会提示输入。

### 启动服务

```shell
i server http -p=8080
i server websocket -p=9001
i website ./dist -p=8000
```

### 扫描网络

```shell
i scan icmp
i scan port
i scan ssh
i scan netstat -f 8080
```

### 下载与安装

```shell
i download frpc
i dl https://example.com/demo.tar.gz -n demo.tar.gz
i dl https://example.com/video.mpd --dir ./videos
i install go 1.20  # 仅适用于 Linux
i upgrade
```

`download`/`dl` 和普通工具的 `install` 默认复用已存在的目标文件。需要重新下载并覆盖时，可使用 `-d1`、`--download=true`，或在资源名/URL 后添加第二个位置参数 `upgrade`（区分大小写）：

```shell
i dl https://example.com/demo.tar.gz upgrade  # 等同于末尾添加 -d1
i download frpc upgrade
i install frps upgrade
```

其他第二个位置参数不会触发覆盖。Linux 上的 `i install go 1.20` 默认复用当前目录已有的 `install_go.sh`，加上 `upgrade` 则会用内置模板覆盖它。两种方式都会在运行后删除该脚本。

内置 Go 安装脚本会先解压并核对版本，再替换 `/usr/local/go`。切换或验证失败、无法配置 PATH 时，脚本会以非零状态退出并尝试恢复旧版。如果自动恢复失败，请按错误提示找到保留的备份。

下载和安装使用 `--proxy` 指定代理；未指定时读取全局 `proxy.addr` 或代理环境变量。需要本次直连时使用 `--proxy=""`，例如 `i dl https://example.com/file.zip --proxy=""`。

作为 CLI 工具，下载和安装遇到临时网络故障会持续重试，不限制次数；等待间隔从 4 秒开始，每次增加 2 秒，最多 30 秒，可按 Ctrl+C 取消。404、权限错误等永久错误会直接返回。

内置 HTTP/HTTPS 下载等待响应头最多 30 秒，超时后按临时故障处理并重试；文件传输不设总时长限制，以支持大文件和慢速下载。该超时不检测正文传输中途停滞，外部下载工具使用各自的超时策略；`.m3u8`、`.mpd`、`.ism/Manifest` 由 N_m3u8DL-RE 处理。

### 文本与目录处理

```shell
i text '{"a":1}' -g a
i text 'hello-world' -r -=_
i dir ./ -f main
i dir ./ -r old=new
```

### 开发辅助

```shell
i http https://httpbin.org/get
i http https://httpbin.org/post -m POST -b '{"name":"test"}'
i build --os=linux --arch=amd64 --upx=false
i swag -g ./main.go
```

`i build` 在当前 Go 项目中运行。上例生成 `<当前目录名>_linux_amd64`，并关闭默认启用的 UPX 压缩。

### 通知与配置

```shell
i push notice 下载完成
i push voice 任务结束
i speak 你好
i config --set proxy.addr=http://127.0.0.1:1081
```

---

## 常见配置

部分命令会读取全局配置，例如：

- 默认代理地址
- 默认下载目录
- 下载完成通知内容
- MinIO 上传配置

查看或修改配置：

`i cfg` 是 `i config` 的别名，支持相同参数；Windows 下也可使用 `i cfg gui`。

```shell
i config
i config --set proxy.addr=http://127.0.0.1:1081
i config -s download.dir=./downloads -s download.noticeEnable=false
i config -a 'resource.urls=https://one.example/{name}' -a 'resource.urls=https://two.example/{name}'
i config -a 'examples=first,second' -a 'examples=a=b'
i config -d examples -d proxy.addr
```

`i config` 以 YAML 输出全部已保存配置，无修改参数时不写文件。`--set/-s` 和
`--append/-a` 每次接收一个 `key=value`，可重复使用；值中的逗号、等号和空值会保留。
原先用 `-s 'a=1,b=2'` 同时设置多项的写法改为 `-s a=1 -s b=2`。
`--del/-d` 可重复使用，也支持逗号分隔多个键。混合操作固定按“设置 → 追加 → 删除”执行，
参数校验失败时不修改配置。Windows 可用 `i config gui` 打开配置表单，按功能分组编辑，
资源地址每行一项，密钥默认隐藏。

配置使用 YAML 格式，默认保存位置如下：

| 平台 | 默认位置 |
| --- | --- |
| macOS | `~/Library/Application Support/injoy/i/config.yaml` |
| Linux | `~/.config/injoy/i/config.yaml`，设置 `XDG_CONFIG_HOME` 时使用该目录 |
| Windows | `%APPDATA%\injoy\i\config.yaml` |

可手动编辑 YAML；通过 CLI 保存时会重新排版，不保留注释。

配置按 `proxy`、`download`、`resource`、`upload`、`open` 分组，CLI 使用点路径访问：

```yaml
proxy:
  addr: http://127.0.0.1:1081
  ignore: "localhost,127.0.0.1"
download:
  dir: ./downloads
  noticeEnable: true
  noticeText: 主人. 您的资源已下载结束
resource:
  urls:
    - https://one.example/{name}
    - https://two.example/{name}
upload:
  minio:
    endpoint: localhost:9000
    access: ""
    secret: ""
    bucket: downloads
    rename: false
open:
  custom:
    docs: /path/to/docs
```

示例地址需替换为实际服务地址。`open.custom` 的键作为 `i open <键>` 的快捷名称。
`proxy.ignore` 继续使用逗号分隔的正则规则；`resource.urls` 使用数组，按列表顺序尝试，
最后仍会追加内置默认资源地址。数组每个元素中的逗号、等号都会保留。

```shell
# 替换资源列表为一个地址；使用 -a 逐项追加
i config -s 'resource.urls=https://one.example/{name}'
i config -a 'resource.urls=https://two.example/{name}'
# 删除第一个地址，或清空列表
i config -d 'resource.urls[0]'
i config -s resource.urls=
```

旧版配置会自动转换为新的配置项名称；后续修改请使用上面的新名称。升级时保留已有配置和自定义项。

配置命令已由 `i global` 改为 `i config`，旧命令不再保留。配置文件位置不变。
测速使用预设地址，不接受自定义地址参数；
已有的旧测速配置保留在文件中，但不再生效。

---

## 帮助

查看全部命令：

```shell
i --help
```

查看某个命令的帮助：

```shell
i dial --help
i server --help
i text --help
i download --help
```

## 脚本调用与文件处理

- `download`、`noticeEnable`、`debug` 等布尔语义选项需要显式传值：`1`/`true` 表示开启，`0`/`false` 表示关闭。例如 `i dl <url> -d1` 等同于 `i dl <url> --download=true`，`--debug=0` 等同于 `--debug=false`；单独的 `-d` 不受支持。帮助中的 `string` 表示参数接收形式，实际由命令按布尔值转换。
- 命令成功退出码为 `0`；参数、下载、安装、上传、构建等执行错误写入标准错误，并以非零状态退出，可配合 `set -e`、`&&` 使用。
- 命令结果、完成提示和交互提示写入标准输出；日志、耗时、进度、警告与下载工具的输出写入标准错误。需要机器读取结果时可只取标准输出，例如 `i len abc | ...`。
- `dir -r old=new` 替换文件内容并保留权限；单个文件失败会停止，已成功处理的其他文件不回滚。
- `install` 以及下载后启动程序的命令会设置执行权限；macOS/Linux 上普通 HTTP/HTTPS 下载的新文件权限为 `0644`，覆盖已有文件时保留其权限。`init go` 生成的构建脚本可直接执行。
