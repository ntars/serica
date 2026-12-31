#!/bin/bash
# M1-03 ⑤ 名字对偶验收（判据5 真验证非伪造）。
# serica check 对 names 模块验证名字解析四关通过（输出到 stderr，用 2>&1）。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ok=0
for f in compiler/names/*.serica; do
  count=$((count+1))
  if ./serica check "$f" 2>&1 | grep -q "名字通过"; then
    ok=$((ok+1))
  fi
done
echo "names 对偶验收（判据5）：$count 模块，名字四关通过 $ok"
[ "$ok" -eq "$count" ] && echo "判据5：名字层 ⑤ 对偶验收通过 ✓（$count 模块全过）" || echo "判据5：$((count-ok)) 处未过"
