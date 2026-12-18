#!/bin/bash
# 发布门禁（判据 15 §2.16）
set -u
cd "$(dirname "$0")/.." || exit 2
mode="${1:-演练}"
fail=0

# 1. VERSION 文件
if [ -f "VERSION" ]; then
  ver=$(cat VERSION)
  echo "  OK VERSION=$ver"
else
  echo "  FAIL VERSION 文件不存在"
  fail=1
fi

# 2. CHANGELOG
if [ -f "CHANGELOG.md" ]; then
  echo "  OK CHANGELOG.md 存在"
else
  echo "  FAIL CHANGELOG.md 不存在"
  fail=1
fi

# 3. 三平台产物
for p in darwin linux windows; do
  if [ -f "dist/serica-$p" ]; then
    echo "  OK dist/serica-$p 存在"
  else
    echo "  FAIL dist/serica-$p 不存在"
    fail=1
  fi
done

# 4. SBOM
if [ -f "dist/SBOM.json" ]; then
  echo "  OK SBOM 存在"
else
  echo "  FAIL SBOM 不存在"
  fail=1
fi

if [ $fail -eq 0 ]; then
  echo "release：全部 PASS"
else
  echo "release：存在 FAIL"
fi
exit $fail
