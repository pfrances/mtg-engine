package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestJuratiCopiesAnArtifactTokenWhenArtifactCreaturesConnect checks "Whenever one or more artifact creatures you control deal combat damage to a player, create a token
// that's a copy of target artifact token you control.".
func TestJuratiCopiesAnArtifactTokenWhenArtifactCreaturesConnect(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Island")}, {Life: 20, Library: engine.NewLibrary("Island")}},
		Battlefield: []engine.Permanent{
			{Card: "Myr Galvanizer"}, {Card: "Jurati, Cordial Queen"}, {Card: "Sol Ring", Token: true},
		},
	})
	mustAttackWithFirstAndResolve(t, g)
	mustPassTo(t, g, 3, model.StepCombatDamage)
	mustResolveStack(t, g)

	got := names(g, g.Permanents(0))
	if want := []string{"Myr Galvanizer", "Jurati, Cordial Queen", "Sol Ring", "Sol Ring"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
}
