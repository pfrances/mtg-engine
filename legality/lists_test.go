package legality_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/cards"
	"mtg-engine/legality"
)

// The tests below hand Check a snapshot of their own, through the bridge of export_test.go: the statuses of the checked-in legalities.json change with every ban announcement.

// TestCheckReportsACardBannedInTheFormat checks the decision of #97: a card on the format's banned list is a violation, whichever of the deck, the sideboard and the commanders holds it.
func TestCheckReportsACardBannedInTheFormat(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Forest": {"legacy": "legal", "modern": "legal", "pioneer": "legal", "vintage": "legal"},
		"Plains": {"commander": "legal"},
		"Sol Ring": {"legacy": "banned", "vintage": "restricted", "commander": "legal"},
		"Demonic Tutor": {"legacy": "banned"},
		"Ponder": {"modern": "banned"},
		"Walking Ballista": {"pioneer": "banned"},
		"Thalia, Guardian of Thraben": {"commander": "legal"}
	}`
	tests := []struct {
		name   string
		format legality.Format
		deck   legality.Deck
		want   []found
	}{
		{name: "sol_ring_in_legacy", format: legality.Legacy, deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Forest", 59))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Sol Ring"}}}},
		{name: "two_banned_cards_listed_once_each", format: legality.Legacy, deck: legality.Deck{Main: cardList(copies("Sol Ring", 4), copies("Demonic Tutor", 4), copies("Forest", 52))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Sol Ring", "Demonic Tutor"}}}},
		{name: "banned_in_the_sideboard", format: legality.Legacy, deck: legality.Deck{Main: copies("Forest", 60), Sideboard: []string{"Sol Ring"}}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Sol Ring"}}}},
		{name: "ponder_in_modern", format: legality.Modern, deck: legality.Deck{Main: cardList(copies("Ponder", 1), copies("Forest", 59))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Ponder"}}}},
		{name: "walking_ballista_in_pioneer", format: legality.Pioneer, deck: legality.Deck{Main: cardList(copies("Walking Ballista", 1), copies("Forest", 59))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Walking Ballista"}}}},
		{name: "sol_ring_in_vintage_is_not_banned", format: legality.Vintage, deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Forest", 59))}, want: nil},
		{name: "sol_ring_in_commander_is_not_banned", format: legality.Commander, deck: thaliaDeck(copies("Sol Ring", 1), copies("Plains", 98)), want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, tc.format, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(%v, %s) mismatch (-want +got):\n%s", tc.format, tc.name, diff)
			}
		})
	}
}

// TestCheckReportsACardRestrictedToOneCopy checks the decision of #97: a restricted card is a violation from a second copy on, the deck and the sideboard counted together.
func TestCheckReportsACardRestrictedToOneCopy(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Forest": {"vintage": "legal"},
		"Sol Ring": {"vintage": "restricted"},
		"Brainstorm": {"vintage": "restricted"},
		"Trinisphere": {"vintage": "restricted"}
	}`
	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "one_copy", deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Forest", 59))}, want: nil},
		{name: "two_copies", deck: legality.Deck{Main: cardList(copies("Sol Ring", 2), copies("Forest", 58))}, want: []found{{Rule: legality.RuleRestricted, Cards: []string{"Sol Ring"}}}},
		{name: "one_copy_in_the_deck_and_one_in_the_sideboard", deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Forest", 59)), Sideboard: []string{"Sol Ring"}}, want: []found{{Rule: legality.RuleRestricted, Cards: []string{"Sol Ring"}}}},
		{name: "one_copy_of_each", deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Brainstorm", 1), copies("Trinisphere", 1), copies("Forest", 57))}, want: nil},
		{name: "two_cards_over", deck: legality.Deck{Main: cardList(copies("Sol Ring", 2), copies("Brainstorm", 2), copies("Forest", 56))}, want: []found{{Rule: legality.RuleRestricted, Cards: []string{"Sol Ring", "Brainstorm"}}}},
		{name: "basic_lands_are_not_restricted", deck: legality.Deck{Main: copies("Forest", 60)}, want: nil},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, legality.Vintage, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Vintage, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestCheckReportsACardNotLegalInTheFormat checks the decision of #97: a card the format doesn't allow at all is a violation, apart from a banned one.
func TestCheckReportsACardNotLegalInTheFormat(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Forest": {"standard": "legal", "modern": "legal", "pauper": "legal"},
		"Plains": {"standard": "legal"},
		"Grizzly Bears": {"standard": "not_legal"},
		"Serra Angel": {"standard": "legal"},
		"Sol Ring": {"modern": "not_legal"},
		"Ponder": {"modern": "banned"},
		"Dryad Arbor": {"pauper": "not_legal"}
	}`
	tests := []struct {
		name   string
		format legality.Format
		deck   legality.Deck
		want   []found
	}{
		{name: "grizzly_bears_in_standard", format: legality.Standard, deck: legality.Deck{Main: cardList(copies("Grizzly Bears", 4), copies("Forest", 56))}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Grizzly Bears"}}}},
		{name: "serra_angel_in_standard", format: legality.Standard, deck: legality.Deck{Main: cardList(copies("Serra Angel", 4), copies("Plains", 56))}, want: nil},
		{name: "sol_ring_in_modern", format: legality.Modern, deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Forest", 59))}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Sol Ring"}}}},
		{name: "a_card_in_the_sideboard", format: legality.Standard, deck: legality.Deck{Main: copies("Forest", 60), Sideboard: []string{"Grizzly Bears"}}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Grizzly Bears"}}}},
		{name: "banned_and_not_legal_are_apart", format: legality.Modern, deck: legality.Deck{Main: cardList(copies("Ponder", 1), copies("Sol Ring", 1), copies("Forest", 58))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Ponder"}}, {Rule: legality.RuleNotLegal, Cards: []string{"Sol Ring"}}}},
		{name: "dryad_arbor_in_pauper", format: legality.Pauper, deck: legality.Deck{Main: cardList(copies("Dryad Arbor", 1), copies("Forest", 59))}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Dryad Arbor"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, tc.format, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(%v, %s) mismatch (-want +got):\n%s", tc.format, tc.name, diff)
			}
		})
	}
}

// TestCheckReadsNoListForConstructedAndLimited checks the decision of #97: Constructed names no format and Limited has no list, so a card legal in none of them is no violation.
func TestCheckReadsNoListForConstructedAndLimited(t *testing.T) {
	t.Parallel()

	const snapshot = `{}`
	tests := []struct {
		name   string
		format legality.Format
		deck   legality.Deck
	}{
		{name: "constructed", format: legality.Constructed, deck: legality.Deck{Main: cardList(copies("Sol Ring", 1), copies("Grizzly Bears", 1), copies("Forest", 58))}},
		{name: "limited", format: legality.Limited, deck: legality.Deck{Main: cardList(copies("Sol Ring", 3), copies("Grizzly Bears", 1), copies("Forest", 36))}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, tc.format, tc.deck, snapshot)

			if diff := cmp.Diff([]found(nil), got); diff != "" {
				t.Errorf("Check(%s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestCheckBrawlReadsStandardBrawl checks 903.12b and the decision of #97: Brawl's cards are Standard's, so its list is Scryfall's standardbrawl.
func TestCheckBrawlReadsStandardBrawl(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Fynn, the Fangbearer": {"standardbrawl": "legal", "brawl": "legal"},
		"Llanowar Elves": {"standardbrawl": "legal"},
		"Forest": {"standardbrawl": "legal"},
		"Plains": {"standardbrawl": "legal"},
		"Grizzly Bears": {"standardbrawl": "not_legal", "brawl": "legal"},
		"Thalia, Guardian of Thraben": {"standardbrawl": "not_legal", "brawl": "legal"}
	}`
	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "a_standard_card", deck: legality.Deck{Commanders: []string{"Fynn, the Fangbearer"}, Main: cardList(copies("Llanowar Elves", 1), copies("Forest", 58))}, want: nil},
		{name: "a_card_not_in_standard", deck: legality.Deck{Commanders: []string{"Fynn, the Fangbearer"}, Main: cardList(copies("Grizzly Bears", 1), copies("Forest", 58))}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Grizzly Bears"}}}},
		{name: "a_commander_not_in_standard", deck: legality.Deck{Commanders: []string{"Thalia, Guardian of Thraben"}, Main: copies("Plains", 59)}, want: []found{{Rule: legality.RuleNotLegal, Cards: []string{"Thalia, Guardian of Thraben"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, legality.Brawl, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Brawl, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestCheckWithASnapshotOfItsOwn checks the decision of #97: a banned commander or card of a Commander deck is a violation, and a card of the catalog the snapshot doesn't list is reported as such: the snapshot is stale.
func TestCheckWithASnapshotOfItsOwn(t *testing.T) {
	t.Parallel()

	const snapshot = `{
		"Thalia, Guardian of Thraben": {"commander": "banned"},
		"Plains": {"commander": "legal"},
		"Sol Ring": {"commander": "banned"}
	}`
	tests := []struct {
		name string
		deck legality.Deck
		want []found
	}{
		{name: "a_banned_commander", deck: thaliaDeck(copies("Plains", 99)), want: []found{{Rule: legality.RuleBanned, Cards: []string{"Thalia, Guardian of Thraben"}}}},
		{name: "a_banned_card", deck: legality.Deck{Commanders: []string{"Thalia, Guardian of Thraben"}, Main: cardList([]string{"Sol Ring"}, copies("Plains", 98))}, want: []found{{Rule: legality.RuleBanned, Cards: []string{"Thalia, Guardian of Thraben", "Sol Ring"}}}},
		{name: "a_card_missing_from_the_snapshot", deck: thaliaDeck([]string{"Swords to Plowshares"}, copies("Plains", 98)), want: []found{{Rule: legality.RuleBanned, Cards: []string{"Thalia, Guardian of Thraben"}}, {Rule: legality.RuleUnlisted, Cards: []string{"Swords to Plowshares"}}}},
		{name: "a_card_the_catalog_doesnt_hold_is_only_reported_as_unknown", deck: thaliaDeck([]string{"No Such Card"}, copies("Plains", 98)), want: []found{{Rule: "", Cards: []string{"No Such Card"}}, {Rule: legality.RuleBanned, Cards: []string{"Thalia, Guardian of Thraben"}}}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got := mustCheckWith(t, legality.Commander, tc.deck, snapshot)

			if diff := cmp.Diff(tc.want, got); diff != "" {
				t.Errorf("Check(Commander, %s) mismatch (-want +got):\n%s", tc.name, diff)
			}
		})
	}
}

// TestCheckRefusesASnapshotItCannotRead checks the decision of #97: a snapshot that isn't JSON of names to format keys to known statuses is an error, not a deck's violation.
func TestCheckRefusesASnapshotItCannotRead(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		snapshot string
	}{
		{name: "not_json", snapshot: `Sol Ring`},
		{name: "an_unknown_status", snapshot: `{"Plains": {"commander": "frowned_upon"}}`},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			catalog, err := sharedCatalog()
			if err != nil {
				t.Fatalf("building the catalog: %v", err)
			}

			_, got := legality.CheckWith(legality.Commander, thaliaDeck(copies("Plains", 99)), catalog, tc.snapshot)

			if got == nil {
				t.Errorf("Check(Commander, %s) error = nil, want an error", tc.name)
			}
		})
	}
}

// TestCheckedInSnapshotHoldsEveryCardInEveryFormat checks the decision of #97: the snapshot checked into the repository parses, and holds a status in each format with a list for every card of the catalog,
// so no card is reported as unlisted; the statuses themselves are Scryfall's and change with a refresh.
func TestCheckedInSnapshotHoldsEveryCardInEveryFormat(t *testing.T) {
	t.Parallel()

	var names []string
	for _, card := range cards.All() {
		names = append(names, card.Front().Name)
	}
	for _, f := range legality.Formats() {
		if f.Key() == "" {
			continue
		}
		t.Run(f.Key(), func(t *testing.T) {
			t.Parallel()

			got := mustCheck(t, f, legality.Deck{Main: names})

			for _, v := range got {
				if v.Rule == legality.RuleUnlisted || v.Rule == "" {
					t.Errorf("Check(%s, every card of the catalog) = %+v, want no card unlisted or unknown", f.Key(), v)
				}
			}
		})
	}
}
