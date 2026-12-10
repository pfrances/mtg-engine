package scripts_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// fixtureSign is the code under mutation in the fixture module: its tests check a negative and a
// positive number, never zero, so a mutation of the zero branch survives them.
const fixtureSign = `package calc

// Sign returns -1, 0 or 1 as n is negative, zero or positive.
func Sign(n int) int {
	if n < 0 {
		return -1
	}
	if n == 0 {
		return 0
	}
	return 1
}
`

// fixtureSignTest prints a line starting with "# ", as go test heads a package that doesn't build.
const fixtureSignTest = `package calc_test

import (
	"fmt"
	"testing"

	"example.com/fixture/calc"
)

func TestSign(t *testing.T) {
	fmt.Println("# Sign of a negative and a positive number")
	if got := calc.Sign(-3); got != -1 {
		t.Errorf("Sign(-3) = %d, want -1", got)
	}
	if got := calc.Sign(5); got != 1 {
		t.Errorf("Sign(5) = %d, want 1", got)
	}
}
`

// newFixtureRepo writes the fixture module in a temporary git repository, committed, and
// returns its root.
func newFixtureRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	files := map[string]string{
		"go.mod":            "module example.com/fixture\n\ngo 1.21\n",
		"calc/sign.go":      fixtureSign,
		"calc/sign_test.go": fixtureSignTest,
	}
	for name, content := range files {
		path := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(path), 0o750); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	for _, args := range [][]string{
		{"init", "-q"},
		{"add", "."},
		{
			"-c", "user.name=fixture", "-c", "user.email=fixture@example.com",
			"-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false",
			"commit", "-q", "-m", "fixture",
		},
	} {
		cmd := exec.CommandContext(t.Context(), "git", args...)
		cmd.Dir = root
		if out, err := cmd.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	return root
}

// runMutate runs mutate.sh in repo with the go test args given, on the table of the given rows
// (cells joined by tabs), and returns its output and exit status.
func runMutate(t *testing.T, repo string, args, rows []string) (string, int) {
	t.Helper()
	table := filepath.Join(t.TempDir(), "table.tsv")
	if err := os.WriteFile(table, []byte(strings.Join(rows, "\n")+"\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("mutate.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", append([]string{script, table}, args...)...)
	cmd.Dir = repo
	cmd.Env = append(os.Environ(), "GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local")
	out, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatalf("running mutate.sh: %v", err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestMutateTable runs mutate.sh on tables of the fixture module and checks the line it prints
// for each row and its exit status. The table format is the one survivors are checked by since
// #174, whose survivor M13 was the bug.
func TestMutateTable(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs go test on a fixture module per row; mutation runs use -short")
	}
	tests := []struct {
		name      string
		args      []string
		rows      []string
		wantLines []string
		wantExit  int
	}{
		{
			name:      "4-column row killed",
			rows:      []string{"neg\tcalc/sign.go\tn < 0\tn > 0"},
			wantLines: []string{"KILLED neg: TestSign"},
			wantExit:  0,
		},
		{
			name:      "4-column survivor",
			rows:      []string{"zero\tcalc/sign.go\tn == 0\tn == 0 && false"},
			wantLines: []string{"SURVIVED zero"},
			wantExit:  1,
		},
		{
			name:      "4-column survivor whose run prints a line starting with # ",
			args:      []string{"-v", "./..."},
			rows:      []string{"zero\tcalc/sign.go\tn == 0\tn == 0 && false"},
			wantLines: []string{"SURVIVED zero"},
			wantExit:  1,
		},
		{
			name:      "too few cells",
			rows:      []string{"zero\tcalc/sign.go\tn == 0"},
			wantLines: []string{"PATCH FAILED zero: the row has 3 cells, want 4"},
			wantExit:  1,
		},
		{
			name:      "too many cells",
			rows:      []string{"zero\tcalc/sign.go\tn == 0\tn == 0 && false\ta\tb\tc"},
			wantLines: []string{"PATCH FAILED zero: the row has 7 cells, want 4"},
			wantExit:  1,
		},
		{
			name:      "empty cell kept in its column",
			rows:      []string{"empty\tcalc/sign.go\t\tn == 0"},
			wantLines: []string{"PATCH FAILED empty: old is empty"},
			wantExit:  1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			out, exit := runMutate(t, newFixtureRepo(t), tc.args, tc.rows)
			if out != strings.Join(tc.wantLines, "\n")+"\n" || exit != tc.wantExit {
				t.Errorf("mutate.sh printed (exit %d):\n%s\nwant (exit %d):\n%s",
					exit, out, tc.wantExit, strings.Join(tc.wantLines, "\n"))
			}
		})
	}
}
