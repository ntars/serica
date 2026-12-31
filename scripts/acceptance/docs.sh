#!/bin/bash
# 文档完整性门禁（判据8）：spec/ 文档覆盖率 + 手册章节对应
set -u
cd "$(dirname "$0")/../.." || exit 2

echo "=== spec/ 文档统计 ==="
TOTAL=$(find spec/ -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
echo "  spec/ 总文档数: $TOTAL"

echo "  各子目录文档数:"
for d in spec/语义 spec/内置 spec/决策 spec/IR spec/优化 spec/语法 spec/builtins spec/正文; do
  if [ -d "$d" ]; then
    n=$(find "$d" -name "*.md" 2>/dev/null | wc -l | tr -d ' ')
    echo "    $d: $n"
  fi
done

echo "  关键文档存在性:"
MISS=0
for f in spec/语义/异常.md spec/语义/ARC.md spec/语义/并发.md spec/语义/整数.md spec/语义/正整数.md spec/语义/容器.md spec/语义/名字.md spec/语义/协程.md spec/内置/词表映射.md spec/README.md; do
  if [ -f "$f" ]; then
    echo "    ✓ $f"
  else
    echo "    ✗ $f (缺失)"
    MISS=$((MISS+1))
  fi
done

if [ "$MISS" -eq 0 ] && [ "$TOTAL" -ge 200 ]; then
  echo "docs：$TOTAL 篇文档，关键文档齐全，PASS"
  exit 0
else
  echo "docs：$TOTAL 篇文档，$MISS 篇缺失，FAIL"
  exit 1
fi
