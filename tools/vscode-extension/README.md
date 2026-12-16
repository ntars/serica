# Serica Language Extension（VS Code）

一.7.3 #3 编辑器插件最小实现。

## 功能

| 功能 | 状态 | 实现方式 |
|---|---|---|
| 语法高亮 | ✅ | TextMate grammar（全中文关键字 + 12 内置名） |
| LSP 补全 | ✅ | `serica lsp` 进程（`seed/lsp/lsp.go`） |
| LSP 跳转/重命名/格式化/悬停 | ✅ | 同上 |
| DAP 断点/单步/变量 | ⚡ 框架 | `serica dap` 进程（`seed/dap/dap.go`） |
| 编译任务 | ✅ | `serica build --target <目标>` |

## 构建

```bash
cd tools/vscode-extension
npm install
npm run compile
```

## 使用

1. 加载扩展开发主机（F5）
2. 打开 `.serica` 文件 → 自动语法高亮 + LSP
3. 配置 `serica.binPath`（默认 `serica`）
4. 按 F5 启动调试（DAP）

## 配置项

| 配置 | 默认 | 说明 |
|---|---|---|
| `serica.binPath` | `serica` | serica 可执行文件路径 |
