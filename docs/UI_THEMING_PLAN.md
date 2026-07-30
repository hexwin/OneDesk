# Web UI 美化计划：统一 Light/Dark 双主题

> 本文档供后续 Claude 修改参考。当前实现已落地于 `src/web/server.go`。

## Context（背景）

此前 4 个页面风格不一致：
- `login`、`text`（查看/编辑）页是浅蓝 Ant 风格（`#f0f2f5` + `#1677ff`）
- `main`、`help` 页是深色 dev-tool 风格（`#0f172a` + `#2563eb`）

色值在各模板内联 `<style>` 里硬编码，无法切换主题，也无法保证一致。

本次目标：
1. 全站统一为 shadcn 极简中性风（浅色主色近黑、深色主色近白，几乎不用强彩色）
2. 支持 light/dark 双主题，一键切换，**首次访问跟随系统** `prefers-color-scheme`，**用户切换后写入 localStorage 跨页持久记忆**
3. 4 个页面共享同一份样式，杜绝风格漂移
4. 不引入前端框架/构建步骤，保持 Go `html/template` 服务端渲染

范围仅限 `src/web/server.go`；`core/ cli/ cmd/`、路由、API、业务逻辑均不变。

## 实现要点

### 1. 设计令牌（CSS 变量，shadcn neutral，hex）

通过 `<html data-theme="light|dark">` 切换。两套令牌：

```
Light:
  --bg #ffffff   --card #ffffff   --muted #f4f4f5   --muted-2 #e4e4e7
  --fg #18181b   --muted-fg #71717a
  --border #e4e4e7   --input #e4e4e7
  --primary #18181b   --primary-fg #fafafa   --primary-hover #27272a
  --danger #ef4444   --danger-fg #fafafa   --success #16a34a
  --code-bg #f4f4f5   --ring #18181b   --radius 12px   --radius-sm 8px

Dark:
  --bg #09090b   --card #0f0f11   --muted #1f1f23   --muted-2 #27272a
  --fg #fafafa   --muted-fg #a1a1aa
  --border #27272a   --input #27272a
  --primary #fafafa   --primary-fg #18181b   --primary-hover #e4e4e7
  --danger #f87171   --danger-fg #18181b   --success #4ade80
  --code-bg #18181b   --ring #d4d4d8
```

### 2. 共享样式 `sharedCSS`（Go 常量）

包含：令牌定义（`:root` 与 `[data-theme="dark"]`）、reset、基础组件类——
`btn` / `btn-primary` / `btn-ghost` / `btn-danger`、`input`/`textarea`、`panel`、`table`、`pathbar`、`tree`（含 `.is-file`/`.hide`/`.match`/`.collapsed`/`hide-files`）、`code`/`code-block`、`msg`/`msg-ok`/`msg-err`、`card`、`topbar`、`actions`、`theme-toggle`、`login-wrap`/`login-card`、`help-list` 等。所有色值、边框、圆角、间距统一走 `var()`。

### 3. 共享脚本 `themeJS`（Go 常量）

- **防闪烁**：`<head>` 内联 IIFE，渲染前读取 `localStorage['fs-theme']`，无则读 `prefers-color-scheme`，设置 `document.documentElement.dataset.theme`
- `toggleTheme()`：翻转 `data-theme`，写 `localStorage`
- 主题按钮图标用纯 CSS 切换（`.icon-sun`/`.icon-moon`，深色显示 ☀、浅色显示 ☾），无外部依赖

### 4. 注入机制（`NewServer` FuncMap）

```go
funcs := template.FuncMap{
    "editable": textEditable,
    "css":      func() template.CSS { return template.CSS(sharedCSS) },
    "themeJS":  func() template.JS  { return template.JS(themeJS) },
}
```
每个模板 `<head>` 内 `<style>{{css}}</style>` + `<script>{{themeJS}}</script>`；`<body>` 右上角放主题切换按钮。

### 5. 各页面

| 页面 | 说明 |
|---|---|
| `loginHTML` | 令牌色；卡片居中；右上角主题切换按钮 |
| `mainHTML` | 令牌色；保留搜索/树/折叠 JS（逻辑不变）；右上 `actions` 含主题切换 + Upload + Help + Logout |
| `textHTML` | 令牌色；语法高亮 `.token.*` 按主题适配；右上角主题切换 + 返回列表 + 编辑/取消 |
| `helpHTML` | 令牌色；右上 `actions` 含主题切换 + Files + Logout |

### 6. 一致性保证

- 4 页共享同一份 `sharedCSS`（通过 `{{css}}` 注入），从源头杜绝漂移
- 按钮统一变体；表格/面板/路径栏/树/代码块全站相同样式
- 主题切换控件位置、行为、记忆逻辑全站统一

## 改动文件

- `src/web/server.go`：新增 `sharedCSS` / `themeJS` 常量、扩展 FuncMap、4 个模板重写为令牌化样式
- `docs/UI_THEMING_PLAN.md`：本文件

## 不改动

- `core/` / `cli/` / `cmd/` / 路由 / API / 业务逻辑 / 会话与 token 机制

## 后续修改指引

- **改配色**：只改 `sharedCSS` 顶部 `:root` 与 `[data-theme="dark"]` 令牌即可全站生效
- **改组件样式**：在 `sharedCSS` 对应类（如 `.btn`、`.panel`、`.table`）修改，全站同步
- **加新页面**：复用 `<style>{{css}}</style>` + `<script>{{themeJS}}</script>` + 右上 `.theme-toggle` 按钮即可保持一致
- **加新组件**：在 `sharedCSS` 增加类定义，所有页面可用

## 验证

1. `cd <your-src-dir> && go build ./...` 通过
2. 启动服务，浏览器登录（<username>/<password>）
3. light/dark 下分别查看 `/`、`/help`、`/view?path=root.txt`、`/edit?path=root.txt`、`/login`，风格一致
4. 主题切换：点击切换 → 跨页持久 → 刷新无闪烁 → 清 localStorage 后跟随系统
5. 回归：搜索模糊检索、目录树折叠/默认隐藏文件、上传、查看、编辑保存、删除、Help 页 token 展示均正常
