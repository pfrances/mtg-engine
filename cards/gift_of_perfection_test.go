package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestGiftOfPerfectionAssimilatesOneOfTheCreaturesRevealed checks "Each opponent reveals cards from the top of their library until they reveal a creature card.
// Assimilate one of the creature cards revealed this way. Then each opponent puts the other cards they revealed this way on the bottom of their library in a random order.".
func TestGiftOfPerfectionAssimilatesOneOfTheCreaturesRevealed(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Gift of Perfection"}},
			{Life: 20, Library: engine.NewLibrary("Island", "Grizzly Bears", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Island", "Hill Giant", "Forest")},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island", "Island", "Island"),
	})

	mustCast(t, g, "Gift of Perfection")
	mustResolveStack(t, g)

	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")
	if !bears.Types.Has(model.CardTypeArtifact) || !slices.Equal(slices.Collect(bears.Subtypes.All), []string{"Borg"}) || bears.Counters.Of(model.CounterKindPlusOnePlusOne) != 1 {
		t.Errorf("Grizzly Bears is %v %v with %d +1/+1 counters, want a Borg artifact creature with one", bears.Types, bears.Subtypes, bears.Counters.Of(model.CounterKindPlusOnePlusOne))
	}
	if got, want := names(g, g.Library(1)), []string{"Forest", "Island"}; !slices.Equal(got, want) {
		t.Errorf("Library(1) = %q, want %q", got, want)
	}
	library := names(g, g.Library(2))
	if got, want := slices.Sorted(slices.Values(library)), []string{"Forest", "Hill Giant", "Island"}; !slices.Equal(got, want) || library[len(library)-1] != "Island" {
		t.Errorf("Library(2) = %q, want the Island on top of the two cards revealed", library)
	}
}

// TestGiftOfPerfectionShowsEveryPlayerTheCardsRevealed checks that the cards each opponent reveals down to their first creature card are seen by every player as one is chosen (701.20a), and no card under them.
func TestGiftOfPerfectionShowsEveryPlayerTheCardsRevealed(t *testing.T) {
	t.Parallel()

	var g *engine.Game
	asked := 0
	chooser := watching{action: model.ActionPutOntoBattlefield, watch: func() {
		asked++
		for p := range model.PlayerID(3) {
			for owner, want := range map[model.PlayerID][]string{1: {"Grizzly Bears", "Forest"}, 2: {"Hill Giant"}} {
				if got := knownTo(g, p, owner); !slices.Equal(got, want) {
					t.Errorf("the cards of player %d's library player %d knows = %q, want %q", owner, p, got, want)
				}
			}
		}
	}}
	g = mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Gift of Perfection"}},
			{Life: 20, Library: engine.NewLibrary("Island", "Grizzly Bears", "Forest")},
			{Life: 20, Library: engine.NewLibrary("Island", "Serra Angel", "Hill Giant")},
		},
		Battlefield: permanentsNamed("Island", "Island", "Island", "Island", "Island"),
	})

	mustCastAndResolve(t, g, "Gift of Perfection")

	if asked == 0 {
		t.Error("player 0 was asked no creature card to assimilate, want one")
	}
}

// watching has the test watch the game as each choice of the action is asked.
type watching struct {
	engine.DefaultChooser

	action model.Action
	watch  func()
}

func (w watching) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == w.action {
		w.watch()
	}
	return w.DefaultChooser.Choose(v, c)
}
