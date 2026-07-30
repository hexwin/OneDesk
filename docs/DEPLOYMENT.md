# 部署指南

## 环境要求

- Go 1.21+
- Node.js 18+ (可选，用于 Chat 功能)
- npm 或 yarn

## 快速启动

### Unix/macOS

```bash
cd src
./start_fs.sh
```

### Windows

```cmd
cd src
start_fs.bat
```

## 手动构建

### 构建 Go 服务

```bash
cd src
go build -o file-server ./cmd/fs-web
go build -o fs ./cmd/fs-cli
```

### 安装 Node 依赖 (Chat 功能)

```bash
cd node-adapter
npm install
```

## 配置

### 环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `FS_USERNAME` | admin | 登录用户名 |
| `FS_PASSWORD` | admin | 登录密码 |
| `FS_SECRET_KEY` | file-server-session-key-default | 会话密钥 |
| `FS_PORT` | 9000 | Web 服务端口 |
| `FS_FILES_DIR` | ../files | 文件存储目录 |
| `FS_SESSION_DAYS` | 30 | 会话有效期(天) |
| `FS_TOKEN_DAYS` | 30 | 下载Token有效期(天) |
| `ADAPTER_PORT` | 9200 | Node adapter 端口 |

### 配置文件

创建 `.hidden.cfg` 存储实际凭据（已 git-ignore）：

```bash
# 复制模板
cp .hidden.cfg.example .hidden.cfg

# 编辑配置
vim .hidden.cfg
```

## 运行

### 启动服务

```bash
./file-server
```

服务启动后：
- Web UI: http://localhost:9000
- Chat: http://localhost:9000/chat
- 默认账号: admin/admin

### 后台运行

```bash
# 使用 nohup
nohup ./file-server > server.log 2>&1 &

# 或使用 systemd
sudo cp file-server.service /etc/systemd/system/
sudo systemctl enable file-server
sudo systemctl start file-server
```

## Docker 部署

```dockerfile
FROM golang:1.21-alpine AS builder
WORKDIR /app
COPY src/ ./src/
RUN cd src && go build -o file-server ./cmd/fs-web

FROM node:18-alpine AS node-builder
WORKDIR /app
COPY node-adapter/ ./node-adapter/
RUN cd node-adapter && npm install

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/src/file-server .
COPY --from=node-builder /app/node-adapter ./node-adapter
COPY files/ ./files/
EXPOSE 9000 9200
CMD ["./file-server"]
```

## 反向代理 (Nginx)

```nginx
server {
    listen 80;
    server_name your-domain.com;

    location / {
        proxy_pass http://localhost:9000;
        proxy_set_header Host $host;
        proxy_set_header X-Real-IP $remote_addr;
    }

    location /ws {
        proxy_pass http://localhost:9000;
        proxy_http_version 1.1;
        proxy_set_header Upgrade $http_upgrade;
        proxy_set_header Connection "upgrade";
    }
}
```

## 安全建议

1. **修改默认密码**: 使用 `.hidden.cfg` 设置强密码
2. **HTTPS**: 生产环境务必启用 HTTPS
3. **防火墙**: 仅开放必要端口
4. **定期备份**: 备份 `files/` 目录和 `.hidden.cfg`
