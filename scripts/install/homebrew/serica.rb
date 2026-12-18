class Serica < Formula
  desc "Serica: Chinese-keyword general-purpose programming language"
  homepage "https://github.com/ntars/serica"
  version "1.0.0"
  license "MIT"

  depends_on "go" => :build

  def install
    system "go", "build", "-o", "serica", "./seed"
    bin.install "serica"
  end

  test do
    output = shell_output("#{bin}/serica version")
    assert_match /1\.0\.0/, output
  end
end
