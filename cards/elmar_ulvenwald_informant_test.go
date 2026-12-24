package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestElmarUntapsTheTargetAndInvestigatesAsItsControllerCastsTheirSecondSpell checks "Whenever you cast your second spell each turn, untap target creature, then
// investigate.": of three Sol Rings cast, the second alone triggers it.
func TestElmarUntapsTheTargetAndInvestigatesAsItsControllerCastsTheirSecondSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Sol Ring", "Sol Ring", "Sol Ring"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Hill Giant", Tapped: true}, {Card: "Elmar, Ulvenwald Informant"}, {Card: "Mountain"}},
	})
	giant := mustPermanentNamed(t, g, 0, "Hill Giant").ID
	mountain := mustPermanentNamed(t, g, 0, "Mountain").ID

	for _, source := range []string{"Mountain", "Sol Ring", ""} {
		if source != "" {
			id := mountain
			if source == "Sol Ring" {
				id = mustPermanentNamed(t, g, 0, source).ID
			}
			if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, %s) returned unexpected error: %v", source, err)
			}
		}
		mustCastFromHandAndResolve(t, g)
	}

	clues := 0
	for _, name := range names(g, g.Permanents(0)) {
		if name == "Clue Token" {
			clues++
		}
	}
	if o, _ := g.Object(giant); o.Tapped || clues != 1 {
		t.Errorf("Hill Giant tapped = %t with %d Clue Tokens, want it untapped with 1", o.Tapped, clues)
	}
}
