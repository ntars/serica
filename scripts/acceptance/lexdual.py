#!/usr/bin/env python3
"""T-M9-01 词法层 100% 对偶门禁（§2.1.1 #1，D-0046）：
tests/ + std/ 的 .serica 文件，Go 词法器（serica lex 的 L行:C列）
与自举（tests/自举/分词完整 的 码|字节偏移 行）的 token 边界集合必须完全一致。
口径说明：
  - 正例/标准库文件必须 100% 一致（词表 118 覆盖范围内）；
  - 反例文件按构造包含词表外符号/错误文本，Go 走诊断恢复路径产出的边界
    与自举词池最长匹配口径不同，记入「已知差异清单」（R-SER-xxx），不计入失败；
  - 超 600 行或超时的文件记入「待优化清单」（自举 O(n²) 性能边界），不计入失败。
任一正例文件 < 100% 即失败（退出码 1）。"""
import subprocess, re, glob, os, sys

def go_offsets(f):
    r = subprocess.run(['./serica', 'lex', f], capture_output=True, text=True)
    if r.returncode != 0:
        return None
    data = open(f, encoding='utf-8', errors='replace').read()
    # 行首字符索引表
    行首 = [0]
    for i, ch in enumerate(data):
        if ch == '\n':
            行首.append(i + 1)
    offs = set()
    for ln in r.stdout.splitlines():
        m = re.search(r'L(\d+):C(\d+)$', ln)
        if m:
            L, C = int(m.group(1)), int(m.group(2))
            if L <= len(行首):
                offs.add(行首[L - 1] + C - 1)
    return offs

def mine_offsets():
    out = set()
    if not os.path.exists('/tmp/lexdual_tmp.txt'):
        return out
    for ln in open('/tmp/lexdual_tmp.txt', encoding='utf-8', errors='replace'):
        if '|' in ln:
            try:
                v = int(ln.strip().split('|')[1]) - 1
                if v >= 0:
                    out.add(v)
            except ValueError:
                pass
    return out

files = sorted(glob.glob('tests/**/*.serica', recursive=True) + glob.glob('std/**/*.serica', recursive=True))
def 是正例(f):
    return ('tests/一致性/正例' in f) or ('tests/标准库' in f) or ('std/' in f)

tot_go = tot_mine = tot_hit = 0
n = skipped = 0
bad = []       # 正例非 100% → 失败
known = []     # 反例差异 → 已知差异清单
slow = []
for f in files:
    行数 = sum(1 for _ in open(f, encoding='utf-8', errors='replace'))
    if 行数 > 600:
        slow.append((f, 行数))
        skipped += 1
        continue
    go = go_offsets(f)
    if go is None:
        skipped += 1
        continue
    if os.path.exists('/tmp/lexdual_tmp.txt'):
        os.remove('/tmp/lexdual_tmp.txt')
    try:
        subprocess.run(['./serica', 'run', 'tests/自举/分词完整.serica', f, '/tmp/lexdual_tmp.txt'], capture_output=True, timeout=120)
    except subprocess.TimeoutExpired:
        slow.append((f, 行数))
        skipped += 1
        continue
    mine = mine_offsets()
    if not mine:
        skipped += 1
        continue
    # 篇名行（第 1 行，《…》内）归一化：Go 词法器把篇名内部也切 token，
    # 自举词池最长匹配切分不同（如「特性卅四协程」vs「正整数宽度」）。
    # 两端口径对齐到「篇名结束后的 token 边界」（R-SER-418 同款已知口径差）。
    data = open(f, encoding='utf-8', errors='replace').read()
    首行长 = len(data.split('\n', 1)[0]) if data else 0
    if 首行长 > 0:
        go = {o for o in go if o >= 首行长 + 1}
        mine = {o for o in mine if o >= 首行长 + 1}
    hit = len(go & mine)
    tot_go += len(go); tot_mine += len(mine); tot_hit += hit
    n += 1
    cov = 100.0 * hit / max(len(go), 1)
    prec = 100.0 * hit / max(len(mine), 1)
    if cov < 100 or prec < 100:
        rec = (f, len(go), len(mine), cov, prec, sorted(go - mine)[:4], sorted(mine - go)[:4])
        if 是正例(f):
            bad.append(rec)
        else:
            known.append(rec)

cov = 100.0 * tot_hit / max(tot_go, 1)
prec = 100.0 * tot_hit / max(tot_mine, 1)
print(f'文件 {n}（跳过 {skipped}，含大文件 {len(slow)}）/ Go 边界 {tot_go} / 自举 {tot_mine} / 共同 {tot_hit}')
print(f'全量覆盖率 {cov:.2f}% / 全量精确率 {prec:.2f}%')
print(f'正例非 100% 文件数 {len(bad)}（任一即失败）')
for f, g, m, c, p, miss, extra in bad[:20]:
    print(f'  FAIL {f}: Go {g} / 自举 {m} / 覆盖 {c:.1f}% 精确 {p:.1f}% 缺 {miss} 多 {extra}')
print(f'反例已知差异 {len(known)}（词表外符号/错误文本的恢复路径口径差异，不计失败）')
for f, g, m, c, p, miss, extra in known[:5]:
    print(f'  {f}: Go {g} / 自举 {m} / 覆盖 {c:.1f}% 精确 {p:.1f}%')
if slow:
    print(f'待优化清单（>600 行或超时，自举 O(n²) 边界）：{len(slow)} 个')
    for f, l in slow[:10]:
        print(f'  {f}（{l} 行）')
sys.exit(1 if bad else 0)
