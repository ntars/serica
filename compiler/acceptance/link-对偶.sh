#!/bin/bash
# M1-10 ⑤ 链接器+汇编器对偶验收（判据5 真验证非伪造）。
# serica check 对 link+asm 模块验证链接/汇编四关全过（输出到 stderr，用 2>&1）。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ok=0
for f in compiler/link/*.serica compiler/asm/*.serica; do
  count=$((count+1))
  if ./serica check "$f" 2>&1 | grep -q "语义通过"; then
    ok=$((ok+1))
  fi
done
echo "link+asm 对偶验收（判据5）：$count 模块，链接/汇编四关通过 $ok"
[ "$ok" -eq "$count" ] && echo "判据5：链接+汇编层 ⑤ 对偶验收通过 ✓（$count 模块全过）" || echo "判据5：$((count-ok)) 处未过"
