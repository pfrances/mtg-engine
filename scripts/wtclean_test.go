package scripts_test

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"syscall"
	"testing"
)

// fixture is a clone of a temporary bare origin, with its own git config, $TMPDIR, PATH and go
// build cache, in which wt-clean.sh runs as it does in the repo, and never trims the machine's
// cache.
type fixture struct {
	t     *testing.T
	clone string
	env   []string
}

// newFixture makes the origin with one commit on main and clones it.
func newFixture(t *testing.T) *fixture {
	t.Helper()
	root := t.TempDir()
	config := filepath.Join(root, "gitconfig")
	err := os.WriteFile(config, []byte("[user]\n\tname = t\n\temail = t@example.com\n[init]\n\tdefaultBranch = main\n"), 0o600)
	if err != nil {
		t.Fatal(err)
	}
	bin := filepath.Join(root, "bin")
	tmp := filepath.Join(root, "tmp")
	for _, d := range []string{bin, tmp} {
		if err := os.Mkdir(d, 0o700); err != nil {
			t.Fatal(err)
		}
	}
	f := &fixture{t: t, clone: filepath.Join(root, "clone"), env: isolatedEnv(
		"GIT_CONFIG_GLOBAL="+config,
		"GIT_CONFIG_NOSYSTEM=1",
		"TMPDIR="+tmp,
		"GOCACHE="+filepath.Join(root, "gocache"),
		"PATH="+bin+string(os.PathListSeparator)+os.Getenv("PATH"),
	)}
	f.run(root, "git", "init", "-q", "--bare", "origin.git")
	f.run(root, "git", "clone", "-q", "origin.git", "clone")
	f.commit(f.clone, "base")
	f.run(f.clone, "git", "push", "-q", "origin", "main")
	f.fakeGh("exit 1")
	return f
}

// run runs a command in dir and returns its output, failing the test when it fails.
func (f *fixture) run(dir, name string, args ...string) string {
	f.t.Helper()
	cmd := exec.CommandContext(f.t.Context(), name, args...)
	cmd.Dir = dir
	cmd.Env = f.env
	out, err := cmd.CombinedOutput()
	if err != nil {
		f.t.Fatalf("%s %s in %s: %v\n%s", name, strings.Join(args, " "), dir, err, out)
	}
	return string(out)
}

// commit commits a new file named after msg in dir and returns the commit's sha.
func (f *fixture) commit(dir, msg string) string {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, msg+".txt"), []byte(msg+"\n"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.run(dir, "git", "add", msg+".txt")
	f.run(dir, "git", "commit", "-q", "-m", msg)
	return strings.TrimSpace(f.run(dir, "git", "rev-parse", "HEAD"))
}

// agent adds the agent worktree .claude/worktrees/<name> on a new branch at origin/main and
// returns its path.
func (f *fixture) agent(name, branch string) string {
	f.t.Helper()
	w := filepath.Join(f.clone, ".claude", "worktrees", name)
	f.run(f.clone, "git", "worktree", "add", "-q", "-b", branch, w, "origin/main")
	return w
}

// age sets the time of the worktree's files, its gitdir's logs/HEAD and index to when,
// a date touch -d reads.
func (f *fixture) age(w, when string) {
	f.t.Helper()
	gitdir := strings.TrimSpace(f.run(w, "git", "rev-parse", "--absolute-git-dir"))
	f.run(w, "find", ".", filepath.Join(gitdir, "logs", "HEAD"), filepath.Join(gitdir, "index"),
		"-exec", "touch", "-h", "-d", when, "{}", "+")
}

// wtClean runs wt-clean.sh in the clone and returns its output.
func (f *fixture) wtClean(args ...string) string {
	f.t.Helper()
	script, err := filepath.Abs("wt-clean.sh")
	if err != nil {
		f.t.Fatal(err)
	}
	return f.run(f.clone, "bash", append([]string{script}, args...)...)
}

// line returns the line of out whose fields include word, failing the test when none does.
func (f *fixture) line(out, word string) []string {
	f.t.Helper()
	for l := range strings.Lines(out) {
		if fields := strings.Fields(l); slices.Contains(fields, word) {
			return fields
		}
	}
	f.t.Fatalf("no line names %s in:\n%s", word, out)
	return nil
}

// touch sets the time of the worktree's gitdir file name (logs/HEAD, index) to now.
func (f *fixture) touch(w, name string) {
	f.t.Helper()
	gitdir := strings.TrimSpace(f.run(w, "git", "rev-parse", "--absolute-git-dir"))
	f.run(w, "touch", filepath.Join(gitdir, name))
}

