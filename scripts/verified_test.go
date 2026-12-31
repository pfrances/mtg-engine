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
// check they run is appended to the file record. The lint fails on a tree holding redlint and
// the tests on one holding redtest, and either when FAKE_FAIL names it. The lint of a tree
// holding leftgen leaves an untracked gen.txt behind, and that of one holding lockindex an index
// no git command can then change.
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
	check := func(name, run string) string {
		return "echo " + run + " >> '" + v.record + "'; [ \"$FAKE_FAIL\" != " + name + " ] && [ ! -e red" + name + " ]"
	}
	fakes := map[string]string{
		"go": `case $1 in
version) [ -n "$FAKE_MUTE" ] || echo "go version $FAKE_GO" ;;
env) shift; for name; do printenv "$name" || echo; done ;;
vet) ` + check("vet", "vet") + ` ;;
test) cat >/dev/null
if [ -n "$FAKE_NEST" ]; then
	FAKE_NEST= bash "$FAKE_NEST" HEAD~1..HEAD >/dev/null && echo nested-ok >> '` + v.record + `'
fi
` + check("test", `"test:$2"`) + `
status=$?
while [ -n "$FAKE_BLOCK" ] && [ -e "$FAKE_BLOCK" ]; do sleep 0.05; done
[ $status = 0 ] ;;
esac`,
		"golangci-lint": `case $1 in
--version) echo "golangci-lint $FAKE_LINT" ;;
run) [ ! -e leftgen ] || : >gen.txt
[ ! -e lockindex ] || : >"$(git rev-parse --git-dir)/index.lock"
` + check("lint", "lint") + ` ;;
esac`,
		"task": `case $1 in
--version) echo "$FAKE_TASK" ;;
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
// env added, and returns the checks it ran, its output and whether it succeeded.
func (v *verifying) run(script, stdin string, env []string, args ...string) (checks []string, out string, ok bool) {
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
	ran, readErr := os.ReadFile(v.record)
	if readErr != nil {
		v.t.Fatal(readErr)
	}
	return strings.Fields(string(ran)), string(b), err == nil
}

func (v *verifying) percommit(env ...string) (checks []string, out string) {
	v.t.Helper()
	checks, out, _ = v.run("percommit.sh", "", env, "HEAD~1..HEAD")
	return checks, out
}

// push runs the pre-push hook as git does for a push of each commit to a branch.
func (v *verifying) push(env []string, commits ...string) (checks []string, out string, ok bool) {
	v.t.Helper()
	var lines strings.Builder
	for _, commit := range commits {
		sha := strings.TrimSpace(git(v.t, v.repo, "rev-parse", commit))
		lines.WriteString("refs/heads/x " + sha + " refs/heads/x " + strings.Repeat("0", 40) + "\n")
	}
	return v.run(filepath.Join("..", ".githooks", "pre-push"), lines.String(), env)
}

// commit commits the file, or its removal when content is empty.
func commit(t *testing.T, repo, file, content string) {
	t.Helper()
	if content == "" {
		git(t, repo, "rm", "-q", file)
	} else {
		writeFile(t, filepath.Join(repo, file), content)
		git(t, repo, "add", file)
	}
	git(t, repo, "commit", "-q", "-m", file)
}

// The checks of a commit that is the tip of its range, and of one below it.
func tipChecks() []string    { return []string{"lint", "test:./..."} }
func middleChecks() []string { return []string{"lint"} }

// TestPercommitSkipsAPassedTree runs percommit.sh twice: the second run checks the commit again
// unless the first passed, on the same tree, with the same tools and environment.
func TestPercommitSkipsAPassedTree(t *testing.T) {
	t.Parallel()
	all := tipChecks()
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
		{name: "another task", second: []string{"FAKE_TASK=2"}, want: all},
		{name: "other go flags", second: []string{"GOFLAGS=-run=TestNone"}, want: all},
		{name: "another slot", first: []string{"MTG_SLOT_HELD=1"}, second: []string{"MTG_SLOT_HELD=2", "MTG_SLOT_DIR=/elsewhere"}},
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

// TestPercommitTestsTheTipAlone runs percommit.sh on a range of two commits: each is linted, and
// the full suite runs on the tip alone, so only a lint fails a commit below it.
func TestPercommitTestsTheTipAlone(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name      string
		red       string // the file the middle commit holds and the tip removes
		wantOK    bool
		wantLines []string // the start of each commit's line, oldest first
	}{
		{name: "a green range", red: "other", wantOK: true, wantLines: []string{"ok   ", "ok   "}},
		{name: "a middle commit with a red test", red: "redtest", wantOK: true, wantLines: []string{"ok   ", "ok   "}},
		{name: "a middle commit with a red lint", red: "redlint", wantLines: []string{"FAIL ", "ok   "}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			commit(t, v.repo, tc.red, "x\n")
			commit(t, v.repo, tc.red, "")

			checks, out, ok := v.run("percommit.sh", "", nil, "HEAD~2..HEAD")

			if want := append(middleChecks(), tipChecks()...); !slices.Equal(checks, want) || ok != tc.wantOK {
				t.Errorf("ran %q, succeeded %t, want %q and %t:\n%s", checks, ok, want, tc.wantOK, out)
			}
			var lines []string
			for line := range strings.Lines(out) {
				if strings.HasPrefix(line, "ok   ") || strings.HasPrefix(line, "FAIL ") {
					lines = append(lines, line[:5])
				}
			}
			if !slices.Equal(lines, tc.wantLines) {
				t.Errorf("commit lines %q, want %q:\n%s", lines, tc.wantLines, out)
			}
		})
	}
}

// TestPercommitChecksTheCommitItNames runs percommit.sh on two commits, the lint of the first
// leaving something in the way of the checkout of the second: the second is checked out all the
// same or fails, and no check of the first passes for its own.
func TestPercommitChecksTheCommitItNames(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		left  string // the file of the first commit that has its lint leave something
		want  []string
		wantP []string // the checks of a push of the second commit, afterwards
	}{
		{name: "an untracked file the second tracks", left: "leftgen", want: append(middleChecks(), tipChecks()...), wantP: tipChecks()},
		{name: "a checkout that fails", left: "lockindex", want: middleChecks(), wantP: tipChecks()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			commit(t, v.repo, tc.left, "x\n")
			git(t, v.repo, "rm", "-q", tc.left)
			writeFile(t, filepath.Join(v.repo, "gen.txt"), "x\n")
			writeFile(t, filepath.Join(v.repo, "redtest"), "x\n")
			git(t, v.repo, "add", "gen.txt", "redtest")
			git(t, v.repo, "commit", "-q", "-m", "red")

			checks, out, ok := v.run("percommit.sh", "", nil, "HEAD~2..HEAD")

			if !slices.Equal(checks, tc.want) || ok || !strings.Contains(out, "\nFAIL ") {
				t.Errorf("ran %q, succeeded %t, want %q and a FAIL of the second commit:\n%s", checks, ok, tc.want, out)
			}
			if checks, out, ok := v.push(nil, "HEAD"); !slices.Equal(checks, tc.wantP) || ok {
				t.Errorf("the push ran %q, succeeded %t, want %q refused:\n%s", checks, ok, tc.wantP, out)
			}
		})
	}
}

// TestPrePushFindsPercommitsRecords runs percommit.sh on a range, then pushes a commit of it:
// the hook runs nothing on a tip percommit.sh passed, whatever go variables either was run
// with that change nothing it builds, and checks in full a commit percommit.sh only linted.
func TestPrePushFindsPercommitsRecords(t *testing.T) {
	t.Parallel()
	// What mise sets for go in what its shims run, as task does: a shell has none of it.
	shim := []string{"GOROOT=/mise/go", "GOBIN=/mise/go/bin"}
	tests := []struct {
		name            string
		percommit, push []string
		commit          string
		want            []string
	}{
		{name: "the tip", commit: "HEAD"},
		{name: "the tip, checked with -trimpath set", percommit: []string{"GOFLAGS=-trimpath"}, commit: "HEAD"},
		{name: "the tip, pushed with -trimpath set", push: []string{"GOFLAGS=-trimpath"}, commit: "HEAD"},
		{name: "the tip, checked under a shim", percommit: shim, commit: "HEAD"},
		{name: "the tip, pushed under a shim", push: shim, commit: "HEAD"},
		{name: "a middle commit", commit: "HEAD~1", want: tipChecks()},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			commit(t, v.repo, "one", "1\n")
			commit(t, v.repo, "two", "2\n")
			if _, out, ok := v.run("percommit.sh", "", tc.percommit, "HEAD~2..HEAD"); !ok {
				t.Fatalf("percommit.sh failed:\n%s", out)
			}
			if checks, out, ok := v.push(tc.push, tc.commit); !slices.Equal(checks, tc.want) || !ok {
				t.Errorf("the push ran %q, succeeded %t, want %q:\n%s", checks, ok, tc.want, out)
			}
		})
	}
}

// TestPrePushChecksWhatIsPushed runs the pre-push hook: the checks run on the commit each ref
// pushed points at, whatever the directory the push comes from holds, and a red one refuses the
// push.
func TestPrePushChecksWhatIsPushed(t *testing.T) {
	t.Parallel()
	// branch leaves the commit holding the red file on the branch red, not checked out.
	branch := func(red string) func(t *testing.T, repo string) {
		return func(t *testing.T, repo string) {
			t.Helper()
			git(t, repo, "checkout", "-q", "-b", "red")
			commit(t, repo, red, "x\n")
			git(t, repo, "checkout", "-q", "-")
		}
	}
	tests := []struct {
		name    string
		before  func(t *testing.T, repo string)
		commits []string
		want    []string
		wantOK  bool
	}{
		{name: "HEAD", commits: []string{"HEAD"}, want: tipChecks(), wantOK: true},
		{name: "a red tip that isn't checked out", before: branch("redtest"), commits: []string{"red"}, want: tipChecks()},
		{name: "a red lint that isn't checked out", before: branch("redlint"), commits: []string{"red"}, want: middleChecks()},
		{name: "a green commit from a red directory", before: func(t *testing.T, repo string) {
			t.Helper()
			writeFile(t, filepath.Join(repo, "redtest"), "x\n")
		}, commits: []string{"HEAD"}, want: tipChecks(), wantOK: true},
		{
			name: "two refs, the first red", before: branch("redtest"),
			commits: []string{"red", "HEAD"}, want: append(tipChecks(), tipChecks()...),
		},
		{name: "an annotated tag", before: func(t *testing.T, repo string) {
			t.Helper()
			git(t, repo, "tag", "-a", "-m", "v1", "v1")
		}, commits: []string{"v1"}, want: tipChecks(), wantOK: true},
		{name: "a merge, checked alone", before: func(t *testing.T, repo string) {
			t.Helper()
			branch("side")(t, repo)
			git(t, repo, "merge", "-q", "--no-ff", "-m", "merge", "red")
		}, commits: []string{"HEAD"}, want: tipChecks(), wantOK: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			v := newVerifying(t)
			// The fixture's two commits share a tree: a branch of its own makes the merge's
			// commits differ from it.
			if tc.before != nil {
				tc.before(t, v.repo)
			}
			if checks, out, ok := v.push(nil, tc.commits...); !slices.Equal(checks, tc.want) || ok != tc.wantOK {
				t.Errorf("the push ran %q, succeeded %t, want %q and %t:\n%s", checks, ok, tc.want, tc.wantOK, out)
			}
		})
	}
}

// TestPrePushDeletedRef pushes the deletion of a branch: there is nothing to check.
func TestPrePushDeletedRef(t *testing.T) {
	t.Parallel()
	v := newVerifying(t)
	line := "(delete) " + strings.Repeat("0", 40) + " refs/heads/x " + strings.Repeat("1", 40) + "\n"
	if checks, out, ok := v.run(filepath.Join("..", ".githooks", "pre-push"), line, nil); len(checks) != 0 || !ok {
		t.Errorf("the push ran %q, succeeded %t:\n%s", checks, ok, out)
	}
}

// TestPercommitRecordsItsTime runs percommit.sh green then red: each run adds a line giving
// its range, its count of commits, its wall time, the machine's load and its outcome.
func TestPercommitRecordsItsTime(t *testing.T) {
	t.Parallel()
	v := newVerifying(t)
	log := filepath.Join(t.TempDir(), "made", "percommit.log")
	v.percommit("MTG_PERCOMMIT_LOG=" + log)
	v.percommit("MTG_PERCOMMIT_LOG="+log, "FAKE_FAIL=lint", "FAKE_GO=go2")

	got, err := os.ReadFile(filepath.Clean(log))
	if err != nil {
		t.Fatal(err)
	}
	line := `\d{4}-\d\d-\d\dT\d\d:\d\d:\d\dZ range=HEAD~1\.\.HEAD commits=1 wall=\d+s waited=0s load=[\d.]+ `
	if want := "^" + line + "ok\n" + line + "FAIL\n$"; !regexp.MustCompile(want).Match(got) {
		t.Errorf("percommit.sh logged %q, want to match %q", got, want)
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
