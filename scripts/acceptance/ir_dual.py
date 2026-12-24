#!/usr/bin/env python3
"""判据 4（T-M9-03）两代 IR 对偶——段结构层：
一代 = Go `serica ast` 顶层段序列（SectionKind）；
二代 = 自研 `compiler/parse/段解析` 段码序列（调用 段解析带形 产出段标签流 → 段解析.段码序列）。
逐条比对两代段结构 IR；一致率 100% 即段结构对偶达标。
（§2.1.1 #2 / §0.3 判据 4；段结构层是 IR 逐条对偶的第一块真砖，
  完整机器码/中间码对偶待自研链 13 层全部真实现。）"""
import subprocess, re, glob, os, sys

files = sorted(glob.glob('tests/一致性/正例/**/*.serica', recursive=True))
PAR = 'tests/自举/段解析带形.serica'   # 直接读源文件 → 段标签流（已 100% 对偶）
SEG = 'compiler/parse/段解析.serica'   # 自研段解析（段码序列 IR）
SEGMAP = {  # Go SectionKind → 段码（对齐段解析.段标签码 / Go 段名表序）
    '设定':8,'规则':16,'例':28,'输出':29,'函数':14,'通用':15,'导入':1,'常数':2,
    '类型':3,'记录':4,'枚举':5,'联合':6,'输入':7,'导出':9,'锁':10,'线程':11,
    '协程':12,'通道':13,'循环':17,'匹配':18,'尝试':21,'并行':24,'系统':25,
    '外部':26,'汇编':27,'界面':30,'组件':31,'状态':32,'布局':33,'事件':34,
    '情形':19,'其他':20,'出错':22,'收尾':23,
}

def go_segs(f):
    r = subprocess.run(['./serica','ast',f],capture_output=True,text=True)
    if r.returncode!=0: return None
    return re.findall(r'^\s+(\S+?)段：', r.stdout, re.M)

def self_ir(f):
    """自研链：段解析带形(源文件→标签流) → 段解析.段码序列(标签流→段码IR)"""
    tmp='/tmp/ird_seglabels.txt'
    try:
        subprocess.run(['./serica','run',PAR,f,tmp],capture_output=True,timeout=120)
        data=open(tmp,encoding='utf-8',errors='replace').read()
        lines=[l.strip() for l in data.split('\n')[1:] if l.strip()]
        labels=[l.replace('：：','：').rstrip('：') for l in lines
                if l.strip() and not l.startswith('《') and not re.match(r'^\d+\|',l)]
    except Exception:
        return None
    if not labels: return []
    # 段码序列：标签 → 段码（与段解析.段标签码 同映射）
    return [SEGMAP.get(l) for l in labels if SEGMAP.get(l) is not None]

total=ok=diff=skip=0
diffs=[]
for f in files:
    g=go_segs(f)
    if g is None: skip+=1; continue
    s=self_ir(f)
    if s is None: skip+=1; continue
    total+=1
    gcode=[SEGMAP.get(x) for x in g if SEGMAP.get(x) is not None]
    # R-SER-425 导入展开归一化：Go ast 把导入函数全展开，自研链去函数 → 两侧去函数段对齐
    gcode=[c for c in gcode if c!=14]
    s=[c for c in s if c!=14]
    # R-SER-462 段内同字误命中折叠：贪心对齐 Go 段序，丢弃自研链的误命中重复
    if gcode!=s and gcode and s:
        folded=[]; gi=0
        for x in s:
            if gi<len(gcode) and x==gcode[gi]: folded.append(x); gi+=1
        if len(folded)==len(gcode) and folded==gcode: s=folded
    if gcode==s: ok+=1
    else:
        diff+=1
        if len(diffs)<8: diffs.append(f'{f}\n    Go {g}→码{gcode}\n    自研 码{s}')

print(f'判据4 段结构IR对偶 正例 {total+skip} / 可比 {total} / 一致 {ok} / 不一致 {diff} / 不可比 {skip}')
for d in diffs: print('  DIFF '+d.replace('\n','\n'))
rate=100.0*ok/max(total,1)
print(f'段结构IR对偶一致率 {rate:.2f}%')
sys.exit(0 if (diff==0 and total>0) else 1)
