package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
)

// TestFactOrFictionPutsThePileYouChooseIntoYourHand checks "Reveal the top five cards of your library. An opponent separates those cards into two piles. Put one pile
// into your hand and the other into your graveyard.".
func TestFactOrFictionPutsThePileYouChooseIntoYourHand(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Fact or Fiction"}, lands("Island", 4)...)
	s.Players[0].Library = engine.NewLibrary("Forest", "Island", "Swamp", "Mountain", "Plains", "Grizzly Bears")
	var offered []string
	g := mustGameChoosingAt(t, piles{first: []string{"Grizzly Bears", "Plains"}, offered: &offered}, s)

	mustCastAndResolve(t, g, "Fact or Fiction")

	if want := []string{"Grizzly Bears, Plains", "Mountain, Swamp, Island"}; !slices.Equal(offered, want) {
		t.Errorf("the piles offered are %q, want %q", offered, want)
	}
	hand := names(g, g.Hand(0))
	slices.Sort(hand)
	if want := []string{"Island", "Mountain", "Swamp"}; !slices.Equal(hand, want) {
		t.Errorf("Hand(0) = %q, want %q", hand, want)
	}
	graveyard := names(g, g.Graveyard(0))
	slices.Sort(graveyard)
	if want := []string{"Fact or Fiction", "Grizzly Bears", "Plains"}; !slices.Equal(graveyard, want) {
		t.Errorf("Graveyard(0) = %q, want %q", graveyard, want)
	}
	if got := names(g, g.Library(0)); !slices.Equal(got, []string{"Forest"}) {
		t.Errorf("Library(0) = %q, want the Forest under the five", got)
	}
}

// TestFactOrFictionOffersAnEmptyPile checks a separation that puts no card in one pile.
func TestFactOrFictionOffersAnEmptyPile(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Fact or Fiction"}, lands("Island", 4)...)
	var offered []string
	g := mustGameChoosingAt(t, piles{offered: &offered}, s)

	mustCastAndResolve(t, g, "Fact or Fiction")

	if len(offered) != 2 || offered[0] != "no card" {
		t.Errorf("the piles offered are %q, want the first empty", offered)
	}
	if got := len(g.Hand(0)); got != 5 {
		t.Errorf("len(Hand(0)) = %d, want 5", got)
	}
}

// piles is a Chooser whose opponent of player 0 puts the named cards in the first pile, and whose player 0 takes the second, keeping the piles they are offered.
type piles struct {
	first   []string
	offered *[]string
}

func (p piles) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	var chosen []int
	switch {
	case c.Player == 1:
		for i, o := range c.Options {
			if slices.Contains(p.first, nameOf(v, o.Object)) {
				chosen = append(chosen, i)
			}
		}
	case c.Options[0].Kind == choices.OptionKindText:
		for _, o := range c.Options {
			*p.offered = append(*p.offered, o.Text)
		}
		chosen = []int{1}
	default:
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return chosen, true
}
