package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const tamiyoUpriserCrowned = "Tamiyo, Upriser Crowned"

// TestTamiyoUpriserCrownedTapsAndPutsAStunCounterOnTheCreaturesThatDealtCombatDamageToYouAsTheMonarch checks "When Tamiyo enters, you become the monarch." and "Whenever one or more creatures deal combat damage to you while you're the monarch, tap those creatures and put a stun counter on each of them.":
// it resolves though that damage also took the monarchy away,
// as "while" is read as the damage is dealt only, and the creatures stay tapped through their controller's next untap step.
func TestTamiyoUpriserCrownedTapsAndPutsAStunCounterOnTheCreaturesThatDealtCombatDamageToYouAsTheMonarch(t *testing.T) {
	t.Parallel()

	g, attackers := mustAttackTamiyo(t)
	mustResolveStack(t, g)

	wantMonarch(t, g, 1)
	for _, id := range attackers {
		wantStunCounters(t, g, id, 1)
		if o, _ := g.Object(id); !o.Tapped {
			t.Errorf("%s is untapped, want tapped", o.Name)
		}
	}
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	for _, id := range attackers {
		wantStunCounters(t, g, id, 0)
		if o, _ := g.Object(id); !o.Tapped {
			t.Errorf("%s is untapped at its controller's next turn, want tapped: its stun counter was removed instead", o.Name)
		}
	}
}

// TestTamiyoUpriserCrownedDoesntTriggerWhileAnotherPlayerIsTheMonarch checks "while you're the monarch": the first damage takes the monarchy away, so the next one,
// two turn cycles later, triggers nothing of Tamiyo's.
func TestTamiyoUpriserCrownedDoesntTriggerWhileAnotherPlayerIsTheMonarch(t *testing.T) {
	t.Parallel()

	g, attackers := mustAttackTamiyo(t)
	mustResolveStack(t, g)
	wantMonarch(t, g, 1)
	mustReachDeclareAttackersOfTurn(t, g, 8)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: attackers[0], Defender: 0})
	mustPassTo(t, g, 8, model.StepCombatDamage)

	if stack := g.Stack(); len(stack) != 0 {
		t.Errorf("Stack() = %v, want no ability", names(g, stack))
	}
}

// mustAttackTamiyo has player 0 cast Tamiyo, Upriser Crowned on turn 3 and player 1's Grizzly Bears and Hill Giant attack them on turn 4, and returns the game once those creatures have dealt their damage.
func mustAttackTamiyo(t *testing.T) (g *engine.Game, attackers []model.ObjectID) {
	t.Helper()

	lands := permanentsNamed("Mountain", "Plains", "Plains", "Plains", "Plains", "Plains")
	start := monarchStart([]string{tamiyoUpriserCrowned}, append(lands, theirs("Grizzly Bears", "Hill Giant")...)...)
	for i := range start.Players {
		start.Players[i].Library = engine.NewLibrary(slices.Repeat([]string{"Island"}, 5)...) // enough for the turns the tests play
	}
	g = mustGameAt(t, start)
	mustCastAndResolve(t, g, tamiyoUpriserCrowned)
	wantMonarch(t, g, 0)
	attackers = []model.ObjectID{mustPermanentNamed(t, g, 1, "Grizzly Bears").ID, mustPermanentNamed(t, g, 1, "Hill Giant").ID}
	mustReachDeclareAttackersOfTurn(t, g, 4)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: attackers[0], Defender: 0}, model.Attack{Attacker: attackers[1], Defender: 0})
	mustPassTo(t, g, 4, model.StepCombatDamage)
	return g, attackers
}
