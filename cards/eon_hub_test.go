package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// Every player skips their upkeep steps (614.1b, 500.11), so nothing triggers at the beginning of one (614.10).
func TestEonHubHasEveryPlayerSkipTheirUpkeepSteps(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepEnd,
		Players: []engine.PlayerStart{
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Eon Hub"}, {Card: "Blood Tyrant"}},
	})

	for _, turn := range []int{4, 5} {
		passRound(t, g)

		if g.Turn() != turn || g.Step() != model.StepDraw {
			t.Fatalf("Turn(), Step() = %d, %v, want %d, %v", g.Turn(), g.Step(), turn, model.StepDraw)
		}
		mustPassTo(t, g, turn, model.StepEnd)
	}
	if got, want := mustPlayer(t, g, 1).Life, 20; got != want {
		t.Errorf("Player(1).Life after Blood Tyrant's controller skipped their upkeep = %d, want %d", got, want)
	}
}

// Two Eon Hubs skip the added upkeep step of a player who has left the game during their turn: the choice between them is made by the next player in turn order (616.1, 800.4h).
func TestEonHubsSkipAStepOfAPlayerWhoHasLeftTheGame(t *testing.T) {
	t.Parallel()

	asked := &replacementChoosers{}
	lib := []string{"Island", "Island"}
	g := mustGameChoosingAt(t, asked, engine.Start{
		Turn: 4, Active: 2, Step: model.StepEnd,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(lib...)}, {Life: 20, Library: engine.NewLibrary(lib...)}, {Life: 20, Library: engine.NewLibrary(lib...)}},
		Battlefield: []engine.Permanent{
			{Card: "The Ninth Doctor", Tapped: true},
			{Card: "Eon Hub", Owner: 1, EnteredUnder: 1},
			{Card: "Eon Hub", Owner: 1, EnteredUnder: 1},
		},
	})
	mustPassTo(t, g, 5, model.StepDraw) // the Doctor's ability is waiting to resolve
	mustResolveStack(t, g)              // its upkeep step is to come after the draw step
	if err := g.Concede(0); err != nil {
		t.Fatalf("Concede(0) returned unexpected error: %v", err)
	}
	*asked = nil // the turn's own upkeep step was skipped before player 0 left

	passRound(t, g) // ends the draw step, the added upkeep step coming next

	if got, want := []model.PlayerID(*asked), []model.PlayerID{1}; !slices.Equal(got, want) {
		t.Errorf("players asked to choose between the Eon Hubs = %v, want %v", got, want)
	}
}

// replacementChoosers notes who is asked to choose between replacement effects, and chooses as the default chooser does.
type replacementChoosers []model.PlayerID

func (c *replacementChoosers) Choose(v engine.PlayerView, choice choices.Choice) ([]int, bool) {
	if choice.Purpose.Action == model.ActionApplyReplacement {
		*c = append(*c, choice.Player)
	}
	return engine.DefaultChooser{}.Choose(v, choice)
}
