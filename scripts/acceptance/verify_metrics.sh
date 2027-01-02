#!/bin/bash
# SC-08 基线校验：对比 HEAD 工作区实测值与 docs/metrics.json。
#
# 用法：
#   bash scripts/acceptance/verify_metrics.sh
#   METRICS_JSON=/tmp/bad.json bash scripts/acceptance/verify_metrics.sh   # 用于红探针
# 退出码：0 = 全部一致；1 = 任一数字不一致 / docs/metrics.json 与 HEAD 不同步。
#
# 校验项（现场命令取得，不读旧文档）：
#   compiler_serica_files / compiler_serica_lines / compiler_placeholder_files
#   consistency_*（./serica test tests/一致性/）
#   stdlib_*（./serica test tests/标准库/）
#   selfhost_*（./serica selfhost --verify）
#   native_run_default_ok / native_run_arm64_selfdev_ok
#   external_toolchains_used / external_toolchains
set -uo pipefail
cd "$(dirname "$0")/../.." || exit 2

METRICS="${METRICS_JSON:-docs/metrics.json}"
fail=0
err() { echo "[FAIL] $*"; fail=1; }

[ -f "$METRICS" ] || { echo "缺 $METRICS"; exit 2; }
[ -x ./serica ] || { echo "缺 ./serica（唯一可用编译器，禁止被空壳覆盖）"; exit 2; }

# ── 1. 与 HEAD 同步（仅默认路径检查）──
if [ "$METRICS" = "docs/metrics.json" ]; then
  if ! git diff --quiet HEAD -- docs/metrics.json 2>/dev/null; then
    err "docs/metrics.json 与 HEAD 不一致（先提交再校验）"
  fi
  dirty=$(git status --porcelain -- compiler tests docs/metrics.json 2>/dev/null | head -5)
  if [ -n "$dirty" ]; then
    err "compiler/tests/docs/metrics.json 工作区与 HEAD 不一致，metrics 数字无法对应 HEAD："
    printf '%s\n' "$dirty" | sed 's/^/    /'
  fi
fi

# ── 2. compiler 文件数/行数/占位字样文件数 ──
compiler_files=$(find compiler -name '*.serica' | wc -l | tr -d ' ')
compiler_lines=$(find compiler -name '*.serica' -exec cat {} + | wc -l | tr -d ' ')
placeholder_files=$(grep -rlE '占位|桩|padding' compiler --include='*.serica' 2>/dev/null | wc -l | tr -d ' ')

# ── 3. 一致性 ──
cons_out=$(./serica test tests/一致性/ 2>&1 || true)
cons_line=$(printf '%s\n' "$cons_out" | grep -E '^通过 [0-9]+ / 运行 [0-9]+' | tail -1)
cons_pass=$(printf '%s' "$cons_line" | sed -E 's/^通过 ([0-9]+) \/ 运行 ([0-9]+).*/\1/')
cons_total=$(printf '%s' "$cons_line" | sed -E 's/^通过 ([0-9]+) \/ 运行 ([0-9]+).*/\2/')
cons_failed=$(printf '%s' "$cons_line" | sed -E 's/.*失败 ([0-9]+).*/\1/')
if [ -z "$cons_pass" ] || [ ! "$cons_pass" -ge 0 ] 2>/dev/null; then
  err "无法从 ./serica test tests/一致性/ 抽取通过/运行数：$cons_line"
  cons_pass=${cons_pass:-0}; cons_total=${cons_total:-0}; cons_failed=${cons_failed:-0}
fi

# ── 4. 标准库 ──
std_out=$(./serica test tests/标准库/ 2>&1 || true)
std_line=$(printf '%s\n' "$std_out" | grep -E '^通过 [0-9]+ / 运行 [0-9]+' | tail -1)
std_pass=$(printf '%s' "$std_line" | sed -E 's/^通过 ([0-9]+) \/ 运行 ([0-9]+).*/\1/')
std_total=$(printf '%s' "$std_line" | sed -E 's/^通过 ([0-9]+) \/ 运行 ([0-9]+).*/\2/')
std_failed=$(printf '%s' "$std_line" | sed -E 's/.*失败 ([0-9]+).*/\1/')
if [ -z "$std_pass" ] || [ ! "$std_pass" -ge 0 ] 2>/dev/null; then
  err "无法从 ./serica test tests/标准库/ 抽取通过/运行数：$std_line"
  std_pass=${std_pass:-0}; std_total=${std_total:-0}; std_failed=${std_failed:-0}