// TestWtCleanStatus runs wt-clean.sh --status on agent worktrees: one an agent wrote in two
// hours ago; three left as they were two hours ago but for a new file, a HEAD that just moved
// (a checkout, a reset) or an index that just changed (a git add); and one whose directory is
// gone. Each line gives the branch, the tip, the commits ahead of and behind
// origin/main, the count of changed files, the lock and the time since the last activity; the
// worktrees changed in the last 30 minutes are ACTIVE.
func TestWtCleanStatus(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	idle := f.agent("agent-idle", "feat/idle")
	tip := f.commit(idle, "work")
	f.age(idle, "2 hours ago")
	f.commit(f.clone, "later")
	f.commit(f.clone, "later-still")
	f.run(f.clone, "git", "push", "-q", "origin", "main")
	busy := f.agent("agent-busy", "feat/busy")
	f.age(busy, "2 hours ago")
	if err := os.WriteFile(filepath.Join(busy, "draft.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, name := range []string{"logs/HEAD", "index"} {
		w := f.agent("agent-"+filepath.Base(name), "feat/"+filepath.Base(name))
		f.age(w, "2 hours ago")
		f.touch(w, name)
	}
	gone := f.agent("agent-gone", "feat/gone")
	if err := os.RemoveAll(gone); err != nil {
		t.Fatal(err)
	}

	// The second run shows that the first left the idle worktree as it found it.
	for range 2 {
		out := f.wtClean("--status")
		got := f.line(out, "agent-idle")
		want := []string{"idle", "agent-idle", "feat/idle", tip[:7], "+1/-2", "dirty", "0", "lock", "none", "2h", "ago"}
		if !slices.Equal(got, want) {
			t.Errorf("--status line of the idle worktree = %q, want %q\n%s", got, want, out)
		}
	}
	out := f.wtClean("--status")
	got := f.line(out, "agent-busy")
	if got[0] != "ACTIVE" || got[5] != "dirty" || got[6] != "1" {
		t.Errorf("--status line of the busy worktree = %q, want ACTIVE with dirty 1\n%s", got, out)
	}
	for _, name := range []string{"agent-HEAD", "agent-index"} {
		if got := f.line(out, name); got[0] != "ACTIVE" {
			t.Errorf("--status line of %s = %q, want ACTIVE\n%s", name, got, out)
		}
	}
	if got := f.line(out, "agent-gone"); got[0] != "gone" {
		t.Errorf("--status line of the removed worktree = %q, want gone\n%s", got, out)
	}
	for l := range strings.Lines(out) {
		if fields := strings.Fields(l); len(fields) < 2 || !strings.HasPrefix(fields[1], "agent-") {
			t.Errorf("--status line %q names no agent worktree\n%s", l, out)
		}
	}
}

// start starts sleep in dir, as an agent's command running there, and returns its pid; the
// test kills it as it ends.
func (f *fixture) start(dir string) string {
	f.t.Helper()
	cmd := exec.CommandContext(f.t.Context(), "sleep", "300")
	cmd.Dir = dir
	if err := cmd.Start(); err != nil {
		f.t.Fatal(err)
	}
	f.t.Cleanup(func() {
		_ = cmd.Process.Kill()
		_ = cmd.Wait()
	})
	return strconv.Itoa(cmd.Process.Pid)
}

// pids returns the pids a status line names, from its last field.
func pids(line []string) []string {
	if len(line) < 2 || line[len(line)-2] != "pids" {
		return nil
	}
	return strings.Split(line[len(line)-1], ",")
}

// branch makes the branch name at from in the clone, commits a file per msg on it and returns
// its tip, leaving the clone on main.
func (f *fixture) branch(name, from string, msgs ...string) string {
	f.t.Helper()
	f.run(f.clone, "git", "switch", "-q", "-c", name, from)
	tip := ""
	for _, msg := range msgs {
		tip = f.commit(f.clone, msg)
	}
	f.run(f.clone, "git", "switch", "-q", "main")
	return tip
}

// branches returns the clone's local branches.
func (f *fixture) branches() []string {
	f.t.Helper()
	return strings.Fields(f.run(f.clone, "git", "for-each-ref", "--format=%(refname:lstrip=2)", "refs/heads"))
}

// fakeGh puts on PATH a gh that appends its arguments to the returned log and runs script.
// newFixture puts one that fails, so that no test reaches GitHub.
func (f *fixture) fakeGh(script string) string {
	f.t.Helper()
	log := filepath.Join(filepath.Dir(f.clone), "gh.log")
	body := "#!/bin/sh\necho \"$*\" >>" + log + "\n" + script + "\n"
	if err := os.WriteFile(filepath.Join(filepath.Dir(f.clone), "bin", "gh"), []byte(body), 0o700); err != nil {
		f.t.Fatal(err)
	}
	return log
}

// write commits content as the file name on the clone's current branch.
func (f *fixture) write(name, content string) {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(f.clone, name), []byte(content), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.run(f.clone, "git", "add", name)
	f.run(f.clone, "git", "commit", "-q", "-m", name)
}

// TestWtCleanBranchesWithoutGh runs wt-clean.sh where gh fails, offline: the unmerged branch
// is listed with its PRs unknown, and no git branch -D line is offered.
func TestWtCleanBranchesWithoutGh(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.branch("feat/unmerged", "main", "work")

	out := f.wtClean()

	if got := f.line(out, "feat/unmerged"); !slices.Contains(got, "unknown") {
		t.Errorf("line of feat/unmerged = %q, want its PRs unknown\n%s", got, out)
	}
	if strings.Contains(out, "branch -D") {
		t.Errorf("wt-clean.sh offers a git branch -D line without the PRs' states\n%s", out)
	}
}

// TestWtCleanBranchesProved runs wt-clean.sh, then wt-clean.sh -f, on a clone whose local
// branches are: merged into main; rebased onto main (feat/rebased, side: their commits are in
// main under other shas); the branch of an agent worktree the run removes, and of one whose
// directory is gone; half in main; holding a merge commit whose other commits are all in main
// (the merge may carry a resolution); differing from main's same commit in whitespace alone
// (feat/ws: git cherry's patch-id ignores whitespace); whose commit main took then reverted;
// whose commits main lacks though they add nothing in all (feat/netzero adds a file, then
// removes it);
// of a worktree gone with unmerged work, which the run lists once it prunes the worktree; and
// at origin/main in an agent worktree the run keeps. The dry run deletes nothing and lists
// what -f deletes: the branches main holds, proved by git alone, never main, even checked out
// nowhere, nor a branch a kept worktree holds.
func TestWtCleanBranchesProved(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.branch("feat/merged", "main", "merged-work")
	f.run(f.clone, "git", "merge", "-q", "--ff-only", "feat/merged")
	rebased := f.branch("feat/rebased", "main~1", "rebased-work")
	f.run(f.clone, "git", "cherry-pick", rebased)
	f.branch("feat/partial", "main~2", "partial-a", "partial-b")
	f.run(f.clone, "git", "cherry-pick", "feat/partial~1")
	f.branch("feat/merge-commit", "main~3", "mc-x")
	side := f.branch("side", "main~3", "mc-y")
	f.run(f.clone, "git", "switch", "-q", "feat/merge-commit")
	f.run(f.clone, "git", "merge", "-q", "--no-ff", "-m", "merge side", "side")
	f.run(f.clone, "git", "switch", "-q", "main")
	f.run(f.clone, "git", "cherry-pick", "feat/merge-commit^1", side)
	f.run(f.clone, "git", "switch", "-q", "-c", "feat/ws", "main")
	f.write("t.yml", "k:\n    v: 1\n")
	f.run(f.clone, "git", "switch", "-q", "main")
	f.write("t.yml", "k:\n  v: 1\n")
	reverted := f.branch("feat/rev", "main~1", "rev-work")
	f.run(f.clone, "git", "cherry-pick", reverted)
	f.run(f.clone, "git", "revert", "--no-edit", "HEAD")
	f.branch("feat/netzero", "main", "netzero-work")
	f.run(f.clone, "git", "switch", "-q", "feat/netzero")
	f.run(f.clone, "git", "rm", "-q", "netzero-work.txt")
	f.run(f.clone, "git", "commit", "-q", "-m", "netzero-undo")
	f.run(f.clone, "git", "switch", "-q", "main")
	f.run(f.clone, "git", "push", "-q", "origin", "main")
	f.agent("agent-done", "feat/done")
	if err := os.RemoveAll(f.agent("agent-gone", "feat/gone")); err != nil {
		t.Fatal(err)
	}
	lost := f.agent("agent-lost", "feat/lost")
	f.commit(lost, "lost-work")
	if err := os.RemoveAll(lost); err != nil {
		t.Fatal(err)
	}
	busy := f.agent("agent-busy", "feat/busy")
	if err := os.WriteFile(filepath.Join(busy, "draft.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.run(f.clone, "git", "switch", "-q", "--detach")
	all := f.branches()
	kept := []string{"feat/busy", "feat/lost", "feat/merge-commit", "feat/netzero", "feat/partial", "feat/rev", "feat/ws", "main"}

	dry := f.wtClean()
	if got := f.branches(); !slices.Equal(got, all) {
		t.Errorf("the dry run left branches %q, want all of %q\n%s", got, all, dry)
	}
	for _, b := range []string{"feat/done", "feat/gone", "feat/merged", "feat/rebased", "side"} {
		if got := f.line(dry, b); got[0] != "delete" {
			t.Errorf("the dry run's line of %s = %q, want delete\n%s", b, got, dry)
		}
	}
	if strings.Contains(dry, "feat/busy") || strings.Contains(dry, " main ") {
		t.Errorf("the dry run names feat/busy, checked out, or main\n%s", dry)
	}
	if got := f.line(dry, "feat/lost"); got[0] != "branch" {
		t.Errorf("the dry run's line of feat/lost = %q, want it listed\n%s", got, dry)
	}
	out := f.wtClean("-f")

	if got := f.branches(); !slices.Equal(got, kept) {
		t.Errorf("wt-clean.sh -f left branches %q, want %q\n%s", got, kept, out)
	}
	if got := f.line(out, "feat/lost"); got[0] != "branch" {
		t.Errorf("line of feat/lost = %q, want it listed\n%s", got, out)
	}
}

// TestWtCleanBranchesPRs runs wt-clean.sh on unmerged branches: one whose tip is the head of
// its merged PR, one whose tip is the head of its closed PR, one with another tip than its
// merged PR's head (commits after the merge, or a reused name), one with an open PR, one with
// no PR. gh runs once; each branch is listed with its PRs; the git branch -D line holds only
// the branches GitHub keeps as a PR's head, the others marked: unpushed, open, or with a tip
// that differs.
func TestWtCleanBranchesPRs(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	pushed := f.branch("feat/pushed", "main", "pushed-work")
	closed := f.branch("feat/closed", "main", "closed-work")
	f.branch("feat/reused", "main", "reused-work")
	open := f.branch("feat/open", "main", "open-work")
	f.branch("feat/local", "main", "local-work")
	ghLog := f.fakeGh("printf '%s\\n' 'feat/pushed " + pushed + " #2 MERGED' 'feat/closed " + closed +
		" #4 CLOSED' 'feat/reused " + pushed + " #1 MERGED' 'feat/open " + open + " #3 OPEN'")

	out := f.wtClean()

	if got := f.line(out, "-D"); !slices.Equal(got[3:], []string{"feat/closed", "feat/pushed"}) {
		t.Errorf("git branch -D line = %q, want the branches whose tip is a closed or merged PR's head\n%s", got, out)
	}
	for b, want := range map[string]string{"feat/reused": "differs", "feat/open": "OPEN", "feat/local": "(unpushed)"} {
		if got := f.line(out, b); !slices.Contains(got, want) {
			t.Errorf("line of %s = %q, want it marked %s\n%s", b, got, want, out)
		}
	}
	calls, err := os.ReadFile(ghLog)
	if err != nil {
		t.Fatal(err)
	}
	if n := strings.Count(string(calls), "\n"); n != 1 {
		t.Errorf("gh ran %d times, want once:\n%s", n, calls)
	}
}

// TestWtCleanBranchesNamed runs wt-clean.sh -f agent-x, as a PR is shipped: it deletes the
// branch of the worktree it removes and no other, even one main holds, and with no branch to
// list it doesn't call gh.
func TestWtCleanBranchesNamed(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.agent("agent-x", "feat/x")
	f.run(f.clone, "git", "branch", "feat/other", "main")

	dry := f.wtClean("agent-x")
	out := f.wtClean("-f", "agent-x")

	if got := f.line(dry, "feat/x"); got[0] != "delete" {
		t.Errorf("the dry run's line of feat/x = %q, want delete\n%s", got, dry)
	}
	if strings.Contains(dry, "feat/other") {
		t.Errorf("the dry run names feat/other, the branch of no named worktree\n%s", dry)
	}
	if want := []string{"feat/other", "main"}; !slices.Equal(f.branches(), want) {
		t.Errorf("wt-clean.sh -f agent-x left branches %q, want %q\n%s", f.branches(), want, out)
	}
	if _, err := os.Stat(filepath.Join(filepath.Dir(f.clone), "gh.log")); err == nil {
		t.Errorf("gh ran with no branch to list\n%s", out)
	}
}

// TestWtCleanBranchesHarness runs wt-clean.sh -f on the worktree-agent-<id> branches Claude
// Code makes: the one whose worktree agent-<id> still exists, on another branch, is kept; the
// one whose worktree is gone is deleted, and the one whose worktree the run removes, which the
// dry run lists.
func TestWtCleanBranchesHarness(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	for _, b := range []string{"worktree-agent-a1", "worktree-agent-a2", "worktree-agent-a3"} {
		f.run(f.clone, "git", "branch", b, "main")
	}
	f.commit(f.agent("agent-a1", "feat/a1"), "a1-work")
	f.agent("agent-a3", "feat/a3")

	dry := f.wtClean()
	out := f.wtClean("-f")

	if got := f.line(dry, "worktree-agent-a3"); got[0] != "delete" {
		t.Errorf("the dry run's line of worktree-agent-a3 = %q, want delete\n%s", got, dry)
	}
	if want := []string{"feat/a1", "main", "worktree-agent-a1"}; !slices.Equal(f.branches(), want) {
		t.Errorf("wt-clean.sh -f left branches %q, want %q\n%s", f.branches(), want, out)
	}
}

// TestWtCleanStatusThrowaway runs wt-clean.sh --status beside the throwaway worktrees that
// scripts/mutate.sh, percommit.sh and bench.sh make under the $TMPDIR of the agent running
// them: each one a process runs in is listed with its process, as the run of an agent whose
// own worktree sits unchanged meanwhile; the one left behind with no process is not.
func TestWtCleanStatusThrowaway(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	tmp := filepath.Join(filepath.Dir(f.clone), "tmp")
	running := map[string]string{}
	for _, run := range []string{"mutate.Ab12Cd", "percommit.Ef34Gh", "bench.Ij56Kl"} {
		tree := filepath.Join(tmp, run, "tree")
		f.run(f.clone, "git", "worktree", "add", "-q", "--detach", tree, "HEAD")
		running[run] = f.start(tree)
	}
	f.run(f.clone, "git", "worktree", "add", "-q", "--detach", filepath.Join(tmp, "percommit.Mn78Op", "tree"), "HEAD")

	out := f.wtClean("--status")

	for run, pid := range running {
		if got := f.line(out, run); got[0] != "RUNNING" || !slices.Contains(pids(got), pid) {
			t.Errorf("--status line of %s = %q, want RUNNING naming pid %s\n%s", run, got, pid, out)
		}
	}
	if strings.Contains(out, "percommit.Mn78Op") {
		t.Errorf("--status lists the throwaway worktree no process runs in\n%s", out)
	}
}

// TestWtCleanShow runs wt-clean.sh --show on an agent worktree holding a commit, a staged
// change to a file and a new file, the work to salvage: the output gives its status line, the
// commit, the new file, and the change against its tip, as a stat and as a diff.
func TestWtCleanShow(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	w := f.agent("agent-salvage", "feat/salvage")
	sha := f.commit(w, "first-step")
	if err := os.WriteFile(filepath.Join(w, "first-step.txt"), []byte("first-step\nhalf-done line\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.run(w, "git", "add", "first-step.txt")
	if err := os.WriteFile(filepath.Join(w, "new-file.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}

	out := f.wtClean("--show", "agent-salvage")

	if got := f.line(out, "agent-salvage"); got[0] != "ACTIVE" {
		t.Errorf("--show status line = %q, want the ACTIVE status line\n%s", got, out)
	}
	for _, want := range []string{sha[:7] + " first-step\n", "?? new-file.txt", "first-step.txt | 1 +", "+half-done line"} {
		if !strings.Contains(out, want) {
			t.Errorf("--show output lacks %q\n%s", want, out)
		}
	}
	if strings.Contains(out, "base") {
		t.Errorf("--show output shows base, the commit of origin/main\n%s", out)
	}
}

// wtCleanFails runs wt-clean.sh in the clone, failing the test when it succeeds, and returns
// its output.
func (f *fixture) wtCleanFails(args ...string) string {
	f.t.Helper()
	script, err := filepath.Abs("wt-clean.sh")
	if err != nil {
		f.t.Fatal(err)
	}
	cmd := exec.CommandContext(f.t.Context(), "bash", append([]string{script}, args...)...)
	cmd.Dir, cmd.Env = f.clone, f.env
	out, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); !exited {
		f.t.Errorf("wt-clean.sh %s: %v, want a failure\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// TestWtCleanShowNothing runs wt-clean.sh --show on a name no worktree has, and on a worktree
// whose directory is gone: both fail, the first naming the worktree it lacks, the second the
// tip its commits are found from.
func TestWtCleanShowNothing(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	w := f.agent("agent-gone", "feat/gone")
	tip := f.commit(w, "gone-work")
	if err := os.RemoveAll(w); err != nil {
		t.Fatal(err)
	}

	if out := f.wtCleanFails("--show", "agent-none"); !strings.Contains(out, "agent-none") {
		t.Errorf("--show agent-none doesn't name the worktree it lacks\n%s", out)
	}
	if out := f.wtCleanFails("--show", "agent-gone"); !strings.Contains(out, tip[:7]) {
		t.Errorf("--show on a gone worktree doesn't name its tip %s\n%s", tip[:7], out)
	}
}

// lockReason returns the reason Claude Code locks an agent worktree with, naming the process
// pid and its start time, or the given start time when start is not empty.
func (f *fixture) lockReason(pid, start string) string {
	f.t.Helper()
	if start == "" {
		stat, err := os.ReadFile("/proc/" + pid + "/stat")
		if err != nil {
			f.t.Fatal(err)
		}
		start = strings.Fields(string(stat))[21]
	}
	return "claude agent (pid " + pid + " start " + start + ")"
}

// TestWtCleanStatusLock runs wt-clean.sh --status on agent worktrees locked by a live process,
// by a process gone since (its pid now another process's, started later), by a reason naming
// no process, and not locked: the lock field tells them apart.
func TestWtCleanStatusLock(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	pid := f.start(f.clone)
	tests := []struct {
		name   string
		reason string
		want   string
	}{
		{name: "agent-live", reason: f.lockReason(pid, ""), want: "live"},
		{name: "agent-dead", reason: f.lockReason(pid, "1"), want: "dead"},
		{name: "agent-held", reason: "kept by hand", want: "held"},
		{name: "agent-free", want: "none"},
	}
	for _, tc := range tests {
		w := f.agent(tc.name, "feat/"+tc.name)
		if tc.reason != "" {
			f.run(f.clone, "git", "worktree", "lock", "--reason", tc.reason, w)
		}
	}

	out := f.wtClean("--status")

	for _, tc := range tests {
		got := f.line(out, tc.name)
		if i := slices.Index(got, "lock"); i < 0 || i+1 >= len(got) || got[i+1] != tc.want {
			t.Errorf("--status line of %s = %q, want lock %s\n%s", tc.name, got, tc.want, out)
		}
	}
}

// worktrees returns the names of the clone's agent worktrees.
func (f *fixture) worktrees() []string {
	f.t.Helper()
	var names []string
	for l := range strings.Lines(f.run(f.clone, "git", "worktree", "list", "--porcelain")) {
		if p, ok := strings.CutPrefix(strings.TrimSpace(l), "worktree "); ok && strings.Contains(p, "/agent-") {
			names = append(names, filepath.Base(p))
		}
	}
	slices.Sort(names)
	return names
}

// TestWtCleanWorktrees runs wt-clean.sh -f on agent worktrees at origin/main locked by a live
// process, by a dead one, by a reason naming no process, or holding a new file, on unmerged
// work, detached by checkouts alone at an unmerged commit (a reviewer's, its lock dead), or
// unlocked with a process working in it: it removes the one with the dead lock and the
// reviewer's. Named, the ones with the live lock and with the process go too.
func TestWtCleanWorktrees(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	pid := f.start(f.clone)
	for name, reason := range map[string]string{
		"agent-live": f.lockReason(pid, ""),
		"agent-dead": f.lockReason(pid, "1"),
		"agent-held": "kept by hand",
	} {
		w := f.agent(name, "feat/"+name)
		f.run(f.clone, "git", "worktree", "lock", "--reason", reason, w)
	}
	dirty := f.agent("agent-dirty", "feat/dirty")
	if err := os.WriteFile(filepath.Join(dirty, "draft.txt"), []byte("x\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	f.commit(f.agent("agent-ahead", "feat/ahead"), "ahead-work")
	review := filepath.Join(f.clone, ".claude", "worktrees", "agent-review")
	f.run(f.clone, "git", "worktree", "add", "-q", "--detach", review, "origin/main")
	f.run(review, "git", "checkout", "-q", "--detach", "feat/ahead")
	f.run(f.clone, "git", "worktree", "lock", "--reason", f.lockReason(pid, "1"), review)
	f.start(f.agent("agent-proc", "feat/proc"))

	out := f.wtClean("-f")

	want := []string{"agent-ahead", "agent-dirty", "agent-held", "agent-live", "agent-proc"}
	if got := f.worktrees(); !slices.Equal(got, want) {
		t.Errorf("wt-clean.sh -f left worktrees %q, want %q\n%s", got, want, out)
	}
	out = f.wtClean("-f", "agent-live", "agent-held", "agent-proc")
	want = []string{"agent-ahead", "agent-dirty", "agent-held"}
	if got := f.worktrees(); !slices.Equal(got, want) {
		t.Errorf("wt-clean.sh -f agent-live agent-held agent-proc left worktrees %q, want %q\n%s", got, want, out)
	}
}

// TestWtCleanStatusOffline runs wt-clean.sh --status with origin unreachable: the status needs
// no network, so it lists the agent worktree against the origin/main it has, while -f, which
// removes on what origin/main holds, refuses.
func TestWtCleanStatusOffline(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	f.agent("agent-x", "feat/x")
	f.run(f.clone, "git", "remote", "set-url", "origin", filepath.Join(filepath.Dir(f.clone), "missing.git"))

	out := f.wtClean("--status")

	if got := f.line(out, "agent-x"); got[0] != "ACTIVE" {
		t.Errorf("--status line offline = %q, want ACTIVE\n%s", got, out)
	}
	script, err := filepath.Abs("wt-clean.sh")
	if err != nil {
		t.Fatal(err)
	}
	cmd := exec.CommandContext(t.Context(), "bash", script, "-f")
	cmd.Dir, cmd.Env = f.clone, f.env
	if out, err := cmd.CombinedOutput(); err == nil {
		t.Errorf("wt-clean.sh -f ran offline, on an origin/main it couldn't refresh\n%s", out)
	}
}

// TestWtCleanStatusProcess runs wt-clean.sh --status on an agent worktree unchanged for three
// days while a process runs in it, as an agent's go test does: the worktree is ACTIVE and its
// line names the process. Its sibling agent-ru, whose path begins the other's, stays idle.
func TestWtCleanStatusProcess(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	w := f.agent("agent-run", "feat/run")
	if err := os.Mkdir(filepath.Join(w, "engine"), 0o700); err != nil {
		t.Fatal(err)
	}
	f.age(w, "3 days ago")
	f.age(f.agent("agent-ru", "feat/ru"), "3 days ago")
	pid := f.start(filepath.Join(w, "engine"))

	out := f.wtClean("--status")

	got := f.line(out, "agent-run")
	if got[0] != "ACTIVE" || !slices.Contains(got, "3d") || !slices.Contains(pids(got), pid) {
		t.Errorf("--status line of a worktree pid %s runs in = %q, want ACTIVE, 3d ago, naming the pid\n%s", pid, got, out)
	}
	if got := f.line(out, "agent-ru"); got[0] != "idle" || pids(got) != nil {
		t.Errorf("--status line of agent-ru = %q, want idle with no process\n%s", got, out)
	}
}

// cacheFile writes the file name of the fixture's go build cache, unused since when, a date
// touch -d reads, and returns its path.
func (f *fixture) cacheFile(name, when string) string {
	f.t.Helper()
	path := filepath.Join(filepath.Dir(f.clone), "gocache", name)
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte("x\n"), 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.run(f.clone, "touch", "-d", when, path)
	return path
}

// TestWtCleanCache runs wt-clean.sh on a go build cache past its limit: the dry run says -f
// trims it and removes nothing; -f removes the entries unused for two days, the directory of a
// cached executable among them, says it is still past its limit, and removes nothing else: no newer entry, no file of go's own, no fuzz
// corpus.
func TestWtCleanCache(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	old := []string{f.cacheFile("00/00aa-a", "3 days ago"), f.cacheFile("ff/ffbb-d", "3 days ago")}
	executable := filepath.Dir(f.cacheFile("a1/a1cc-d/tool", "3 days ago"))
	f.run(f.clone, "touch", "-d", "3 days ago", executable)
	old = append(old, executable)
	kept := []string{
		f.cacheFile("00/00dd-a", "47 hours ago"), f.cacheFile("trim.txt", "3 days ago"),
		f.cacheFile("README", "3 days ago"), f.cacheFile("fuzz/pkg/FuzzX/ee-d", "3 days ago"),
		f.cacheFile("00/notes", "3 days ago"),
	}
	f.env = append(f.env, "MTG_GOCACHE_MAX_KB=1")

	dry := f.wtClean()
	for _, path := range append(old, kept...) {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("the dry run removed %s\n%s", path, dry)
		}
	}
	if got := f.line(dry, "cache"); !slices.Contains(got, "-f") {
		t.Errorf("the dry run's line of the cache = %q, want what -f does\n%s", got, dry)
	}

	out := f.wtClean("-f")

	for _, path := range old {
		if _, err := os.Stat(path); err == nil {
			t.Errorf("-f kept %s, unused for 3 days\n%s", path, out)
		}
	}
	for _, path := range kept {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("-f removed %s\n%s", path, out)
		}
	}
	// The kept entries alone are past this limit of 1 KB, which the line says.
	if got := f.line(out, "trimmed"); !slices.Contains(got, "still") {
		t.Errorf("line of the trimmed cache = %q, want it still past the limit\n%s", got, out)
	}
}

// TestWtCleanCacheUnderLimit runs wt-clean.sh -f on a go build cache of a few files, far from
// the 80 GB past which it is trimmed: every entry stays, the old ones too.
func TestWtCleanCacheUnderLimit(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	old := f.cacheFile("00/00aa-a", "30 days ago")

	out := f.wtClean("-f")

	if _, err := os.Stat(old); err != nil {
		t.Errorf("-f trimmed a cache under its limit\n%s", out)
	}
	if strings.Contains(out, "cache") {
		t.Errorf("-f reports a cache under its limit\n%s", out)
	}
}

// throwaway makes <tmp>/<run>/tree, a worktree of the clone as percommit.sh and mutate.sh make
// theirs, all of it last changed two hours ago, and returns <tmp>/<run>.
func (f *fixture) throwaway(tmp, run string) string {
	f.t.Helper()
	dir := filepath.Join(tmp, run)
	f.run(f.clone, "git", "worktree", "add", "-q", "--detach", filepath.Join(dir, "tree"), "HEAD")
	f.ageAll(dir, "2 hours ago")
	return dir
}

// ageAll sets the time of the directory and all it holds to when, a date touch -d reads.
func (f *fixture) ageAll(dir, when string) {
	f.t.Helper()
	f.run(f.clone, "find", dir, "-exec", "touch", "-h", "-d", when, "{}", "+")
}

// mark leaves in dir the marker a run writes in its temporary directory, and returns dir.
func (f *fixture) mark(dir string) string {
	f.t.Helper()
	if err := os.WriteFile(filepath.Join(dir, ".mtg-run"), nil, 0o600); err != nil {
		f.t.Fatal(err)
	}
	f.ageAll(dir, "2 hours ago")
	return dir
}

// leftover makes the directory of the path under tmp, holding the file of the name when one is
// given, all of it last changed two hours ago, and returns it.
func (f *fixture) leftover(tmp, path, name, content string) string {
	f.t.Helper()
	dir := filepath.Join(tmp, path)
	if err := os.MkdirAll(filepath.Join(dir, filepath.Dir(name)), 0o700); err != nil {
		f.t.Fatal(err)
	}
	if name != "" {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0o600); err != nil {
			f.t.Fatal(err)
		}
	}
	f.ageAll(dir, "2 hours ago")
	return dir
}

// TestWtCleanLeftovers runs wt-clean.sh on the temporary directories of percommit.sh and
// mutate.sh. Left by a killed run, unused for hours, they are removed by -f, their worktree
// with them: one git still registers, under $TMPDIR or not, one it no longer does, and an empty
// one. A run marks its directory; one without the marker, left by an older run, is removed only
// when it holds nothing but what the script makes. So a directory of the user's, whose name alone
// matches, stays. One stays too that a process works in, that its run holds, that just changed or
// whose worktree is locked; so does one holding the worktree of another repository, and one of
// another name. The dry run removes nothing and says what -f removes.
func TestWtCleanLeftovers(t *testing.T) {
	t.Parallel()
	f := newFixture(t)
	root := filepath.Dir(f.clone)
	tmp := filepath.Join(root, "tmp")
	marked := f.mark(f.leftover(tmp, "percommit.Aa11Aa", "anything", "x\n"))
	registered := f.mark(f.throwaway(tmp, "percommit.Ii99Ii"))
	elsewhere := f.throwaway(filepath.Join(root, "other-tmp"), "mutate.Bb22Bb")
	unregistered := f.leftover(tmp, "percommit.Cc33Cc", "log", "ok\n")
	empty := f.leftover(tmp, "mutate.Dd44Dd", "", "")
	older := f.throwaway(tmp, "mutate.Jj00Jj")
	f.leftover(tmp, "mutate.Jj00Jj", "mutant", "x\n")
	f.leftover(tmp, "mutate.Jj00Jj", "cover.out", "mode: set\n")
	removed := []string{marked, registered, elsewhere, unregistered, empty, older}

	worked := f.mark(f.throwaway(tmp, "mutate.Ee55Ee"))
	f.start(filepath.Join(worked, "tree"))
	heldDir := f.mark(f.throwaway(tmp, "percommit.Ff66Ff"))
	d, err := os.Open(filepath.Clean(heldDir))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = d.Close() })
	if err := syscall.Flock(int(d.Fd()), syscall.LOCK_EX); err != nil {
		t.Fatal(err)
	}
	recent := f.leftover(tmp, "mutate.Gg77Gg", "mutant", "x\n")
	f.ageAll(filepath.Join(recent, "mutant"), "29 minutes ago")
	locked := f.mark(f.throwaway(tmp, "mutate.Kk11Kk"))
	f.run(f.clone, "git", "worktree", "lock", "--reason", "inspecting", filepath.Join(locked, "tree"))
	notes := f.leftover(tmp, "percommit.review", "notes.md", "mine\n")
	tables := f.leftover(tmp, "mutate.tables", "rows.tsv", "mine\n")
	otherScript := f.leftover(tmp, "mutate.Ll22Ll", "log", "mine\n")
	plainTree := f.leftover(tmp, "percommit.Mm33Mm", "tree/notes.md", "mine\n")
	logDir := f.leftover(tmp, "percommit.output", "log/notes.md", "mine\n")
	mine := f.throwaway(filepath.Join(root, "work"), "mutate.mine01")
	f.leftover(filepath.Join(root, "work"), "mutate.mine01", "notes.md", "mine\n")
	foreign := f.leftover(tmp, "percommit.Hh88Hh", "tree/.git", "gitdir: /elsewhere/.git/worktrees/tree\n")
	unnamed := f.leftover(tmp, "percommit.notes", "log", "ok\n")
	said := []string{worked, heldDir, recent, locked, notes, tables, otherScript, plainTree, logDir, mine}
	kept := append([]string{foreign, unnamed}, said...)

	dry := f.wtClean()
	for _, dir := range append(removed, kept...) {
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("the dry run removed %s\n%s", dir, dry)
		}
	}
	for _, dir := range removed {
		if got := f.line(dry, dir); got[0] != "remove" {
			t.Errorf("the dry run's line of %s = %q, want remove\n%s", dir, got, dry)
		}
	}
	for _, dir := range said {
		if got := f.line(dry, dir); got[0] != "keep" {
			t.Errorf("the dry run's line of %s = %q, want keep\n%s", dir, got, dry)
		}
	}

	out := f.wtClean("-f")

	for _, dir := range removed {
		if _, err := os.Stat(dir); err == nil {
			t.Errorf("-f kept %s\n%s", dir, out)
		}
	}
	for _, dir := range kept {
		if _, err := os.Stat(dir); err != nil {
			t.Errorf("-f removed %s\n%s", dir, out)
		}
	}
	registrations := f.run(f.clone, "git", "worktree", "list", "--porcelain")
	for _, dir := range []string{registered, elsewhere} {
		if strings.Contains(registrations, dir) {
			t.Errorf("-f left the worktree of %s registered\n%s", dir, registrations)
		}
	}
}
