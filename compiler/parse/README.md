# compiler/parse/ — 自研语法层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 文件

| 文件 | 来源 | 行数 | 职责 |
|---|---|---|---|
| `段解析AST2.serica` | `tests/自举/段解析AST2.serica` | 64 | 段解析：token 流→段 AST（函数/循环/条件/声明/类型/语句计数） |
| `段解析AST.serica` | `tests/自举/段解析AST.serica` | 53 | 段解析 v1：段序列 + 结构计数 |
| `段解析.serica` | `tests/自举/段解析.serica` | 33 | 段标签识别 |
| `嵌套解析.serica` | `tests/自举/嵌套解析.serica` | 77 | 嵌套段解析（循环/如果嵌套深度） |
| `迷你解析.serica` | `tests/自举/迷你解析.serica` | 58 | 迷你解析：型表 + 句子计数 |

## 构建

```bash
for f in compiler/parse/*.serica; do
  ./bootstrap/serica-seed build "$f" --target llvm-ir -o /tmp/serica-parse-$(basename $f .serica)
done
```

## 验收

```bash
bash compiler/acceptance/parse.sh
```
