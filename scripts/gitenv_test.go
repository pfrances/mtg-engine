package scripts_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// isolatedEnv returns the environment the tests run git and the scripts in: their own without
// any GIT_* variable, then extra. A git hook exports GIT_DIR and others to what it runs, the
// pre-push hook's task check running these tests: inherited, they would send the git commands
// meant for a fixture to the repository being pushed. percommit.sh, which the pre-push hook runs,
// finds no place to record a passed tree, so that no fixture's run is skipped or kept, unless
// extra names one. Its time is logged nowhere, likewise, and no heavy script waits for one of the
// machine's slots, which the run of these tests may hold one of.
func isolatedEnv(extra ...string) []string {
	var env []string
	for _, kv := range os.Environ() {
		if !strings.HasPrefix(kv, "GIT_") {
			env = append(env, kv)
		}
	}
	return append(append(env, "MTG_VERIFIED_DIR=/dev/null/none", "MTG_PERCOMMIT_LOG=/dev/null",
		"MTG_SLOT_HELD=test"), extra...)
}

// git runs git in dir with isolatedEnv and returns its output, failing the test when it fails.
func git(t *testing.T, dir string, args ...string) string {
	t.Helper()
	args = append([]string{
		"-c", "user.name=fixture", "-c", "user.email=fixture@example.com",
		"-c", "core.hooksPath=/dev/null", "-c", "commit.gpgsign=false",
	}, args...)
	cmd := exec.CommandContext(t.Context(), "git", args...)
	cmd.Dir = dir
	cmd.Env = isolatedEnv()
	out, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("git %v in %s: %v\n%s", args, dir, err, out)
	}
	return string(out)
}

// repoState returns what a git command acting on the repository at dir by mistake would
// change: its config, its HEAD, the commit HEAD names and the status of its tree and index.
func repoState(t *testing.T, dir string) string {
	t.Helper()
	config, err := os.ReadFile(filepath.Join(dir, ".git", "config"))
	if err != nil {
		t.Fatal(err)
	}
	return string(config) + git(t, dir, "rev-parse", "--symbolic-full-name", "HEAD") + git(t, dir, "rev-parse", "HEAD") +
		git(t, dir, "status", "--porcelain", "--untracked-files=all")
}

// newDecoy returns a repository holding one commit, a staged change and a new file, for a test
// to point a hook's GIT_DIR at.
func newDecoy(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()
	git(t, dir, "init", "-q")
	writeFile(t, filepath.Join(dir, "kept.txt"), "kept\n")
	writeFile(t, filepath.Join(dir, "staged.txt"), "staged\n")
	git(t, dir, "add", "kept.txt")
	git(t, dir, "commit", "-q", "-m", "decoy")
	git(t, dir, "add", "staged.txt")
	writeFile(t, filepath.Join(dir, "new.txt"), "new\n")
	return dir
}

// TestFixturesIgnoreHookGitDir builds the fixtures of the tests with GIT_DIR set, as when the
// pre-push hook runs them: the repository it names is left as it was. Run by that hook, they once
// committed on the branch being pushed, replaced its index and set core.bare in its config.
func TestFixturesIgnoreHookGitDir(t *testing.T) {
	decoy := newDecoy(t)
	before := repoState(t, decoy)
	t.Setenv("GIT_DIR", filepath.Join(decoy, ".git"))

	// A subtest, so that the decoy is checked even when a fixture fails on it.
	t.Run("fixtures", func(t *testing.T) {
		newFixtureRepo(t)
		f := newFixture(t)
		f.commit(f.agent("agent-x", "feat/x"), "work")
	})

	if after := repoState(t, decoy); after != before {
		t.Errorf("the fixtures changed the repository of GIT_DIR from\n%s\nto\n%s", before, after)
	}
}

// TestScriptsIgnoreHookGitDir runs the scripts that run git in other worktrees than the one
// they start in with GIT_DIR and GIT_WORK_TREE naming that one, as a hook may export them, go
// and golangci-lint faked: percommit.sh and bench.sh check commits out in their throwaway
// worktree and mutate.sh cleans its own between rows, leaving the HEAD, index and tree they
// start in as they were; wt-clean.sh -f removes a merged agent worktree by its own status.
func TestScriptsIgnoreHookGitDir(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		args   []string
		goOut  string
		goCode int
		want   string
	}{
		{name: "percommit.sh", args: []string{"HEAD~1..HEAD"}, want: "ok   "},
		{
			name:  "bench.sh",
			args:  []string{"HEAD~1", "HEAD"},
			goOut: benchOutput(runs("no_clones", 133040, 133040, 133040)...),
			want:  "BenchmarkGame/no_clones",
		},
		{name: "mutate.sh", goOut: "--- FAIL: TestSign (0.00s)\nFAIL\n", goCode: 1, want: "KILLED neg: TestSign"},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			writeFile(t, filepath.Join(repo, "app", "app.go"), "package app\n\n// Run is the app.\nfunc Run() {}\n")
			git(t, repo, "commit", "-q", "-am", "app")
			writeFile(t, filepath.Join(repo, "calc", "twice.go"), "package calc\n")
			writeFile(t, filepath.Join(repo, "draft.txt"), "draft\n")
			before := repoState(t, repo)
			path, record := fakeGo(t, tc.goOut, tc.goCode)
			if err := os.WriteFile(filepath.Join(filepath.Dir(record), "golangci-lint"), []byte("#!/bin/sh\n"), 0o700); err != nil {
				t.Fatal(err)
			}
			args := tc.args
			if tc.name == "mutate.sh" {
				args = []string{writeOutput(t, "table.tsv", "neg\tcalc/sign.go\tn < 0\tn > 0\n")}
			}
			script, err := filepath.Abs(tc.name)
			if err != nil {
				t.Fatal(err)
			}
			cmd := exec.CommandContext(t.Context(), "bash", append([]string{script}, args...)...)
			cmd.Dir = repo
			cmd.Env = isolatedEnv("PATH="+path, "GIT_DIR="+filepath.Join(repo, ".git"), "GIT_WORK_TREE="+repo)
			out, err := cmd.CombinedOutput()
			if err != nil || !strings.Contains(string(out), tc.want) {
				t.Errorf("%s: %v, want an output holding %q\n%s", tc.name, err, tc.want, out)
			}
			if after := repoState(t, repo); after != before {
				t.Errorf("%s changed the repository it runs in from\n%s\nto\n%s", tc.name, before, after)
			}
		})
	}
	t.Run("wt-clean.sh", func(t *testing.T) {
		t.Parallel()
		f := newFixture(t)
		f.agent("agent-done", "feat/done")
		writeFile(t, filepath.Join(f.agent("agent-draft", "feat/draft"), "draft.txt"), "draft\n")
		script, err := filepath.Abs("wt-clean.sh")
		if err != nil {
			t.Fatal(err)
		}
		cmd := exec.CommandContext(t.Context(), "bash", script, "-f")
		cmd.Dir = f.clone
		cmd.Env = append(slices.Clone(f.env), "GIT_DIR="+filepath.Join(f.clone, ".git"), "GIT_WORK_TREE="+f.clone)
		out, err := cmd.CombinedOutput()
		if err != nil {
			t.Fatalf("wt-clean.sh -f: %v\n%s", err, out)
		}
		if got, want := f.worktrees(), []string{"agent-draft"}; !slices.Equal(got, want) {
			t.Errorf("wt-clean.sh -f left worktrees %q, want %q, the agents' own status read\n%s", got, want, out)
		}
	})
}

// writeFile writes the content to the file at path.
func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}
