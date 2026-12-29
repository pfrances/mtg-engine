package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestAstralCornucopiaEntersWithXCountersAndAddsThatMuch checks "This artifact enters with X charge counters on it." and "Add one mana of that color for each charge counter":
// cast with X = 2, it taps for {U}{U}.
func TestAstralCornucopiaEntersWithXCountersAndAddsThatMuch(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Astral Cornucopia"}}, {Life: 20}},
	}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameAt(t, s)
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{X: 2}); err != nil {
		t.Fatalf("CastSpell(0, Astral Cornucopia, {X: 2}) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	cornucopia := g.Permanents(0)[len(g.Permanents(0))-1]
	if got := mustObject(t, g, cornucopia).Counters.Of(model.CounterKindCharge); got != 2 {
		t.Fatalf("Object(Astral Cornucopia).Counters.Of(charge) = %d, want 2", got)
	}
	if err := g.TapForMana(0, cornucopia, engine.ManaChoice{Ability: 1, Color: model.ColorBlue}); err != nil {
		t.Fatalf("TapForMana(0, Astral Cornucopia, {Color: Blue}) returned unexpected error: %v", err)
	}
	if got := mustPlayer(t, g, 0).ManaPool[model.ColorBlue]; got != 2 {
		t.Errorf("Player(0).ManaPool[Blue] = %d, want 2", got)
	}
}
