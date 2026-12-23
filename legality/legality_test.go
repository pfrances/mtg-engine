package legality_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/legality"
	"mtg-engine/model"
)

// TestFormatGameIsTheEngineFormatItIsPlayedIn checks the decision of #40: the engine tells constructed and limited apart from neither (100.2a, 100.2b), which only deck construction does.
func TestFormatGameIsTheEngineFormatItIsPlayedIn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		format legality.Format
		want   model.Format
	}{
		{name: "constructed", format: legality.Constructed, want: model.FormatNoCommander},
		{name: "limited", format: legality.Limited, want: model.FormatNoCommander},
		{name: "commander", format: legality.Commander, want: model.FormatCommander},
		{name: "brawl", format: legality.Brawl, want: model.FormatBrawl},
		{name: "standard", format: legality.Standard, want: model.FormatNoCommander},
		{name: "pioneer", format: legality.Pioneer, want: model.FormatNoCommander},
		{name: "modern", format: legality.Modern, want: model.FormatNoCommander},
		{name: "legacy", format: legality.Legacy, want: model.FormatNoCommander},
		{name: "vintage", format: legality.Vintage, want: model.FormatNoCommander},
		{name: "pauper", format: legality.Pauper, want: model.FormatNoCommander},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.format.Game(); got != tc.want {
				t.Errorf("%v.Game() = %v, want %v", tc.format, got, tc.want)
			}
		})
	}
}

// TestFormatKeyIsTheScryfallKeyOfItsList checks the decision of #97: the card list of a format is read under its key in Scryfall's legalities, and Brawl is "standardbrawl" because 903.12b builds it from Standard.
func TestFormatKeyIsTheScryfallKeyOfItsList(t *testing.T) {
	t.Parallel()

	tests := []struct {
		format legality.Format
		want   string
	}{
		{format: legality.Constructed, want: ""},
		{format: legality.Limited, want: ""},
		{format: legality.Commander, want: "commander"},
		{format: legality.Brawl, want: "standardbrawl"},
		{format: legality.Standard, want: "standard"},
		{format: legality.Pioneer, want: "pioneer"},
		{format: legality.Modern, want: "modern"},
		{format: legality.Legacy, want: "legacy"},
		{format: legality.Vintage, want: "vintage"},
		{format: legality.Pauper, want: "pauper"},
	}
	for _, tc := range tests {
		t.Run(tc.want, func(t *testing.T) {
			t.Parallel()

			if got := tc.format.Key(); got != tc.want {
				t.Errorf("%v.Key() = %q, want %q", tc.format, got, tc.want)
			}
		})
	}
}

// TestCheckRefusesADeckThatDoesntFitItsFormat checks the decision of #40: Check returns an error, not a violation, for a format it doesn't know and for commanders in a format that has none: the caller asked a question that has no answer.
func TestCheckRefusesADeckThatDoesntFitItsFormat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		format legality.Format
		deck   legality.Deck
		want   error
	}{
		{name: "no_format", format: 0, deck: legality.Deck{Main: copies("Forest", 60)}, want: engine.ErrNoFormat},
		{name: "commander_in_constructed", format: legality.Constructed, deck: legality.Deck{Commanders: []string{"Thalia, Guardian of Thraben"}, Main: copies("Plains", 59)}, want: engine.ErrCommandersNotAllowed},
		{name: "commander_in_limited", format: legality.Limited, deck: legality.Deck{Commanders: []string{"Thalia, Guardian of Thraben"}, Main: copies("Plains", 39)}, want: engine.ErrCommandersNotAllowed},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			catalog, err := sharedCatalog()
			if err != nil {
				t.Fatalf("building the catalog: %v", err)
			}

			_, got := legality.Check(tc.format, tc.deck, catalog)

			if !errors.Is(got, tc.want) {
				t.Errorf("Check(%s) error = %v, want %v", tc.name, got, tc.want)
			}
		})
	}
}
