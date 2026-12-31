package scripts_test

import (
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"syscall"
	"testing"
	"time"
)

// slotTimeout ends a run that waits for a slot nothing will free.
const slotTimeout = time.Minute

// waiting is what a heavy run says once, when both slots are held.
const waiting = "waiting for a slot"

// holdSlot takes the slot's lock in dir, as the run of pid 1234 does, and returns what frees it.
func holdSlot(t *testing.T, dir, slot string) (free func()) {
	t.Helper()
	f, err := os.OpenFile(filepath.Join(dir, slot), os.O_CREATE|os.O_RDWR, 0o600)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = f.Close() })
	if err := syscall.Flock(int(f.Fd()), syscall.LOCK_EX|syscall.LOCK_NB); err != nil {
		t.Fatalf("%s is held: %v", slot, err)
	}
	if _, err := f.WriteString("percommit.sh (pid 1234)\n"); err != nil {
		t.Fatal(err)
	}
	return func() { _ = f.Close() }
}

// slotRun is a script started beside the test.
type slotRun struct {
	t      *testing.T
	output string
	// timedOut returns the error that stopped the run for outlasting slotTimeout.
	timedOut func() error
	ended    chan struct{}
}

// startRun starts the script of this package in dir.
func startRun(t *testing.T, dir string, env []string, script string, args ...string) *slotRun {
	t.Helper()
	abs, err := filepath.Abs(script)
	if err != nil {
		t.Fatal(err)
	}
	out, err := os.Create(filepath.Join(t.TempDir(), "output"))
	if err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), slotTimeout)
	t.Cleanup(cancel)
	cmd := exec.CommandContext(ctx, "bash", append([]string{abs}, args...)...)
	cmd.Dir, cmd.Env, cmd.Stdout, cmd.Stderr, cmd.WaitDelay = dir, env, out, out, time.Second
	if err := cmd.Start(); err != nil {
		t.Fatal(err)
	}
	r := &slotRun{t: t, output: out.Name(), timedOut: ctx.Err, ended: make(chan struct{})}
	go func() {
		_ = cmd.Wait() // a fake go may fail the run; the tests check what it did
		_ = out.Close()
		close(r.ended)
	}()
	t.Cleanup(func() {
		cancel()
		<-r.ended
	})
	return r
}

func (r *slotRun) said() string {
	r.t.Helper()
	b, err := os.ReadFile(r.output)
	if err != nil {
		r.t.Fatal(err)
	}
	return string(b)
}

func (r *slotRun) waits() bool {
	r.t.Helper()
	return strings.Contains(r.said(), waiting)
}

// end waits for the run to end and returns its output, failing the test when it had to be
// stopped.
func (r *slotRun) end() string {
	r.t.Helper()
	<-r.ended
	if r.timedOut() != nil {
		r.t.Errorf("the run had not ended after %s:\n%s", slotTimeout, r.said())
	}
	return r.said()
}

// until polls cond, failing the test when it doesn't come true.
func until(t *testing.T, what string, cond func() bool) {
	t.Helper()
	for deadline := time.Now().Add(slotTimeout / 2); !cond(); time.Sleep(20 * time.Millisecond) {
		if time.Now().After(deadline) {
			t.Fatalf("never %s", what)
		}
	}
}

// slotEnv returns the environment of a run that takes a slot of dir, with extra added. Its
// temporary directories are the test's: a run the test kills leaves them there.
func slotEnv(t *testing.T, dir string, extra ...string) []string {
	t.Helper()
	env := []string{"MTG_SLOT_HELD=", "MTG_SLOT_DIR=" + dir, "GOFLAGS=", "GOWORK=", "TMPDIR=" + t.TempDir()}
	return isolatedEnv(append(env, extra...)...)
}

// slotArgs are the arguments that have each heavy script run go test in newFixtureRepo, given a
// second commit.
func slotArgs(t *testing.T, script string) []string {
	t.Helper()
	return map[string][]string{
		"percommit.sh": {"HEAD~1..HEAD"},
		"bench.sh":     {"HEAD~1", "HEAD"},
		"mutate.sh":    {writeOutput(t, "table.tsv", "neg\tcalc/sign.go\tn < 0\tn > 0\n")},
	}[script]
}

