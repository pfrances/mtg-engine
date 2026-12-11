package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// The titles of the faults of testdata/failures.json, recorded from `go test -json` on a test whose seeds fail as simulated games can:
// seeds 3 and 7 panic on the same line but for the object and the powers, 5 diverges, 9 is unfinished, 12 stops on a fatal error of its setup, and 13 is unfinished and diverges.
const (
	panicTitle      = "Simulated game: panic: playing the game alone: the cached characteristics of object N (Serra Angel) are {power:N}, want {power:N}"
	divergedTitle   = "Simulated game: diverged: the game with clones played ahead came to another game than alone on turn N"
	unfinishedTitle = "Simulated game: unfinished: N players are still in the game alone on turn N, want it to have come to an end"
	setupTitle      = `Simulated game: failure: NewGame() returned unexpected error: card "Black Lotus" not in catalog`
)

const runURL = "https://github.com/pfrances/mtg-engine/actions/runs/123"

// seedTitle is a fault as the tests compare it: the seed of its game and the title of its issue.
type seedTitle struct {
	Seed  uint64
	Title string
}

// TestReadFailures checks that each fault of a seed's game is read, with its seed and the title its issue gets, and that the failure of the test of all seeds is not a fault.
func TestReadFailures(t *testing.T) {
	t.Parallel()

	failures := mustReadFailures(t, "testdata/failures.json")
	var got []seedTitle
	for _, f := range failures {
		got = append(got, seedTitle{f.seed, title(f)})
	}
	want := []seedTitle{
		{3, panicTitle},
		{5, divergedTitle},
		{7, panicTitle},
		{9, unfinishedTitle},
		{12, setupTitle},
		{13, unfinishedTitle},
		{13, divergedTitle},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("readFailures(testdata/failures.json) mismatch (-want +got):\n%s", diff)
	}
}

// TestReadFailuresOfAHang checks that a seed whose game was still played when `go test -timeout` stopped the test, which gets no event of its end, has a fault of kind timeout,
// read from the running tests the panic of the timeout lists, and that the other seeds keep their faults, their logs without the goroutines the panic dumps after them.
// testdata/timeout.json is recorded from Go 1.27.3 on a test whose seed 1 fails, 2 runs past -timeout 3s and 3 fails with a fatal error, its paths made those of a runner.
func TestReadFailuresOfAHang(t *testing.T) {
	t.Parallel()

	failures := mustReadFailures(t, "testdata/timeout.json")
	var got []seedTitle
	for _, f := range failures {
		got = append(got, seedTitle{f.seed, title(f)})
		for _, line := range f.log {
			if strings.HasPrefix(line, "goroutine ") {
				t.Errorf("readFailures(testdata/timeout.json) log of seed %d holds %q, want the output of its game alone", f.seed, line)
			}
		}
	}
	want := []seedTitle{
		{1, "Simulated game: error: playing the game alone: object N refused `$(touch /tmp/pwn)` \"q\""},
		{2, "Simulated game: timeout: the game was still played when the test timed out after Ns"},
		{3, "Simulated game: failure: no kind word here N"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("readFailures(testdata/timeout.json) mismatch (-want +got):\n%s", diff)
	}
}

// TestReadFailuresOfAPanicOutOfAGame checks that a seed whose test failed with no message, as one panicking out of the recovered simulation, which the parent test reports,
// has the fault of that panic's first line rather than one without a message.
// testdata/panic.json is recorded from Go 1.27.3 on a test whose seed 1 fails, 2 panics on a nil map and 3 fails with a fatal error, its paths made those of a runner.
func TestReadFailuresOfAPanicOutOfAGame(t *testing.T) {
	t.Parallel()

	var got []seedTitle
	for _, f := range mustReadFailures(t, "testdata/panic.json") {
		got = append(got, seedTitle{f.seed, title(f)})
	}
	want := []seedTitle{
		{1, "Simulated game: error: playing the game alone: object N refused `$(touch /tmp/pwn)` \"q\""},
		{2, "Simulated game: panic: assignment to entry in nil map [recovered, repanicked]"},
		{3, "Simulated game: failure: no kind word here N"},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Errorf("readFailures(testdata/panic.json) mismatch (-want +got):\n%s", diff)
	}
}

// TestReadFailuresOfABuildFailure checks that a build that fails, so that no game is played, has no seed's game fail: the workflow fails, and no issue is opened.
func TestReadFailuresOfABuildFailure(t *testing.T) {
	t.Parallel()

	if got := mustReadFailures(t, "testdata/build-failure.json"); len(got) != 0 {
		t.Errorf("readFailures(testdata/build-failure.json) = %+v, want none", got)
	}
}

// TestReadFailuresRejectsWhatIsNotJSON checks that output that isn't `go test -json`'s is an error, not a run without failures.
func TestReadFailuresRejectsWhatIsNotJSON(t *testing.T) {
	t.Parallel()

	const input = "--- FAIL: TestSimulatedGames/seed=3 (1.00s)\n"
	if got, err := readFailures(strings.NewReader(input)); err == nil {
		t.Errorf("readFailures(%q) = %+v, nil, want an error", input, got)
	}
}

// TestTitle checks that a title has the kind, and the message with its numbers made N so that the same fault in other games gets the same title, cut short when long.
func TestTitle(t *testing.T) {
	t.Parallel()

	long := strings.Repeat("a", 200)
	for _, test := range []struct {
		name  string
		input failure
		want  string
	}{
		{"numbers", failure{kind: "panic", message: "object 412 on turn 17"}, "Simulated game: panic: object N on turn N"},
		{"long", failure{kind: "error", message: long}, "Simulated game: error: " + long[:titleMessageLength] + "..."},
	} {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			if got := title(test.input); got != test.want {
				t.Errorf("title(%+v) = %q, want %q", test.input, got, test.want)
			}
		})
	}
}

