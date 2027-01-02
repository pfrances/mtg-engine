package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMotherOfRunesGivesProtectionFromTheChosenColor checks "Target creature you control gains protection from the color of your choice until end of turn":
// with the first color offered, white, Swords to Plowshares can't target the creature anymore.
func TestMotherOfRunesGivesProtectionFromTheChosenColor(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Swords to Plowshares"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Mother of Runes"}, {Card: "Grizzly Bears"}},
	})
	mother, bears := g.Permanents(0)[0], g.Permanents(0)[1]

	if err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Mother of Runes) returned unexpected error: %v", err)
	}
	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if got, want := targetNames(g, g.Hand(0)[0]), []string{"Mother of Runes"}; !slices.Equal(got, want) {
		t.Errorf("targets of Swords to Plowshares = %q, want %q", got, want)
	}
}