// fakeTools puts a fake go and a fake golangci-lint on the returned PATH; go records its runs
// in the returned file.
func fakeTools(t *testing.T) (path, record string) {
	t.Helper()
	path, record = fakeGo(t, "", 0)
	if err := os.WriteFile(filepath.Join(filepath.Dir(record), "golangci-lint"), []byte("#!/bin/sh\n"), 0o700); err != nil {
		t.Fatal(err)
	}
	return path, record
}

// ranGoTest reports whether the last run of fakeTools' go was a go test.
func ranGoTest(record string) bool {
	b, err := os.ReadFile(filepath.Clean(record))
	return err == nil && strings.Contains(string(b), "\ntest ")
}

// held reports whether the one directory under tmp is locked.
func held(t *testing.T, tmp string) bool {
	t.Helper()
	entries, err := os.ReadDir(tmp)
	if err != nil || len(entries) != 1 {
		t.Fatalf("want one directory under %s: %v %v", tmp, entries, err)
	}
	d, err := os.Open(filepath.Join(tmp, entries[0].Name()))
	if err != nil {
		t.Fatal(err)
	}
	defer func() { _ = d.Close() }()
	return syscall.Flock(int(d.Fd()), syscall.LOCK_EX|syscall.LOCK_NB) != nil
}

// marked reports whether the one directory under tmp holds the marker of a run.
func marked(t *testing.T, tmp string) bool {
	t.Helper()
	found, err := filepath.Glob(filepath.Join(tmp, "*", ".mtg-run"))
	if err != nil {
		t.Fatal(err)
	}
	return len(found) == 1
}

// TestHeavyRunWaitsForASlot starts each heavy script while both slots are held: it says it
// waits, and for whom, runs no go test, and runs it once a slot is freed.
// percommit.sh and mutate.sh hold and mark their temporary directory meanwhile, as wt-clean.sh
// reads it.
func TestHeavyRunWaitsForASlot(t *testing.T) {
	t.Parallel()
	for _, script := range []string{"percommit.sh", "bench.sh", "mutate.sh"} {
		t.Run(script, func(t *testing.T) {
			t.Parallel()
			repo := newFixtureRepo(t)
			git(t, repo, "commit", "-q", "--allow-empty", "-m", "second")
			slots := t.TempDir()
			path, record := fakeTools(t)
			holdSlot(t, slots, "slot-1")
			free := holdSlot(t, slots, "slot-2")

			tmp := t.TempDir()

			r := startRun(t, repo, slotEnv(t, slots, "PATH="+path, "TMPDIR="+tmp), script, slotArgs(t, script)...)

			until(t, "said it waits", r.waits)
			if ranGoTest(record) {
				t.Errorf("%s ran go test while it waited:\n%s", script, r.said())
			}
			if script != "bench.sh" && !held(t, tmp) {
				t.Errorf("%s holds no directory under $TMPDIR:\n%s", script, r.said())
			}
			if script != "bench.sh" && !marked(t, tmp) {
				t.Errorf("%s marks no directory under $TMPDIR:\n%s", script, r.said())
			}
			free()
			said := r.end()
			if !strings.Contains(said, "percommit.sh (pid 1234)") {
				t.Errorf("%s doesn't say whom it waits for:\n%s", script, said)
			}
			if !ranGoTest(record) {
				t.Errorf("%s ran no go test once a slot was freed:\n%s", script, said)
			}
		})
	}
}

