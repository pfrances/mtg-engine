package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const ladyLoki = "Lady Loki, Agent of Chaos"

// ladyLokiStart is player 0 with Lady Loki, the mana, the cards of the hand and a library whose top card is a Forest, then Hill Giant.
func ladyLokiStart(hand ...string) engine.Start {
	s := mainPhase(hand, with(append(lands("Mountain", 6), forests(2)...), ladyLoki)...)
	s.Players[0].Library = engine.NewLibrary("Island", "Hill Giant", "Forest")
	return s
}

// TestLadyLokiExilesYourFirstSuchSpellForAnotherCard checks "Whenever you cast your first instant, sorcery, or Villain spell each turn, exile it, then exile
// cards from the top of your library until you exile a nonland card. Lady Loki deals damage to each opponent equal to the difference between that spell's mana
// value and that nonland card's mana value. You may cast that card without paying its mana cost.".
func TestLadyLokiExilesYourFirstSuchSpellForAnotherCard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		giants  int
	}{
		{"cast", engine.DefaultChooser{}, 1},
		{"declined", decliner{declined: []model.Action{model.ActionCast}}, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameChoosingAt(t, test.chooser, ladyLokiStart("Lightning Bolt"))

			mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
			mustResolveStack(t, g)

			if got := lifeOfEach(g); got[0] != 20 || got[1] != 17 {
				t.Errorf("life = %v, want [20 17]: the difference of 1 and 4, and the exiled Lightning Bolt deals nothing", got)
			}
			if got := countNamed(g, 0, "Hill Giant"); got != test.giants {
				t.Errorf("Hill Giant permanents = %d, want %d", got, test.giants)
			}
			if got := names(g, g.Graveyard(0)); len(got) != 0 {
				t.Errorf("Graveyard(0) = %q, want it empty", got)
			}
		})
	}
}

// TestLadyLokiOnlyTakesTheFirstInstantSorceryOrVillainSpellOfATurn checks "your first instant, sorcery, or Villain spell each turn".
func TestLadyLokiOnlyTakesTheFirstInstantSorceryOrVillainSpellOfATurn(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		casts []string
		life  int // of the opponent
	}{
		{"a second instant resolves", []string{"Lightning Bolt", "Lightning Bolt"}, 14},
		{"a Villain spell", []string{"Batroc the Leaper"}, 18},
		{"after a spell that is neither", []string{"Grizzly Bears", "Lightning Bolt"}, 17},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			g := mustGameAt(t, ladyLokiStart(test.casts...))

			for _, name := range test.casts {
				var targets []model.Target
				if name == "Lightning Bolt" {
					targets = []model.Target{model.TargetPlayer(1)}
				}
				mustCast(t, g, name, targets...)
				mustResolveStack(t, g)
			}

			if got := mustPlayer(t, g, 1).Life; got != test.life {
				t.Errorf("Player(1).Life = %d, want %d", got, test.life)
			}
		})
	}
}

// TestLadyLokiTakesNoSpellOfAnOpponent checks "you cast".
func TestLadyLokiTakesNoSpellOfAnOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lightning Bolt", []string{"Mountain"}, ladyLoki))

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPlayer(t, g, 0).Life; got != 17 {
		t.Errorf("Player(0).Life = %d, want 17", got)
	}
}

// TestLadyLokiDealsTheDifferenceEitherWay checks "sorcery" and "the difference between that spell's mana value and that nonland card's mana value",
// whichever of the two is the greater.
func TestLadyLokiDealsTheDifferenceEitherWay(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		card string // the nonland card exiled
		life int    // of the opponent
	}{
		{"the card's is greater", "Hill Giant", 18},
		{"the spell's is greater", "Mother of Runes", 19},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			s := ladyLokiStart("Rampant Growth")
			s.Players[0].Library = engine.NewLibrary("Island", test.card, "Forest")
			g := mustGameAt(t, s)

			mustCastAndResolve(t, g, "Rampant Growth")

			if got := mustPlayer(t, g, 1).Life; got != test.life {
				t.Errorf("Player(1).Life = %d, want %d", got, test.life)
			}
		})
	}
}
