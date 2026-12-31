package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// greedStart is a start of player 0's main phase with Consumed by Greed in hand, three Swamps, and Grizzly Bears in player 0's graveyard.
func greedStart(permanents ...engine.Permanent) engine.Start {
	s := giftStart("Consumed by Greed", []string{"Swamp", "Swamp", "Swamp"}, permanents...)
	s.Players[0].Graveyard = []string{"Grizzly Bears"}
	return s
}

// TestConsumedByGreedSacrificesTheirGreatestPower checks "Target opponent sacrifices a creature with the greatest power among creatures they control",
// without a gift: nothing returns, and no one draws (702.174b).
func TestConsumedByGreedSacrificesTheirGreatestPower(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, greedStart(append(opponents("Grizzly Bears", "Hill Giant"), permanentsNamed("Colossal Dreadmaw")...)...))

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}, {}}}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Hill Giant"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
	mustPermanentNamed(t, g, 0, "Colossal Dreadmaw")
	if got := len(g.Hand(0)) + len(g.Hand(1)); got != 0 {
		t.Errorf("cards in hands = %d, want 0: nothing returns or is drawn", got)
	}
}

// drawnAsTheySacrifice chooses as [engine.DefaultChooser] does, and keeps how many cards the player sacrificing had in hand as they chose.
type drawnAsTheySacrifice struct {
	engine.DefaultChooser

	hand *int
}

func (d drawnAsTheySacrifice) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionSacrifice {
		*d.hand = len(v.Hand(c.Player))
	}
	return d.DefaultChooser.Choose(v, c)
}

// TestConsumedByGreedGivesItsGiftBeforeItsOtherEffects checks that the opponent draws first (702.174j), then that the creature card promised for returns.
func TestConsumedByGreedGivesItsGiftBeforeItsOtherEffects(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, greedStart(opponents("Hill Giant", "Hill Giant")...))
	hand := -1
	g.SetChooser(drawnAsTheySacrifice{hand: &hand})

	greed := engine.CastChoices{Optional: []int{0}, GiftTo: 1, Targets: [][]model.Target{{model.TargetPlayer(1)}, {model.TargetObject(g.Graveyard(0)[0])}}}
	if err := g.CastSpell(0, g.Hand(0)[0], greed); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if hand != 1 {
		t.Errorf("cards in the hand of player 1 as they sacrifice = %d, want the card of the gift", hand)
	}
	if got, want := names(g, g.Hand(0)), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}

// TestConsumedByGreedTargetsACardOnlyWithAGift checks that the target of the part that needs a gift is chosen only if it is promised (702.174m):
// with no creature card of theirs to target, one casts it without a gift but not with one.
func TestConsumedByGreedTargetsACardOnlyWithAGift(t *testing.T) {
	t.Parallel()

	s := greedStart(opponents("Hill Giant")...)
	s.Players[0].Graveyard, s.Players[1].Graveyard = nil, []string{"Grizzly Bears"} // "from your graveyard"
	g := mustGameAt(t, s)
	card := g.Hand(0)[0]

	actions := slices.DeleteFunc(g.Actions(0), func(a engine.Action) bool { return a.Object != card })
	for _, a := range actions {
		if got := g.CastOptions(0, card, engine.CastChoices{Proposal: a.Proposal}).Modes; (len(got) > 0) != (len(a.Optional) == 0) {
			t.Errorf("modes with optional costs %v = %v, want one only without the gift", a.Optional, got)
		}
	}
	theirs := [][]model.Target{{model.TargetPlayer(1)}, {model.TargetObject(g.Graveyard(1)[0])}}
	if err := g.CastSpell(0, card, engine.CastChoices{Optional: []int{0}, GiftTo: 1, Targets: theirs}); err == nil {
		t.Error("CastSpell() with a gift targeting a card of their graveyard returned no error")
	}
	if err := g.CastSpell(0, card, engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(1)}, {}}}); err != nil {
		t.Errorf("CastSpell() without a gift returned unexpected error: %v", err)
	}
}

// TestConsumedByGreedCannotTargetItsController checks "target opponent".
func TestConsumedByGreedCannotTargetItsController(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, greedStart(permanentsNamed("Hill Giant")...))

	err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}, {}}})
	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("CastSpell() targeting oneself error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestCastOptionsIgnoresAnOptionalCostTheCardHasNot checks that listing what can be chosen reads no optional cost past those of the card.
func TestCastOptionsIgnoresAnOptionalCostTheCardHasNot(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, greedStart())

	for _, i := range []int{-1, 5} {
		g.CastOptions(0, g.Hand(0)[0], engine.CastChoices{Optional: []int{i}})
	}
}
