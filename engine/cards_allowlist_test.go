package engine_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"testing"
)

// cardsAllowlistLen is the number of tests testdata/cards-allowlist.txt names. It only goes down: a test taken off the list lowers it.
const cardsAllowlistLen = 1138

// TestATestOffTheAllowlistPlaysWithFixturesAlone checks that the catalog of a test holds no card of package cards unless the allowlist names the test (#179).
func TestATestOffTheAllowlistPlaysWithFixturesAlone(t *testing.T) {
	t.Parallel()

	catalog := mustCatalog(t)
	for name, want := range map[string]bool{"Grizzly Bears": true, "Sol Ring": false} {
		if _, got := catalog.Card(name); got != want {
			t.Errorf("Card(%q) = _, %v, want %v", name, got, want)
		}
	}
}

// TestTheCardsAllowlistOnlyShrinks checks that no test joins the allowlist (#179).
func TestTheCardsAllowlistOnlyShrinks(t *testing.T) {
	t.Parallel()

	if got := len(mustReadCardsAllowlist(t)); got != cardsAllowlistLen {
		t.Errorf("testdata/cards-allowlist.txt names %d tests, want %d: a new test plays with fixtures (docs/testing.md), and a test taken off the list lowers cardsAllowlistLen", got, cardsAllowlistLen)
	}
}

// TestTheCardsAllowlistIsSorted checks that the allowlist names each test once, in the order its lookup searches (#179).
func TestTheCardsAllowlistIsSorted(t *testing.T) {
	t.Parallel()

	allowlist := mustReadCardsAllowlist(t)
	for i := 1; i < len(allowlist); i++ {
		if allowlist[i-1] >= allowlist[i] {
			t.Errorf("testdata/cards-allowlist.txt has %s before %s, want each test once, sorted", allowlist[i-1], allowlist[i])
		}
	}
}

// TestTheCardsAllowlistNamesTests checks that a test renamed or removed leaves the allowlist, so that its name lets no new test in (#179).
func TestTheCardsAllowlistNamesTests(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*_test.go")
	if err != nil {
		t.Fatalf("Glob() returned unexpected error: %v", err)
	}
	declaration := regexp.MustCompile(`(?m)^func ((?:Test|Benchmark)\w*)\(`)
	var declared []string
	for _, file := range files {
		source, err := os.ReadFile(file)
		if err != nil {
			t.Fatalf("ReadFile(%q) returned unexpected error: %v", file, err)
		}
		for _, m := range declaration.FindAllSubmatch(source, -1) {
			declared = append(declared, string(m[1]))
		}
	}
	for _, name := range mustReadCardsAllowlist(t) {
		if !slices.Contains(declared, name) {
			t.Errorf("testdata/cards-allowlist.txt names %s, want only tests of this package", name)
		}
	}
}
