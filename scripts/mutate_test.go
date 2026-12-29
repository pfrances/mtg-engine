package scripts_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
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

// fixtureTwice is a second file of package calc, whose lines 4 to 9 the probes run, so that a
// probe reaching a line of it says nothing of the same line of sign.go. Half's odd branch, on
// the line of its even branch, is a block of its own.
const fixtureTwice = `package calc

// Twice returns 2n.
func Twice(n int) int {
	d := n
	d += n
	d += 0
	d += 0
	return d
}

// Half returns n/2 for an even n, else 0.
func Half(n int) int { if n%2 != 0 { return 0 }; return n / 2 }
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
		"calc/twice.go":     fixtureTwice,
		"app/app.go":        "package app\n",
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
	git(t, root, "init", "-q")
	git(t, root, "add", ".")
	git(t, root, "commit", "-q", "-m", "fixture")
	return root
}

// fixtureProbes returns the probes the rows name, by file name: test files kept outside the
// fixture repo.
func fixtureProbes() map[string]string {
	return map[string]string{
		// Passes on every mutant of Sign that keeps its signs, and runs the condition of the zero
		// branch, never its body nor the negative branch; it runs all of Twice, and the even
		// branch of Half.
		"positive_test.go": `package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbePositive(t *testing.T) {
	if got := calc.Sign(7); got != 1 {
		t.Errorf("Sign(7) = %d, want 1", got)
	}
	if got := calc.Twice(7); got != 14 {
		t.Errorf("Twice(7) = %d, want 14", got)
	}
	if got := calc.Half(4); got != 2 {
		t.Errorf("Half(4) = %d, want 2", got)
	}
}
`,
		// positive_test.go's test, from another package.
		"app_test.go": `package app_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbeFromApp(t *testing.T) {
	if got := calc.Sign(7); got != 1 {
		t.Errorf("Sign(7) = %d, want 1", got)
	}
	if got := calc.Twice(7); got != 14 {
		t.Errorf("Twice(7) = %d, want 14", got)
	}
}
`,
		// Asks what the suite doesn't: the sign of zero.
		"zero_test.go": `package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbeZero(t *testing.T) {
	if got := calc.Sign(0); got != 0 {
		t.Errorf("Sign(0) = %d, want 0", got)
	}
}
`,
		"broken_test.go": `package calc_test

import "testing"

func TestProbeBroken(t *testing.T) { undefined() }
`,
		"empty_test.go": "package calc_test\n",
		// Named like the suite's external TestSign, from the internal test package: it runs nothing.
		"shadow_test.go": `package calc

import "testing"

func TestSign(t *testing.T) {}
`,
		// Runs the zero branch's condition, then asserts nothing.
		"skip_test.go": `package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbeSkip(t *testing.T) {
	calc.Sign(7)
	t.Skip("asserts nothing")
}
`,
		// Left out of every build by its constraint.
		"tagged_test.go": `//go:build never

