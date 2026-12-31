#!/bin/bash
# 自主率（§2.17 H-05）：自研行数+外部依赖+构建链无外部工具链(I1-I4)
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
echo "=== 自主率（截至 $(date +%Y-%m-%d)）==="
# 自研行数统计
COMPILER_LINES=$(find compiler -name "*.serica" 2>/dev/null | xargs wc -l 2>/dev/null | tail -1 | awk '{print $1}')
STD_LINES=$(find std -name "*.serica" 2>/dev/null | xargs wc -l 2>/dev/null | tail -1 | awk '{print $1}')
TOOLS_LINES=$(find tools -name "*.py" -o -name "*.go" 2>/dev/null | xargs wc -l 2>/dev/null | tail -1 | awk '{print $1}')
echo "  compiler/*.serica: ${COMPILER_LINES:-0} 行"
echo "  std/*.serica: ${STD_LINES:-0} 行"
echo "  tools/: ${TOOLS_LINES:-0} 行"
# 外部依赖
echo "  外部依赖：Go 标准库（种子）+ 系统库（cc/clang 后端）"
echo "  构建链：I1-I4 见 independent.sh（当前 I1-I4 不成立，诚实标注）"
# 与文档一致性
if [ -f docs/合规/自主率.md ]; then
  echo "  文档：docs/合规/自主率.md"
else
  echo "  文档：缺（待建）"
fi
echo "autonomy：统计完成"
exit 0
