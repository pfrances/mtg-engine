package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestEmergencyRegenerationGivesYourArtifactsHexproofAndIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Emergency Regeneration"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Plains"}, {Card: "Sol Ring"}, {Card: "Grizzly Bears"}, {Card: "Sol Ring", Owner: 1, EnteredUnder: 1}},
	})
	mustCastFromHandAndResolve(t, g)

	if o, _ := g.Object(g.Permanents(1)[0]); o.Keywords.Has(model.KeywordHexproof) {
		t.Errorf("the opponent's Sol Ring has hexproof")
	}
	for i, want := range []bool{true, false} {
		o, _ := g.Object(g.Permanents(0)[2+i])
		if o.Keywords.Has(model.KeywordHexproof) != want || o.Keywords.Has(model.KeywordIndestructible) != want {
			t.Errorf("%s has hexproof %v and indestructible %v, want %v", o.Name, o.Keywords.Has(model.KeywordHexproof), o.Keywords.Has(model.KeywordIndestructible), want)
		}
	}
}
