package link

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadRealFile(t *testing.T) {
	// 找一个真实 .serica 文件
	candidates := []string{"../../std/数学.serica", "../../std/哈希.serica", "../../std/文本.serica"}
	var found string
	for _, c := range candidates {
		c = filepath.Join("..", c)
		if _, err := os.Stat(c); err == nil {
			found = c
			break
		}
	}
	if found == "" {
		t.Skip("无可用 std 样本")
	}
	a, errs := Load(found)
	if a == nil {
		t.Fatalf("Load %s 返回 nil: %v", found, errs)
	}
	if a.Name == "" {
		t.Error("Load 后 Name 应非空")
	}
}

func TestLoadMissing(t *testing.T) {
	a, _ := Load("/nonexistent/xxx.serica")
	if a != nil {
		t.Errorf("不存在文件应返回 nil，得 %v", a)
	}
}
