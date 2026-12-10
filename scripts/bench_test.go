package scripts_test

import (
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

// run is one line go test prints for a run of a variant of BenchmarkGame: its allocs/op and the games it played; acts "" for none reported.
type run struct {
	variant string
	allocs  int
	acts    string
	turns   string
}

// benchOutput renders the runs as go test -bench -benchmem prints them, with the other metrics of BenchmarkGame around those bench.sh reads.
func benchOutput(runs ...run) string {
	var b strings.Builder
	b.WriteString("goos: linux\ngoarch: amd64\npkg: mtg-engine/engine\n")
	for _, r := range runs {
		acts := ""
		if r.acts != "" {
			acts = "      " + r.acts + " acts/game\t"
		}
		fmt.Fprintf(&b, "BenchmarkGame/%s \t       8\t 463092337 ns/op\t        31.00 activations/game\t%s"+
			"         0 answers/game\t        %s turns/game\t         0.1250 unpayableChoices/game\t60985673 B/op\t  %d allocs/op\n",
			r.variant, acts, r.turns, r.allocs)
		fmt.Fprintf(&b, "--- BENCH: BenchmarkGame/%s\n    bench_test.go:340: seed 0: the game refused: declaring blockers\n", r.variant)
	}
	b.WriteString("PASS\nok  \tmtg-engine/engine\t73.389s\n")
	return b.String()
}

// runs returns a run of the variant per allocs/op, each playing the same games.
func runs(variant string, allocs ...int) []run {
	rs := make([]run, len(allocs))
	for i, a := range allocs {
		rs[i] = run{variant: variant, allocs: a, acts: "2074", turns: "47.62"}
	}
	return rs
}

var verdictLine = regexp.MustCompile(`^(BenchmarkGame/\S+)\s+(ok|ABOVE .*|GAMES DIFFER.*)$`)

// writeOutput writes the output to a file of the test's own and returns its path.
func writeOutput(t *testing.T, name, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), name)
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

// compare runs bench.sh --compare on the output files and returns its exit code, its output, and the verdict it prints for each variant.
func compare(t *testing.T, base, tip string) (code int, out string, verdicts map[string]string) {
	t.Helper()
	cmd := exec.CommandContext(t.Context(), "bash", "bench.sh", "--compare", base, tip)
	cmd.Env = isolatedEnv()
	b, err := cmd.CombinedOutput()
	if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
		t.Fatalf("running bench.sh: %v", err)
	}
	verdicts = map[string]string{}
	for line := range strings.Lines(string(b)) {
		if m := verdictLine.FindStringSubmatch(strings.TrimSpace(line)); m != nil {
			verdicts[m[1]] = m[2]
		}
	}
	return cmd.ProcessState.ExitCode(), string(b), verdicts
}

