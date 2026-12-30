package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestOccultEpiphanyCreatesASpiritForEachCardTypeDiscarded checks "Draw X cards, then discard X cards. Create a 1/1 white Spirit creature token with flying for each
// card type among cards discarded this way.": an artifact land, a land and a creature card are three card types.
func TestOccultEpiphanyCreatesASpiritForEachCardTypeDiscarded(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Occult Epiphany", "Darksteel Citadel", "Grizzly Bears"}, lands("Island", 4)...)
	g := mustGameChoosingAt(t, discarding{"Darksteel Citadel", "Grizzly Bears", "Forest"}, s)

	if err := g.CastSpell(0, mustInHand(t, g, "Occult Epiphany"), engine.CastChoices{X: 3}); err != nil {
		t.Fatalf("CastSpell(0, Occult Epiphany) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := countNamed(g, 0, "Spirit Token"); got != 3 {
		t.Errorf("player 0 controls %d Spirit Tokens, want 3", got)
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) = %d, want the two cards drawn and not discarded", got)
	}
}

// TestOccultEpiphanyCountsNoTypeOfACardDiscardedOntoYourLibrary checks a card discarded into a hidden zone without being revealed, whose card types are undefined
// (701.9c): Library of Leng has it put on top of the library.
func TestOccultEpiphanyCountsNoTypeOfACardDiscardedOntoYourLibrary(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Occult Epiphany", "Grizzly Bears"}, append(lands("Island", 2), permanentsNamed("Library of Leng")...)...)
	g := mustGameChoosingAt(t, discarding{"Grizzly Bears"}, s)

	if err := g.CastSpell(0, mustInHand(t, g, "Occult Epiphany"), engine.CastChoices{X: 1}); err != nil {
		t.Fatalf("CastSpell(0, Occult Epiphany) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	library := names(g, g.Library(0))
	if library[len(library)-1] != "Grizzly Bears" {
		t.Fatalf("Library(0) = %q from the bottom, want the Grizzly Bears on top", library)
	}
	if got := countNamed(g, 0, "Spirit Token"); got != 0 {
		t.Errorf("player 0 controls %d Spirit Tokens, want none", got)
	}
}

// discarding is a Chooser that discards one card of each of its names, and chooses as [engine.DefaultChooser] does otherwise.
type discarding []string

func (names discarding) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionDiscard {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	var chosen []int
	for _, name := range names {
		for i, o := range c.Options {
			if nameOf(v, o.Object) == name && !slices.Contains(chosen, i) {
				chosen = append(chosen, i)
				break
			}
		}
	}
	return chosen, true
}
