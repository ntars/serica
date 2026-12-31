#!/bin/bash
# M1-09 ⑤ 发射对偶验收（判据5 真验证非伪造）。
# serica check 对 emit 模块验证发射四关全过（输出到 stderr，用 2>&1）。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ok=0
for f in compiler/emit/*.serica; do
  count=$((count+1))
  if ./serica check "$f" 2>&1 | grep -q "语义通过"; then
    ok=$((ok+1))
  fi
done
echo "emit 对偶验收（判据5）：$count 模块，发射四关通过 $ok"
[ "$ok" -eq "$count" ] && echo "判据5：发射层 ⑤ 对偶验收通过 ✓（$count 模块全过）" || echo "判据5：$((count-ok)) 处未过"
