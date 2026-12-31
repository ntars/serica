package check_test

import (
	"os"
	"path/filepath"
	"testing"

	"serica/archive/seed/check"
	"serica/archive/seed/link"
)

var 样本 = []string{"../../std/数学.serica", "../../std/哈希.serica", "../../std/文本.serica", "../../std/整数.serica"}

func TestNamesOnRealFile(t *testing.T) {
	for _, c := range 样本 {
		c = filepath.Join("..", c)
		if _, err := os.Stat(c); err != nil {
			continue
		}
		a, _ := link.Load(c)
		if a == nil {
			continue
		}
		errs := check.Names(a)
		t.Logf("Names(%s): %d 错", c, len(errs))
		return
	}
	t.Skip("无可用 std 样本")
}

func TestTypesOnRealFile(t *testing.T) {
	for _, c := range 样本 {
		c = filepath.Join("..", c)
		if _, err := os.Stat(c); err != nil {
			continue
		}
		a, _ := link.Load(c)
		if a == nil {
			continue
		}
		errs := check.Types(a)
		t.Logf("Types(%s): %d 错", c, len(errs))
		return
	}
	t.Skip("无可用 std 样本")
}
