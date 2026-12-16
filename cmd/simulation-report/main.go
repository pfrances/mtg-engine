// Command simulation-report reads the `go test -json` output of the daily simulation (.github/workflows/simulation.yml), which plays TestSimulatedGames of package sim,
// and writes as JSON what to tell GitHub about the seeds whose games failed: one action per fault title, a comment on the open issue of that title or a new issue.
// A fault's title is its kind, the first word of the test's message, and the rest of the message's first line, its numbers made N so that the same fault in other games has the same title.
// A seed whose game was still played when `go test -timeout` stopped the test has a fault of kind timeout, and a seed that failed without a message, as on a panic the test didn't recover,
// the fault of the first panic the output reports out of the seeds' tests.
// A message TestSimulatedGames itself fails with, if it played games, is a fault of the run as a whole, as too many draws by the turn limit: it has one action, whatever its seeds did.
// Output with no such fault and no failed seed, as that of a build that failed, makes no action: the workflow fails on the test's exit status alone.
//
// Usage:
//
//	simulation-report -events go-test.json -issues open-issues.json -run-url URL -commit SHA > actions.json
//
// where open-issues.json is `gh issue list --label simulation --state open --json number,title`'s output, and SHA the commit the games were played at:
// a later change to the cards, the engine or the simulation may make a seed another game.
package main

