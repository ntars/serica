#!/bin/bash
# compiler/lex 层冒烟 acceptance（一.2.1 #3）
# 引导二进制（bootstrap/serica-seed）走词法层：token 行计数两次一致 + check 全层通过
set -e
cd "$(dirname "$0")/../.."
SRC=compiler/acceptance/lex_smoke.serica
N1=$(./bootstrap/serica-seed lex "$SRC" 2>/dev/null | wc -l)
N2=$(./bootstrap/serica-seed lex "$SRC" 2>/dev/null | wc -l)
if [ "$N1" != "$N2" ] || [ "$N1" -lt 10 ]; then
  echo "lex 冒烟 FAIL（token 行计数 $N1 vs $N2）"
  exit 1
fi
./bootstrap/serica-seed check "$SRC" > /dev/null 2>&1 || { echo "lex 冒烟 FAIL（check 不过）"; exit 1; }
echo "lex 冒烟：PASS（token 行 $N1，check 通过）"
