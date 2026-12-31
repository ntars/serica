package migrate

import (
	"os"
	"path/filepath"
	"testing"
)

func TestMigrateFile(t *testing.T) {
	rules := []Rule{{Old: "内联：", New: "汇编："}}
	out, n := MigrateFile("《t》\n内联：\n段结束。", rules)
	if n != 1 {
		t.Errorf("改写计数=%d", n)
	}
	if out == "" || out == "《t》\n内联：\n段结束。" {
		t.Errorf("未改写: %q", out)
	}
	// 无匹配
	_, n2 := MigrateFile("《t》\n段结束。", rules)
	if n2 != 0 {
		t.Errorf("无匹配应 0，得 %d", n2)
	}
}

func TestMigrateDirDryRun(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "x.serica")
	os.WriteFile(f, []byte("内联：\n"), 0o644)
	total, count, err := MigrateDir(dir, []Rule{{Old: "内联：", New: "汇编："}}, true)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	if total != 1 || count != 1 {
		t.Errorf("total=%d count=%d", total, count)
	}
	// dryRun 不应写文件
	b, _ := os.ReadFile(f)
	if string(b) != "内联：\n" {
		t.Errorf("dryRun 改了文件: %q", b)
	}
}

func TestMigrateDirWrite(t *testing.T) {
	dir := t.TempDir()
	f := filepath.Join(dir, "y.serica")
	os.WriteFile(f, []byte("内联：\n"), 0o644)
	_, _, err := MigrateDir(dir, []Rule{{Old: "内联：", New: "汇编："}}, false)
	if err != nil {
		t.Fatalf("err=%v", err)
	}
	b, _ := os.ReadFile(f)
	if string(b) != "汇编：\n" {
		t.Errorf("应改写: %q", b)
	}
}

func TestDefaultRules(t *testing.T) {
	if len(DefaultRules) == 0 {
		t.Error("DefaultRules 空")
	}
}
