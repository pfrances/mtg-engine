package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestOneBorgEvolvedGivesArtifactCreaturesItsKeywords(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Swords to Plowshares"}}},
		Battlefield: []engine.Permanent{{Card: "One, Borg Evolved"}, {Card: "Command Subadjunct"}, {Card: "Grizzly Bears"}, {Card: "Plains", Owner: 1, EnteredUnder: 1}},
	})
	subadjunct, bears := g.Permanents(0)[1], g.Permanents(0)[2]

	granted := []model.Keyword{model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordVigilance, model.KeywordMenace, model.KeywordLifelink}
	o, _ := g.Object(subadjunct)
	other, _ := g.Object(bears)
	for _, k := range granted {
		if !o.Keywords.Has(k) || other.Keywords.Has(k) {
			t.Errorf("keyword %v: Command Subadjunct has it %v and Grizzly Bears %v, want true and false", k, o.Keywords.Has(k), other.Keywords.Has(k))
		}
	}

	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(subadjunct)}}}); err != nil {
		t.Fatalf("CastSpell(1, Swords to Plowshares) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if _, ok := g.Object(subadjunct); !ok || len(g.Graveyard(1)) != 1 {
		t.Errorf("Command Subadjunct survived %v with Graveyard(1) = %q, want Swords to Plowshares countered by ward {2}", ok, names(g, g.Graveyard(1)))
	}
}
