# compiler/rt/ — 自研运行时层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 文件

| 文件 | 行数 | 职责 |
|---|---|---|
| `协程冒烟.serica` | 19 | M:N 协程：两个协程 + 让出 + 共享状态 |
| `引用计数冒烟.serica` | 10 | ARC：文本 retain/release 生命周期 |

## 归档对照（seed/rt/）

| 文件 | Go 行数 | Serica 行数 | 说明 |
|---|---|---|---|
| `runtime_c.txt` | ~1800 | — | C 运行时（ARC/协程/异常/通道/锁） |
| `coroutine.go` | 82 | — | Go 协程运行时 |
| `runtime.go` | 10 | — | runtime 嵌入 |

## 构建

```bash
./bootstrap/serica-seed build compiler/rt/协程冒烟.serica --target llvm-ir -o /tmp/serica-coro
./bootstrap/serica-seed build compiler/rt/引用计数冒烟.serica --target llvm-ir -o /tmp/serica-arc
```

## 验收

```bash
bash compiler/acceptance/rt.sh
```

门禁：
1. 四目标构建 exit 0
2. 协程冒烟：整数值（甲出/乙出）四目标一致（文本共享值因调度顺序不同，不强制一致）
3. ARC 冒烟：文本输出四目标一致
