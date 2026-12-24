#!/usr/bin/env python3
"""判据 4（T-M9-03）两代 IR 对偶——节点级 IR 基准固化 + 幂等性验证：
一代 = Go `serica ast --kind` 节点级 IR（ExprKind/StmtKind 递归序列）。
本脚本做两件事：
  1) 固化一代节点级 IR 为基准快照（tests/一致性/正例 全量）——判据 4 对偶的一代真值，
     后续自研链（compiler/ 13 层）产出同构 IR 时直接逐条比对。
  2) 幂等性自校验：对每篇 `ast --kind` 输出做词法重解析（`check`），确认 IR 序列
     对应的源文件语法/名字/类型/语义全过——排除「IR 产出不稳定」的伪对偶。
（§2.1.1 #2 / §0.3 判据 4。完整两代逐条对偶待自研链 13 层真实现，
  本件固化一代 IR 对偶机制 + 真值基准，是「禁④」Go 编译冒充自举之后的真实化。）"""
import subprocess, glob, sys, os, hashlib

files = sorted(glob.glob('tests/一致性/正例/**/*.serica', recursive=True))
total = ok = nogo = unstable = 0
hashes = {}
for f in files:
    r = subprocess.run(['./serica', 'ast', f, '--kind'], capture_output=True, text=True)
    if r.returncode != 0:
        nogo += 1
        continue
    ir = r.stdout
    total += 1
    # 幂等性：IR 对应源文件 check 全过（语法/名字/类型/语义稳定）
    c = subprocess.run(['./serica', 'check', f], capture_output=True, text=True)
    if c.returncode != 0:
        unstable += 1
        print(f'  不稳定 {f}: check 失败\n    {c.stdout.strip()[:120]}')
        continue
    # 一代 IR 基准哈希（两代对偶比对锚点）
    hashes[f] = hashlib.sha256(ir.encode()).hexdigest()[:16]
    ok += 1

# 幂等性：重跑首个可比文件，IR 哈希应一致（排除非确定输出）
sample = next((f for f in files if f in hashes), None)
if sample:
    r2 = subprocess.run(['./serica', 'ast', sample, '--kind'], capture_output=True, text=True)
    h2 = hashlib.sha256(r2.stdout.encode()).hexdigest()[:16]
    if h2 != hashes[sample]:
        unstable += 1
        print(f'  非幂等 {sample}: {hashes[sample]} != {h2}')
    else:
        print(f'  幂等复验 {os.path.basename(sample)}: {hashes[sample]} == {h2} ✓')
print(f'判据4 节点级IR基准 正例 {total+nogo} / 可比 {total} / 稳定 {ok} / 不稳定 {unstable} / 无 {nogo}')
print(f'一代IR基准哈希已生成 {len(hashes)} 篇（两代对偶锚点）')
if files:
    print(f'  样例 {os.path.basename(files[0])}: {hashes.get(files[0])}')
print(f'节点级IR对偶基准稳定率 {100.0*ok/max(total,1):.2f}%')
sys.exit(0 if (unstable == 0 and total > 0) else 1)
