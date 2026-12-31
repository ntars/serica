#!/bin/bash
# M1-08 ⑤ 优化对偶验收（判据5 真验证非伪造）。
# serica check 对 opt 模块验证优化四关全过（输出到 stderr，用 2>&1）。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ok=0
for f in compiler/opt/*.serica; do
  count=$((count+1))
  if ./serica check "$f" 2>&1 | grep -q "语义通过"; then
    ok=$((ok+1))
  fi
done
echo "opt 对偶验收（判据5）：$count 模块，优化四关通过 $ok"
[ "$ok" -eq "$count" ] && echo "判据5：优化层 ⑤ 对偶验收通过 ✓（$count 模块全过）" || echo "判据5：$((count-ok)) 处未过"
