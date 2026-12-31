// Package migrate 是 `serica migrate` 的实现（§2.16 V-04）。
package migrate

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// Rule 是一条废弃语法→新语法映射。
type Rule struct {
	Old string
	New string
}

// MigrateFile 对单文件内容执行改写，返回改写后内容与改写计数。
func MigrateFile(src string, rules []Rule) (string, int) {
	count := 0
	out := src
	for _, r := range rules {
		for {
			pos := strings.Index(out, r.Old)
			if pos < 0 {
				break
			}
			out = out[:pos] + r.New + out[pos+len(r.Old):]
			count++
		}
	}
	return out, count
}

// MigrateDir 对目录下所有 .serica 文件执行改写。
func MigrateDir(dir string, rules []Rule, dryRun bool) (int, int, error) {
	total := 0
	fileCount := 0
	backups := make(map[string]string)
	err := filepath.Walk(dir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".serica") {
			return nil
		}
		orig, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		new, n := MigrateFile(string(orig), rules)
		fileCount++
		if n > 0 {
			total += n
			backups[path] = string(orig)
			if dryRun {
				fmt.Printf("[dry-run] %s: %d changes\n", path, n)
			} else {
				if err := os.WriteFile(path, []byte(new), 0o644); err != nil {
					rollback(backups)
					return fmt.Errorf("write %s failed, rolled back: %w", path, err)
				}
				fmt.Printf("  %s: %d changes\n", path, n)
			}
		}
		return nil
	})
	if err != nil {
		rollback(backups)
		return 0, 0, err
	}
	return total, fileCount, nil
}

// rollback 还原备份。
func rollback(backups map[string]string) {
	for path, orig := range backups {
		os.WriteFile(path, []byte(orig), 0o644)
	}
}

// DefaultRules 是 1.0→1.1 的废弃语法映射。
var DefaultRules = []Rule{
	{Old: "内联：", New: "汇编："}, // D-0051：内联不入词表，改用汇编
}
