package cards_test

import (
	"testing"

	"mtg-engine/engine"
)

// TestStarnheimAspirantHasYourAngelSpellsCostTwoLess checks "Angel spells you cast cost {2} less to cast.".
func TestStarnheimAspirantHasYourAngelSpellsCostTwoLess(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Dazzling Angel"}, permanentsNamed("Starnheim Aspirant", "Plains")...))

	mustCastAndResolve(t, g, "Dazzling Angel")

	if got := countNamed(g, 0, "Dazzling Angel"); got != 1 {
		t.Errorf("player 0 controls %d Dazzling Angels, want 1", got)
	}
}

// TestStarnheimAspirantReducesByExactlyTwo checks "{2} less": Serra Angel, of {3}{W}{W}, takes three Plains.
func TestStarnheimAspirantReducesByExactlyTwo(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Serra Angel"}, permanentsNamed("Starnheim Aspirant", "Plains", "Plains")...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(Serra Angel) with two Plains returned no error, want one")
	}

	g = mustGameAt(t, mainPhase([]string{"Serra Angel"}, permanentsNamed("Starnheim Aspirant", "Plains", "Plains", "Plains")...))
	mustCastAndResolve(t, g, "Serra Angel")
}

// TestStarnheimAspirantReducesNoOtherSpell checks "Angel spells" and "you cast": a Human creature spell of yours and an opponent's Angel spell cost
// what is printed.
func TestStarnheimAspirantReducesNoOtherSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Starnheim Aspirant"}, permanentsNamed("Starnheim Aspirant", "Plains")...))
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(Starnheim Aspirant) with one Plains returned no error, want one")
	}

	g = mustGameAt(t, opponentsTurn("Dazzling Angel", []string{"Plains"}, "Starnheim Aspirant"))
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Dazzling Angel) with one Plains returned no error, want one")
	}
}
