package pcsutil_test

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/qjfoidnh/BaiduPCS-Go/pcsutil"
)

func TestWalkDir(t *testing.T) {
	dirPth := "/Users/syy/tmp"
	if _, err := os.Stat(dirPth); err != nil {
		t.Skipf("目录不存在, 跳过: %s", dirPth)
	}
	files, err := pcsutil.WalkDir(dirPth, "")
	if err != nil {
		t.Fatal(err)
	}
	for _, file := range files {
		fmt.Println(file)
	}
}

func TestWalkDirExclude(t *testing.T) {
	dir := t.TempDir()
	entries := []string{
		"keep.txt",
		"Thumbs.db",
		".svn/wc.db",
		".git/config",
		"sub/keep.txt",
		"sub/.svn/wc.db",
	}
	for _, e := range entries {
		p := filepath.Join(dir, filepath.FromSlash(e))
		if err := os.MkdirAll(filepath.Dir(p), 0777); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("x"), 0666); err != nil {
			t.Fatal(err)
		}
	}

	got, err := pcsutil.WalkDir(dir, "", ".svn", ".git", "Thumbs.db")
	if err != nil {
		t.Fatal(err)
	}

	want := map[string]bool{
		"keep.txt":     true,
		"sub/keep.txt": true,
	}
	gotSet := make(map[string]bool, len(got))
	for _, f := range got {
		rel, err := filepath.Rel(dir, f)
		if err != nil {
			t.Fatal(err)
		}
		name := filepath.ToSlash(rel)
		gotSet[name] = true
		if !want[name] {
			t.Errorf("排除失败, 不应上传的文件: %s", name)
		}
	}
	for name := range want {
		if !gotSet[name] {
			t.Errorf("缺少应上传的文件: %s", name)
		}
	}
	if len(gotSet) != len(want) {
		t.Errorf("文件数量不符, 期望 %d 个, 实际 %d 个: %v", len(want), len(gotSet), gotSet)
	}
}
