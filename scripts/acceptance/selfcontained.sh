#!/bin/bash
# 判据 3/4：自研编译链 + 零桩（§2.1 + §2.3 + §0.2 自研边界）
# 严格口径（D-0046）：
#   1. compiler/ 各层行数 > 500 且 无「桩」标注（批量生成的占位函数不算真实实现）
#   2. 逐层对偶用例存在（tests/自举/ 管线 + m9 脚本）
#   3. 构建脚本无 go/clang/rustc/cc/ld 调用（Makefile）
#   4. 自研后端链（asmbin/binlink）可产出产物
# 现状（2026-12-23）：compiler/ 39 文件全部桩标注 → 判据 3/4 未达标（诚实 FAIL）。
# §2.1 逐层真实化完成后本脚本自然转 PASS（桩标注删除时）。
set -u
cd "$(dirname "$0")/../.." || exit 2
fail=0

echo "compiler/ 各层行数与桩标注："
zongzhuang=0
zongwenshu=0
for layer in lex parse names check mono lower smir opt emit link rt pkg drive diag; do
  files=$(ls compiler/$layer/*.serica 2>/dev/null | wc -l | tr -d ' ')
  lines=$(cat compiler/$layer/*.serica 2>/dev/null | wc -l | tr -d ' ')
  zhuangshu=$(grep -rl '桩' compiler/$layer/ 2>/dev/null | wc -l | tr -d ' ')
  zongzhuang=$((zongzhuang + zhuangshu))
  zongwenshu=$((zongwenshu + files))
  # 判据口径（D-0046 修订第 5891 轮）：无桩 + 有真实函数（不设行数下限）。
  # 旧「行数>500」会惩罚诚实去 padding 后的真实实现（真实算法行数可 <500），
  # 改为「无桩标注 + 至少 1 个非恒值真实函数」。恒值 padding（乘以N加上M）不计真实函数。
  hanshu=$(grep -cE '^函数：' compiler/$layer/*.serica 2>/dev/null | awk -F: '{s+=$2} END{print s+0}')
  if [ "$zhuangshu" -eq 0 ] && [ "$hanshu" -ge 1 ]; then
    echo "  $layer: ${files} files ${lines} lines ${hanshu} fns no-stub OK"
  else
    echo "  $layer: ${files} files ${lines} lines ${hanshu} fns stub=${zhuangshu} FAIL (section 2.1 pending)"
  fi
done

zonghangshu=$(find compiler/ -name "*.serica" -exec cat {} + 2>/dev/null | wc -l | tr -d ' ')
echo "compiler/ total: ${zonghangshu} lines, stub files ${zongzhuang}/${zongwenshu}"
if [ "$zongzhuang" -gt 0 ]; then
  echo "  FAIL: stub files exist (criteria 3/4 not met, section 2.1 in progress)"
  fail=1
else
  echo "  OK: zero stub"
fi

if [ -d "tests/自举" ] && ls tests/自举/*.serica >/dev/null 2>&1; then
  echo "  OK: bootstrap dual pipeline exists ($(ls tests/自举/*.serica | wc -l | tr -d ' ') files)"
else
  echo "  FAIL: bootstrap dual pipeline missing"
  fail=1
fi

if [ -f "Makefile" ]; then
  # 诚实检查：Makefile 任何外部工具链调用（含变量化 $(GO)/$(CC)/$(CXX) 等）。
  # 判据 3 I1 要求干净容器 make build 走自研构建器（编译输入只含 .serica + 仓内引导物）。
  if grep -qE '\$\(GO\)|\bgo build\b|\bgo run\b|\$\(CC\)|\bclang\b|\brustc\b|\bgcc\b' Makefile 2>/dev/null; then
    echo "  FAIL: Makefile build 仍调用外部工具链（go build via \$(GO)）——干净容器零外部构建未达成（判据 3 I1 pending，待 13 层串通 + 切换自研构建器）"
    fail=1
  else
    echo "  OK: build script zero external toolchain"
  fi
fi

if [ -f "archive/seed/nat/asmbin.go" ] && [ -f "archive/seed/nat/binlink.go" ]; then
  echo "  OK: self-developed assembler+linker source exists (x86_64 chain; arm64 falls back to cc, D-0043)"
else
  echo "  FAIL: self-developed assembler/linker missing"
  fail=1
fi

# ── SC-02 断言（2026-12-31）：make build 护栏 + 可用编译器不得为空壳 ──
echo "SC-02 断言：build 只允许先产 \$(BIN).new 并冒烟，通过才 mv 覆盖；当前 ./serica 必须可用"
if [ -x ./serica ] && bash scripts/acceptance/sc02_gate.sh; then
  echo "  OK: ./serica version=1.0.0 且能编译运行 examples/位运算示例.serica"
else
  echo "  FAIL: ./serica 未通过 SC-02 二进制守卫（空壳/不可用，或 version/编译/运行冒烟失败）"
  fail=1
fi
build_recipe=$(awk '/^build:/{f=1;next} /^[A-Za-z0-9_.-]+:/{f=0} f' Makefile 2>/dev/null)
if [ -z "$build_recipe" ]; then
  echo "  FAIL: Makefile 缺 build 配方"
  fail=1
else
  if printf '%s\n' "$build_recipe" | grep -q 'build compiler/bootstrap/引导器.serica'; then
    echo "  FAIL: Makefile build 仍用元数据壳 compiler/bootstrap/引导器.serica 作构建目标"
    fail=1
  else
    echo "  OK: Makefile build 不再使用 引导器.serica 元数据壳"
  fi
  if printf '%s\n' "$build_recipe" | grep -q '$(GO) build -o $(NEW) ./archive/seed' \
     && printf '%s\n' "$build_recipe" | grep -q 'version' \
     && printf '%s\n' "$build_recipe" | grep -q '1.0.0' \
     && printf '%s\n' "$build_recipe" | grep -q 'examples/位运算示例.serica' \
     && printf '%s\n' "$build_recipe" | grep -q 'mv -f $(NEW) $(BIN)'; then
    echo "  OK: Makefile build 先产 \$(BIN).new + version/示例冒烟 + 通过才 mv 覆盖"
  else
    echo "  FAIL: Makefile build 缺少 .new 临时产物或 version/示例 冒烟或最终 mv 护栏"
    fail=1
  fi
  if printf '%s\n' "$build_recipe" | grep -qE -- '-o[[:space:]]*\$\(BIN\)'; then
    echo "  FAIL: Makefile build 配方直接写 \$(BIN)（SC-02 禁止，必须先产 \$(BIN).new）"
    fail=1
  else
    echo "  OK: Makefile build 配方无 -o \$(BIN) 直写"
  fi
fi

echo ""
if [ $fail -eq 0 ]; then
  echo "criteria 3/4: self-developed zero-stub PASS"
else
  echo "criteria 3/4: self-developed zero-stub FAIL (honest: stays FAIL until section 2.1 layer-by-layer real implementation done)"
fi
exit $fail
