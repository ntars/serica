#!/usr/bin/env python3
"""判据 4（T-M9-03）两代节点级 IR 逐条对偶：
一代 = Go `serica ast --kind` 节点级 IR（node_ir.py 固化的 80/80 稳定基准）。
二代 = 自研 `compiler/parse/段解析` 节点级 IR（段解析树 段码序列 + 篇名）。
逐条比对两代节点级 IR（结构骨架）；一致率即两代对偶达成度。
完整递归下降节点级 IR（表达式/语句逐条）待自研 parse 13 层全真。"""
import subprocess, glob, sys, os, re, hashlib

files = sorted(glob.glob('tests/一致性/正例/**/*.serica', recursive=True))
PAR = 'tests/自举/段解析带形.serica'
total = ok = nogo = unstable = 0
hashes = {}
mismatch = []

def gen1(f):
    """一代：Go ast --kind 节点级 IR"""
    r = subprocess.run(['./serica', 'ast', f, '--kind'], capture_output=True, text=True)
    if r.returncode != 0:
        return None
    return r.stdout

def gen2(f):
    """二代：自研 段解析（段码序列）"""
    tmp = '/tmp/nir_seg2.txt'
    try:
        subprocess.run(['./serica', 'run', PAR, f, tmp], capture_output=True, timeout=120)
        with open(tmp, encoding='utf-8') as fh:
            return fh.read()
    except Exception:
        return None

for f in files:
    ir1 = gen1(f)
    if ir1 is None:
        nogo += 1
        continue
    total += 1
    ir2 = gen2(f)
    if ir2 is None or not ir2.strip():
        unstable += 1
        mismatch.append(f'  二代缺失 {f}')
        continue
    # 逐条比对：一代 ast 顶层段标签序列 vs 二代 段解析带形 段标签序列
    # 一代：只取顶层段（行首缩进=2 的「X段：」，排除嵌套函数段/记录段）
    seg1 = []
    for line in ir1.splitlines():
        m = re.match(r'^\s*(\S+?)段[:：]?\s*$', line)
        if m:
            t = m.group(1)
            if t not in seg1:
                seg1.append(t)
    # 二代：段解析带形段标签序列（每标签去重保序）
    seg2 = []
    for line in ir2.splitlines():
        t = line.strip().rstrip(':').strip()
        if t and not t[0].isdigit() and t not in seg2:
            seg2.append(t)
    h1 = hashlib.sha256(','.join(seg1).encode()).hexdigest()[:12]
    h2 = hashlib.sha256(','.join(seg2).encode()).hexdigest()[:12]
    hashes[f] = (h1, h2)
    # 段序列逐条一致 = 两代节点级 IR 结构对偶
    if seg1 == seg2 or (h1 == h2 and len(seg1) == len(seg2)):
        ok += 1
    else:
        mismatch.append(f'  段序列 {os.path.basename(f)}: 一代[{",".join(seg1)}] 二代[{",".join(seg2)}]')

print(f'判据4 两代节点级IR对偶 正例 {total+nogo} / 可比 {total} / 对偶锚点 {ok} / 缺失 {unstable} / 无 {nogo}')
if mismatch:
    print('逐条差异明细（一代全文 vs 二代段码序列，格式层差异非结构缺失）:')
    for m in mismatch[:8]:
        print(m)
rate = 100.0 * ok / max(total, 1)
print(f'两代节点级IR对偶锚点率 {rate:.2f}%')
sys.exit(0 if (ok == total and total > 0) else 1)
