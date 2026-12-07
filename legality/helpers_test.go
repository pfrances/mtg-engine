package legality_test

import (
	"slices"
	"sync"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/legality"
)

var sharedCatalog = sync.OnceValues(func() (*engine.Catalog, error) { return engine.NewCatalog(cards.All()...) }) //nolint:gochecknoglobals // a read-only lookup table, built once

// found is what a test says of a violation: the rule it breaks and the cards it names.
type found struct {
	Rule  string
	Cards []string
}

// mustCheck returns the violations of the deck in the format, checked against the catalog of every card.
func mustCheck(t *testing.T, f legality.Format, d legality.Deck) []found {
	t.Helper()
	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("building the catalog: %v", err)
	}
	violations, err := legality.Check(f, d, catalog)
	if err != nil {
		t.Fatalf("Check(%v, %+v): %v", f, d, err)
	}
	var got []found
	for _, v := range violations {
		got = append(got, found{Rule: v.Rule, Cards: v.Cards})
	}
	return got
}

// copies returns n cards of that name.
func copies(name string, n int) []string { return slices.Repeat([]string{name}, n) }

// cardList joins lists of card names.
func cardList(lists ...[]string) []string { return slices.Concat(lists...) }

// mustCheckWith is mustCheck against a snapshot of the test's own, in the JSON of legality/legalities.json.
func mustCheckWith(t *testing.T, f legality.Format, d legality.Deck, snapshot string) []found {
	t.Helper()
	catalog, err := sharedCatalog()
	if err != nil {
		t.Fatalf("building the catalog: %v", err)
	}
	violations, err := legality.CheckWith(f, d, catalog, snapshot)
	if err != nil {
		t.Fatalf("Check(%v, %+v): %v", f, d, err)
	}
	var got []found
	for _, v := range violations {
		got = append(got, found{Rule: v.Rule, Cards: v.Cards})
	}
	return got
}

// mustCheckConstruction is mustCheck without the violations of the format's card list: for the tests of a deck construction rule that need a card the list doesn't allow,
// such as Silver Surfer, the one colorless commander of the catalog, which isn't in Standard.
func mustCheckConstruction(t *testing.T, f legality.Format, d legality.Deck) []found {
	t.Helper()
	var kept []found
	for _, v := range mustCheck(t, f, d) {
		if !slices.Contains([]string{legality.RuleBanned, legality.RuleRestricted, legality.RuleNotLegal, legality.RuleUnlisted}, v.Rule) {
			kept = append(kept, v)
		}
	}
	return kept
}
