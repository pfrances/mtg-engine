package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestArcaneDenialCountersAndDrawsAtTheNextUpkeep checks "Counter target spell. Its controller may draw up to two cards at the beginning of the next turn's
// upkeep." and "You draw a card at the beginning of the next turn's upkeep.".
func TestArcaneDenialCountersAndDrawsAtTheNextUpkeep(t *testing.T) {
	t.Parallel()

	for _, c := range []struct {
		draws int // what the controller of the countered spell chooses
	}{{2}, {0}} {
		s := opponentsTurn("Grizzly Bears", []string{"Forest", "Forest"}, "Island", "Island")
		s.Players[0].Hand = []string{"Arcane Denial"}
		s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest")
		var offered int
		g := mustGameChoosingAt(t, choosingNumberAt{c.draws, &offered}, s)
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, Grizzly Bears) returned unexpected error: %v", err)
		}
		mustPass(t, g, 1)
		mustCast(t, g, "Arcane Denial", model.TargetObject(g.Stack()[0]))
		mustResolveStack(t, g)

		if got := names(g, g.Graveyard(1)); len(got) != 1 {
			t.Errorf("Graveyard(1) = %q, want Grizzly Bears countered", got)
		}
		mine, theirs := len(g.Hand(0)), len(g.Hand(1))

		mustPassTo(t, g, 4, model.StepUpkeep)
		mustResolveStack(t, g)

		if offered != 3 {
			t.Errorf("numbers of cards offered = %d, want 0, 1 and 2", offered)
		}

		if got := len(g.Hand(0)) - mine; got != 1 {
			t.Errorf("you drew %d cards at the next upkeep, want 1", got)
		}
		if got := len(g.Hand(1)) - theirs; got != c.draws {
			t.Errorf("its controller drew %d cards at the next upkeep, want %d", got, c.draws)
		}
	}
}

// TestArcaneDenialDrawsAtTheNextUpkeepWhoseverTurnItIs checks "the next turn's upkeep": cast on your own turn, you draw in the opponent's.
func TestArcaneDenialDrawsAtTheNextUpkeepWhoseverTurnItIs(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Arcane Denial"}, with(opponents("Island"), "Island", "Island")...)
	s.Players[1].Hand = []string{"Opt"}
	s.Players[1].Library = engine.NewLibrary("Forest", "Forest", "Forest", "Forest")
	g := mustGameChoosingAt(t, choosingNumberAt{0, new(int)}, s)
	mustPass(t, g, 0)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1, Opt) returned unexpected error: %v", err)
	}
	mustPass(t, g, 1)
	mustCast(t, g, "Arcane Denial", model.TargetObject(g.Stack()[0]))
	mustResolveStack(t, g)
	before := len(g.Hand(0))

	mustPassTo(t, g, 4, model.StepUpkeep)
	mustResolveStack(t, g)

	if got := len(g.Hand(0)) - before; got != 1 {
		t.Errorf("you drew %d cards at the opponent's upkeep, want 1", got)
	}
}

// choosingNumberAt chooses the option of that index among the numbers to draw, which start at 0, and makes every other choice as [engine.DefaultChooser] does.
type choosingNumberAt struct {
	at      int
	offered *int // how many options there were
}

func (n choosingNumberAt) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionDraw {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*n.offered = len(c.Options)
	return []int{n.at}, true
}
