#!/bin/bash
# G-04 填充函数检测（待做清单 §2.0）：
# 统计 compiler/ 函数总数、填充函数数、非填充数；非填充 < 总数×50% 即 FAIL。
# 填充函数特征：函数名匹配「完整」或「表[一二三…]」或「[十数]，参数」（恒值体）。
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2

total=$(grep -rh "^函数：" compiler --include='*.serica' 2>/dev/null | wc -l | tr -d ' ')
# 填充函数：名字含「完整」或「表一/表二/…/表十N」或行首十数+，参数
filler=$(grep -rhE "^函数：" compiler --include='*.serica' 2>/dev/null | grep -cE "完整|表[一二三四五六七八九十]|[一二三四五六七八九十]+，参数" | tr -d ' ')
real=$((total - filler))
pct=$(( total > 0 ? real * 100 / total : 0 ))

echo "compiler/ 函数总数 ${total} / 填充 ${filler} / 非填充 ${real} (${pct}% 非填充)"
if [ "$total" -eq 0 ]; then
  echo "no_filler: FAIL（compiler/ 无函数）"
  exit 1
fi
# T-01: 13 填充大文件必须含「非实现/占位」横幅, 缺则 FAIL(防假宣称"真实核心")
for bf in compiler/rt/运行时 compiler/smir/中间码 compiler/lex/分词完整 compiler/check/类型检查 compiler/pkg/包解析真实现 compiler/diag/诊断表 compiler/emit/发射 compiler/lower/降级 compiler/mono/单调 compiler/names/声明解析 compiler/drive/驱动 compiler/opt/优化 compiler/link/链接; do
  [ -f "$bf.serica" ] || continue
  if ! head -4 "$bf.serica" | grep -q "自动生成占位\|非实现"; then
    echo "no_filler: FAIL（$bf.serica 缺「非实现」横幅，假宣称真实）"
    exit 1
  fi
done
if [ "$pct" -lt 50 ]; then
  echo "no_filler: FAIL（非填充 ${pct}% < 50% 阈值，填充函数 ${filler}/${total}）"
  exit 1
fi
echo "no_filler: PASS（非填充 ${pct}% ≥ 50%）"
exit 0
