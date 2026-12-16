# compiler/parse/ — 自研语法层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 文件

| 文件 | 来源 | 行数 | 职责 |
|---|---|---|---|
| `段解析AST2.serica` | `tests/自举/段解析AST2.serica` | 64 | 段解析：token 流→段 AST 树（函数/循环/条件/声明/类型/语句计数） |

## 构建

```bash
./bootstrap/serica-seed build compiler/parse/段解析AST2.serica --target llvm-ir -o /tmp/serica-parse
```

## 验收

```bash
bash compiler/acceptance/parse.sh
```

门禁：
1. bootstrap 构建 exit 0
2. 四目标构建 exit 0
3. 对 `tests/自举/词法.serica` 运行：四目标输出逐字节一致
4. 段序列与 Go parser AST 对偶（T-M9-02 74/74）
