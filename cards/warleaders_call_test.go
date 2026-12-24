package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestWarleadersCallPumpsYourCreaturesAndPingsAsEachEnters checks "Creatures you control get +1/+1." and "Whenever a creature you control enters, this enchantment
// deals 1 damage to each opponent.".
func TestWarleadersCallPumpsYourCreaturesAndPingsAsEachEnters(t *testing.T) {
	t.Parallel()

	s := spellStart("Grizzly Bears", []string{"Forest", "Forest"}, append(permanentsNamed("Warleader's Call"), opponents("Hill Giant")...)...)
	g := mustGameAt(t, s)

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{3, 3}; got != want {
		t.Errorf("Grizzly Bears is %v, want %v", got, want)
	}
	if got, want := lifeOfEach(g), []int{20, 19}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
	if got := mustPermanentNamed(t, g, 1, "Hill Giant"); got.Power != 3 {
		t.Errorf("opponent's Hill Giant has power %d, want 3", got.Power)
	}
}

// TestWarleadersCallIgnoresAnOpponentsCreatureEntering checks "a creature you control".
func TestWarleadersCallIgnoresAnOpponentsCreatureEntering(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Grizzly Bears"}}},
		Battlefield: append(opponents("Forest", "Forest"), engine.Permanent{Card: "Warleader's Call"}),
	})

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Grizzly Bears) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := lifeOfEach(g), []int{20, 20}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
