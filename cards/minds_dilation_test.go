package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// dilationStart is the opponent's main phase with Lightning Bolts, player 0 with Mind's Dilation, and the top card of the opponent's library.
func dilationStart(top string, bolts int) engine.Start {
	s := opponentsTurn("Lightning Bolt", []string{"Mountain", "Mountain"}, "Mind's Dilation")
	for range bolts - 1 {
		s.Players[1].Hand = append(s.Players[1].Hand, "Lightning Bolt")
	}
	s.Players[1].Library = engine.NewLibrary("Forest", top)
	return s
}

func mustOpponentBolt(t *testing.T, g *engine.Game) {
	t.Helper()

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
}

// TestMindsDilationCastsTheTopCardOfTheFirstSpellsController checks "Whenever an opponent casts their first spell each turn, that player exiles the top card
// of their library. If it's a nonland card, you may cast it without paying its mana cost.".
func TestMindsDilationCastsTheTopCardOfTheFirstSpellsController(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		top     string
		chooser engine.Chooser
		bears   int // of player 0
		exiled  int
	}{
		{"cast", "Grizzly Bears", engine.DefaultChooser{}, 1, 0},
		{"declined", "Grizzly Bears", decliner{declined: []model.Action{model.ActionCast}}, 0, 1},
		{"a land", "Island", engine.DefaultChooser{}, 0, 1},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, dilationStart(test.top, 2))

			mustOpponentBolt(t, g)
			mustOpponentBolt(t, g)

			if got := countNamed(g, 0, "Grizzly Bears"); got != test.bears {
				t.Errorf("Grizzly Bears permanents of player 0 = %d, want %d", got, test.bears)
			}
			if got := len(g.Exile()); got != test.exiled {
				t.Errorf("len(Exile()) = %d, want %d: only the first spell triggers", got, test.exiled)
			}
		})
	}
}

// TestMindsDilationIgnoresYourSpells checks "an opponent casts".
func TestMindsDilationIgnoresYourSpells(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Lightning Bolt"}, permanentsNamed("Mind's Dilation", "Mountain")...)
	g := mustGameAt(t, s)

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := len(g.Exile()); got != 0 {
		t.Errorf("len(Exile()) = %d, want 0", got)
	}
}
