#!/bin/bash
# G-03 判据 13：标准库「行为用例」而非「有没有 stub 字样」（§2.14 + §2.3）
# ① 对每个 std/<模块>.serica 要求对应 tests/标准库/<模块>_*.serica 行为用例 ≥N 条
# ② 静态检测空壳函数（函数体只一行 返回<常量/形参> 且不在白名单），有效函数比 <60% 判 FAIL
# ③ ./serica test tests/标准库/ 实跑通过
# 当前代码（2,236 行玩具）预期 FAIL（诚实）；§2.3/§2.14 完成后 PASS
set -u -o pipefail
cd "$(dirname "$0")/../.." || exit 2
[ -x ./serica ] || { echo "缺 ./serica：先 make build"; exit 2; }

fail=0
total_mod=0
no_case_mod=0
shell_ratio_sum=0
shell_ratio_n=0

# 白名单：这些函数名允许单行返回（合理简单函数）
WHITELIST='项数|长度|首项|末项|是空|存在|版本|名称|新建|构造'

for f in std/*.serica; do
  [ -f "$f" ] || continue
  total_mod=$((total_mod+1))
  mod=$(basename "$f" .serica)

  # ① 行为用例计数：tests/标准库/ 下含模块名的 .serica
  ncase=$(ls tests/标准库/*${mod}*.serica 2>/dev/null | grep -v "/${mod}.serica$" | wc -l | tr -d ' ')
  # 门槛：玩具模块（<100 行）要求 ≥6 条行为用例
  modlines=$(wc -l < "$f" | tr -d ' ')
  threshold=6
  if [ "$modlines" -ge 100 ]; then threshold=10; fi
  if [ "$ncase" -lt $threshold ]; then
    no_case_mod=$((no_case_mod+1))
    echo "  缺用例 ${mod}.serica（${modlines} 行，行为用例 ${ncase}/${threshold}）"
    fail=1
  fi

  # ② 空壳函数检测：函数体只一行「返回 <常量或形参本身>」且函数名不在白名单
  total_fn=$(grep -cE "^函数：" "$f" 2>/dev/null | head -1)
  [ -z "$total_fn" ] || [ "$total_fn" -eq 0 ] && { continue; }
  # 空壳：函数名后一行是 返回<常量/形参> 且无其他逻辑行
  shell_fn=0
  while IFS= read -r fnline; do
    fname=$(echo "$fnline" | sed -E 's/^函数：([^(，,（].*)/。\1/; s/、参数.*//; s/，参数.*//; s/。$//' | head -c 12)
    # 取函数体（函数：行到 段结束。）
    body=$(awk "/^函数：/{p=1} p&&/段结束/{p=0} p" "$f" | grep -v "^函数：" | grep -v "^段结束" | head -5)
    nonempty=$(echo "$body" | grep -cE "." || echo 0)
    # 单行 返回 且无算术/调用/控制
    if [ "$nonempty" -le 1 ] && echo "$body" | grep -qE "^返回" && ! echo "$body" | grep -qE "乘以|加上|大于|小于|等于|【|〈|如果|循环"; then
      if ! echo "$fname" | grep -qE "$WHITELIST"; then
        shell_fn=$((shell_fn+1))
      fi
    fi
  done < <(grep -E "^函数：" "$f" 2>/dev/null)
  ratio=$(( (total_fn - shell_fn) * 100 / total_fn ))
  shell_ratio_sum=$((shell_ratio_sum + ratio))
  shell_ratio_n=$((shell_ratio_n+1))
  if [ "$ratio" -lt 60 ]; then
    echo "  空壳高 ${mod}.serica（有效函数 ${ratio}% < 60%，空壳 ${shell_fn}/${total_fn}）"
    fail=1
  fi
done

# ③ 实跑行为用例
if [ -d tests/标准库 ]; then
  if timeout 120 bash scripts/acceptance/run_cases.sh tests/标准库 >/tmp/stdlib_run.$$ 2>&1; then
    echo "  行为用例实跑：$(tail -1 /tmp/stdlib_run.$$)"
  else
    echo "  行为用例实跑失败：$(grep -E 'MISMATCH|BUILD_FAIL' /tmp/stdlib_run.$$ | head -3)"
    fail=1
  fi
  rm -f /tmp/stdlib_run.$$
fi

avg_ratio=0
[ "$shell_ratio_n" -gt 0 ] && avg_ratio=$((shell_ratio_sum / shell_ratio_n))
echo ""
echo "std/ 共 ${total_mod} 模块 / 缺用例 ${no_case_mod} / 平均有效函数比 ${avg_ratio}%"
if [ $fail -eq 0 ]; then
  echo "判据13：标准库行为用例 + 空壳比 ✓"
else
  echo "判据13：标准库未达标 ✗（§2.3/§2.14 待完成；当前为诚实 FAIL）"
fi
exit $fail
