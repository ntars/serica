#!/bin/bash
# 覆盖率门禁（判据7 #3）：Go 种子测试覆盖率
set -u
cd "$(dirname "$0")/../.." || exit 2
[ -d archive/seed ] || { echo "coverage：缺 archive/seed"; exit 1; }
cd archive/seed
# 跑所有测试并收集覆盖率
COVER=/tmp/serica_cover.out
go test -coverprofile="$COVER" ./... 2>&1 | tail -5
# 提取覆盖率百分比
PCT=$(go tool cover -func="$COVER" 2>/dev/null | grep "^total:" | awk '{print $3}' | tr -d '%')
if [ -z "$PCT" ]; then
  echo "coverage：无法提取覆盖率"
  exit 1
fi
echo "coverage：Go 种子测试覆盖率 ${PCT}%"
# 门禁：覆盖率 >= 60%（生产级质量基线）
INT_PCT=${PCT%.*}
if [ "${INT_PCT:-0}" -ge 60 ]; then
  echo "coverage：${PCT}% >= 60% 门禁 PASS"
  exit 0
else
  echo "coverage：${PCT}% < 60% 门禁 FAIL"
  exit 1
fi
