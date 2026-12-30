package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestOversoldCemeteryReturnsACreatureCardWithFourCreatureCardsInYourGraveyard checks "At the beginning of your upkeep, if you have four or more creature cards
// in your graveyard, you may return target creature card from your graveyard to your hand.".
func TestOversoldCemeteryReturnsACreatureCardWithFourCreatureCardsInYourGraveyard(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name          string
		yours, theirs []string
		active        model.PlayerID
		chooser       engine.Chooser
		returned      int
	}{
		{"three creature cards", []string{"Hill Giant", "Hill Giant", "Hill Giant", "Island"}, []string{"Hill Giant"}, 0, nil, 0},
		{"four creature cards", []string{"Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant"}, nil, 0, nil, 1},
		{"an opponent's upkeep", []string{"Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant"}, nil, 1, nil, 0},
		{"the return declined", []string{"Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant"}, nil, 0, decliner{declined: []model.Action{model.ActionReturnToHand}}, 0},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, permanentsNamed("Oversold Cemetery")...)
			s.Players[0].Graveyard = tc.yours
			s.Players[1].Graveyard = tc.theirs
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustPassTo(t, g, 4+int(1-tc.active), model.StepUpkeep)
			mustResolveStack(t, g)

			if got := handSize(g); got != tc.returned {
				t.Errorf("player 0 has %d cards in hand, want %d", got, tc.returned)
			}
		})
	}
}

// TestOversoldCemeteryTargetsOnlyACreatureCardFromYourGraveyard checks "target creature card from your graveyard".
func TestOversoldCemeteryTargetsOnlyACreatureCardFromYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Oversold Cemetery")...)
	s.Players[0].Graveyard = []string{"Hill Giant", "Hill Giant", "Hill Giant", "Hill Giant", "Sol Ring"}
	s.Players[1].Graveyard = []string{"Grizzly Bears"}
	var offered []string
	g := mustGameChoosingAt(t, offeredTargets{names: &offered}, s)

	mustPassTo(t, g, 5, model.StepUpkeep)

	if slices.Contains(offered, "Grizzly Bears") || slices.Contains(offered, "Sol Ring") || !slices.Contains(offered, "Hill Giant") {
		t.Errorf("targets offered = %q, want your Hill Giants alone", offered)
	}
}

// offeredTargets records the names of the cards offered as targets, and chooses as [engine.DefaultChooser] does.
type offeredTargets struct{ names *[]string }

func (r offeredTargets) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		for _, o := range c.Options {
			*r.names = append(*r.names, nameOf(v, o.Object))
		}
	}
	return engine.DefaultChooser{}.Choose(v, c)
}
