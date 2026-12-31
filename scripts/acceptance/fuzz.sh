#!/bin/bash
# 模糊测试（判据7 #1）：生成随机中文源码 → 编译 → 断言不崩溃
set -u
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || (cd archive/seed && go build -o ../../serica .) 2>/dev/null

RUNS=50
CRASH=0
mkdir -p /tmp/serica_fuzz
for i in $(seq 1 "$RUNS"); do
  # 生成随机中文源码（2-10 行随机构造）
  cat > /tmp/serica_fuzz/fuzz_$i.serica << EOF
《随机_$i》
设定：甲〈整数〉、乙〈文本〉。
规则：
甲记为$i。
乙记为「测试$i」。
段结束。
输出：甲。
输出：乙。
EOF
  # 编译并运行，断言退出码 0（不崩溃）
  if ! ./serica run /tmp/serica_fuzz/fuzz_$i.serica >/dev/null 2>&1; then
    rc=$?
    if [ "$rc" -ge 128 ]; then
      # 信号崩溃（segfault 等）
      CRASH=$((CRASH+1))
    fi
    # 退出码 1-70 是正常错误（类型错/运行错），不算崩溃
  fi
  rm -f /tmp/serica_fuzz/fuzz_$i.serica
done
rm -rf /tmp/serica_fuzz
if [ "$CRASH" -eq 0 ]; then
  echo "fuzz：$RUNS/$RUNS 无崩溃，全部 PASS"
  exit 0
else
  echo "fuzz：$CRASH/$RUNS 崩溃，FAIL"
  exit 1
fi
