# compiler/lex/ — 自研词法层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 文件

| 文件 | 来源 | 行数 | 职责 |
|---|---|---|---|
| `分词完整.serica` | `tests/自举/分词完整.serica` | 312 | 完整词法器：读文件→token 流（SoA 平行整数表）→写输出 |

## 构建

```bash
# 引导构建（一次性）
./bootstrap/serica-seed build compiler/lex/分词完整.serica --target llvm-ir -o /tmp/serica-lex
# 或任意目标
./bootstrap/serica-seed build compiler/lex/分词完整.serica --target go -o /tmp/serica-lex
```

## 验收

```bash
bash compiler/acceptance/lex.sh
```

门禁：
1. bootstrap 构建 exit 0
2. 四目标（llvm-ir/go/c/rust）构建 exit 0
3. 对 `tests/自举/词法.serica` 运行：四目标输出逐字节一致
4. 与 `./serica lex`（Go 编译器）输出对偶
