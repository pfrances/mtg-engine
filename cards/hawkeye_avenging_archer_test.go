package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const hawkeye = "Hawkeye, Avenging Archer"

// hawkeyeGame is a game where player 0, with Hawkeye, a Mountain and a Lightning Bolt, faces player 1, or themself, with the creature.
func hawkeyeGame(t *testing.T, creature string, owner model.PlayerID) (*engine.Game, model.ObjectID) {
	t.Helper()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Lightning Bolt"}, Library: engine.NewLibrary("Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: hawkeye}, {Card: "Mountain"}, {Card: creature, Owner: owner, EnteredUnder: owner}},
	})
	return g, mustPermanentNamed(t, g, owner, creature).ID
}

// TestHawkeyeDrawsAsACreatureItDealtDamageToThisTurnDies checks "Whenever a creature an opponent controls dies, if Hawkeye dealt damage to it this turn, draw a card.",
// for one the damage kills and for one that dies later in the turn.
func TestHawkeyeDrawsAsACreatureItDealtDamageToThisTurnDies(t *testing.T) {
	t.Parallel()

	t.Run("of_the_damage", func(t *testing.T) {
		t.Parallel()

		g, elves := hawkeyeGame(t, "Llanowar Elves", 1)

		mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(elves))

		if got := len(g.Hand(0)); got != 2 {
			t.Errorf("cards in Hand(0) = %d, want 2, the Lightning Bolt and the card drawn", got)
		}
	})
	t.Run("later_that_turn", func(t *testing.T) {
		t.Parallel()

		g, giant := hawkeyeGame(t, "Hill Giant", 1)

		mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(giant))
		mustCast(t, g, "Lightning Bolt", model.TargetObject(giant))
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != 1 {
			t.Errorf("cards in Hand(0) = %d, want 1, the card drawn", got)
		}
	})
}

// TestHawkeyeDrawsNothingForACreatureItDidntDamageThisTurn checks "if Hawkeye dealt damage to it this turn" and "a creature an opponent controls".
func TestHawkeyeDrawsNothingForACreatureItDidntDamageThisTurn(t *testing.T) {
	t.Parallel()

	t.Run("damaged_by_another_source", func(t *testing.T) {
		t.Parallel()

		g, giant := hawkeyeGame(t, "Hill Giant", 1)

		mustCast(t, g, "Lightning Bolt", model.TargetObject(giant))
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != 0 {
			t.Errorf("cards in Hand(0) = %d, want 0", got)
		}
	})
	t.Run("damaged_on_an_earlier_turn", func(t *testing.T) {
		t.Parallel()

		g, giant := hawkeyeGame(t, "Hill Giant", 1)

		mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(giant))
		mustPassTo(t, g, 4, model.StepUpkeep)
		mustPass(t, g, 1)
		mustCast(t, g, "Lightning Bolt", model.TargetObject(giant))
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != 0 {
			t.Errorf("cards in Hand(0) = %d, want 0", got)
		}
	})
	t.Run("one_of_yours", func(t *testing.T) {
		t.Parallel()

		g, elves := hawkeyeGame(t, "Llanowar Elves", 0)

		mustActivateAndResolve(t, g, hawkeye, 1, model.TargetObject(elves))

		if got := len(g.Hand(0)); got != 1 {
			t.Errorf("cards in Hand(0) = %d, want 1, the Lightning Bolt", got)
		}
	})
}
