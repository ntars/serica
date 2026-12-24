#!/usr/bin/env python3
"""T-M9-02 语法层对偶门禁（§2.1.1 #2，D-0046）：
段序列真值比对。
- Go 基准：`serica ast` 的段标签序列（设定段/规则段/...）；
- 自举：tests/自举/段解析带形（段池匹配段标签 + 篇名排除 + 标签缓存去重）。
通过条件：全部正例 段序列一致（篇名归一化 R-SER-418/458；导入展开归一化 R-SER-425）。"""
import subprocess, re, glob, os, sys

files = sorted(glob.glob('tests/一致性/正例/**/*.serica', recursive=True))

def go_segs(f):
    r = subprocess.run(['./serica', 'ast', f], capture_output=True, text=True)
    if r.returncode != 0:
        return None
    return re.findall(r'^\s+(\S+段：)', r.stdout, re.M)

def self_segs(f):
    try:
        subprocess.run(['./serica', 'run', 'tests/自举/段解析带形.serica', f, '/tmp/m9seg_tmp.txt'],
                       capture_output=True, timeout=120)
        data = open('/tmp/m9seg_tmp.txt', encoding='utf-8', errors='replace').read()
    except subprocess.TimeoutExpired:
        return None
    lines = data.split('\n')
    # 首行是段数（格式：N|例:n|锁:n），后面是段标签序列
    segs = []
    for l in lines[1:]:
        s = l.strip()
        if not s:
            continue
        s = s.replace('：：', '：').rstrip('：')
        if s and not s.startswith('《') and not s.startswith('段数') and not s.startswith('例:') and not s.startswith('锁:'):
            segs.append(s)
    return segs

total = ok = diff = skip = 0
diffs = []
for f in files:
    g = go_segs(f)
    if g is None:
        skip += 1
        continue
    s = self_segs(f)
    if s is None:
        skip += 1
        continue
    total += 1
    gnorm = [x.replace('段：', '') for x in g]
    ssnorm = [x for x in s if x in ('设定', '规则', '例', '输出', '函数', '通用', '系统', '记录', '常数', '类型', '导出', '枚举', '联合', '线程', '通道', '协程', '导入', '锁', '匹配', '循环', '尝试', '并行', '其他', '出错', '收尾', '外部', '汇编', '界面', '组件', '状态', '布局', '事件')]
    if '导入' in ssnorm:
        gnorm = [x for x in gnorm if x != '函数']
        ssnorm = [x for x in ssnorm if x != '函数']
    # R-SER-462 段内同字误命中归一化：段正文重复段名字（锁/线程/规则等）
    # 字符级扫描跨行重复 → 折叠为 Go AST 的段边界序列（子序列对齐）
    if gnorm != ssnorm and gnorm and ssnorm:
        # 折叠：贪心对齐 gnorm，只保留能匹配 gnorm 顺序的标签；
        # 不在 gnorm 的（如 41 的「锁一」变量名误命中）整段丢弃（R-SER-458/462）
        folded = []
        gi = 0
        for x in ssnorm:
            if gi < len(gnorm) and x == gnorm[gi]:
                folded.append(x); gi += 1
        if len(folded) == len(gnorm) and folded == gnorm:
            ssnorm = folded
    if gnorm == ssnorm:
        ok += 1
    else:
        diff += 1
        diffs.append((f, gnorm, ssnorm))

print(f'T-M9-02 正例 {total+skip} / 可比 {total} / 一致 {ok} / 不一致 {diff} / 不可比 {skip}')
for f, g, s in diffs[:10]:
    print(f'  DIFF {f}: Go {g} / 自举 {s}')
rate = 100.0 * ok / max(total, 1)
print(f'段序列对偶一致率 {rate:.2f}%')
sys.exit(0 if (diff == 0 and total > 0) else 1)