package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbeTagged(t *testing.T) { calc.Sign(7) }
`,
		// Wrong on HEAD as well as on any mutant.
		"wrong_test.go": `package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestProbeWrong(t *testing.T) {
	if got := calc.Sign(7); got != 2 {
		t.Errorf("Sign(7) = %d, want 2", got)
	}
}
`,
	}
}

// allAdversaries is a tried cell naming every adversary of docs/testing.md, each with a note.
const allAdversaries = "copy (Chameleon), control (Act of Treason), leaving, simultaneous (Open the Vaults), " +
	"phasing, zones, batch"

// runMutate runs mutate.sh in repo with the go test args given, on the table of the given rows
// (cells joined by tabs), env added to its environment, and returns its output and exit status.
// A row names a probe of fixtureProbes as PROBES/<file name>.
func runMutate(t *testing.T, repo string, args, rows []string, env ...string) (string, int) {
	t.Helper()
	probes := t.TempDir()
	for name, content := range fixtureProbes() {
		if err := os.WriteFile(filepath.Join(probes, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	table := filepath.Join(t.TempDir(), "table.tsv")
	text := strings.ReplaceAll(strings.Join(rows, "\n")+"\n", "PROBES", probes)
	if err := os.WriteFile(table, []byte(text), 0o600); err != nil {
		t.Fatal(err)
	}
	script, err := filepath.Abs("mutate.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", append([]string{script, table}, args...)...)
	cmd.Dir = repo
	cmd.Env = isolatedEnv(append([]string{"GOWORK=off", "GOFLAGS=", "GOTOOLCHAIN=local"}, env...)...)
	out, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatalf("running mutate.sh: %v", err)
	}
	return string(out), cmd.ProcessState.ExitCode()
}

// TestMutateAdversaryKeys checks that the adversary keys mutate.sh asks of a tried cell are the
// keys docs/testing.md lists for mutation runs, in its order. The keys came with the probes of
// survivors, after #174's survivor M13, called unreachable, turned out to be the bug.
func TestMutateAdversaryKeys(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile("mutate.sh")
	if err != nil {
		t.Fatal(err)
	}
	doc, err := os.ReadFile(filepath.Join("..", "docs", "testing.md"))
	if err != nil {
		t.Fatal(err)
	}
	inScript := regexp.MustCompile(`(?m)^adversaries=\(([^)]*)\)$`).FindSubmatch(script)
	if inScript == nil {
		t.Fatal("mutate.sh sets no adversaries=(...)")
	}
	_, section, found := strings.Cut(string(doc), "\n## Mutation runs\n")
	if !found {
		t.Fatal("docs/testing.md has no section Mutation runs")
	}
	section, _, _ = strings.Cut(section, "\n## ")
	var inDoc []string
	for _, m := range regexp.MustCompile("(?m)^- `([a-z]+)`: ").FindAllStringSubmatch(section, -1) {
		inDoc = append(inDoc, m[1])
	}
	if got, want := string(inScript[1]), strings.Join(inDoc, " "); got != want {
		t.Errorf("mutate.sh's adversaries are %q, docs/testing.md lists %q", got, want)
	}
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
			name:      "too many cells",
			rows:      []string{"zero\tcalc/sign.go\tn == 0\tn == 0 && false\ta\tb\tc"},
			wantLines: []string{"PATCH FAILED zero: the row has 7 cells, want 4 to 6"},
			wantExit:  1,
		},
		{
			name:      "too few cells",
			rows:      []string{"zero\tcalc/sign.go\tn == 0"},
			wantLines: []string{"PATCH FAILED zero: the row has 3 cells, want 4 to 6"},
			wantExit:  1,
		},
		{
			name: "survivor unreached by a probe naming every adversary",
			rows: []string{
				"neg\tcalc/sign.go\tn < 0\tn > 0",
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{
				"KILLED neg: TestSign",
				"UNREACHED zero: TestProbePositive reaches calc/sign.go:8",
			},
			wantExit: 0,
		},
		{
			name:      "survivor with tried and no probe",
			rows:      []string{"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries},
			wantLines: []string{"SURVIVED zero: no probe"},
			wantExit:  1,
		},
		{
			name: "survivor whose tried lacks one adversary",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\tcopy, control, leaving, simultaneous, phasing, zones" +
					"\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED zero: tried lacks batch"},
			wantExit:  1,
		},
		{
			name: "survivor whose tried lacks adversaries",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\tcopying, control, leaving, zones\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED zero: tried lacks copy simultaneous phasing batch"},
			wantExit:  1,
		},
		{
			name: "survivor unreached by a probe of another package",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tapp:PROBES/app_test.go",
			},
			wantLines: []string{"UNREACHED zero: TestProbeFromApp reaches calc/sign.go:8"},
			wantExit:  0,
		},
		{
			name: "survivor the probe doesn't reach",
			rows: []string{
				"ret0\tcalc/sign.go\treturn 0\treturn 2\t" + allAdversaries + "\t./calc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED ret0: TestProbePositive doesn't reach calc/sign.go:9"},
			wantExit:  1,
		},
		{
			name: "survivor the tests reach and the probe doesn't",
			rows: []string{
				"neg0\tcalc/sign.go\treturn -1\treturn -1 + 0\t" + allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED neg0: TestProbePositive doesn't reach calc/sign.go:6"},
			wantExit:  1,
		},
		{
			name: "survivor the probe kills",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/zero_test.go",
			},
			wantLines: []string{"KILLED BY PROBE zero: TestProbeZero"},
			wantExit:  1,
		},
		{
			name: "probe left out of the next row",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/zero_test.go",
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false",
			},
			wantLines: []string{"KILLED BY PROBE zero: TestProbeZero", "SURVIVED zero"},
			wantExit:  1,
		},
		{
			name: "probe at a path relative to the repo",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:calc/sign_test.go",
			},
			wantLines: []string{"PATCH FAILED zero: no probe file at calc:calc/sign_test.go, want <pkg>:<absolute path>"},
			wantExit:  1,
		},
		{
			name: "probe holding no test",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/empty_test.go",
			},
			wantLines: []string{"PATCH FAILED zero: the probe holds no test"},
			wantExit:  1,
		},
		{
			name: "probe that doesn't build",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/broken_test.go",
			},
			wantLines: []string{
				"PATCH FAILED zero: the probe doesn't build: calc/mutate_probe_test.go:5:38: undefined: undefined",
			},
			wantExit: 1,
		},
		{
			name: "probe that fails on HEAD",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/wrong_test.go",
			},
			wantLines: []string{"PATCH FAILED zero: the probe fails on HEAD: TestProbeWrong"},
			wantExit:  1,
		},
		{
			name: "probe named like a test of the other test package",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/shadow_test.go",
			},
			wantLines: []string{"PATCH FAILED zero: the probe's TestSign is already a test of calc"},
			wantExit:  1,
		},
		{
			name: "probe that skips",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/skip_test.go",
			},
			wantLines: []string{"SURVIVED zero: TestProbeSkip skipped"},
			wantExit:  1,
		},
		{
			name: "probe that runs no test",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tcalc:PROBES/tagged_test.go",
			},
			wantLines: []string{"SURVIVED zero: the probe ran no test"},
			wantExit:  1,
		},
		{
			name: "probe in a directory out of the repo",
			rows: []string{
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\t..:PROBES/positive_test.go",
				"zero\tcalc/sign.go\tn == 0\tn == 0 && false\t" + allAdversaries + "\tnope:PROBES/positive_test.go",
			},
			wantLines: []string{
				"PATCH FAILED zero: no package directory .. in the repo",
				"PATCH FAILED zero: no package directory nope in the repo",
			},
			wantExit: 1,
		},
		{
			name: "multi-line row reached on its changed line",
			rows: []string{
				"tail\tcalc/sign.go\treturn 0\\n\\t}\\n\\treturn 1\treturn 0\\n\\t}\\n\\treturn 1 + 0\t" +
					allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"UNREACHED tail: TestProbePositive reaches calc/sign.go:11"},
			wantExit:  0,
		},
		{
			name: "multi-line row reached only on a line it leaves as it was",
			rows: []string{
				"head\tcalc/sign.go\tif n == 0 {\\n\\t\\treturn 0\tif n == 0 {\\n\\t\\treturn 0 + 0\t" +
					allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED head: TestProbePositive doesn't reach calc/sign.go:9"},
			wantExit:  1,
		},
		{
			name: "row reached only on a trailing line it leaves as it was",
			rows: []string{
				"keep\tcalc/sign.go\treturn 0\\n\\t}\\n\\treturn 1\treturn 2\\n\\t}\\n\\treturn 1\t" +
					allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED keep: TestProbePositive doesn't reach calc/sign.go:9"},
			wantExit:  1,
		},
		{
			name: "change reached on its last line only",
			rows: []string{
				"late\tcalc/sign.go\treturn 0\\n\\t}\\n\\treturn 1\treturn 2\\n\\t}\\n\\treturn 1 + 0\t" +
					allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"UNREACHED late: TestProbePositive reaches calc/sign.go:9-11"},
			wantExit:  0,
		},
		{
			name: "change reached on its first line only",
			rows: []string{
				"early\tcalc/sign.go\tn == 0 {\\n\\t\\treturn 0\tn == 0 && true {\\n\\t\\treturn 2\t" +
					allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"UNREACHED early: TestProbePositive reaches calc/sign.go:8-9"},
			wantExit:  0,
		},
		{
			name: "mutation the probe's line reaches and its block doesn't",
			rows: []string{
				"half\tcalc/twice.go\treturn 0 }\treturn 1 }\t" + allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"SURVIVED half: TestProbePositive doesn't reach calc/twice.go:13"},
			wantExit:  1,
		},
		{
			name: "deletion reached where it was made",
			rows: []string{
				"del\tcalc/twice.go\td += 0\\n\\td += 0\td += 0\t" + allAdversaries + "\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"UNREACHED del: TestProbePositive reaches calc/twice.go:7"},
			wantExit:  0,
		},
		{
			name: "multi-line change spanning its lines",
			rows: []string{
				"span\tcalc/twice.go\td += 0\\n\\td += 0\td -= 0\\n\\td -= 0\t" + allAdversaries +
					"\tcalc:PROBES/positive_test.go",
			},
			wantLines: []string{"UNREACHED span: TestProbePositive reaches calc/twice.go:7-8"},
			wantExit:  0,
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

// fixtureZeroTest is a test file a branch of the fixture module adds: it asks what the suite
// doesn't, the sign of zero.
const fixtureZeroTest = `package calc_test

