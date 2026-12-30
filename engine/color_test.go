package engine_test

// Turn to Frog, {1}{U}: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1." Hill Giant is red.

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule105_3_ANewColorReplacesThePreviousOnesUntilTheEffectEnds checks that a creature that "becomes a blue" one is blue alone (613.1e), its mana cost what it was,
// and its printed color again once the effect has ended.
func TestRule105_3_ANewColorReplacesThePreviousOnesUntilTheEffectEnds(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t)}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Turn to Frog"}, Library: []string{"Island"}}, {Life: 20, Library: []string{"Island"}}},
		Battlefield: []engine.Permanent{{Card: "Island"}, {Card: "Island"}, {Card: "Hill Giant", Owner: 1, EnteredUnder: 1}},
	})
	giant := g.Permanents(1)[0]
	printed := mustObject(t, g, giant).ManaCost

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(giant)}}})
	mustResolveStack(t, g)

	frog := mustObject(t, g, giant)
	if want := model.NewColors(model.ColorBlue); frog.Colors != want || frog.ManaCost != printed {
		t.Errorf("Hill Giant turned to a frog has colors %v and mana cost %v, want %v and %v", frog.Colors, frog.ManaCost, want, printed)
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if got, want := mustObject(t, g, giant).Colors, model.NewColors(model.ColorRed); got != want {
		t.Errorf("Hill Giant's colors once the turn has ended = %v, want %v", got, want)
	}
}
