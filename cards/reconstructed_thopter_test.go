package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestReconstructedThopterIsUnearthed checks "Unearth {2}": its owner pays {2} and it comes back from their graveyard with haste, until the next end step, when it is exiled.
func TestReconstructedThopterIsUnearthed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Graveyard: []string{"Reconstructed Thopter"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Swamp"}, {Card: "Swamp"}},
	})

	if err := g.ActivateAbility(0, g.Graveyard(0)[0], 0, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(unearth) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	thopter := g.Permanents(0)[2]
	if o, _ := g.Object(thopter); mustObject(t, g, thopter).Name != "Reconstructed Thopter" || !o.Keywords.Has(model.KeywordHaste) || !o.Keywords.Has(model.KeywordFlying) {
		t.Errorf("permanent %q with keywords %v, want the Thopter with flying and haste", mustObject(t, g, thopter).Name, o.Keywords)
	}
	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); len(got) != 1 || got[0] != "Reconstructed Thopter" {
		t.Errorf("exile = %v, want the Thopter", got)
	}
}
