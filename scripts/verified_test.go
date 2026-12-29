package scripts_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// verifying is a fixture repository of two commits, with go, golangci-lint and task faked: each
// check they run is appended to the file record, and fails when FAKE_FAIL names it.
type verifying struct {
	t           *testing.T
	repo        string
	bin, record string
	dir         string // where the passed trees are recorded
}

func newVerifying(t *testing.T) *verifying {
	t.Helper()
	v := &verifying{t: t, repo: newFixtureRepo(t), bin: t.TempDir(), dir: t.TempDir()}
	v.record = filepath.Join(v.bin, "record")
	git(t, v.repo, "commit", "-q", "--allow-empty", "-m", "second")
	check := func(name string) string {
		return "echo " + name + " >> '" + v.record + "'; [ \"$FAKE_FAIL\" != " + name + " ]"
	}
	fakes := map[string]string{
		"go": `case $1 in
version) [ -n "$FAKE_MUTE" ] || echo "go version $FAKE_GO" ;;
env) shift; for name; do printenv "$name" || echo; done ;;
vet) ` + check("vet") + ` ;;
test) ` + check("test") + ` ;;
esac`,
		"golangci-lint": `case $1 in
--version) echo "golangci-lint $FAKE_LINT" ;;
run) ` + check("lint") + ` ;;
esac`,
		"task": `case $1 in
--version) echo "$FAKE_TASK" ;;
check) ` + check("check") + ` ;;
esac`,
	}
	for name, body := range fakes {
		if err := os.WriteFile(filepath.Join(v.bin, name), []byte("#!/bin/sh\n"+body+"\n"), 0o700); err != nil {
			t.Fatal(err)
		}
	}
	return v
}

// run runs the script of the path relative to this package in the repository, with stdin and
// env added, and returns the checks it ran and its output.
func (v *verifying) run(script, stdin string, env []string, args ...string) (checks []string, out string) {
	v.t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		v.t.Fatal(err)
	}
	if err := os.WriteFile(v.record, nil, 0o600); err != nil {
		v.t.Fatal(err)
	}
	cmd := exec.CommandContext(v.t.Context(), "bash", append([]string{abs}, args...)...)
	cmd.Dir = v.repo
	cmd.Stdin = strings.NewReader(stdin)
	cmd.Env = isolatedEnv(append([]string{
		"PATH=" + v.bin + string(os.PathListSeparator) + os.Getenv("PATH"),
		"MTG_VERIFIED_DIR=" + v.dir, "GOFLAGS=", "GOWORK=", "FAKE_FAIL=",
	}, env...)...)
	b, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		v.t.Fatalf("running %s: %v", script, err)
	}
	ran, err := os.ReadFile(v.record)
	if err != nil {
		v.t.Fatal(err)
	}
	return strings.Fields(string(ran)), string(b)
}

func (v *verifying) percommit(env ...string) (checks []string, out string) {
	v.t.Helper()
	return v.run("percommit.sh", "", env, "HEAD~1..HEAD")
}

// push runs the pre-push hook as git does for a push of the commit to a branch.
func (v *verifying) push(commit string, env ...string) (checks []string, out string) {
	v.t.Helper()
	sha := strings.TrimSpace(git(v.t, v.repo, "rev-parse", commit))
	line := "refs/heads/x " + sha + " refs/heads/x " + strings.Repeat("0", 40) + "\n"
	return v.run(filepath.Join("..", ".githooks", "pre-push"), line, env)
}

// TestPercommitSkipsAPassedTree runs percommit.sh twice: the second run checks the commit again
// unless the first passed, on the same tree, with the same tools and environment.
func TestPercommitSkipsAPassedTree(t *testing.T) {
	t.Parallel()
	all := []string{"lint", "vet", "test"}
	tests := []struct {
		name          string
		first, second []string
		between       func(t *testing.T, repo string)
		want          []string
	}{
		{name: "the same commit"},
		{name: "another commit of the same tree", between: func(t *testing.T, repo string) {
			t.Helper()
			git(t, repo, "commit", "-q", "--amend", "--allow-empty", "-m", "reworded")
		}},
		{name: "a changed tree", between: func(t *testing.T, repo string) {
			t.Helper()
			writeFile(t, filepath.Join(repo, "app", "app.go"), "package app // changed\n")
			git(t, repo, "commit", "-q", "-am", "change")
		}, want: all},
		{name: "a go that tells no version", first: []string{"FAKE_MUTE=1"}, second: []string{"FAKE_MUTE=1"}, want: all},
		{name: "a failed run", first: []string{"FAKE_FAIL=test"}, want: all},
		{name: "another go", second: []string{"FAKE_GO=go2"}, want: all},
		{name: "another golangci-lint", second: []string{"FAKE_LINT=2"}, want: all},
		{name: "other go flags", second: []string{"GOFLAGS=-run=TestNone"}, want: all},
		{name: "a variable the tests read", second: []string{"UPDATE_GOLDEN=1"}, want: all},
		{name: "a go.work, whose modules are no part of the tree", first: []string{"GOWORK=/w/go.work"}, second: []string{"GOWORK=/w/go.work"}, want: all},
		{name: "an overlay", first: []string{"GOFLAGS=-overlay=o.json"}, second: []string{"GOFLAGS=-overlay=o.json"}, want: all},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			if checks, out := v.percommit(tc.first...); len(checks) == 0 {
				t.Fatalf("the first run ran no check:\n%s", out)
			}
			if tc.between != nil {
				tc.between(t, v.repo)
			}
			checks, out := v.percommit(tc.second...)
			if !slices.Equal(checks, tc.want) || !strings.HasPrefix(out, "ok   ") ||
				strings.Contains(out, "passed before") != (tc.want == nil) {
				t.Errorf("the second run ran %q, want %q:\n%s", checks, tc.want, out)
			}
		})
	}
}

