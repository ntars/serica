# Makefile — Serica（多源编译枢纽）。
#
# 构建入口与手册 §3.2 一致：只用 go 工具链。
# 旧版 Makefile 调用 cc 编译 src/main.c —— src/ 已在 M0 清空，该目标不再成立（R-SER-16 核心自研：
# 编译器实现只走 Go 种子 + 自举后的 Serica 源码）。
#
# 2026-12-18 止血（待做清单二版 §2.2 #1，第 704 轮）：
#   删除「自研链优先」分支。此前 bootstrap/serica-seed 以 `-o ./serica` 构建 24 行恒值桩
#   `compiler/drive/构建驱动.serica`，会直接把真编译器覆盖成打印 `成功码:1、层数:14` 的玩具。
#   在 §2.1 自研编译链 13 层全部真实现并过门禁之前，构建一律走 Go 种子（archive/seed）。
#   约束：任何自举尝试不得写 `-o ./serica`；`bootstrap/serica-seed build -o ./serica` 由
#   scripts/acceptance/selfcontained.sh 的 grep 门禁持续拦截。
#
# 2026-12-23 自研汇编器/链接器（§2.1.2，D-0046）：
#   build 走 Go 种子构建编译器（不变）；`make nat x86_64` 演示自研汇编+链接全链。
#   自研链接现状仅 x86_64（ELF）；arm64 等其他目标降级 cc（D-0043 环境边界）。
#   真自举闭包（判据 4）仍归 §2.1.3，未达成前 `make build` 不切换。
#
# 2026-12-31 SC-02 止血（P0，待做清单 §2.20 SC-02）：
#   路线选择：删除「用 compiler/bootstrap/引导器.serica 自研构建」的 build 配方，
#   「自研链未闭环，build 仍走 Go 种子」。
#   依据（实测）：引导器.serica 仅 61 行元数据函数（总层数/查层名/查层源/编译层恒返 1），
#   不是编排 13 层解析/检查/生成的驱动；`./serica build compiler/bootstrap/引导器.serica
#   --target arm64 -o /tmp/x` 产出 81,920 字节空壳（`version` 被内核杀 rc=137、无输出）。
#   真驱动需读入 13 层源并按序调用各层产出与 Go 种子一致的产物，属 SC-06 闭环，本轮无法
#   真实验证，故选择删除该配方而非空壳驱动。
#   安全护栏：build 先产到 $(BIN).new，冒烟（version==1.0.0 且能 build 并运行
#   examples/位运算示例.serica 输出 1/7/6）通过才 mv 覆盖 $(BIN)；失败保留旧 $(BIN) 并 exit 1。
#   红探针：bash scripts/acceptance/sc02_red_probe.sh（直写 $(BIN) 旧配方必被 sc02_gate 打红；
#   $(BIN).new 为空壳时 make build 必 exit 1 且旧 $(BIN) sha256 不变）。

BIN ?= ./serica
NEW := $(BIN).new
GO ?= go

all: build

build:
	@echo "[build] 自研链未闭环（compiler/bootstrap/引导器.serica 仅元数据）；build 仍走 Go 种子 ./archive/seed"
	@rm -f $(NEW)
	@$(GO) build -o $(NEW) ./archive/seed
	@v=$$($(NEW) version 2>&1 | tr -d '\r'); \
	if [ "$$v" != "1.0.0" ]; then \
		echo "[build] 冒烟失败：$(NEW) version 输出「$${v}」（期望 1.0.0），保留原 $(BIN)，删除 $(NEW)"; \
		rm -f $(NEW); exit 1; \
	fi
	@echo "[build] 冒烟：version=1.0.0，编译并运行 examples/位运算示例.serica（期望 1/7/6）"
	@tmpout=$$(mktemp /tmp/serica-build-smoke.XXXXXX); rm -f "$$tmpout"; \
	if ! $(NEW) build examples/位运算示例.serica --target go -o "$$tmpout" >/tmp/serica-build-smoke.log 2>&1; then \
		echo "[build] 冒烟失败：$(NEW) 编译 examples/位运算示例.serica 失败，保留原 $(BIN)，删除 $(NEW)"; \
		tail -20 /tmp/serica-build-smoke.log; rm -f "$$tmpout" /tmp/serica-build-smoke.log $(NEW); exit 1; \
	fi; \
	"$$tmpout" >/tmp/serica-build-smoke.out 2>&1; rc=$$?; \
	got=$$(tr '\n' ' ' < /tmp/serica-build-smoke.out | sed 's/ *$$//'); \
	rm -f "$$tmpout"; \
	if [ $$rc -ne 0 ] || [ "$$got" != "1 7 6" ]; then \
		echo "[build] 冒烟失败：产物运行 rc=$${rc} 输出「$${got}」（期望 rc=0 输出 1 7 6），保留原 $(BIN)，删除 $(NEW)"; \
		rm -f /tmp/serica-build-smoke.log /tmp/serica-build-smoke.out $(NEW); exit 1; \
	fi; \
	rm -f /tmp/serica-build-smoke.log /tmp/serica-build-smoke.out
	@mv -f $(NEW) $(BIN)
	@echo "[build] 冒烟通过：已用 $(NEW) 覆盖 $(BIN)（$(BIN) version 仍为 1.0.0）"

# SC-02：旧 seed-bootstrap 目标只 echo 不做事，已随自研 build 配方一并删除。
# 自研链闭环（13 层串通，产物可运行）归 SC-06；达成并真实验证前，build 只走 Go 种子。

test:
	./serica test ./...

consistency:
	./serica test tests/一致性/

stdlib:
	./serica test tests/标准库/

four-targets:
	bash scripts/acceptance/four-targets.sh

builtins:
	bash scripts/acceptance/builtins.sh

examples:
	bash scripts/acceptance/examples.sh

converter:
	bash scripts/acceptance/converter.sh
	bash scripts/acceptance/converter-go.sh
	bash scripts/acceptance/converter-js.sh
	bash scripts/acceptance/converter-c.sh
	bash scripts/acceptance/net.sh
	bash scripts/acceptance/tools.sh
	bash scripts/acceptance/diagq.sh

accept:
	bash scripts/acceptance/all.sh

gate:
	./serica gate

acceptance-verify:
	./serica acceptance --verify

# 自研汇编+链接全链（判据 3 零外部工具链）。
# x86_64 走自研链；其他目标（arm64 等）当前降级 cc（D-0043）。
# 用法：make nat TARGET=x86_64 [FILE=tests/标准库/位运算_基本.serica]
TARGET ?= x86_64
FILE ?= tests/标准库/位运算_基本.serica
nat: build
	mkdir -p bin
	$(BIN) build $(FILE) --target $(TARGET) -o bin/$(TARGET)_test
	@echo "自研链产物：bin/$(TARGET)_test"

clean:
	rm -f $(BIN) $(BIN).new
	rm -rf bin

.PHONY: all build test consistency stdlib four-targets examples converter accept gate acceptance-verify nat clean
