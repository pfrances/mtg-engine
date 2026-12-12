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
	todoWord   = regexp.MustCompile(`(?i)\btodo\b`)
	todoCiting = regexp.MustCompile(`\bTODO\(#[0-9]+[,)]`)
)

// uncitedTodo reports whether the line holds a TODO, in any case, that does not cite the issue that tracks it.
func uncitedTodo(line string) bool {
	return todoWord.MatchString(line) && !todoCiting.MatchString(line)
}

// TestUncitedTodo checks which lines uncitedTodo refuses.
func TestUncitedTodo(t *testing.T) {
	t.Parallel()
	tests := []struct {
		line string
		want bool
	}{
		{"// TODO: x", true},
		{"// TODO(707.5): x", true},
		{"// TODO(#): x", true},
		{"// TODO(#12)", false},
		{"// todo: x", true},
		{"// TODO(#12, 707.5): x", false},
		{"// no marker here", false},
	}
	for _, tt := range tests {
		if got := uncitedTodo(tt.line); got != tt.want {
			t.Errorf("uncitedTodo(%q) = %v, want %v", tt.line, got, tt.want)
		}
	}
}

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
			if uncitedTodo(line) {
				t.Errorf("%s:%d: a TODO must cite the issue that tracks it, TODO(#123): %s", path, i+1, strings.TrimSpace(line))
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