fi

# ── 5. selfhost --verify（SC-05 口径：通过 / 跳过（数据） / 跳过（库） / 跳过（缺规则） / 失败）──
sh_out=$(./serica selfhost --verify 2>&1 || true)
sh_line=$(printf '%s\n' "$sh_out" | grep -E '^selfhost: [0-9-]+ 通过' | tail -1)
sh_pass=$(printf '%s' "$sh_line" | sed -E 's/^selfhost: (-?[0-9]+) 通过.*/\1/')
sh_skip=$(printf '%s' "$sh_line" | sed -E 's/.*跳过（缺规则）([0-9]+).*/\1/')   # SC-05：缺规则（旧口径=无规则段）
sh_skip_data=$(printf '%s' "$sh_line" | sed -E 's/.*跳过（数据）([0-9]+).*/\1/')
sh_skip_lib=$(printf '%s' "$sh_line" | sed -E 's/.*跳过（库）([0-9]+).*/\1/')
sh_fail=$(printf '%s' "$sh_line" | sed -E 's/.*\/ ([0-9]+) 失败.*/\1/')
sh_total=$(printf '%s' "$sh_line" | sed -E 's/.*共 ([0-9]+) 个文件.*/\1/')
if [ -z "$sh_pass" ] || [ ! "$sh_pass" -ge 0 ] 2>/dev/null; then
  err "无法从 ./serica selfhost --verify 抽取计数：$sh_line"
  sh_pass=${sh_pass:-0}; sh_skip=${sh_skip:-0}; sh_skip_data=${sh_skip_data:-0}; sh_skip_lib=${sh_skip_lib:-0}; sh_fail=${sh_fail:-0}; sh_total=${sh_total:-0}
fi

# ── 6. 运行路径（arm64 主机默认自研 arm64 链；外部 clang 仅降级）──
run_out=$(./serica run examples/位运算示例.serica 2>/dev/null); run_rc=$?
if [ "$run_rc" -eq 0 ] && printf '%s\n' "$run_out" | grep -qx '1' \
   && printf '%s\n' "$run_out" | grep -qx '7' \
   && printf '%s\n' "$run_out" | grep -qx '6'; then
  # 检查 stderr 是否走了自研链（含「自研」字样）
  if ./serica run examples/位运算示例.serica 2>&1 >/dev/null | grep -q '自研'; then
    native_default=true  # 自研 arm64 链
  else
    native_default=false  # 外部 clang
  fi
else
  native_default=false
fi
./serica run examples/位运算示例.serica --target arm64 >/dev/null 2>&1; arm_rc=$?
if [ "$arm_rc" -eq 0 ]; then native_arm64=true; else native_arm64=false; fi

# ── 7. 外部工具链依赖（按源码中的实际外部命令调用判定）──
ext=()
if command -v go >/dev/null 2>&1 && grep -q 'go工具' archive/seed/main.go 2>/dev/null; then ext+=("go"); fi
if grep -q 'clang' archive/seed/main.go 2>/dev/null; then ext+=("clang"); fi
if grep -q 'rustc' archive/seed/main.go 2>/dev/null; then ext+=("rustc"); fi
if grep -q 'exec.Command(cc' archive/seed/main.go archive/seed/nat/link.go 2>/dev/null; then ext+=("cc"); fi
if grep -q 'exec.Command("codesign"' archive/seed/nat/arm64link.go 2>/dev/null; then ext+=("codesign"); fi
if [ "${#ext[@]}" -gt 0 ]; then ext_used=true; else ext_used=false; fi

# ── 7b. 判据 3/4 严格口径 + 默认/自研运行结论（SC-07）──
if bash scripts/acceptance/criteria34_strict.sh >/tmp/verify_metrics_c34.$$ 2>&1; then
  c34=PASS
else
  c34=FAIL