import (
	"testing"

	"example.com/fixture/calc"
)

func TestSignOfZero(t *testing.T) {
	if got := calc.Sign(0); got != 0 {
		t.Errorf("Sign(0) = %d, want 0", got)
	}
}
`

// TestMutateBranchTestsFirst runs mutate.sh on a branch of the fixture module: the tests it adds
// or changes since origin/main run first, and a row they leave alive faces every test, so that
// each verdict is the full suite's. A row that doesn't apply stops the run before any row.
func TestMutateBranchTestsFirst(t *testing.T) {
	t.Parallel()
	if testing.Short() {
		t.Skip("runs go test on a fixture module per row; mutation runs use -short")
	}
	const (
		zero = "zero\tcalc/sign.go\tn == 0\tn == 0 && false" // only the branch's test kills it
		neg  = "neg\tcalc/sign.go\tn < 0\tn > 0"             // only TestSign, of origin/main, kills it
	)
	changed := strings.Replace(fixtureSignTest, "calc.Sign(5); got != 1", "calc.Sign(5); got < 1", 1)
	// TestNeedsFirst passes only after TestFirst, of another file.
	const (
		first = `package calc_test

import "testing"

var ran bool

func TestFirst(t *testing.T) { ran = true }
`
		needsFirst = `package calc_test

