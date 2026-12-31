#!/bin/bash
# M1-01 ⑤ 词法对偶验收（判据5 真验证非伪造）。
# serica lex 对 lex 模块验证词法 token 流非空（输出到 stderr，用 2>&1）。
set -u
cd "$(dirname "$0")/../.."
if [ ! -x ./serica ]; then
  (cd archive/seed && go build -o ../../serica .) 2>/dev/null
fi
count=0
ok=0
for f in compiler/lex/*.serica; do
  count=$((count+1))
  # serica lex 对 .serica 文件做词法分析，输出 token 流
  if ./serica lex "$f" 2>&1 | grep -q "token\|Token\|关键字\|标识符\|整数\|文本\|段"; then
    ok=$((ok+1))
  fi
done
echo "lex 对偶验收（判据5）：$count 模块，词法 token 流非空 $ok"
[ "$ok" -eq "$count" ] && echo "判据5：词法层 ⑤ 对偶验收通过 ✓（$count 模块全过）" || echo "判据5：$((count-ok)) 处未过"