fi
rm -f /tmp/verify_metrics_c34.$$
if [ "$native_default" = "true" ]; then native_default_s="PASS_ARM64_SELFDEV"; else native_default_s="FAIL"; fi
if [ "$native_arm64" = "true" ]; then native_selfdev_s="PASS"; else native_selfdev_s="FAIL"; fi
if [ "$c34" = "PASS" ]; then criteria_reason="自研链产物可运行 + 零外部工具链 + 零桩"; else criteria_reason="自研 arm64 链产物不可运行（build 81920 字节、run rc=137）；Makefile build 仍调外部 go；compiler 28 文件含占位/桩/padding 字样"; fi
if [ "$c34" = "PASS" ] && [ "$cons_failed" -eq 0 ] && [ "$std_failed" -eq 0 ]; then final_s=PASS; else final_s=FAIL; fi

# ── 8. 对比 docs/metrics.json ──
CATS=$(IFS=,; echo "${ext[*]}")
export METRICS compiler_files compiler_lines placeholder_files \
  cons_pass cons_total cons_failed std_pass std_total std_failed \
  sh_pass sh_skip sh_skip_data sh_skip_lib sh_fail sh_total native_default native_arm64 ext_used CATS \
  c34 native_default_s native_selfdev_s criteria_reason final_s
python3 - "$METRICS" <<'PY'
import json, os, sys
path = sys.argv[1]
try:
    m = json.load(open(path, encoding='utf-8'))
except Exception as e:
    print(f"[FAIL] 读取 {path} 失败：{e}")
    sys.exit(1)
expect = {
    'compiler_serica_files': int(os.environ['compiler_files']),
    'compiler_serica_lines': int(os.environ['compiler_lines']),
    'compiler_placeholder_files': int(os.environ['placeholder_files']),
    'consistency_pass': int(os.environ['cons_pass']),
    'consistency_total': int(os.environ['cons_total']),
    'consistency_failed': int(os.environ['cons_failed']),
    'stdlib_pass': int(os.environ['std_pass']),
    'stdlib_total': int(os.environ['std_total']),
    'stdlib_failed': int(os.environ['std_failed']),
    'selfhost_pass': int(os.environ['sh_pass']),
    'selfhost_skip_no_rules': int(os.environ['sh_skip']),
    'selfhost_skip_data': int(os.environ['sh_skip_data']),
    'selfhost_skip_lib': int(os.environ['sh_skip_lib']),
    'selfhost_fail': int(os.environ['sh_fail']),
    'selfhost_total': int(os.environ['sh_total']),
    'native_run_default_ok': os.environ['native_default'] == 'true',
    'native_run_arm64_selfdev_ok': os.environ['native_arm64'] == 'true',
    'native_run_default': os.environ['native_default_s'],
    'native_run_selfdev': os.environ['native_selfdev_s'],
    'external_toolchains_used': os.environ['ext_used'] == 'true',
    'criteria_3_4': os.environ['c34'],
    'criteria_3_4_reason': os.environ['criteria_reason'],
    'final_goal': os.environ['final_s'],
}
ext = [x for x in os.environ['CATS'].split(',') if x]
bad = []
for k, v in expect.items():
    if m.get(k) != v:
        bad.append(f"{k}: metrics={m.get(k)!r} 实测={v!r}")
if m.get('external_toolchains') != ext:
    bad.append(f"external_toolchains: metrics={m.get('external_toolchains')!r} 实测={ext!r}")
for k, v in expect.items():
    print(f"  {k}: {v}")
print(f"  external_toolchains: {ext}")
if bad:
    print(f"[FAIL] 实测与 {path} 不一致（{len(bad)} 项）：")
    for b in bad:
        print("    -", b)
    sys.exit(1)
print(f"[OK] {path} 与现场实测 {len(expect)+1} 项一致")
PY
py_rc=$?
[ "$py_rc" -eq 0 ] || fail=1

if [ "$fail" -eq 0 ]; then
  echo "verify_metrics: PASS（docs/metrics.json 与 HEAD 现场一致）"
  exit 0
else
  echo "verify_metrics: FAIL（见上）"
  exit 1
fi
