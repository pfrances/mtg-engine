package engine_test

// Which physical card an event and an object are about (#245, docs/adr/0003-events-told-per-act.md).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule121_1_ADrawNamesTheCardDrawn checks 121.1, 400.7: the draw of the draw step names the card in the hand.
func TestRule121_1_ADrawNamesTheCardDrawn(t *testing.T) {
	t.Parallel()

	o := &observed{}
	s := startAt(model.StepUpkeep)
	s.Players[0].Library = []string{"Forest"}
	g := mustStartAt(t, engine.Config{Observer: o}, s)

	passAll(g)

	hand := g.Hand(0)
	if len(hand) != 1 {
		t.Fatalf("Hand(0) = %v, want the card drawn", hand)
	}
	if want := model.Event(model.Drawn{Player: 0, Nth: 1, Card: hand[0]}); !slices.Contains(o.events(), want) {
		t.Errorf("observer was told %v, want %v among it", o.events(), want)
	}
}

// TestRule402_3_AViewDoesntNameTheCardDrawnInTheCausesOfATrigger checks 402.3, 603.2: what triggered Niv-Mizzet tells the cards drawn to the player who drew them alone,
// as the triggers wait to be put on the stack and once they are there.
func TestRule402_3_AViewDoesntNameTheCardDrawnInTheCausesOfATrigger(t *testing.T) {
	t.Parallel()

	s := discardStart("Careful Study", nil, []string{"Forest", "Forest"}, nil, nil)
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Niv-Mizzet, the Firemind"})
	g := mustStartAt(t, engine.Config{Chooser: waiter{}}, s)
	drawn := func(causes []model.Event) model.ObjectID {
		if len(causes) == 1 {
			if d, ok := causes[0].(model.Drawn); ok {
				return d.Card
			}
		}
		t.Fatalf("Causes = %v, want one draw", causes)
		return 0
	}

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustAnswer(t, g, 0) // the land that pays for it
	passAll(g)          // Careful Study draws two cards, which it has them discard, and the game asks how to order the two triggers

	read := func(triggered []engine.TriggeredAbility) (cards []model.ObjectID) {
		for _, a := range triggered {
			cards = append(cards, drawn(a.Causes))
		}
		return cards
	}
	cards := read(g.Triggered())
	if len(cards) != 2 || slices.Contains(cards, 0) {
		t.Fatalf("the game reads the cards drawn as %v, want two", cards)
	}
	for p, want := range [][]model.ObjectID{cards, {0, 0}} {
		if got := read(g.ViewOf(model.PlayerID(p)).Triggered()); !slices.Equal(got, want) {
			t.Errorf("player %d reads the cards drawn as %v as the triggers wait, want %v", p, got, want)
		}
	}

	mustAnswer(t, g, 0, 1) // order the two triggers
	mustAnswer(t, g, 0)    // the target of the first one put on the stack

	for p, want := range []model.ObjectID{cards[0], 0} {
		o, _ := g.ViewOf(model.PlayerID(p)).Object(g.Stack()[0])
		if got := drawn(o.Causes); got != want {
			t.Errorf("player %d reads the card drawn as %d on the stack, want %d", p, got, want)
		}
	}
	if o := mustObject(t, g, g.Stack()[0]); drawn(o.Causes) != cards[0] {
		t.Errorf("the game reads the card drawn as %d, want %d: a view writes a copy", drawn(o.Causes), cards[0])
	}
}
