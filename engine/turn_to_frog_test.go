package engine_test

// Turn to Frog: "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1." (611.2a, 613.1d, 613.1f, 613.4b, 613.6)

import (
	"testing"

	"mtg-engine/engine"
)

// TestRule613_6_TurnToFrogOnAnOpponentsCreatureAppliesItsPartsInTheirLayers checks 613.6, 613.1d, 613.1f, 613.4b, 611.2a: player 0 casts Turn to Frog on player 1's Serra Angel,
// which is then a 1/1 creature Frog with no flying and no vigilance and no longer an Angel, until the turn ends, when it is a 4/4 Angel with its abilities again.
func TestRule613_6_TurnToFrogOnAnOpponentsCreatureAppliesItsPartsInTheirLayers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	angel := engine.PutOntoBattlefield(g, 1, "Serra Angel")

	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(engine.TargetObject(angel))}, engine.ColorBlue, engine.ColorColorless)
	resolveStack(t, g)

	if power, toughness := g.Power(angel), g.Toughness(angel); power != 1 || toughness != 1 {
		t.Errorf("Serra Angel's power and toughness = %d/%d, want 1/1", power, toughness)
	}
	if engine.HasKeyword(g, angel, engine.KeywordFlying) || engine.HasKeyword(g, angel, engine.KeywordVigilance) {
		t.Errorf("Serra Angel has flying = %t, vigilance = %t, want neither: it lost all abilities", engine.HasKeyword(g, angel, engine.KeywordFlying), engine.HasKeyword(g, angel, engine.KeywordVigilance))
	}
	if !engine.HasSubtype(g, angel, "Frog") || engine.HasSubtype(g, angel, "Angel") || !engine.HasType(g, angel, engine.CardTypeCreature) {
		t.Errorf("Serra Angel is a Frog = %t, an Angel = %t, a creature = %t, want a Frog creature that is no longer an Angel", engine.HasSubtype(g, angel, "Frog"), engine.HasSubtype(g, angel, "Angel"), engine.HasType(g, angel, engine.CardTypeCreature))
	}

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if power, toughness := g.Power(angel), g.Toughness(angel); power != 4 || toughness != 4 || !engine.HasKeyword(g, angel, engine.KeywordFlying) || !engine.HasSubtype(g, angel, "Angel") {
		t.Errorf("Serra Angel after the turn is %d/%d with flying = %t, an Angel = %t, want a 4/4 flying Angel again", power, toughness, engine.HasKeyword(g, angel, engine.KeywordFlying), engine.HasSubtype(g, angel, "Angel"))
	}
}
