package engine_test

// Act of Treason: "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn." (611.2a, 701.26b, 702.10b)

import (
	"testing"

	"mtg-engine/engine"
)

// castActOfTreason has player p cast Act of Treason on the creature, with the mana to pay for it.
func castActOfTreason(t *testing.T, g *engine.Game, p engine.PlayerID, target engine.ObjectID) {
	t.Helper()

	mustCastWith(t, g, p, "Act of Treason", engine.CastChoices{Targets: oneEach(engine.TargetObject(target))}, engine.ColorRed, engine.ColorColorless, engine.ColorColorless)
}

// TestRule611_2a_ActOfTreasonGainsControlUntilEndOfTurnUntapsAndGivesHaste checks 611.2a, 701.26b, 702.10b: the thief controls the creature this turn, untapped, and can attack
// with it as it came under their control this turn; the owner has it back when the turn ends.
func TestRule611_2a_ActOfTreasonGainsControlUntilEndOfTurnUntapsAndGivesHaste(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.Tap(g, bears)

	castActOfTreason(t, g, 0, bears)
	passAll(g)

	if !controls(g, 0, bears) || isTapped(g, bears) {
		t.Fatalf("Permanents(0) = %q, tapped = %v, want an untapped Grizzly Bears under player 0", permanentNames(g, 0), isTapped(g, bears))
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1})

	mustPassUntil(t, g, 2, engine.StepPrecombatMain)
	if !controls(g, 1, bears) {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears back with its owner at end of turn", permanentNames(g, 1))
	}
}
