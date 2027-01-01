package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFolkHeroDrawsForTheFirstSpellSharingACreatureTypeWithYourCommander checks "Commander creatures you own have "Whenever you cast a spell that shares a
// creature type with this creature, draw a card. This ability triggers only once each turn."": Tobias Andrion is a Human.
func TestFolkHeroDrawsForTheFirstSpellSharingACreatureTypeWithYourCommander(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		casts []string
		drawn int
	}{
		{"a Human spell", []string{"Mother of Runes"}, 1},
		{"two Human spells", []string{"Mother of Runes", "Mother of Runes"}, 1},
		{"a Bear spell", []string{"Grizzly Bears"}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := marshalStart("Tobias Andrion", "Lyra Dawnbringer", with(append(lands("Plains", 2), lands("Forest", 2)...), "Folk Hero", "Tobias Andrion")...)
			s.Players[0].Hand = test.casts
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

			for _, name := range test.casts {
				mustCastAndResolve(t, g, name)
			}

			if got := len(g.Hand(0)); got != test.drawn {
				t.Errorf("len(Hand(0)) = %d, want %d", got, test.drawn)
			}
		})
	}
}

// TestFolkHeroGivesTheAbilityToNoOtherCreature checks "Commander creatures you own": neither a creature that is no commander nor an opponent's commander you
// control has it.
func TestFolkHeroGivesTheAbilityToNoOtherCreature(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name      string
		commander string
		permanent engine.Permanent
	}{
		{"no commander", "Director Nick Fury", engine.Permanent{Card: "Tobias Andrion"}},
		{"an opponent's commander", "Director Nick Fury", engine.Permanent{Card: "Tobias Andrion", Owner: 1}},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			theirs := "Lyra Dawnbringer"
			if test.permanent.Owner == 1 {
				theirs = test.permanent.Card
			}
			s := marshalStart(test.commander, theirs, append(with(lands("Plains", 1), "Folk Hero"), test.permanent)...)
			s.Players[0].Hand = []string{"Mother of Runes"}
			g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

			mustCastAndResolve(t, g, "Mother of Runes")

			if got := len(g.Hand(0)); got != 0 {
				t.Errorf("len(Hand(0)) = %d, want 0", got)
			}
		})
	}
}
