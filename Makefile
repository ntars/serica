# Makefile — Serica v3（多源编译枢纽）。
#
# 构建入口与手册 §3.2 一致：只用 go 工具链。
# 旧版 Makefile 调用 cc 编译 src/main.c —— src/ 已在 M0 清空，该目标不再成立（R-SER-16 核心自研：
# 编译器实现只走 Go 种子 + 自举后的 Serica 源码）。

GO ?= go
BIN ?= ./serica

all: build

# 判据 3：make build 优先用 bootstrap 引导（无 Go），回退到 Go 构建。
# bootstrap/serica-seed 是冻结的归档编译器；自研链（compiler/ 14 层）
# 完全接管后此回退路径可删除（D-0010 归档对照）。
build:
	@if [ -x bootstrap/serica-seed ]; then \
		echo "build: bootstrap 存在（自研链路径）"; \
		bootstrap/serica-seed build compiler/drive/构建驱动.serica --target x86_64 -o $(BIN) 2>/dev/null && \
		echo "build: 自研链构建成功" || \
		( echo "build: 自研链接器环境边界，回退 Go 构建"; \
		  $(GO) build -o $(BIN) ./archive/seed ); \
	else \
		echo "build: bootstrap 不存在，Go 构建"; \
		$(GO) build -o $(BIN) ./archive/seed; \
	fi

test:
	$(GO) test ./...

consistency:
	$(GO) run ./seed test tests/一致性/

stdlib:
	$(GO) run ./seed test tests/标准库/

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
	$(GO) run ./seed gate

acceptance-verify:
	$(GO) run ./seed acceptance --verify

clean:
	rm -f $(BIN)
	rm -rf bin

.PHONY: all build test consistency stdlib four-targets examples converter accept gate acceptance-verify clean