import (
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"log/slog"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

const (
	titlePrefix        = "Simulated game: "
	titleMessageLength = 120 // the most bytes of the message a title holds, past which it is cut short

	// A body holds the message and the last lines of a game's log, each line cut short, which keeps it far within the 65,536 characters GitHub takes in an issue or a comment.
	logTailLines = 60  // the most lines of a game's log a body holds, its last ones
	logLineBytes = 400 // the most bytes of a line a body holds

	fence = "````" // a code fence that a ``` in a log doesn't close
)

// runTest is the test whose subtests are the seeds': a fault it reports itself is the run's.
const runTest = "TestSimulatedGames"

var (
	seedTest   = regexp.MustCompile(`^TestSimulatedGames/seed=(\d+)$`)
	timedOut   = regexp.MustCompile(`^panic: (test timed out after .*)$`)   // the panic of `go test -timeout`, then the tests still running, one a line, until an empty line
	running    = regexp.MustCompile(`^\s+(TestSimulatedGames/seed=\d+) \(`) // a test still running when the test timed out
	kindPrefix = regexp.MustCompile(`^([a-z]+(?:-[a-z]+)*): (.*)$`)
	errorFrom  = regexp.MustCompile(`^\s*[\w.-]+\.go:\d+: `) // where t.Error says it was called
	digits     = regexp.MustCompile(`\d+`)
	noFault    = failure{kind: "failure", message: "the game failed without a message"} //nolint:gochecknoglobals // a read-only value
)

// testEvent is the part of an event of `go test -json` (cmd/test2json) that the report reads.
type testEvent struct {
	Action     string `json:"Action"`
	Test       string `json:"Test"`
	Output     string `json:"Output"`
	OutputType string `json:"OutputType"`
}

// failure is a fault of the game of a seed, or of the run as a whole: its kind and the rest of its message's first line, and the whole output of the test that reported it.
type failure struct {
	seed    uint64 // the seed of the game, or the first of the run's
	games   uint64 // how many games the run played, for a fault of the run; 0 for one of a game
	kind    string
	message string
	log     []string
}

// issue is an open issue, as `gh issue list --json number,title` gives it.
type issue struct {
	Number int    `json:"number"`
	Title  string `json:"title"`
}

// action is what to tell GitHub of the faults of a title: a comment on the open issue Issue, or a new issue if Issue is 0.
type action struct {
	Issue int      `json:"issue,omitempty"`
	Title string   `json:"title"`
	Seeds []uint64 `json:"seeds"` // none for a fault of the run
	Body  string   `json:"body"`
}

// workflowRun is the run of the simulation the faults were found in: its link, and the commit its games were played at.
type workflowRun struct {
	url    string
	commit string
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	events := flag.String("events", "", "the `go test -json` output of the simulation")
	issues := flag.String("issues", "", "the open issues labeled simulation, as `gh issue list --json number,title` writes them")
	runURL := flag.String("run-url", "", "the link to the workflow run, which the issues give")
	commit := flag.String("commit", "", "the commit the games were played at, which the issues give")
	flag.Parse()
	if err := run(*events, *issues, workflowRun{url: *runURL, commit: *commit}, os.Stdout); err != nil {
		logger.Error("reporting the simulation", "error", err)
		os.Exit(1) //nolint:forbidigo // main is the one place that exits
	}
}

func run(eventsPath, issuesPath string, from workflowRun, w io.Writer) error {
	events, err := os.Open(eventsPath)
	if err != nil {
		return err
	}
	defer events.Close()
	failures, err := readFailures(events)
	if err != nil {
		return fmt.Errorf("reading %s: %w", eventsPath, err)
	}
	data, err := os.ReadFile(issuesPath)
	if err != nil {
		return err
	}
	var open []issue
	if err := json.Unmarshal(data, &open); err != nil {
		return fmt.Errorf("reading %s: %w", issuesPath, err)
	}
	actions := plan(failures, open, from)
	if actions == nil {
		actions = []action{} // an empty list, not null, for the workflow's jq
	}
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	return enc.Encode(actions)
}

// readFailures returns the faults of the run as a whole, then those of the seeds whose test failed or was still running when the test timed out, by seed and then in the order the test reported them.
// A fault begins at each message of t.Error or t.Fatal (an output event of type error); a seed whose test failed without one has the fault of the first panic
// out of the seeds' tests, or noFault if there is none. The output from the panic of a timeout on, its list of running tests and the goroutines it dumps, is no seed's log.
func readFailures(r io.Reader) ([]failure, error) {
	logs := map[string][]string{}    // the output of each seed's test, line by line
	faults := map[string][]failure{} // the faults each seed's test reported
	var seeds []uint64               // the seeds the run played
	var failed, hung []string        // the seeds' tests that failed, and those still running when the test timed out
	var timeout string               // what the panic of the timeout says, once read
	listing := false                 // whether the lines are the running tests the panic of the timeout lists
	var panicked *failure            // the first panic out of the seeds' tests
	dec := json.NewDecoder(r)
	for {
		var e testEvent
		if err := dec.Decode(&e); errors.Is(err, io.EOF) {
			break
		} else if err != nil {
			return nil, err
		}
		if e.Action == "run" && seedTest.MatchString(e.Test) {
			seed, err := seedOf(e.Test)
			if err != nil {
				return nil, err
			}
			seeds = append(seeds, seed)
		}
		if e.Action == "fail" && seedTest.MatchString(e.Test) {
			failed = append(failed, e.Test)
		}
		if e.Action != "output" {
			continue
		}
		line := strings.TrimSuffix(e.Output, "\n")
		switch {
		case timeout != "":
			if m := running.FindStringSubmatch(line); listing && m != nil {
				hung = append(hung, m[1])
			}
			listing = listing && line != ""
		case timedOut.MatchString(line):
			timeout, listing = timedOut.FindStringSubmatch(line)[1], true
		case !seedTest.MatchString(e.Test):
			if panicked == nil && strings.HasPrefix(line, "panic: ") {
				f := fault(line)
				panicked = &f
			}
			if e.Test == runTest {
				logs[runTest] = append(logs[runTest], line)
				if e.OutputType == "error" {
					faults[runTest] = append(faults[runTest], fault(errorFrom.ReplaceAllString(line, "")))
				}
			}
		default:
			logs[e.Test] = append(logs[e.Test], line)
			if e.OutputType == "error" {
				faults[e.Test] = append(faults[e.Test], fault(errorFrom.ReplaceAllString(line, "")))
			}
		}
	}
	var failures []failure
	add := func(test string, reported []failure) error {
		seed, err := seedOf(test)
		if err != nil {
			return err
		}
		for _, f := range reported {
			f.seed, f.log = seed, logs[test]
			failures = append(failures, f)
		}
		return nil
	}
	for _, test := range failed {
		reported := faults[test]
		if len(reported) == 0 && panicked != nil {
			reported = []failure{*panicked}
		} else if len(reported) == 0 {
			reported = []failure{noFault}
		}
		if err := add(test, reported); err != nil {
			return nil, err
		}
	}
	for _, test := range hung {
		if err := add(test, []failure{{kind: "timeout", message: "the game was still played when the " + timeout}}); err != nil {
			return nil, err
		}
	}
	slices.SortStableFunc(failures, func(a, b failure) int { return cmp.Compare(a.seed, b.seed) })
	return append(ofRun(faults[runTest], seeds, logs[runTest]), failures...), nil
}

// ofRun returns the faults the run reported itself as those of its games, with its log. A run that stopped before its games, as on a variable it can't read, has none:
// the workflow fails, and there is nothing to play again.
func ofRun(reported []failure, seeds []uint64, log []string) []failure {
	if len(seeds) == 0 {
		return nil
	}
	failures := slices.Clone(reported)
	for i := range failures {
		failures[i].seed, failures[i].games, failures[i].log = slices.Min(seeds), uint64(len(seeds)), log
	}
	return failures
}

// seedOf returns the seed of the game the seed's test plays.
func seedOf(test string) (uint64, error) {
	seed, err := strconv.ParseUint(seedTest.FindStringSubmatch(test)[1], 10, 64)
	if err != nil {
		return 0, fmt.Errorf("the seed of %s: %w", test, err)
	}
	return seed, nil
}

// fault returns the fault of the first line of a message: its first word is the kind if it is one, a lowercase word before a colon; the kind is failure otherwise.
func fault(line string) failure {
	if m := kindPrefix.FindStringSubmatch(line); m != nil {
		return failure{kind: m[1], message: m[2]}
	}
	return failure{kind: "failure", message: line}
}

// title returns the title of the issue of the fault, the same for the same fault in any game.
func title(f failure) string {
	return titlePrefix + f.kind + ": " + cut(digits.ReplaceAllString(f.message, "N"), titleMessageLength)
}

// plan returns an action per title of the faults, in the order of their first seed: a comment on the open issue of the same title, or a new issue.
func plan(failures []failure, open []issue, from workflowRun) []action {
	var actions []action
	index := map[string]int{} // the action of each title
	first := map[string]failure{}
	for _, f := range failures {
		t := title(f)
		i, ok := index[t]
		if !ok {
			i = len(actions)
			index[t], first[t] = i, f
			actions = append(actions, action{Title: t})
			for _, o := range open {
				if o.Title == t {
					actions[i].Issue = o.Number
				}
			}
		}
		if f.games == 0 && !slices.Contains(actions[i].Seeds, f.seed) {
			actions[i].Seeds = append(actions[i].Seeds, f.seed)
		}
	}
	for i := range actions {
		actions[i].Body = body(first[actions[i].Title], actions[i].Seeds, from)
	}
	return actions
}

// body returns the body of the issue or comment of the fault seen in the games of the seeds, or in the run as a whole: where it was seen, the message,
// how to play the first seed again, or the run, at the commit it was played at, the tail of its log, and the run.
func body(f failure, seeds []uint64, from workflowRun) string {
	var b strings.Builder
	again := fmt.Sprintf("the game of seed %d", f.seed)
	if f.games > 0 {
		again = "the games of the run"
		fmt.Fprintf(&b, "The [daily simulation](%s) found this fault in its %d games from seed %d as a whole, not in one of them.\n\n", from.url, f.games, f.seed)
	} else {
		list := make([]string, len(seeds))
		for i, s := range seeds {
			list[i] = strconv.FormatUint(s, 10)
		}
		fmt.Fprintf(&b, "The [daily simulation](%s) found this fault in the games of these seeds: %s.\n\n", from.url, strings.Join(list, ", "))
	}
	fmt.Fprintf(&b, "%s\n%s: %s\n%s\n\n", fence, f.kind, cut(f.message, logLineBytes), fence)
	fmt.Fprintf(&b, "Play %s again, at the commit of the run:\n\n%s\ngit checkout %s\n%s\n%s\n\n", again, fence, from.commit, repro(f), fence)
	tail := slices.Clone(f.log[max(0, len(f.log)-logTailLines):])
	for i, line := range tail {
		tail[i] = cut(line, logLineBytes)
	}
	fmt.Fprintf(&b, "The end of its log:\n\n%s\n%s\n%s\n", fence, strings.Join(tail, "\n"), fence)
	return b.String()
}

// repro returns the command that plays the game of the failure's seed again, alone, as docs/testing.md gives it, or all the games of the run for a fault of the run,
// with a timeout longer than go test's 10 minutes, as a game of four players may take minutes.
func repro(f failure) string {
	if f.games > 0 {
		return fmt.Sprintf("MTG_SIMULATION_SEEDS=%d MTG_SIMULATION_FIRST_SEED=%d go test -timeout 45m -run '^%s$' ./sim -v", f.games, f.seed, runTest)
	}
	return fmt.Sprintf("MTG_SIMULATION_SEEDS=1 MTG_SIMULATION_FIRST_SEED=%d go test -timeout 30m -run '%s/seed=%d$' ./sim -v", f.seed, runTest, f.seed)
}

// cut returns the text cut short to its first n bytes, if it is longer, which "..." then ends.
func cut(text string, n int) string {
	if len(text) <= n {
		return text
	}
	return strings.ToValidUTF8(text[:n], "") + "..."
}
