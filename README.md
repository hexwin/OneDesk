# File Server

一个轻量级本地/局域网文件服务，使用 Go 实现，支持 Web UI 和 CLI 两种访问方式。

## 功能说明

本项目提供一个轻量级的本地/局域网文件服务，支持：

- Web 登录与会话保持
- 开发者工具风格 Web UI
- 独立 Help 页面承载 Token、CLI、API 提示
- 临时下载 Token
- 文件夹浏览与返回上级
- 文件/文件夹列表显示
- 按名称、修改时间、大小排序
- 文件详情查看
- 文本文件在线查看与编辑
- 文件上传、下载、删除
- CLI / AI 工具接入

### 文本文件支持

支持在线查看与编辑的文本文件包括：

- `md`
- `txt`
- `log`
- `json`
- `yaml` / `yml`
- `ini`
- `java`
- `c` / `cc` / `cpp` / `cxx`
- `h` / `hpp` / `hh`
- `sh`
- `toml`
- `xml`
- `html`
- `css`
- `js`
- `ts`
- `py`

编辑时会进行：

- UTF-8 校验
- 文件大小限制
- 路径越权校验
- 修改时间冲突检测

## 架构说明

项目采用 `core / web / cli / cmd` 分层：

### core

核心业务层，只负责文件与会话能力，不关心 UI 或命令行形式。

职责包括：

- 用户登录校验
- 会话创建、校验、失效
- 下载 Token 创建、校验、失效
- 文件夹列表与排序
- 文件详情读取
- 文本内容读取与保存
- 文件上传、下载、删除
- 路径安全校验

### web

对外提供 Web UI 与 HTTP API。

职责包括：

- 登录页
- 文件浏览页
- 文本查看/编辑页
- 下载 Token 展示
- JSON API
- 保存冲突提示

### cli

对外提供命令行访问入口，作为 HTTP 客户端调用 Web 服务。

适合：

- 人工命令行操作
- Shell 脚本
- 其他 AI 工具接入

### cmd

可执行入口层：

- `cmd/fs-web`：Web 服务入口
- `cmd/fs-cli`：CLI 入口

## 打包说明

### 构建 Web 服务

```bash
cd <your-src-dir>
go build -o file-server ./cmd/fs-web
```

### 构建 CLI

```bash
cd <your-src-dir>
go build -o fs ./cmd/fs-cli
```

### 一次性构建

启动脚本会同时构建两个二进制：

- `src/file-server`
- `src/fs`

### 产物说明

- `file-server`：Web 服务二进制
- `fs`：CLI 二进制

这两个产物都已写入 `.gitignore`，不会提交到仓库。

## 部署说明

### 本地部署

1. 安装 Go
2. 配置环境变量（可选）
3. 运行启动脚本

```bash
cd <your-project-dir>
./src/start_fs.sh
```

### 常用环境变量

```bash
export FS_USERNAME="admin"
export FS_PASSWORD="admin"
export FS_PORT=9000
export FS_FILES_DIR="<your-files-dir>"
export FS_SESSION_DAYS=30
export FS_TOKEN_DAYS=30
export FS_SECRET_KEY="<your-secret-key>"
export FS_BASE_URL="http://localhost:9000"
```

### 部署目录建议

- 源码：`<your-src-dir>`
- 文件目录：`<your-files-dir>`
- Web 服务端口：`9000`

### 运行顺序

1. 启动 Web 服务
2. 使用浏览器访问 Web UI
3. 或使用 `fs` CLI 调用 HTTP API

### 退出与恢复

- 关闭终端后服务会退出
- 重新运行 `./src/start_fs.sh` 即可恢复
- 登录会话与下载 Token 有超时机制，过期后需要重新登录

```text
src/
├── core/
│   └── manager.go          # 核心能力：登录、会话、token、文件操作
├── web/
│   └── server.go           # Web UI 和 HTTP API
├── cli/
│   └── cli.go              # CLI HTTP 客户端
├── cmd/
│   ├── fs-web/
│   │   └── main.go         # Web 服务入口
│   └── fs-cli/
│       └── main.go         # CLI 入口
├── go.mod
└── start_fs.sh
```

## 分层说明

### core

`core` 是核心实现，不依赖 Web 或 CLI。

职责包括：

- 用户登录校验
- 会话创建、校验、超时清理
- 下载 Token 创建、校验、超时清理
- 登出清理会话和 Token
- 文件夹列表
- 文件详情
- 文件上传
- 文件下载路径解析
- 文件删除
- 路径安全校验，防止访问根目录外文件

### web

`web` 是对外提供的 Web UI 和 HTTP API 层。

职责包括：

- 登录页面
- 文件浏览页面
- 上传表单
- 下载链接
- 删除入口
- 临时下载 Token 展示
- JSON API

### cli

`cli` 是对外提供的命令行访问入口。

CLI 通过 HTTP 调用正在运行的 Web 服务，适合：

- 人工命令行操作
- Shell 脚本
- 其他 AI 工具接入

详细说明见：[`docs/CLI_AI_INTEGRATION.md`](docs/CLI_AI_INTEGRATION.md)。

## 启动服务

```bash
cd <your-project-dir>
./src/start_fs.sh
```

默认配置：

| 配置 | 默认值 |
|---|---|
| 地址 | `http://localhost:9000` |
| 用户名 | `admin` |
| 密码 | `admin` |
| 文件根目录 | `<your-files-dir>` |
| 登录会话有效期 | 30 天 |
| 下载 Token 有效期 | 30 天 |

## 环境变量

启动脚本中已设置默认值，也可以自行覆盖：

```bash
export FS_USERNAME="admin"
export FS_PASSWORD="admin"
export FS_PORT=9000
export FS_FILES_DIR="<your-files-dir>"
export FS_SESSION_DAYS=30
export FS_TOKEN_DAYS=30
export FS_SECRET_KEY="<your-secret-key>"
```

## Web 使用

打开：

```text
http://localhost:9000
```

登录：

```text
用户名：admin
密码：admin
```

登录后可以：

- 浏览文件夹
- 返回上级目录
- 上传文件到当前目录
- 按名称、时间、大小排序
- 下载文件
- 删除文件
- 查看临时下载 Token

## CLI 使用示例

构建并启动服务后，会生成 CLI：

```text
src/fs
```

登录：

```bash
cd <your-src-dir>
SESSION=$(./fs login | python3 -c 'import json,sys; print(json.load(sys.stdin)["session"])')
```

列出文件：

```bash
./fs list -session "$SESSION" -dir "" -sort name -order asc
```

获取下载 Token：

```bash
TOKEN=$(./fs token -session "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["download_token"])')
```

下载文件：

```bash
./fs download -token "$TOKEN" -path "alpha/demo.txt" -out /tmp/demo.txt
```

更多 CLI / AI 接入说明见：[`docs/CLI_AI_INTEGRATION.md`](docs/CLI_AI_INTEGRATION.md)。

## HTTP API

| 方法 | 路径 | 说明 |
|---|---|---|
| `POST` | `/api/login` | 登录，返回 session |
| `POST` | `/api/token` | 获取下载 token |
| `GET` | `/api/list` | 列出目录 |
| `GET` | `/api/detail` | 查看文件/目录详情 |
| `POST` | `/api/upload` | 上传文件 |
| `DELETE` | `/api/delete` | 删除文件 |
| `GET` | `/download` | 下载文件 |

CLI 使用这些 API，不直接操作本地文件目录。

## 分支说明

- `main`：Go 实现，当前主线
- `imp_python`：早期 Python Flask 实现