// TestPlan checks that the faults are grouped by title, one action each with its seeds, each once: a comment on the open issue of the same title, not one of the same kind only, or a new issue,
// whose body has the reproduction command of its first seed, the message, and the link to the run.
func TestPlan(t *testing.T) {
	t.Parallel()

	failures := mustReadFailures(t, "testdata/failures.json")
	failures = append(failures, failures[0]) // seed 3's panic, reported twice
	open := []issue{{Number: 17, Title: panicTitle}, {Number: 18, Title: "Simulated game: unfinished: something else"}}

	actions := plan(failures, open, runURL)

	type summary struct {
		Issue int
		Title string
		Seeds []uint64
	}
	var got []summary
	for _, a := range actions {
		got = append(got, summary{a.Issue, a.Title, a.Seeds})
	}
	want := []summary{
		{17, panicTitle, []uint64{3, 7}},
		{0, divergedTitle, []uint64{5, 13}},
		{0, unfinishedTitle, []uint64{9, 13}},
		{0, setupTitle, []uint64{12}},
	}
	if diff := cmp.Diff(want, got); diff != "" {
		t.Fatalf("plan(testdata/failures.json, issues 17 and 18) mismatch (-want +got):\n%s", diff)
	}
	for _, test := range []struct {
		action int
		repro  string
		line   string
	}{
		{0, "MTG_SIMULATION_SEEDS=1 MTG_SIMULATION_FIRST_SEED=3 go test -timeout 30m -run 'TestSimulatedGames/seed=3$' ./engine -v", "the cached characteristics of object 412 (Serra Angel)"},
		{1, "MTG_SIMULATION_SEEDS=1 MTG_SIMULATION_FIRST_SEED=5 go test -timeout 30m -run 'TestSimulatedGames/seed=5$' ./engine -v", "came to another game than alone on turn 17"},
	} {
		body := actions[test.action].Body
		for _, want := range []string{test.repro, test.line, runURL} {
			if !strings.Contains(body, want) {
				t.Errorf("plan() action %d body = %q, want it to hold %q", test.action, body, want)
			}
		}
	}
}

// TestPlanBodyFitsAnIssue checks that a body stays within the 65,536 characters GitHub takes for an issue or a comment, however long the message and the log of the game.
func TestPlanBodyFitsAnIssue(t *testing.T) {
	t.Parallel()

	const maxBody = 65_536
	line := strings.Repeat("x", 100_000)
	log := strings.Split(strings.Repeat(line+"\n", 1_000), "\n")
	failures := []failure{{seed: 1, kind: "panic", message: line, log: log}}
	for _, a := range plan(failures, nil, runURL) {
		if len(a.Body) > maxBody {
			t.Errorf("plan(a message of %d bytes, a log of %d lines) body of %d bytes, want at most %d", len(line), len(log), len(a.Body), maxBody)
		}
	}
}

// mustReadFailures reads the failures of the recorded output.
func mustReadFailures(t *testing.T, path string) []failure {
	t.Helper()

	f, err := os.Open(path)
	if err != nil {
		t.Fatalf("Open(%q) returned unexpected error: %v", path, err)
	}
	defer f.Close()
	failures, err := readFailures(f)
	if err != nil {
		t.Fatalf("readFailures(%q) returned unexpected error: %v", path, err)
	}
	return failures
}

// TestRunWithoutFailures checks that a run without a failed seed, as a build that fails, writes an empty list, which the workflow's loop over the actions reads as nothing to do.
func TestRunWithoutFailures(t *testing.T) {
	t.Parallel()

	issues := filepath.Join(t.TempDir(), "issues.json")
	if err := os.WriteFile(issues, []byte("[]"), 0o600); err != nil {
		t.Fatalf("WriteFile(%q) returned unexpected error: %v", issues, err)
	}
	var out bytes.Buffer
	if err := run("testdata/build-failure.json", issues, runURL, &out); err != nil {
		t.Fatalf("run(testdata/build-failure.json) returned unexpected error: %v", err)
	}
	if got := strings.TrimSpace(out.String()); got != "[]" {
		t.Errorf("run(testdata/build-failure.json) wrote %q, want []", got)
	}
}
