# Serica Playground（一.7.4 #5）

在线代码编辑器：左侧编辑 `.serica`，右侧看输出，支持四目标切换。

## 运行

```bash
python3 tools/playground/server.py --port 8080 --serica-bin ./serica
# 浏览器打开 http://localhost:8080
```

## 组成

| 文件 | 作用 |
|---|---|
| `index.html` | 前端（编辑器 + 输出面板 + 目标选择） |
| `server.py` | 后端（`/api/build` → 调用 `serica build` + 运行） |

## API

```
POST /api/build
{ "code": "《…》\n…", "target": "go|llvm-ir|c|rust" }
→ { "stdout": "…", "exit": 0 }  或  { "error": "…" }
```

## 快捷键

- `Ctrl/Cmd + Enter`：运行
