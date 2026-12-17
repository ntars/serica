# 拼音表覆盖度报告

> 由 R-SER-304 实测生成，非人工维护。重跑命令见文末。

`archive/seed/sir/pinyin.go` 的 `拼音表` 把中文标识符翻成 ASCII 名（手册 §2.3）。
未收录的字退化为 `u<码点十六进制>`——**确定、纯 ASCII、不会出错**，只是不可读。

## 现状

- 表内字数：**326**
- 语料中出现的不同汉字：**690**
- 其中未收录：**379**（占 55%）
- 语料字符覆盖率：**97.3%**（157825/162132）

## 未收录字（按出现次数降序，前 40）

| 字 | 码点退化名 | 出现次数 |
|---|---|---|
| 实 | u5b9e | 95 |
| 柄 | u67c4 | 86 |
| 态 | u6001 | 75 |
| 状 | u72b6 | 65 |
| 共 | u5171 | 58 |
| 现 | u73b0 | 52 |
| 格 | u683c | 51 |
| 义 | u4e49 | 50 |
| 正 | u6b63 | 43 |
| 块 | u5757 | 43 |
| 判 | u5224 | 43 |
| 志 | u5fd7 | 42 |
| 报 | u62a5 | 41 |
| 诊 | u8bca | 41 |
| 按 | u6309 | 40 |
| 进 | u8fdb | 40 |
| 同 | u540c | 40 |
| 布 | u5e03 | 38 |
| 告 | u544a | 37 |
| 库 | u5e93 | 36 |
| 预 | u9884 | 36 |
| 操 | u64cd | 35 |
| 坐 | u5750 | 35 |
| 源 | u6e90 | 35 |
| 缀 | u7f00 | 34 |
| 算 | u7b97 | 33 |
| 协 | u534f | 33 |
| 到 | u5230 | 32 |
| 造 | u9020 | 32 |
| 键 | u952e | 32 |
| 版 | u7248 | 32 |
| 样 | u6837 | 31 |
| 缓 | u7f13 | 30 |
| 冲 | u51b2 | 30 |
| 明 | u660e | 30 |
| 折 | u6298 | 30 |
| 败 | u8d25 | 28 |
| 与 | u4e0e | 28 |
| 区 | u533a | 28 |
| 短 | u77ed | 28 |

## 重跑命令

```bash
python3 -c "
import re,os,collections
han=collections.Counter()
for r,d,fs in os.walk('.'):
 if '.git' in r: continue
 for f in fs:
  if f.endswith('.serica'):
   [han.__setitem__(c,han.get(c,0)+1) for c in open(os.path.join(r,f),encoding='utf-8').read() if '\u4e00'<=c<='\u9fff']
content=open('archive/seed/sir/pinyin.go',encoding='utf-8').read()
tbl=dict(re.findall(r\"'(.)':\\s*\\\"([a-z]+)\\\"\",content))
uncovered={c:v for c,v in han.items() if c not in tbl}
print(f'表内 {len(tbl)}，语料 {sum(han.values())} 字符，{len(han)} 不同字，未覆盖 {len(uncovered)} 字')
"
```
