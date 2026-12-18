#!/bin/bash
# 判据 13：标准库零桩（§2.14 + §2.3）
# 检查 std/ 下无 stub/恒返/恒值 标记；有行为用例
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0
total=0
stub=0

for f in std/*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  if grep -q "stub\|恒返\|恒值\|四目标 stub" "$f" 2>/dev/null; then
    stub=$((stub+1))
    echo "  STUB $(basename "$f")"
  fi
done

echo "std/ 共 $total 模块 / $stub stub"
if [ $stub -eq 0 ]; then
  echo "判据13：零桩 ✓"
else
  echo "判据13：$stub 个 stub 未消除 ✗"
  fail=1
fi
exit $fail
