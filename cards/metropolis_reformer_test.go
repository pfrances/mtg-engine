package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestMetropolisReformerGivesYouHexproof checks "You have hexproof.": an opponent can't target you, and only you.
func TestMetropolisReformerGivesYouHexproof(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Secret Rendezvous", []string{"Plains", "Plains", "Plains"}, "Metropolis Reformer"))

	choices := engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}
	if err := g.CastSpell(1, g.Hand(1)[0], choices); err == nil {
		t.Error("CastSpell() at the controller of Metropolis Reformer returned no error, want one")
	}
}

// TestMetropolisReformerGivesNoOtherPlayerHexproof checks "You have hexproof": you can still target an opponent.
func TestMetropolisReformerGivesNoOtherPlayerHexproof(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Secret Rendezvous"}, permanentsNamed("Metropolis Reformer", "Plains", "Plains", "Plains")...))

	mustCast(t, g, "Secret Rendezvous", model.TargetPlayer(1))
}

// TestMetropolisReformerGainsAsMuchLifeAsTheDamageDealtToIt checks "Whenever this creature is dealt damage, you gain that much life.": once for the damage
// two blockers deal it at once (510.2), even as it dies.
func TestMetropolisReformerGainsAsMuchLifeAsTheDamageDealtToIt(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(opponents("Serra Angel", "Serra Angel"), "Metropolis Reformer")...))
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker, blockers := g.Permanents(0)[0], g.Permanents(1)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passRound(t, g)
	mustDeclareBlockers(t, g, model.Block{Blocker: blockers[0], Attacker: attacker}, model.Block{Blocker: blockers[1], Attacker: attacker})

	passRound(t, g)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("the stack holds %d abilities, want one for the damage dealt at once", got)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 28 {
		t.Errorf("Player(0).Life = %d, want 28", got)
	}
}
