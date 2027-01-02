package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestFirstFamilyCountsTheColorsOfYourPermanentsAndSpells checks "You draw X cards and gain X life, where X is the number of colors among permanents you
// control and spells you've cast this turn.": First Family itself is blue and green.
func TestFirstFamilyCountsTheColorsOfYourPermanentsAndSpells(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		s     func() engine.Start
		first string // cast and resolved before First Family
		want  int
	}{
		{"its own colors", func() engine.Start {
			return mainPhase([]string{"First Family"}, forestsAndIslands()...)
		}, "", 2},
		{"a permanent's colors", func() engine.Start {
			return mainPhase([]string{"First Family"}, with(forestsAndIslands(), "Hill Giant", "Grizzly Bears")...)
		}, "", 3},
		{"an earlier spell's color", func() engine.Start {
			return mainPhase([]string{"Lightning Bolt", "First Family"}, with(forestsAndIslands(), "Mountain")...)
		}, "Lightning Bolt", 3},
		{"not an opponent's permanents", func() engine.Start {
			return mainPhase([]string{"First Family"}, append(forestsAndIslands(), opponents("Hill Giant")...)...)
		}, "", 2},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, test.s())
			if test.first != "" {
				mustCast(t, g, test.first, model.TargetPlayer(1))
				mustResolveStack(t, g)
			}

			mustCastAndResolve(t, g, "First Family")

			if got := len(g.Hand(0)); got != test.want {
				t.Errorf("len(Hand(0)) = %d, want %d", got, test.want)
			}
			if got := mustPlayer(t, g, 0).Life; got != 20+test.want {
				t.Errorf("Player(0).Life = %d, want %d", got, 20+test.want)
			}
		})
	}
}

// forestsAndIslands is the lands First Family is cast with.
func forestsAndIslands() []engine.Permanent {
	return permanentsNamed("Forest", "Forest", "Island", "Island")
}

// TestFirstFamilyCountsNoSpellOfAnOpponent checks "spells you've cast this turn": an opponent's red spell doesn't count.
func TestFirstFamilyCountsNoSpellOfAnOpponent(t *testing.T) {
	t.Parallel()

	s := opponentsTurn("Lightning Bolt", []string{"Mountain"}, "Forest", "Forest", "Island", "Island")
	s.Players[0].Hand = []string{"First Family"}
	g := mustGameAt(t, s)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPass(t, g, 1)

	mustCastAndResolve(t, g, "First Family")

	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) = %d, want 2", got)
	}
}