// TestBenchCompareGate runs the gate of bench.sh on outputs of three runs a side: the tip's largest allocs/op may exceed the base's largest
// by the base's spread, or by 1% of it when that is more; above that, bench.sh exits 3. When a run played other games, allocs/op don't compare:
// the change of allocs/op per act is printed, which a change of games alone moves by more than 10%, and nothing is gated.
func TestBenchCompareGate(t *testing.T) {
	t.Parallel()
	join := func(rs ...[]run) []run {
		var all []run
		for _, r := range rs {
			all = append(all, r...)
		}
		return all
	}
	otherGames := func(rs []run, acts, turns string) []run {
		rs[1].acts, rs[1].turns = acts, turns
		return rs
	}
	played := func(rs []run, acts, turns string) []run {
		for i := range rs {
			rs[i].acts, rs[i].turns = acts, turns
		}
		return rs
	}
	tests := []struct {
		name     string
		base     []run
		tip      []run
		want     map[string]string
		wantCode int
	}{
		{
			name:     "the same allocations",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      runs("no_clones", 133040, 133040, 133040),
			want:     map[string]string{"BenchmarkGame/no_clones": "ok"},
			wantCode: 0,
		},
		{
			name:     "up to 1% above a base without spread",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      runs("no_clones", 133040, 134370, 133041),
			want:     map[string]string{"BenchmarkGame/no_clones": "ok"},
			wantCode: 0,
		},
		{
			name:     "past 1% above a base without spread",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      runs("no_clones", 133040, 134371, 133041),
			want:     map[string]string{"BenchmarkGame/no_clones": "ABOVE +1331 (+1.00%)"},
			wantCode: 3,
		},
		{
			name:     "up to the base's spread when it is more",
			base:     runs("clones", 179000, 182000, 180500),
			tip:      runs("clones", 185000, 182001, 182000),
			want:     map[string]string{"BenchmarkGame/clones": "ok"},
			wantCode: 0,
		},
		{
			name:     "past the base's spread",
			base:     runs("clones", 179000, 182000, 180500),
			tip:      runs("clones", 185001, 182001, 182000),
			want:     map[string]string{"BenchmarkGame/clones": "ABOVE +3001 (+1.65%)"},
			wantCode: 3,
		},
		{
			name:     "fewer allocations",
			base:     runs("clones", 194964, 194965, 194962),
			tip:      runs("clones", 194072, 194075, 194070),
			want:     map[string]string{"BenchmarkGame/clones": "ok"},
			wantCode: 0,
		},
		{
			name: "one variant above among others",
			base: join(runs("no_clones", 144718, 144718, 144719), runs("clones", 194964, 194965, 194962)),
			tip:  join(runs("no_clones", 146171, 146170, 146171), runs("clones", 194964, 194965, 194962)),
			want: map[string]string{
				"BenchmarkGame/no_clones": "ABOVE +1452 (+1.00%)",
				"BenchmarkGame/clones":    "ok",
			},
			wantCode: 3,
		},
		{
			name:     "a tip run with other acts per game",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      otherGames(runs("no_clones", 133040, 133040, 133040), "2075", "47.62"),
			want:     map[string]string{"BenchmarkGame/no_clones": "GAMES DIFFER (per act +0.00%)"},
			wantCode: 0,
		},
		{
			name:     "a base run with other turns per game",
			base:     otherGames(runs("no_clones", 133040, 133040, 133040), "2074", "47.75"),
			tip:      runs("no_clones", 133040, 133040, 133040),
			want:     map[string]string{"BenchmarkGame/no_clones": "GAMES DIFFER (per act +0.00%)"},
			wantCode: 0,
		},
		{
			name:     "other games, fewer allocations per act",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      played(runs("no_clones", 120000, 120000, 120000), "1900", "45.00"),
			want:     map[string]string{"BenchmarkGame/no_clones": "GAMES DIFFER (per act -1.54%)"},
			wantCode: 0,
		},
		{
			name:     "other games, far more allocations per act",
			base:     runs("no_clones", 133040, 133040, 133040),
			tip:      played(runs("no_clones", 150000, 150000, 150000), "2074", "49.00"),
			want:     map[string]string{"BenchmarkGame/no_clones": "GAMES DIFFER (per act +12.75%)"},
			wantCode: 0,
		},
		{
			name: "other games beside a variant above",
			base: join(runs("no_clones", 133040, 133040, 133040), runs("clones", 179970, 179970, 179970)),
			tip:  join(played(runs("no_clones", 133040, 133040, 133040), "2116", "49.25"), runs("clones", 189970, 189970, 189970)),
			want: map[string]string{
				"BenchmarkGame/no_clones": "GAMES DIFFER (per act -1.98%)",
				"BenchmarkGame/clones":    "ABOVE +10000 (+5.56%)",
			},
			wantCode: 3,
		},
		{
			name:     "a base without acts/game",
			base:     played(runs("no_clones", 133040, 133040, 133040), "", "47.62"),
			tip:      runs("no_clones", 133040, 133040, 133040),
			want:     map[string]string{"BenchmarkGame/no_clones": "GAMES DIFFER"},
			wantCode: 0,
		},
		{
			name: "a variant only the base has",
			base: join(runs("no_clones", 133040, 133040, 133040), runs("clones", 179970, 179970, 179970)),
			tip:  runs("no_clones", 133040, 133040, 133040),
			want: map[string]string{
				"BenchmarkGame/no_clones": "ok",
				"BenchmarkGame/clones":    "GAMES DIFFER",
			},
			wantCode: 0,
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			code, out, got := compare(t, writeOutput(t, "base.out", benchOutput(tc.base...)), writeOutput(t, "tip.out", benchOutput(tc.tip...)))
			if code != tc.wantCode {
				t.Errorf("bench.sh --compare: exit %d, want %d\n%s", code, tc.wantCode, out)
			}
			if len(got) != len(tc.want) {
				t.Errorf("bench.sh --compare: verdicts %v, want %v\n%s", got, tc.want, out)
			}
			for variant, want := range tc.want {
				if got[variant] != want {
					t.Errorf("bench.sh --compare: %s %q, want %q\n%s", variant, got[variant], want, out)
				}
			}
		})
	}
}

