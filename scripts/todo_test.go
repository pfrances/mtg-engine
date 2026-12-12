package scripts_test

import (
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var (
	todoWord   = regexp.MustCompile(`\bTODO\b`)
	todoCiting = regexp.MustCompile(`\bTODO\(#[0-9]+[,)]`)
)

// TestTodosCiteAnIssue fails on a TODO in a Go file that does not name the issue that tracks it,
// `TODO(#123): ...` or `TODO(#123, 707.5): ...`, as docs/go-style-guide/comments.md asks (#227).
// It does not ask the tracker whether the issue is still open, which a test run offline cannot.
func TestTodosCiteAnIssue(t *testing.T) {
	t.Parallel()
	root := ".."
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if path != root && (strings.HasPrefix(name, ".") || name == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") || name == "todo_test.go" {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for i, line := range strings.Split(string(src), "\n") {
			if todoWord.MatchString(line) && !todoCiting.MatchString(line) {
				t.Errorf("%s:%d: a TODO must cite the issue that tracks it, TODO(#123): %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