import "testing"

func TestNeedsFirst(t *testing.T) {
	if !ran {
		t.Error("TestFirst didn't run")
	}
}
`
	)
	tests := []struct {
		name string
		// The files of origin/main beside the fixture's, and those the branch writes.
		main   map[string]string
		branch map[string]string
		args   []string
		rows   []string
		// Holds each row's line, and nothing else but go's note of a test run alone.
		wantLines []string
		wantExit  int
		// The -run of each go test of the calc package, in order, "" for a run of every test.
		wantRuns []string
	}{
		{
			name:      "a row the added test kills runs only it, one it leaves alive every test",
			branch:    map[string]string{"calc/zero_test.go": fixtureZeroTest},
			rows:      []string{zero, neg},
			wantLines: []string{"KILLED zero: TestSignOfZero", "KILLED neg: TestSign"},
			wantRuns:  []string{"^(TestSignOfZero)$", "^(TestSignOfZero)$", "^(TestSignOfZero)$", ""},
		},
		{
			name:      "a changed test runs first",
			branch:    map[string]string{"calc/sign_test.go": changed},
			rows:      []string{neg},
			wantLines: []string{"KILLED neg: TestSign"},
			wantRuns:  []string{"^(TestSign)$", "^(TestSign)$"},
		},
		{
			name:      "a survivor faces every test",
			branch:    map[string]string{"calc/sign_test.go": changed},
			rows:      []string{zero},
			wantLines: []string{"SURVIVED zero"},
			wantExit:  1,
			wantRuns:  []string{"^(TestSign)$", "^(TestSign)$", ""},
		},
		{
			name:      "a branch without test changes",
			branch:    map[string]string{"app/app.go": "package app\n\n// Run runs.\nfunc Run() {}\n"},
			rows:      []string{neg},
			wantLines: []string{"KILLED neg: TestSign"},
			wantRuns:  []string{""},
		},
		{
			name:      "args with their own -run",
			branch:    map[string]string{"calc/zero_test.go": fixtureZeroTest},
			args:      []string{"-run", "^TestSign$", "./..."},
			rows:      []string{zero},
			wantLines: []string{"SURVIVED zero"},
			wantExit:  1,
			wantRuns:  []string{"^TestSign$"},
		},
		{
			name:   "branch tests that fail run without the others",
			main:   map[string]string{"calc/a_test.go": first},
			branch: map[string]string{"calc/b_test.go": needsFirst},
			rows:   []string{neg},
			wantLines: []string{
				"the branch's tests fail on HEAD run alone: every row runs every test",
				"KILLED neg: TestSign",
			},
			wantRuns: []string{"^(TestNeedsFirst)$", ""},
		},
		{
			name:   "rows that don't apply stop the run",
			branch: map[string]string{"calc/zero_test.go": fixtureZeroTest},
			rows: []string{
				neg,
				"gone\tcalc/sign.go\tn == 9\tn == 0",
				"short\tcalc/sign.go\tn == 0",
			},
			wantLines: []string{
				"PATCH FAILED gone: old occurs 0 times",
				"PATCH FAILED short: the row has 3 cells, want 4 to 6",
			},
			wantExit: 1,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			commit := func(message string, files map[string]string) {
				for name, content := range files {
					writeFile(t, filepath.Join(repo, name), content)
				}
				git(t, repo, "add", ".")
				git(t, repo, "commit", "-q", "--allow-empty", "-m", message)
			}
			commit("main", tc.main)
			git(t, repo, "update-ref", "refs/remotes/origin/main", "HEAD")
			commit("branch", tc.branch)
			path, record := recordingGo(t)

			out, exit := runMutate(t, repo, tc.args, tc.rows, "PATH="+path)
			if out != strings.Join(tc.wantLines, "\n")+"\n" || exit != tc.wantExit {
				t.Errorf("mutate.sh printed (exit %d):\n%s\nwant (exit %d):\n%s",
					exit, out, tc.wantExit, strings.Join(tc.wantLines, "\n"))
			}
			if got := recordedRuns(t, record); !slices.Equal(got, tc.wantRuns) {
				t.Errorf("mutate.sh ran go test with -run %q, want %q", got, tc.wantRuns)
			}
		})
	}
}

// recordingGo returns a PATH on which go appends its arguments to the file record, then runs.
func recordingGo(t *testing.T) (path, record string) {
	t.Helper()
	goTool, err := exec.LookPath("go")
	if err != nil {
		t.Fatal(err)
	}
	dir := t.TempDir()
	record = filepath.Join(dir, "record")
	script := fmt.Sprintf("#!/bin/sh\necho \"$*\" >> %q\nexec %q \"$@\"\n", record, goTool)
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH"), record
}

// recordedRuns returns the -run of each go test recordingGo recorded, "" for one without.
func recordedRuns(t *testing.T, record string) []string {
	t.Helper()
	b, err := os.ReadFile(record)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	if err != nil {
		t.Fatal(err)
	}
	var runs []string
	for line := range strings.Lines(string(b)) {
		fields := strings.Fields(line)
		if len(fields) == 0 || fields[0] != "test" {
			continue
		}
		run := ""
		if i := slices.Index(fields, "-run"); i >= 0 && i+1 < len(fields) {
			run = fields[i+1]
		}
		runs = append(runs, run)
	}
	return runs
}
