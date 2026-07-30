# Claude Relay Node Adapter

Node.js 适配层：连接 Go Relay 和 Claude CLI，提供 WebUI 聊天界面。

## 架构

```
Browser  ←→  Node Adapter  ←→  Go Relay
                ↓
           Claude CLI
```

## 快速启动

```bash
cd node-adapter
./start.sh
```

WebUI 默认在 http://localhost:9200

## 环境变量

| 变量 | 默认值 | 说明 |
|---|---|---|
| `ADAPTER_PORT` | `9000` | WebUI 和 WebSocket 端口 |
| `RELAY_WS_URL` | `ws://localhost:9100/ws` | Go Relay WebSocket 地址 |
| `RELAY_HTTP_URL` | `http://localhost:9100` | Go Relay HTTP 地址 |

## 目录结构

```
node-adapter/
├── src/
│   ├── index.ts          # 入口：HTTP + WebSocket server
│   ├── config/index.ts   # 配置加载
│   ├── relay/
│   │   ├── client.ts     # WebSocket 客户端连接 Go Relay
│   │   └── protocol.ts   # JSON 消息类型定义
│   ├── claude/
│   │   └── process.ts    # Claude CLI 子进程管理
│   └── session/
│       └── manager.ts    # 会话生命周期管理
├── web/
│   └── index.html        # WebUI 聊天界面
├── package.json
├── tsconfig.json
└── start.sh
```

## 协议

浏览器通过 WebSocket (`/ws`) 与 adapter 通信：

### 客户端 → 服务端

```json
{"type": "prompt.send", "session_id": "...", "payload": {"prompt": "hello"}}
```

### 服务端 → 客户端

```json
{"type": "session.created", "session_id": "..."}
{"type": "stream.start", "session_id": "..."}
{"type": "stream.chunk", "session_id": "...", "content": "..."}
{"type": "stream.end", "session_id": "...", "exit_code": 0}
{"type": "error", "error": "..."}
```
