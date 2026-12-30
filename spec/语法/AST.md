# AST 节点种类冻结规格（§2.1 M1-02 ① / 判据12 规格先行）

本文件冻结 Serica 语法分析层（M1-02）产出的抽象语法树（AST）节点种类。
三种节点族与 Go 种子 `archive/seed/parse/ast.go` 的 SectionKind/ExprKind/StmtKind
逐字段对齐，中文为第一等公民（全角种类码，拼音派生名供四后端）。

## 1. 段种（SectionKind，34 种）

记录体 `段【种类码 段体 位置 起始行 结束行 起始列 结束列】`。种类码为整数，中文名一一对应：

| 种类码 | 中文名 | Go seed 类型 |
|---|---|---|
| 1 | 导入 | ImportSection |
| 2 | 常数 | ConstSection |
| 3 | 类型 | TypeSection |
| 4 | 记录 | RecordSection |
| 5 | 枚举 | EnumSection |
| 6 | 联合 | UnionSection |
| 7 | 输入 | InputSection |
| 8 | 设定 | SetSection |
| 9 | 导出 | ExportSection |
| 10 | 锁 | LockSection |
| 11 | 线程 | ThreadSection |
| 12 | 协程 | CoroutineSection |
| 13 | 通道 | ChannelSection |
| 14 | 函数 | FunctionSection |
| 15 | 通用 | GenericSection |
| 16 | 规则 | RuleSection |
| 17 | 循环 | LoopSection |
| 18 | 匹配 | MatchSection |
| 19 | 情形 | CaseSection |
| 20 | 其他 | OtherSection |
| 21 | 尝试 | TrySection |
| 22 | 出错 | ErrorSection |
| 23 | 收尾 | FinallySection |
| 24 | 并行 | ParallelSection |
| 25 | 系统 | SystemSection |
| 26 | 外部 | ExternalSection |
| 27 | 汇编 | AssemblySection |
| 28 | 例 | ExampleSection |
| 29 | 输出 | OutputSection |
| 30 | 界面 | 界面段 |
| 31 | 组件 | 组件段 |
| 32 | 状态 | 状态段 |
| 33 | 布局 | 布局段 |
| 34 | 事件 | 事件段 |

## 2. 表达式种（ExprKind，22 种）

记录体 `表达式【种类码 左 右 操作码 操作数列表 位置 起始行 结束行 起始列 结束列】`：

| 种类码 | 中文名 | Go seed 类型 |
|---|---|---|
| 1 | 数字 | NumberLit |
| 2 | 文本 | TextLit |
| 3 | 字符 | CharLit |
| 4 | 真假 | BoolLit |
| 5 | 标识符 | IdentRef |
| 6 | 索引 | IndexExpr |
| 7 | 调用 | CallExpr |
| 8 | 二元运算 | BinaryExpr |
| 9 | 一元运算 | UnaryExpr |
| 10 | 括号 | ParenExpr |
| 11 | 转换 | CastExpr |
| 12 | 地址 | AddressExpr |
| 13 | 取值 | DerefExpr |
| 14 | 字段 | FieldExpr |
| 15 | 枚举成员 | EnumMemberExpr |
| 16 | 跨篇引用 | CrossRefExpr |
| 17 | 集合操作 | CollectionExpr |
| 18 | 标签参数 | LabeledParam |
| 19 | 定长数组 | ArrayLit |
| 20 | 分配 | AllocExpr |
| 21 | 空值 | NullLit |
| 22 | 原子 | AtomicExpr |

## 3. 语句种（StmtKind，19 种）

记录体 `语句【种类码 目标 条件 体 位置 起始行 结束行 起始列 结束列】`：

| 种类码 | 中文名 | Go seed 类型 |
|---|---|---|
| 1 | 局部声明 | LocalDeclStmt |
| 2 | 段语句 | SectionStmt |
| 3 | 赋值 | AssignStmt |
| 4 | 内存屏障 | BarrierStmt |
| 5 | 中断 | InterruptStmt |
| 6 | 内联 | InlineStmt |
| 7 | 条件 | IfStmt |
| 8 | 循环 | LoopStmt |
| 9 | 跳出 | BreakStmt |
| 10 | 返回 | ReturnStmt |
| 11 | 抛出 | ThrowStmt |
| 12 | 加锁 | LockStmt |
| 13 | 解锁 | UnlockStmt |
| 14 | 原子操作 | AtomicStmt |
| 15 | 让出 | YieldStmt |
| 16 | 通道操作 | ChannelStmt |
| 17 | 调用语句 | CallStmt |
| 18 | 输出 | OutputStmt |
| 19 | 系统调用 | SystemStmt |

## 4. 篇（顶层）

记录体 `篇【篇名 段列表 导入数】`。

## 5. 字段约定

- 位置：`位置` 整数（0=未定位，>0 为词元序号）；行/列全角口径。
- 左/右：表达式二元/索引/字段等用，空=无。
- 操作数列表：调用/集合操作用 `列表〈表达式〉`。
- 所有节点种类码冻结，新增需走规格变更（判据12）。

## 4. 篇结构段（M1-02 ②-b）

| 段码 | 篇结构段 | 说明 |
|---|---|---|
| 1 | 篇名 | 篇标题 |
| 2 | 导入段 | 导入： |
| 3 | 设定段 | 设定： |
| 4 | 规则段 | 规则： |
