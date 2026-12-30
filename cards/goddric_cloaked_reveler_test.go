package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGoddricIsADragonOnceTwoNonlandPermanentsEnteredThisTurn checks "Celebration — As long as two or more nonland permanents entered the battlefield under your
// control this turn, Goddric is a Dragon with base power and toughness 4/4, flying, and "{R}: Dragons you control get +1/+0 until end of turn."": a land doesn't
// count, one that left still does, and it ends with the turn.
func TestGoddricIsADragonOnceTwoNonlandPermanentsEnteredThisTurn(t *testing.T) {
	t.Parallel()

	s := threePlayers(permanentsNamed("Goddric, Cloaked Reveler", "Forest", "Forest", "Forest", "Forest", "Mountain")...)
	s.Players[0].Hand = []string{"Island", "Grizzly Bears", "Lightning Bolt", "Grizzly Bears"}
	g := mustGameAt(t, s)
	goddric := mustPermanentNamed(t, g, 0, "Goddric, Cloaked Reveler").ID
	size := func() [2]int {
		o := mustPermanent(t, g, goddric)
		return [2]int{o.Power, o.Toughness}
	}

	mustPlayLandAndResolve(t, g)
	mustCastAndResolve(t, g, "Grizzly Bears")
	if got := size(); got != [2]int{3, 3} {
		t.Fatalf("Goddric is %v after a land and one nonland permanent entered, want 3/3", got)
	}
	mustCast(t, g, "Lightning Bolt", model.TargetObject(mustPermanentNamed(t, g, 0, "Grizzly Bears").ID))
	mustResolveStack(t, g)
	mustCastAndResolve(t, g, "Grizzly Bears")

	o := mustPermanent(t, g, goddric)
	if got := size(); got != [2]int{4, 4} || !o.Keywords.Has(model.KeywordFlying) || !o.Subtypes.Has("Dragon") {
		t.Errorf("Goddric is %v with %v, a %v, want a 4/4 Dragon with flying", got, o.Keywords, o.Subtypes)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got := size(); got != [2]int{3, 3} {
		t.Errorf("Goddric is %v on the next turn, want 3/3", got)
	}
}

// TestGoddricCountsWhatEnteredUnderItsControllerAlone checks "under your control": an opponent's two permanents don't count.
func TestGoddricCountsWhatEnteredUnderItsControllerAlone(t *testing.T) {
	t.Parallel()

	s := threePlayers(engine.Permanent{Card: "Goddric, Cloaked Reveler"},
		engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1})
	s.Active = 1
	s.Players[1].Hand = []string{"Llanowar Elves", "Llanowar Elves"}
	g := mustGameAt(t, s)

	for range 2 {
		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, Llanowar Elves) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
	}

	if got := mustPermanentNamed(t, g, 0, "Goddric, Cloaked Reveler").Power; got != 3 {
		t.Errorf("Goddric has power %d, want 3", got)
	}
}
