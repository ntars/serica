# Serica 编译器 Docker 镜像
# 构建：docker build -t serica -f scripts/install/Dockerfile .
# 运行：docker run --rm -v $(pwd):/src -w /src serica serica build test.serica --target go
FROM golang:1.22 AS builder

WORKDIR /build
COPY archive/seed/ archive/seed/
COPY go.mod go.sum ./
RUN go build -o /usr/local/bin/serica ./seed

FROM alpine:3.19
COPY --from=builder /usr/local/bin/serica /usr/local/bin/serica
# 安装 C 编译器（C 目标需要）
RUN apk add --no-cache clang
ENTRYPOINT ["serica"]
CMD ["--help"]