// TestBenchCompareRealOutput runs the gate of bench.sh on an output go test printed for BenchmarkGame at -count 3, the same file on both sides:
// each of its four variants is read on each side, and each is ok.
func TestBenchCompareRealOutput(t *testing.T) {
	t.Parallel()
	path := filepath.Join("testdata", "bench-game.txt")
	code, out, got := compare(t, path, path)
	want := map[string]string{
		"BenchmarkGame/no_clones":              "ok",
		"BenchmarkGame/clones":                 "ok",
		"BenchmarkGame/clones_and_waiting":     "ok",
		"BenchmarkGame/waiting_without_clones": "ok",
	}
	if code != 0 || len(got) != len(want) {
		t.Fatalf("bench.sh --compare: exit %d, verdicts %v, want exit 0 and %v\n%s", code, got, want, out)
	}
	for variant, w := range want {
		if got[variant] != w {
			t.Errorf("bench.sh --compare: %s %q, want %q\n%s", variant, got[variant], w, out)
		}
	}
	for _, side := range []string{"base", "tip "} {
		line := regexp.MustCompile(`(?m)^BenchmarkGame/no_clones\s+` + side +
			`\s+allocs/op\s+133040-133041\s+B/op\s+60985673\s+ns/op\s+355484434\s+acts/game\s+2074\s+turns/game\s+47\.62$`)
		if !line.MatchString(out) {
			t.Errorf("bench.sh --compare doesn't print the %s runs of no_clones as allocs/op 133040-133041, their largest B/op 60985673, "+
				"their smallest ns/op 355484434, acts/game 2074 and turns/game 47.62:\n%s", side, out)
		}
	}
}

// TestBenchCompareOtherLines runs the gate of bench.sh on outputs with lines of other forms: the bare name of a variant, which go prints
// before a benchmark's own output, is no run; and a variant named with the GOMAXPROCS suffix of another -cpu is the same variant.
func TestBenchCompareOtherLines(t *testing.T) {
	t.Parallel()
	base := benchOutput(runs("no_clones", 133040, 133041, 133040)...)
	tests := []struct {
		name string
		tip  string
	}{
		{name: "a bare name line", tip: strings.Replace(base, "pkg: mtg-engine/engine\n", "pkg: mtg-engine/engine\nBenchmarkGame/no_clones\n", 1)},
		{name: "a GOMAXPROCS suffix", tip: strings.ReplaceAll(base, "BenchmarkGame/no_clones \t", "BenchmarkGame/no_clones-8 \t")},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			code, out, got := compare(t, writeOutput(t, "base.out", base), writeOutput(t, "tip.out", tc.tip))
			if code != 0 || len(got) != 1 || got["BenchmarkGame/no_clones"] != "ok" {
				t.Errorf("bench.sh --compare: exit %d, verdicts %v, want exit 0 and no_clones ok\n%s", code, got, out)
			}
			if !regexp.MustCompile(`(?m)^BenchmarkGame/no_clones\s+tip\s+allocs/op\s+133040-133041\s`).MatchString(out) {
				t.Errorf("bench.sh --compare doesn't print the tip's runs of no_clones as allocs/op 133040-133041:\n%s", out)
			}
		})
	}
}

