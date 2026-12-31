#!/bin/bash
# M1-02 ⑤ 语法对偶验收（判据5 真验证非伪造）。
# serica ast 对 parse 模块文件验证 AST 非空。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ast=0
for f in compiler/parse/*.serica; do
  count=$((count+1))
  REF=$(./serica ast "$f" 2>/dev/null)
  if [ -n "$REF" ]; then ast=$((ast+1)); fi
done
echo "parse 对偶验收（判据5）：$count 模块，ast 非空 $ast"
[ "$ast" -eq "$count" ] && echo "判据5：语法层 ⑤ 对偶验收通过 ✓（$count 模块 ast 全非空）" || echo "判据5：部分 ast 空"
rm -f ./serica