// TestTwoHeavyRunsAtOnce runs percommit.sh three times, the tests of the first two going on
// until the test lets them: both run beside each other, the third waits, naming them, and runs
// once they end. It logs how long it waited.
func TestTwoHeavyRunsAtOnce(t *testing.T) {
	t.Parallel()
	slots := t.TempDir()
	gate := writeOutput(t, "gate", "")
	log := filepath.Join(t.TempDir(), "percommit.log")
	start := func(extra ...string) (*verifying, *slotRun) {
		v := newVerifying(t)
		env := slotEnv(t, slots, append([]string{"PATH=" + v.bin + string(os.PathListSeparator) + os.Getenv("PATH")}, extra...)...)
		return v, startRun(t, v.repo, env, "percommit.sh", "HEAD~1..HEAD")
	}
	testing := func(v *verifying) func() bool {
		return func() bool {
			b, err := os.ReadFile(v.record)
			return err == nil && strings.Contains(string(b), "test:")
		}
	}
	va, a := start("FAKE_BLOCK=" + gate)
	until(t, "ran the first tests", testing(va))
	vb, b := start("FAKE_BLOCK=" + gate)
	until(t, "ran the second tests beside the first", testing(vb))
	vc, c := start("MTG_PERCOMMIT_LOG=" + log)
	until(t, "made the third wait", c.waits)
	if testing(vc)() {
		t.Errorf("the third ran its tests beside two others:\n%s", c.said())
	}

	if err := os.Remove(gate); err != nil {
		t.Fatal(err)
	}

	said := c.end()
	if first, second := a.end(), b.end(); a.waits() || b.waits() {
		t.Errorf("one of the first two waited:\n%s\n%s", first, second)
	}
	if n := len(regexp.MustCompile(`percommit\.sh \(pid \d+\)`).FindAllString(said, -1)); n != 2 {
		t.Errorf("the third names %d runs it waits for, want 2:\n%s", n, said)
	}
	if !testing(vc)() {
		t.Errorf("the third ran no test once the others ended:\n%s", said)
	}
	got, err := os.ReadFile(filepath.Clean(log))
	if err != nil {
		t.Fatal(err)
	}
	if !regexp.MustCompile(` waited=\d+s `).Match(got) {
		t.Errorf("the third logged %q, want the time it waited", got)
	}
}

// TestNestedHeavyRunTakesNoSlot holds one slot and runs percommit.sh, whose tests run it again,
// as go test ./... runs the scripts' own tests: the inner run takes no slot, or it would wait
// for the one the outer run holds, for ever.
func TestNestedHeavyRunTakesNoSlot(t *testing.T) {
	t.Parallel()
	slots := t.TempDir()
	holdSlot(t, slots, "slot-1")
	v := newVerifying(t)
	script, err := filepath.Abs("percommit.sh")
	if err != nil {
		t.Fatal(err)
	}
	env := slotEnv(t, slots, "PATH="+v.bin+string(os.PathListSeparator)+os.Getenv("PATH"),
		"FAKE_NEST="+script, "MTG_VERIFIED_DIR="+v.dir)

	said := startRun(t, v.repo, env, "percommit.sh", "HEAD~1..HEAD").end()

	if strings.Contains(said, waiting) {
		t.Errorf("a run waited:\n%s", said)
	}
	ran, err := os.ReadFile(v.record)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.Count(string(ran), "nested-ok"); got != 1 {
		t.Errorf("the inner run passed %d times, want once: %q\n%s", got, ran, said)
	}
}

// TestPassedTreeTakesNoSlot runs percommit.sh again on a tree it passed, with both slots held:
// it has nothing heavy to run, so it doesn't wait, as the pre-push hook of a shipped tip.
func TestPassedTreeTakesNoSlot(t *testing.T) {
	t.Parallel()
	slots := t.TempDir()
	v := newVerifying(t)
	env := slotEnv(t, slots, "PATH="+v.bin+string(os.PathListSeparator)+os.Getenv("PATH"), "MTG_VERIFIED_DIR="+v.dir)
	startRun(t, v.repo, env, "percommit.sh", "HEAD~1..HEAD").end()
	holdSlot(t, slots, "slot-1")
	holdSlot(t, slots, "slot-2")

	said := startRun(t, v.repo, env, "percommit.sh", "HEAD~1..HEAD").end()

	if !strings.Contains(said, "passed before") || strings.Contains(said, waiting) {
		t.Errorf("want the tree found passed without waiting:\n%s", said)
	}
}
