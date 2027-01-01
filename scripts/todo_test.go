package scripts_test

import (
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
)

var (
	todoWord   = regexp.MustCompile(`(?i)\btodo\b`)
	todoCiting = regexp.MustCompile(`\bTODO\(#([0-9]+)[,)]`)
)

// uncitedTodo reports whether the line holds a TODO, in any case, that does not cite the issue that tracks it.
func uncitedTodo(line string) bool {
	return todoWord.MatchString(line) && !todoCiting.MatchString(line)
}

// citedIssue returns the number of the issue the line's TODO cites, and whether it cites one.
func citedIssue(line string) (int, bool) {
	m := todoCiting.FindStringSubmatch(line)
	if m == nil {
		return 0, false
	}
	n, err := strconv.Atoi(m[1])
	return n, err == nil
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

// TestCitedIssue checks which issue citedIssue reads from a line.
func TestCitedIssue(t *testing.T) {
	t.Parallel()
	tests := []struct {
		line string
		want int
		ok   bool
	}{
		{"// TODO(#12): x", 12, true},
		{"// TODO(#279, 614.15): x", 279, true},
		{"// TODO: x", 0, false},
		{"// TODO(707.5): x", 0, false},
	}
	for _, tt := range tests {
		if got, ok := citedIssue(tt.line); got != tt.want || ok != tt.ok {
			t.Errorf("citedIssue(%q) = %d, %v, want %d, %v", tt.line, got, ok, tt.want, tt.ok)
		}
	}
}

// goLines calls visit with the path, the number and the text of each line of the Go files of the repository,
// but for this file and the directories that start with a dot or are named testdata.
func goLines(t *testing.T, visit func(path string, number int, line string)) {
	t.Helper()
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
			visit(path, i+1, line)
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestTodosCiteAnIssue fails on a TODO in a Go file that does not name the issue that tracks it,
// `TODO(#123): ...` or `TODO(#123, 707.5): ...`, as docs/go-style-guide/comments.md asks (#227).
// It does not ask the tracker whether the issue is still open, which a test run offline cannot: TestTodosCiteAnOpenIssue does.
func TestTodosCiteAnIssue(t *testing.T) {
	t.Parallel()
	goLines(t, func(path string, number int, line string) {
		if uncitedTodo(line) {
			t.Errorf("%s:%d: a TODO must cite the issue that tracks it, TODO(#123): %s", path, number, strings.TrimSpace(line))
		}
	})
}

// issueStates asks the tracker, through gh, the state of issues of the repository gh runs in, "open" or "closed", each one once.
type issueStates map[int]string

func (s issueStates) state(n int) (string, error) {
	if state, ok := s[n]; ok {
		return state, nil
	}
	out, err := exec.Command("gh", "api", fmt.Sprintf("repos/{owner}/{repo}/issues/%d", n), "--jq", ".state").Output()
	if err != nil {
		return "", err
	}
	s[n] = strings.TrimSpace(string(out))
	return s[n], nil
}

// TestTodosCiteAnOpenIssue fails on a TODO that cites an issue that has closed (#283).
// It needs the tracker, so `task test` skips it: the daily workflow (.github/workflows/todo.yml) sets MTG_CHECK_TRACKER to run it with gh.
func TestTodosCiteAnOpenIssue(t *testing.T) {
	t.Parallel()
	if os.Getenv("MTG_CHECK_TRACKER") == "" {
		t.Skip("MTG_CHECK_TRACKER is not set: the check asks the tracker through gh")
	}
	states := issueStates{}
	goLines(t, func(path string, number int, line string) {
		n, ok := citedIssue(line)
		if !ok {
			return
		}
		state, err := states.state(n)
		if err != nil {
			t.Errorf("%s:%d: the state of issue #%d: %v", path, number, n, err)
			return
		}
		if state != "open" {
			t.Errorf("%s:%d: the TODO cites issue #%d, which is %s: %s", path, number, n, state, strings.TrimSpace(line))
		}
	})
}
