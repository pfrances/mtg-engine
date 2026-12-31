package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestInvisibleForceFieldMakesUpToFourOfYourPermanentsIndestructible checks "Up to four target permanents you control gain indestructible until end of turn.".
func TestInvisibleForceFieldMakesUpToFourOfYourPermanentsIndestructible(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Invisible Force Field"}, with(theirs("Hill Giant"), "Plains", "Plains", "Grizzly Bears", "Mind Stone", "Hill Giant")...))
	cast := func(p model.PlayerID, names ...string) error {
		var targets []model.Target
		for _, name := range names {
			targets = append(targets, model.TargetObject(mustPermanentNamed(t, g, p, name).ID))
		}
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{targets}})
	}

	if err := cast(1, "Hill Giant"); err == nil {
		t.Fatal("CastSpell targeting an opponent's permanent returned no error")
	}
	five := []model.Target{}
	for _, id := range g.Permanents(0) {
		five = append(five, model.TargetObject(id))
	}
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{five[:5]}}); err == nil {
		t.Fatal("CastSpell with five targets returned no error")
	}
	if err := cast(0, "Grizzly Bears", "Mind Stone", "Hill Giant"); err != nil {
		t.Fatalf("CastSpell(0, Invisible Force Field) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for _, name := range []string{"Grizzly Bears", "Mind Stone", "Hill Giant"} {
		if !mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordIndestructible) {
			t.Errorf("%s isn't indestructible", name)
		}
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordIndestructible) {
		t.Error("Grizzly Bears is still indestructible after the turn")
	}
}
