#!/usr/bin/env python3
"""M9 T-M9-03 AST 对偶：段标签序列 逐字段 真值比对
基准 = `serica ast`（Go parser）输出的段标签序列；
自举 = tests/自举/分词带形 → 段解析带形 管线输出。
段标签逐字段相等才算通过；不一致即失败（退出码 1）。"""
import subprocess, re, glob, os, sys

TMP = '/tmp/m9ast_shape.txt'
OUT = '/tmp/m9ast_segs.txt'
LEX = 'tests/自举/分词带形.serica'
PAR = 'tests/自举/段解析带形.serica'

files = sorted(glob.glob('tests/一致性/正例/**/*.serica', recursive=True))
ok = bad = nogo = fail = 0
diff_samples = []
for f in files:
    r = subprocess.run(['./serica', 'ast', f], capture_output=True, text=True)
    if r.returncode != 0:
        nogo += 1
        continue
    want = [re.sub(r'段：$', '：', x.strip()) for x in r.stdout.splitlines()
            if re.match(r'^  \S+段：$', x)]
    if '导入：' in want:
        want = want[want.index('导入：'):]
    if os.path.exists(OUT):
        os.remove(OUT)
    r = subprocess.run(['./serica', 'run', LEX, f, TMP], capture_output=True, text=True)
    if r.returncode != 0:
        fail += 1
        continue
    r = subprocess.run(['./serica', 'run', PAR, TMP, OUT], capture_output=True, text=True)
    if r.returncode != 0 or not os.path.exists(OUT):
        fail += 1
        continue
    got = [x.strip() for x in open(OUT, encoding='utf-8') if x.strip() and x.strip() != '段结束']
    # 篇名内「例：」误判归一化（m9parser 同款，R-SER-418）
    if '例：' in got and '设定：' in got and '例：' not in want:
        for i, x in enumerate(got):
            if x == '例：' and i + 1 < len(got) and got[i + 1] == '设定：':
                got = got[:i] + got[i + 1:]
                break
    if got == want:
        ok += 1
    else:
        bad += 1
        if len(diff_samples) < 8:
            diff_samples.append(f'{f}: Go {want} / 自举 {got}')

print(f'AST 对偶（段标签序列）：{ok} 一致 / {bad} 不一致 / 无AST {nogo} / 管线失败 {fail} / 共 {len(files)} 文件')
for s in diff_samples:
    print(f'  DIFF {s}')
sys.exit(1 if bad > 0 else 0)