// TestPrePush runs the pre-push hook: it runs task check unless every tree pushed passed it
// before, and records a pass only of a working tree that held HEAD's tree and nothing more.
func TestPrePush(t *testing.T) {
	t.Parallel()
	check := []string{"check"}
	write := func(name string) func(t *testing.T, repo string) {
		return func(t *testing.T, repo string) {
			t.Helper()
			writeFile(t, filepath.Join(repo, name), "package calc\n")
		}
	}
	tests := []struct {
		name    string
		before  func(t *testing.T, repo string) // before the first push
		between func(t *testing.T, repo string)
		env     []string // of the first push
		second  []string
		want    []string // the second push's checks
	}{
		{name: "pushed again"},
		{name: "after a failure", env: []string{"FAKE_FAIL=check"}, want: check},
		{name: "another task", second: []string{"FAKE_TASK=2"}, want: check},
		{name: "a changed commit", between: func(t *testing.T, repo string) {
			t.Helper()
			write("calc/more.go")(t, repo)
			git(t, repo, "add", ".")
			git(t, repo, "commit", "-q", "-m", "more")
		}, want: check},
		{name: "a modified file", before: write("calc/twice.go"), want: check},
		{name: "an untracked file", before: write("calc/new.go"), want: check},
		{name: "an ignored Go file", before: func(t *testing.T, repo string) {
			t.Helper()
			writeFile(t, filepath.Join(repo, ".git", "info", "exclude"), "new.go\n")
			write("calc/new.go")(t, repo)
		}, want: check},
		{name: "a change status is told not to see", before: func(t *testing.T, repo string) {
			t.Helper()
			git(t, repo, "update-index", "--assume-unchanged", "calc/twice.go")
			write("calc/twice.go")(t, repo)
		}, want: check},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			if tc.before != nil {
				tc.before(t, v.repo)
			}
			if checks, out := v.push("HEAD", tc.env...); !slices.Equal(checks, check) {
				t.Fatalf("the first push ran %q, want %q:\n%s", checks, check, out)
			}
			if tc.between != nil {
				tc.between(t, v.repo)
			}
			if checks, out := v.push("HEAD", tc.second...); !slices.Equal(checks, tc.want) {
				t.Errorf("the second push ran %q, want %q:\n%s", checks, tc.want, out)
			}
		})
	}
}

// TestPassedSuitesStayApart passes percommit.sh, whose tests are -short, on a tree, then pushes
// it: the pre-push hook still runs the full suite.
func TestPassedSuitesStayApart(t *testing.T) {
	t.Parallel()
	v := newVerifying(t)
	v.percommit()
	if checks, out := v.push("HEAD"); !slices.Equal(checks, []string{"check"}) {
		t.Errorf("the push ran %q, want task check:\n%s", checks, out)
	}
}

// TestVerifiedRecordCoversTheTestsVariables checks that each environment variable a test reads to
// decide what it does is one verified-record.sh names a record by.
func TestVerifiedRecordCoversTheTestsVariables(t *testing.T) {
	t.Parallel()
	script, err := os.ReadFile("verified-record.sh")
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`(?m)^variables=\$\(env \| grep -E '([^']+)'`).FindSubmatch(script)
	if named == nil {
		t.Fatal("verified-record.sh takes no variables of env")
	}
	covered := regexp.MustCompile(string(named[1]))
	read := regexp.MustCompile(`os\.(?:Getenv|LookupEnv)\("([^"]+)"\)`)
	var missed []string
	err = filepath.WalkDir("..", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && d.Name() != ".." && strings.HasPrefix(d.Name(), ".") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(filepath.Clean(path))
		if err != nil {
			return err
		}
		for _, m := range read.FindAllSubmatch(src, -1) {
			if name := string(m[1]); name != "PATH" && !covered.MatchString(name+"=") {
				missed = append(missed, name+" in "+path)
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if len(missed) > 0 {
		t.Errorf("verified-record.sh leaves out of a record's name: %s", strings.Join(missed, ", "))
	}
}
