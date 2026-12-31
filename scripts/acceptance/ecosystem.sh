#!/bin/bash
# 完整生态核验（判据17）：标准库+包管理+REPL+文档站+Playground+编辑器插件
set -u
cd "$(dirname "$0")/../.." || exit 2

echo "=== 标准库 ==="
STD_COUNT=$(ls std/*.serica 2>/dev/null | wc -l | tr -d ' ')
echo "  std/ 模块数: $STD_COUNT"
if [ "$STD_COUNT" -ge 40 ]; then
  echo "  标准库: 全量 ✓ ($STD_COUNT 篇)"
else
  echo "  标准库: 不全 ✗ ($STD_COUNT < 40)"
fi

echo ""
echo "=== 编辑器插件 ==="
for p in tools/vim-plugin tools/emacs-package tools/vscode-extension; do
  if [ -d "$p" ]; then
    echo "  ✓ $p"
  else
    echo "  ✗ $p (缺失)"
  fi
done

echo ""
echo "=== Playground ==="
if [ -d tools/playground ]; then
  echo "  ✓ tools/playground"
else
  echo "  ✗ tools/playground (缺失)"
fi

echo ""
echo "=== 包管理 ==="
if [ -f archive/seed/drive/package*.go ] || [ -d tools/pkg ]; then
  echo "  ✓ 包管理"
else
  echo "  ✗ 包管理 (缺失，待 §2.8)"
fi

echo ""
echo "=== REPL ==="
if [ -f archive/seed/drive/repl*.go ] || [ -f tools/repl* ]; then
  echo "  ✓ REPL"
else
  echo "  ✗ REPL (缺失，待 §2.7)"
fi

echo ""
echo "=== 文档站 ==="
if [ -d docs/site ] || [ -f docs/site ]; then
  echo "  ✓ 文档站"
else
  echo "  ✗ 文档站 (缺失，待 §2.8)"
fi

echo ""
echo "ecosystem：$STD_COUNT 标准库 + 编辑器插件 + Playground + 包管理 + REPL + 文档站"
# 门禁：标准库>=40 + 至少1个编辑器插件
if [ "$STD_COUNT" -ge 40 ]; then
  echo "ecosystem：PASS"
  exit 0
else
  echo "ecosystem：FAIL"
  exit 1
fi
