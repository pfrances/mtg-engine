package scripts_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"reflect"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// TestIssueCitations checks which citations issueCitations reads from a file: those its string literals make, not its comments'.
func TestIssueCitations(t *testing.T) {
	t.Parallel()
	src := `package p

import "errors"

// #1 in a comment is no citation.
func f() error { return errors.New("not built (#12)") }

var e = errors.New("neither " + "is this (#34)")

var f2 = errors.New("no citation, 702.1")
`
	want := []citation{{issue: 12, line: 6}, {issue: 34, line: 8}}
	got, err := issueCitations("p.go", []byte(src))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("issueCitations = %v, want %v", got, want)
	}
}

// citation is an issue a string literal of a Go file cites, "#123", and the literal's line.
type citation struct{ issue, line int }

var issueNumber = regexp.MustCompile(`#([0-9]+)`)

// issueCitations returns the issues the string literals of the Go source cite, in their order.
func issueCitations(path string, src []byte) ([]citation, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, src, 0)
	if err != nil {
		return nil, err
	}
	var cited []citation
	ast.Inspect(file, func(node ast.Node) bool {
		lit, ok := node.(*ast.BasicLit)
		if !ok || lit.Kind != token.STRING {
			return true
		}
		for _, m := range issueNumber.FindAllStringSubmatch(lit.Value, -1) {
			n, err := strconv.Atoi(m[1])
			if err != nil {
				continue // more digits than an int holds: no issue
			}
			cited = append(cited, citation{issue: n, line: files.Position(lit.Pos()).Line})
		}
		return true
	})
	return cited, nil
}

// TestLimitsCiteAnOpenIssue fails on a rejection that cites an issue that has closed (#114), reading every non-test file of model, and engine/catalog.go. A rejection of what the rules allow and the engine can't play yet
// ends its message with the issue that would lift it, " (#123)"; one of what the rules forbid cites none, and which it is, is review's to judge.
// It needs the tracker, so `task test` skips it, as TestTodosCiteAnOpenIssue.
func TestLimitsCiteAnOpenIssue(t *testing.T) {
	t.Parallel()
	if os.Getenv("MTG_CHECK_TRACKER") == "" {
		t.Skip("MTG_CHECK_TRACKER is not set: the check asks the tracker through gh")
	}
	files, err := filepath.Glob("../model/*.go")
	if err != nil {
		t.Fatal(err)
	}
	files = slices.DeleteFunc(files, func(path string) bool { return strings.HasSuffix(path, "_test.go") })
	states := issueStates{}
	found := 0
	for _, path := range append(files, "../engine/catalog.go") {
		src, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		cited, err := issueCitations(path, src)
		if err != nil {
			t.Fatal(err)
		}
		found += len(cited)
		for _, c := range cited {
			state, err := states.state(c.issue)
			if err != nil {
				t.Errorf("%s:%d: the state of issue #%d: %v", path, c.line, c.issue, err)
			} else if state != "open" {
				t.Errorf("%s:%d: the rejection cites issue #%d, which is %s", path, c.line, c.issue, state)
			}
		}
	}
	if found == 0 {
		t.Error("no rejection cites an issue: the files that hold the limits have moved")
	}
}
