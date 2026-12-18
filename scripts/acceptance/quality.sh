#!/bin/bash
# 判据 14：质量与安全（§2.15）
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

# 1. fuzz 目录
if [ -d "fuzz" ] || [ -f "scripts/acceptance/fuzz.sh" ]; then
  echo "  OK fuzz 框架存在"
else
  echo "  FAIL fuzz 框架不存在"
  fail=1
fi

# 2. 性能基线
if [ -f "docs/perf-baseline.md" ]; then
  echo "  OK 性能基线文档存在"
else
  echo "  FAIL 性能基线文档不存在"
  fail=1
fi

# 3. 可复现构建
if [ -f "scripts/acceptance/reproducible.sh" ]; then
  echo "  OK 可复现构建脚本存在"
else
  echo "  FAIL 可复现构建脚本不存在"
  fail=1
fi

# 4. SBOM
if [ -f "scripts/acceptance/audit.sh" ]; then
  echo "  OK 供应链审计脚本存在"
else
  echo "  FAIL 供应链审计脚本不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "判据14：质量门禁 ✓"
else
  echo "判据14：质量门禁未达标 ✗"
fi
exit $fail
