package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestArchfiendOfDespairHasEachOpponentLoseTheLifeTheyLostAgain checks "At the beginning of each end step, each opponent loses life equal to the life that
// player lost this turn. (Damage causes loss of life.)": damage from Lightning Bolt counts, and each opponent reads their own, this turn's alone.
func TestArchfiendOfDespairHasEachOpponentLoseTheLifeTheyLostAgain(t *testing.T) {
	t.Parallel()

	s := threePlayers(with([]engine.Permanent{{Card: "Archfiend of Despair"}}, "Mountain")...)
	s.Players[0].Hand = []string{"Lightning Bolt"}
	g := mustGameAt(t, s)
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	mustPassTo(t, g, 3, model.StepEnd)
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepEnd)
	mustResolveStack(t, g)

	if got := lifeOfEach(g); got[0] != 20 || got[1] != 14 || got[2] != 20 {
		t.Errorf("life totals = %v, want [20 14 20]", got)
	}
}

// TestArchfiendOfDespairStopsOpponentsGainingLifeAlone checks "Your opponents can't gain life.": the Vampire Nighthawk of its controller gains it, that of an
// opponent none.
func TestArchfiendOfDespairStopsOpponentsGainingLifeAlone(t *testing.T) {
	t.Parallel()

	for p, want := range map[model.PlayerID]int{0: 22, 1: 20} {
		s := threePlayers(engine.Permanent{Card: "Archfiend of Despair"}, engine.Permanent{Card: "Vampire Nighthawk", Owner: p, EnteredUnder: p})
		s.Turn, s.Active = 3, p
		g := mustGameAt(t, s)
		attacker := mustPermanentNamed(t, g, p, "Vampire Nighthawk")
		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		mustDeclareAttackersOf(t, g, p, model.Attack{Attacker: attacker.ID, Defender: 2})
		mustPassTo(t, g, 3, model.StepPostcombatMain)

		if got := mustPlayer(t, g, p).Life; got != want {
			t.Errorf("Player(%d).Life = %d after their Nighthawk dealt damage, want %d", p, got, want)
		}
	}
}
