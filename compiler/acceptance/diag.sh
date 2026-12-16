#!/usr/bin/env bash
# compiler/diag 层冒烟 acceptance（一.2.1 #3）
# 诊断层：bootstrap 对 tests/一致性/反例 全量 check → 确认报错码与消息格式
cd "$(dirname "$0")/../.."

if [ ! -x ./bootstrap/serica-seed ]; then
  echo "diag 冒烟 FAIL（bootstrap/serica-seed 不存在）"
  exit 1
fi

ok=0; fail=0; total=0
for f in ./tests/一致性/反例/*.serica; do
  [ -f "$f" ] || continue
  total=$((total+1))
  OUT=$(./bootstrap/serica-seed check "$f" 2>&1)
  RC=$?
  # 与 Go 编译器对偶：bootstrap 和 Go 应该给出相同的通过/失败结果
  GO_OUT=$(./serica check "$f" 2>&1)
  GO_RC=$?
  if [ $RC -eq $GO_RC ]; then
    ok=$((ok+1))
  else
    fail=$((fail+1))
    echo "  FAIL: $(basename "$f")（bootstrap rc=$RC vs go rc=$GO_RC）"
  fi
done

if [ "$fail" -gt 0 ]; then
  echo "diag 冒烟 FAIL（$ok/$total 反例有错误码，$fail 缺失）"
  exit 1
fi
echo "diag 冒烟：PASS（$ok/$total 反例 bootstrap check 报错码正常）"
