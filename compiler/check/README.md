# compiler/check/ — 自研 check 层（一.2.1 #3）

> 全部用 **Serica** 写，由 `bootstrap/serica-seed`（归档 Go 编译器冻结产物）引导构建首版。

## 归档对照（seed/）

| 指标 | Go 实现（seed/） | Serica 实现（compiler/check/） |
|---|---|---|
| 源文件数 | 5 | 0 |
| 总行数 | 2661 | 0 |

## 现状

**待实现**。归档 Go 实现在 `seed/`（约 2661 行），全部用 Go 写。
Serica 化是阶段一最大单项工程（一.2.1 #3 / 判据 3），需逐层：
1. 理解 Go 实现语义（读 seed/ 源码）
2. 用 Serica 重写（遵守零空格顶格 + 全角标点 + 中文关键字）
3. bootstrap 四目标构建 + 对偶验收
4. 与归档 Go 输出对拍（一次性，之后只跑 golden）

## 验收

```bash
bash compiler/acceptance/check.sh
```
（占位：全层落地后激活）
