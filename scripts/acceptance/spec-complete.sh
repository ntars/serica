#!/bin/bash
# 判据 12：语言规格完整（§2.13 十二类）
# 检查 spec/ 下十二类规格条目均有正文（非空、>50 字）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 十二类规格条目（§2.13）
declare -a CHAPTERS=(
  "spec/语义/浮点.md"
  "spec/语义/求值顺序.md"
  "spec/语义/文本模型.md"
  "spec/语义/整数.md"
  "spec/语法/字面量.md"
  "spec/语法/函数.md"
  "spec/语义/抽象.md"
  "spec/语法/注解.md"
  "spec/语义/unsafe.md"
  "spec/演进.md"
  "docs/取舍.md"
  "spec/语义/运行时健壮性.md"
)

for f in "${CHAPTERS[@]}"; do
  if [ -f "$f" ]; then
    size=$(wc -c < "$f" | tr -d ' ')
    if [ "$size" -gt 50 ]; then
      echo "  OK $f ($size 字符)"
    else
      echo "  FAIL $f 过短 ($size 字符 ≤ 50)"
      fail=1
    fi
  else
    echo "  FAIL $f 不存在"
    fail=1
  fi
done

if [ $fail -eq 0 ]; then
  echo "判据12：12 类规格条目全有正文 ✓"
else
  echo "判据12：存在缺失/过短条目 ✗"
fi
exit $fail
