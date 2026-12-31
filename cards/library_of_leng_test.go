package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestLibraryOfLengKeepsAHandOfEight checks 402.2: Library of Leng's controller has no maximum hand size, and discards nothing in their cleanup step.
func TestLibraryOfLengKeepsAHandOfEight(t *testing.T) {
	t.Parallel()

	hand := []string{"Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}
	g := mustGameAt(t, engine.Start{
		Turn: 2, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20, Hand: hand, Library: engine.NewLibrary("Forest")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: []engine.Permanent{{Card: "Library of Leng"}},
	})

	mustPassTo(t, g, 3, model.StepUpkeep)

	if got := len(g.Hand(0)); got != 8 {
		t.Errorf("Hand(0) holds %d cards, want 8", got)
	}
}

// onTop is a chooser whose players put every card they may on top of their library instead of into their graveyard, and aim at player 1.
type onTop struct{ engine.DefaultChooser }

func (p onTop) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionPutDiscardOnTop {
		return []int{0}, true
	}
	if c.Purpose.Action == model.ActionTarget {
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindPlayer && o.Player == 1 })}, true
	}
	return p.DefaultChooser.Choose(v, c)
}

// TestLibraryOfLengOffersNothingForADiscardThatIsNotItsControllersByAnEffect checks 614.1a: the card its controller discards as a cost, and the cards an
// opponent is made to discard, go to the graveyard.
func TestLibraryOfLengOffersNothingForADiscardThatIsNotItsControllersByAnEffect(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, onTop{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Thrill of Possibility", "Forest", "Mind Rot"}, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Hand: []string{"Plains", "Plains"}, Library: engine.NewLibrary("Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Library of Leng"}, {Card: "Mountain"}, {Card: "Mountain"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}},
	})

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Paid: []model.ObjectID{g.Hand(0)[1]}}); err != nil {
		t.Fatalf("CastSpell(0, Thrill of Possibility) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	i := slices.IndexFunc(g.Hand(0), func(id model.ObjectID) bool { return mustObject(t, g, id).Name == "Mind Rot" })
	if err := g.CastSpell(0, g.Hand(0)[i], engine.CastChoices{Targets: [][]model.Target{{{Player: 1}}}}); err != nil {
		t.Fatalf("CastSpell(0, Mind Rot) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(0)); !slices.Contains(got, "Forest") {
		t.Errorf("Graveyard(0) = %q, want Forest among them", got)
	}
	if got, want := names(g, g.Graveyard(1)), []string{"Plains", "Plains"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestLibraryOfLengOffersNothingForADiscardForHandSize checks 402.2, 514.1: Null Profusion, entering after Library of Leng, gives its controller a maximum
// hand size of two, and the cards they discard for it go to the graveyard, as no effect has them discard.
func TestLibraryOfLengOffersNothingForADiscardForHandSize(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, onTop{}, engine.Start{
		Turn: 2, Step: model.StepEnd,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Forest", "Forest", "Forest"}, Library: engine.NewLibrary("Forest")}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: []engine.Permanent{{Card: "Library of Leng"}, {Card: "Null Profusion"}},
	})

	mustPassTo(t, g, 3, model.StepUpkeep)

	if got, want := names(g, g.Graveyard(0)), []string{"Forest"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}
