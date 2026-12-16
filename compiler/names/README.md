# compiler/names/ — 自研名字检查层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 文件

| 文件 | 来源 | 行数 | 职责 |
|---|---|---|---|
| `声明解析.serica` | `tests/自举/声明解析.serica` | 32 | 声明提取：段标签识别 → 段计数 → 写输出 |
| `词流.serica` | `tests/自举/词流.serica` | 164 | token 流生成：码点整数表 → SoA 平行表（型/值/位） |

## 归档对照（seed/check/names.go，548 行 Go）

| 检查 | Go 实现 | Serica 实现 |
|---|---|---|
| 名字未定义 | ✅ E3007 | 待写 |
| 重名声明 | ✅ E3008 | 待写 |
| 词表词冲突 | ✅ E1012 | 待写 |
| 跨篇引用 | ✅ E3005 | 待写 |
| 声明提取 | ✅ | ✅ 声明解析.serica（32 行） |
| token 流 | ✅ | ✅ 词流.serica（164 行） |

## 构建

```bash
./bootstrap/serica-seed build compiler/names/声明解析.serica --target llvm-ir -o /tmp/serica-names
./bootstrap/serica-seed build compiler/names/词流.serica --target llvm-ir -o /tmp/serica-names-flow
```

## 验收

```bash
bash compiler/acceptance/names.sh
```
