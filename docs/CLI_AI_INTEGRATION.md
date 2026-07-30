# CLI / AI 工具接入指南

本文档说明如何让其他 AI 工具、脚本或自动化系统通过 CLI 接入 File Server。

CLI 二进制为：

```text
src/fs
```

CLI 是 HTTP 客户端，不直接读写本地文件服务目录。它会访问正在运行的 Web 服务：

```text
http://localhost:9000
```

可以通过环境变量修改服务地址：

```bash
export FS_BASE_URL="http://localhost:9000"
```

## 设计目标

CLI 同时面向两类调用者：

1. 人类用户：可直接在终端执行命令
2. AI / 脚本：默认输出 JSON，方便解析

## 前置条件

先启动 Web 服务：

```bash
cd <your-project-dir>
./src/start_fs.sh
```

启动脚本会构建两个二进制：

```text
src/file-server   # Web 服务
src/fs            # CLI 客户端
```

进入 CLI 目录：

```bash
cd <your-src-dir>
```

## 鉴权模型

CLI 使用两类凭据：

### Session

通过登录获得，用于：

- 列目录
- 查看详情
- 上传文件
- 删除文件
- 申请下载 Token

### Download Token

通过 session 申请，用于：

- 免用户名密码下载文件

Download Token 只允许下载，不允许上传、删除、浏览。

## 登录

```bash
./fs login
```

默认使用环境变量或内置默认账号：

| 字段 | 默认值 |
|---|---|
| 用户名 | `admin` |
| 密码 | `admin` |

也可以显式传参：

```bash
./fs login -username admin -password admin
```

输出示例：

```json
{
  "ok": true,
  "session": "<session-token>",
  "expires_at": "2026-08-23T20:00:00+08:00"
}
```

AI 工具推荐提取 session：

```bash
SESSION=$(./fs login | python3 -c 'import json,sys; print(json.load(sys.stdin)["session"])')
```

## 获取下载 Token

```bash
./fs token -session "$SESSION"
```

输出示例：

```json
{
  "ok": true,
  "download_token": "<download-token>"
}
```

AI 工具推荐提取 token：

```bash
TOKEN=$(./fs token -session "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["download_token"])')
```

## 列出目录

```bash
./fs list -session "$SESSION" -dir "" -sort name -order asc
```

参数：

| 参数 | 说明 | 可选值 |
|---|---|---|
| `-session` | 登录 session | 必填 |
| `-dir` | 相对目录 | 可为空，表示根目录 |
| `-sort` | 排序字段 | `name` / `time` / `size` |
| `-order` | 排序方向 | `asc` / `desc` |

示例：

```bash
./fs list -session "$SESSION" -dir "alpha" -sort time -order desc
```

输出示例：

```json
{
  "ok": true,
  "items": [
    {
      "Name": "demo.txt",
      "Path": "alpha/demo.txt",
      "IsDir": false,
      "Size": 12,
      "SizeFmt": "12 B",
      "ModTime": "2026-07-24T20:00:00+08:00",
      "TimeFmt": "2026-07-24 20:00:00"
    }
  ]
}
```

## 查看文件或目录详情

```bash
./fs detail -session "$SESSION" -path "alpha/demo.txt"
```

输出示例：

```json
{
  "ok": true,
  "item": {
    "Name": "demo.txt",
    "Path": "alpha/demo.txt",
    "IsDir": false,
    "Size": 12,
    "SizeFmt": "12 B",
    "ModTime": "2026-07-24T20:00:00+08:00",
    "TimeFmt": "2026-07-24 20:00:00"
  }
}
```

## 文本文件查看与编辑

### 查看文本文件

```bash
./fs view -session "$SESSION" -path "alpha/demo.txt"
```

### 编辑文本文件

```bash
./fs edit -session "$SESSION" -path "alpha/demo.txt" -content "new content"
```

### 直接保存文本

```bash
./fs save -session "$SESSION" -path "alpha/demo.txt" -content "new content"
```

