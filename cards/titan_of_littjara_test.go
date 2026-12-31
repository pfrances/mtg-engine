package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const titan = "Titan of Littjara"

// mustCastTitan is a game where player 0 has cast Titan of Littjara choosing Giant, and resolved what it triggered, holding the other cards.
func mustCastTitan(t *testing.T, chooser engine.Chooser, others []string, creatures ...string) *engine.Game {
	t.Helper()

	s := mainPhase(append([]string{titan}, others...), with(append(theirs("Hill Giant"), permanentsNamed(creatures...)...), "Island", "Island", "Island", "Island", "Island", "Island")...)
	g := mustGameChoosingAt(t, chooser, s)
	mustCastAndResolve(t, g, titan)
	return g
}

// giantChooser chooses Giant as a creature type, and declines the actions it is told to.
type giantChooser struct{ decliner }

func (c giantChooser) Choose(v engine.PlayerView, q choices.Choice) ([]int, bool) {
	if q.Purpose.Action == model.ActionChooseCreatureType {
		return choosingType("Giant").Choose(v, q)
	}
	return c.decliner.Choose(v, q)
}

// TestTitanOfLittjaraDrawsForEachOtherCreatureSharingATypeThenDiscards checks "This creature is the chosen type in addition to its other types." and "Whenever
// this creature enters ..., you may draw a card for each other creature you control that shares a creature type with it. If you do, discard a card.": neither
// itself, nor an opponent's Giant, nor a Bear counts.
func TestTitanOfLittjaraDrawsForEachOtherCreatureSharingATypeThenDiscards(t *testing.T) {
	t.Parallel()

	g := mustCastTitan(t, giantChooser{}, nil, "Hill Giant", "Hill Giant", "Grizzly Bears")

	subtypes := mustPermanentNamed(t, g, 0, titan).Subtypes
	if !subtypes.Has("Giant") || !subtypes.Has("Illusion") {
		t.Errorf("Subtypes = %v, want Illusion and Giant", subtypes)
	}
	if hand, graveyard := len(g.Hand(0)), len(g.Graveyard(0)); hand != 1 || graveyard != 1 {
		t.Errorf("hand and graveyard = %d and %d, want 1 and 1", hand, graveyard)
	}
}

// TestTitanOfLittjaraDiscardsNothingWhenItsControllerDeclinesToDraw checks the "may" and the "If you do".
func TestTitanOfLittjaraDiscardsNothingWhenItsControllerDeclinesToDraw(t *testing.T) {
	t.Parallel()

	g := mustCastTitan(t, giantChooser{decliner{declined: []model.Action{model.ActionDraw}}}, []string{"Forest"}, "Hill Giant")

	if hand, graveyard := len(g.Hand(0)), len(g.Graveyard(0)); hand != 1 || graveyard != 0 {
		t.Errorf("hand and graveyard = %d and %d, want 1 and 0", hand, graveyard)
	}
}

// TestTitanOfLittjaraStudiesAgainAsItAttacks checks "Whenever this creature ... attacks".
func TestTitanOfLittjaraStudiesAgainAsItAttacks(t *testing.T) {
	t.Parallel()

	g := mustCastTitan(t, giantChooser{}, nil, "Hill Giant")
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	before := len(g.Graveyard(0))

	mustAttackWith(t, g, []string{titan}, []model.PlayerID{1})

	if got := len(g.Graveyard(0)) - before; got != 1 {
		t.Errorf("cards put into the graveyard by the attack = %d, want 1", got)
	}
}
