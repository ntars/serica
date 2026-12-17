# Serica 语言包（Serica Language Compiler）
# Homebrew formula for the Serica compiler.
#
# 构建方式：
#   brew install serica
#
# 源码头路径：https://github.com/ntars/Serica
# 二进制入口：bootstrap/serica-seed（arm64 macOS 冻结二进制）
# 源码构建：  make build（Go 工具链）

class Serica < Formula
  desc "Serica: 全中文关键字编译型语言编译器"
  homepage "https://github.com/ntars/Serica"
  version "1.0.0"
  license "MIT"

  # arm64 macOS 冻结二进制（bootstrap 交接产物）
  on_macos do
    on_arm do
      url "https://github.com/ntars/Serica/releases/download/v1.0.0/serica-seed-darwin-arm64"
      sha256 "PLACEHOLDER_SHA256"
    end
    on_intel do
      url "https://github.com/ntars/Serica/releases/download/v1.0.0/serica-seed-darwin-amd64"
      sha256 "PLACEHOLDER_SHA256"
    end
  end

  on_linux do
    url "https://github.com/ntars/Serica/releases/download/v1.0.0/serica-seed-linux-amd64"
    sha256 "PLACEHOLDER_SHA256"
  end

  def install
    bin.install "serica-seed" => "serica"
  end

  test do
    output = shell_output("#{bin}/serica --version")
    assert output.include?("1.0.0"), "expected version 1.0.0, got: #{output}"
  end
end
