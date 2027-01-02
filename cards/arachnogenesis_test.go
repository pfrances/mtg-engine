package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestArachnogenesisCreatesASpiderForEachCreatureAttackingYou checks "Create X 1/2 green Spider creature tokens with reach, where X is the number of creatures
// attacking you": one attacking your planeswalker isn't attacking you (508.1b).
func TestArachnogenesisCreatesASpiderForEachCreatureAttackingYou(t *testing.T) {
	t.Parallel()

	g, _ := mustArachnogenesisAgainstAnAttack(t)

	if got := countNamed(g, 0, "Spider Token"); got != 1 {
		t.Errorf("Spider tokens = %d, want 1", got)
	}
}

// TestArachnogenesisPreventsTheCombatDamageOfNonSpiders checks "Prevent all combat damage that would be dealt this turn by non-Spider creatures": neither player 0
// nor their planeswalker is damaged, and a Spider still deals its damage.
func TestArachnogenesisPreventsTheCombatDamageOfNonSpiders(t *testing.T) {
	t.Parallel()

	g, attackers := mustArachnogenesisAgainstAnAttack(t)
	mustPassTo(t, g, g.Turn(), model.StepDeclareBlockers)
	spider := mustPermanentNamed(t, g, 0, "Spider Token").ID
	if err := g.DeclareBlockers(0, []model.Block{{Blocker: spider, Attacker: attackers[0]}}); err != nil {
		t.Fatalf("DeclareBlockers(0) returned unexpected error: %v", err)
	}
	mustPassTo(t, g, g.Turn(), model.StepPostcombatMain)

	if got := mustPlayer(t, g, 0).Life; got != 20 {
		t.Errorf("player 0's life = %d, want 20", got)
	}
	if got := mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").Counters.Of(model.CounterKindLoyalty); got != 3 {
		t.Errorf("Liliana's loyalty = %d, want 3", got)
	}
	if got := mustObject(t, g, spider).Damage; got != 0 {
		t.Errorf("damage on the Spider = %d, want 0", got)
	}
	if got := mustObject(t, g, attackers[0]).Damage; got != 1 {
		t.Errorf("damage on the blocked Grizzly Bears = %d, want 1, the Spider's", got)
	}
}

// mustArachnogenesisAgainstAnAttack has player 1 attack with two Grizzly Bears, one on player 0 and one on their Liliana, the Last Hope, and player 0 answer with Arachnogenesis.
func mustArachnogenesisAgainstAnAttack(t *testing.T) (g *engine.Game, attackers []model.ObjectID) {
	t.Helper()

	battlefield := with(forests(3), "Liliana, the Last Hope")
	battlefield[0].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	s := mainPhase([]string{"Arachnogenesis"}, append(battlefield, opponents("Grizzly Bears", "Grizzly Bears")...)...)
	s.Active = 1
	g = mustGameAt(t, s)
	liliana := mustPermanentNamed(t, g, 0, "Liliana, the Last Hope").ID
	attackers = g.Permanents(1)
	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	mustDeclareAttackersOf(t, g, 1, model.Attack{Attacker: attackers[0], Defender: 0}, model.Attack{Attacker: attackers[1], Defender: 0, Planeswalker: liliana})
	mustPass(t, g, 1)
	mustCastAndResolve(t, g, "Arachnogenesis")
	return g, attackers
}