## 上传文件
支持一次上传多个文件：

```bash
./fs upload -session "$SESSION" -dir "alpha" /tmp/a.txt /tmp/b.txt
```

输出示例：

```json
{
  "ok": true,
  "uploaded": ["demo.txt"]
}
```

## 下载文件

推荐使用 download token：

```bash
./fs download -token "$TOKEN" -path "alpha/demo.txt" -out /tmp/demo.txt
```

也可以使用 session：

```bash
./fs download -session "$SESSION" -path "alpha/demo.txt" -out /tmp/demo.txt
```

如果不指定 `-out`，文件内容会输出到 stdout：

```bash
./fs download -token "$TOKEN" -path "alpha/demo.txt"
```

## 打包说明

构建后会生成两个可执行文件：

```text
src/file-server
src/fs
```

### 构建命令

```bash
cd <your-src-dir>
go build -o file-server ./cmd/fs-web
go build -o fs ./cmd/fs-cli
```

## 部署说明

### 运行 Web 服务

```bash
cd <your-project-dir>
./src/start_fs.sh
```

### 运行 CLI

```bash
cd <your-src-dir>
./fs login
```

### 推荐环境变量

```bash
export FS_BASE_URL="http://localhost:9000"
export FS_USERNAME="admin"
export FS_PASSWORD="admin"
```

### AI 工具接入建议

1. 先调用 `login` 获取 session
2. 再调用 `token` 获取下载 token
3. 通过 `list` / `detail` / `view` 获取文件信息
4. 通过 `download` 获取文件内容
5. 需要修改时使用 `edit` 或 `save`

## 删除文件


```bash
./fs delete -session "$SESSION" -path "alpha/demo.txt"
```

输出示例：

```json
{
  "ok": true,
  "deleted": "demo.txt"
}
```

## AI 工具推荐流程

### 1. 登录

```bash
SESSION=$(./fs login | python3 -c 'import json,sys; print(json.load(sys.stdin)["session"])')
```

### 2. 列目录

```bash
./fs list -session "$SESSION" -dir "" -sort name -order asc
```

### 3. 查看详情

```bash
./fs detail -session "$SESSION" -path "alpha/demo.txt"
```

### 4. 获取下载 Token

```bash
TOKEN=$(./fs token -session "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["download_token"])')
```

### 5. 下载文件

```bash
./fs download -token "$TOKEN" -path "alpha/demo.txt" -out /tmp/demo.txt
```

## 机器可读约定

- 成功响应包含：`"ok": true`
- 失败响应打印到 stderr，并返回非 0 exit code
- 默认 stdout 为 JSON
- 下载到 stdout 时，stdout 是文件内容，不是 JSON
- 下载到 `-out` 时，stdout 返回 JSON

## 退出码

| 退出码 | 含义 |
|---|---|
| `0` | 成功 |
| `1` | 失败 |

## 安全注意事项

- 不要把 `session` 或 `download_token` 写入公开日志
- `download_token` 只允许下载，不能上传或删除
- `session` 可执行上传和删除操作，需要妥善保管
- 文件路径必须是相对路径，不能访问服务根目录之外的文件
- 服务端会拒绝 `../` 等路径越权访问

## 常见问题

### 1. CLI 提示连接失败

确认服务已启动：

```bash
curl http://localhost:9000/login
```

如果服务地址不是默认值，设置：

```bash
export FS_BASE_URL="http://host:9000"
```

### 2. 返回 invalid session

重新登录：

```bash
SESSION=$(./fs login | python3 -c 'import json,sys; print(json.load(sys.stdin)["session"])')
```

### 3. 下载返回 401

重新获取下载 token：

```bash
TOKEN=$(./fs token -session "$SESSION" | python3 -c 'import json,sys; print(json.load(sys.stdin)["download_token"])')
```

### 4. 路径不存在

先列出目录确认路径：

```bash
./fs list -session "$SESSION" -dir "alpha"
```