// TestBenchUsage runs bench.sh on arguments it can't use: --compare on a missing file or one with no line of BenchmarkGame, --run with no file
// or too many arguments; it exits 2.
func TestBenchUsage(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	empty := filepath.Join(dir, "empty.out")
	if err := os.WriteFile(empty, []byte("PASS\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	valid := filepath.Join(dir, "valid.out")
	if err := os.WriteFile(valid, []byte(benchOutput(runs("no_clones", 133040)...)), 0o600); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{
		{"--compare", valid},
		{"--compare", filepath.Join(dir, "missing.out"), valid},
		{"--compare", empty, valid},
		{"--compare", valid, empty},
		{"--run"},
		{"--run", valid, "8x", "extra"},
	} {
		cmd := exec.CommandContext(t.Context(), "bash", append([]string{"bench.sh"}, args...)...)
		cmd.Env = isolatedEnv()
		out, err := cmd.CombinedOutput()
		if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
			t.Fatalf("running bench.sh: %v", err)
		}
		if got := cmd.ProcessState.ExitCode(); got != 2 {
			t.Errorf("bench.sh %v: exit %d, want 2\n%s", args, got, out)
		}
	}
}

// fakeGo puts on PATH a go that records the directory it runs in and its arguments, then prints the output and exits with the code;
// it returns the PATH to run with and the file it records to.
func fakeGo(t *testing.T, output string, code int) (path, record string) {
	t.Helper()
	dir := t.TempDir()
	record = filepath.Join(dir, "record")
	out := writeOutput(t, "output", output)
	script := fmt.Sprintf("#!/usr/bin/env bash\n{ pwd; echo \"$*\"; } > %q\ncat %q\nexit %d\n", record, out, code)
	if err := os.WriteFile(filepath.Join(dir, "go"), []byte(script), 0o700); err != nil {
		t.Fatal(err)
	}
	return dir + string(os.PathListSeparator) + os.Getenv("PATH"), record
}

// TestBenchRun runs bench.sh --run with a fake go: it plays BenchmarkGame at the repo's root with the command bench.sh plays each side with,
// and writes go's output to the file; when go fails, it exits 1 and shows the output's tail.
func TestBenchRun(t *testing.T) {
	t.Parallel()
	root, err := filepath.Abs("..")
	if err != nil {
		t.Fatal(err)
	}
	const command = "test -run ^$ -bench ^BenchmarkGame$ -benchmem -benchtime 8x -cpu 1 -count 3 ./engine"
	tests := []struct {
		name     string
		args     []string
		goCode   int
		want     string
		wantCode int
	}{
		{name: "the default benchtime", want: command, wantCode: 0},
		{name: "a benchtime given", args: []string{"2x"}, want: strings.Replace(command, "8x", "2x", 1), wantCode: 0},
		{name: "go failing", goCode: 1, want: command, wantCode: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			output := benchOutput(runs("no_clones", 133040, 133041, 133040)...)
			path, record := fakeGo(t, output, tc.goCode)
			out := filepath.Join(t.TempDir(), "game.out")
			cmd := exec.CommandContext(t.Context(), "bash", append([]string{"bench.sh", "--run", out}, tc.args...)...)
			cmd.Env = isolatedEnv("PATH=" + path)
			b, err := cmd.CombinedOutput()
			if _, exited := errors.AsType[*exec.ExitError](err); err != nil && !exited {
				t.Fatalf("running bench.sh: %v", err)
			}
			if got := cmd.ProcessState.ExitCode(); got != tc.wantCode {
				t.Errorf("bench.sh --run: exit %d, want %d\n%s", got, tc.wantCode, b)
			}
			rec, err := os.ReadFile(record)
			if err != nil {
				t.Fatalf("bench.sh --run didn't run go: %v\n%s", err, b)
			}
			if want := root + "\n" + tc.want + "\n"; string(rec) != want {
				t.Errorf("bench.sh --run ran go as\n%s\nwant\n%s", rec, want)
			}
			if tc.wantCode != 0 {
				if !strings.Contains(string(b), "PASS") {
					t.Errorf("bench.sh --run doesn't show the tail of go's output as it fails:\n%s", b)
				}
				return
			}
			if got, err := os.ReadFile(out); err != nil || string(got) != output {
				t.Errorf("bench.sh --run wrote %q (%v), want go's output %q", got, err, output)
			}
		})
	}
}
