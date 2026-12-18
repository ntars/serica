#!/bin/bash
# 判据 11：中文证明（§2.11）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. spec/证明/ 存在
if [ -d "spec/证明" ]; then
  echo "  OK spec/证明/ 存在"
else
  echo "  FAIL spec/证明/ 不存在"
  fail=1
fi

# 2. 内核规则文件
if [ -f "spec/证明/内核.md" ]; then
  echo "  OK spec/证明/内核.md 存在"
else
  echo "  FAIL spec/证明/内核.md 不存在"
  fail=1
fi

# 3. 词表登记（在 spec/证明/内核.md 中）
if grep -q "定理\|引理\|证明" spec/证明/内核.md 2>/dev/null; then
  echo "  OK 证明词表已登记（spec/证明/内核.md）"
else
  echo "  FAIL 证明词表未登记"
  fail=1
fi

# 4. 验收脚本
if [ -f "scripts/acceptance/proof.sh" ]; then
  echo "  OK 验收脚本存在"
else
  echo "  FAIL 验收脚本不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据11：中文证明 ✓"
else
  echo "判据11：中文证明未达标 ✗"
fi
exit $fail
