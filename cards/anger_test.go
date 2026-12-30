package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAngerInYourGraveyardGivesYourCreaturesHaste checks "As long as this card is in your graveyard and you control a Mountain, creatures you control have haste.":
// the card in the graveyard gives it, to its owner's creatures alone, and only with a Mountain of theirs.
func TestAngerInYourGraveyardGivesYourCreaturesHaste(t *testing.T) {
	t.Parallel()

	opponents := engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}
	for _, tc := range []struct {
		name  string
		start engine.Start
		haste bool
	}{
		{name: "with_a_mountain", start: angerInGraveyard(with([]engine.Permanent{opponents}, "Mountain", "Grizzly Bears")...), haste: true},
		{name: "without_a_mountain", start: angerInGraveyard(with([]engine.Permanent{opponents}, "Forest", "Grizzly Bears")...)},
		{name: "with_an_opponents_mountain_alone", start: angerInGraveyard(with([]engine.Permanent{opponents, {Card: "Mountain", Owner: 1, EnteredUnder: 1}}, "Grizzly Bears")...)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, tc.start)

			if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordHaste); got != tc.haste {
				t.Errorf("your Grizzly Bears has haste = %t, want %t", got, tc.haste)
			}
			if mustPermanentNamed(t, g, 1, "Grizzly Bears").Keywords.Has(model.KeywordHaste) {
				t.Errorf("the opponent's Grizzly Bears has haste, want it without")
			}
		})
	}
}

// angerInGraveyard returns a main phase of player 0 with an Anger in their graveyard.
func angerInGraveyard(permanents ...engine.Permanent) engine.Start {
	s := mainPhase(nil, permanents...)
	s.Players[0].Graveyard = []string{"Anger"}
	return s
}
