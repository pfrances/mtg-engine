package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// mendingStart has player 0 hold a Faithful Mending, which gains 2 life, draws two cards and discards two, the player of the given seat controlling Alhammarret's Archive.
func mendingStart(archiveOf model.PlayerID) engine.Start {
	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Faithful Mending"}, Library: engine.NewLibrary("Island", "Island", "Island", "Island", "Island", "Island")},
			{Life: 20, Library: engine.NewLibrary("Island", "Island")},
		},
		Battlefield: []engine.Permanent{{Card: "Plains"}, {Card: "Island"}, {Card: "Island"}},
	}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Alhammarret's Archive", Owner: archiveOf, EnteredUnder: archiveOf})
	return s
}

func TestAlhammarretsArchiveDoublesTheLifeGainedAndTheCardsDrawn(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mendingStart(0))

	mustCastAndResolve(t, g, "Faithful Mending")

	if got, want := mustPlayer(t, g, 0).Life, 24; got != want {
		t.Errorf("life after gaining 2 = %d, want %d", got, want)
	}
	if got, want := len(g.Library(0)), 2; got != want {
		t.Errorf("library after drawing two = %d cards, want %d", got, want)
	}
	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("hand after drawing and discarding two = %d cards, want %d", got, want)
	}
}

func TestAlhammarretsArchiveLeavesAnOpponentsGainsAndDrawsAlone(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mendingStart(1))

	mustCastAndResolve(t, g, "Faithful Mending")

	if got, want := mustPlayer(t, g, 0).Life, 22; got != want {
		t.Errorf("life after gaining 2 = %d, want %d", got, want)
	}
	if got, want := len(g.Library(0)), 4; got != want {
		t.Errorf("library after drawing two = %d cards, want %d", got, want)
	}
}

func TestAlhammarretsArchiveDoesNotDoubleTheFirstDrawOfItsControllersDrawStep(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Alhammarret's Archive"}, {Card: "Howling Mine"}},
	})

	mustPassTo(t, g, 4, model.StepPrecombatMain)

	if got, want := len(g.Hand(1)), 2; got != want {
		t.Errorf("the opponent's hand after their draw step with Howling Mine = %d cards, want %d", got, want)
	}

	mustPassTo(t, g, 5, model.StepPrecombatMain)

	if got, want := len(g.Hand(0)), 3; got != want {
		t.Errorf("hand after its draw step with Howling Mine = %d cards, want %d", got, want)
	}
}

func TestAlhammarretsArchiveDoublesAGainOfOne(t *testing.T) {
	t.Parallel()

	s := mendingStart(0)
	s.Players[0].Hand = []string{"Risa"}
	g := mustGameAt(t, s)

	if _, err := g.PlayLand(0, mustInHand(t, g, "Risa")); err != nil {
		t.Fatalf("PlayLand(0, Risa) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := mustPlayer(t, g, 0).Life, 22; got != want {
		t.Errorf("life after gaining 1 = %d, want %d", got, want)
	}
}

// returningCommanders has a commander that would be put into a hand or a library go to the command zone instead (903.9b).
type returningCommanders struct{}

func (returningCommanders) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionReturnToCommandZone {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return []int{0}, true
}

// TestAlhammarretsArchiveExceptsTheFirstCardDrawnInTheDrawStep checks "except the first one you draw in each of your draw steps": the draw of the turn-based action
// puts the commander into the command zone instead, so it draws nothing (121.6c), and Howling Mine's card is the first drawn.
func TestAlhammarretsArchiveExceptsTheFirstCardDrawnInTheDrawStep(t *testing.T) {
	t.Parallel()

	commander := []engine.Commander{{Card: "Data, Exploring Humanity"}}
	g := mustGameOfFormatAt(t, model.FormatCommander, returningCommanders{}, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players: []engine.PlayerStart{
			{Life: 40, Library: engine.NewLibrary("Island", "Island", "Island", "Data, Exploring Humanity"), Commanders: commander},
			{Life: 40, Library: engine.NewLibrary("Data, Exploring Humanity"), Commanders: commander},
		},
		Battlefield: permanentsNamed("Alhammarret's Archive", "Howling Mine"),
	})

	mustPassTo(t, g, 3, model.StepDraw)
	mustResolveStack(t, g)

	if got, want := len(g.Hand(0)), 1; got != want {
		t.Errorf("hand after its draw step = %d cards, want %d", got, want)
	}
}

// TestAlhammarretsArchiveDoublesADrawAfterOneInAnEarlierStep checks "except the first one you draw in each of your draw steps": Opt's card, drawn in the upkeep,
// is two, and the draw step's card is still the first of that step.
func TestAlhammarretsArchiveDoublesADrawAfterOneInAnEarlierStep(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Opt"}, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Alhammarret's Archive"}, {Card: "Island"}},
	})

	mustCastAndResolve(t, g, "Opt")
	mustPassTo(t, g, 3, model.StepDraw)

	if got, want := len(g.Hand(0)), 3; got != want {
		t.Errorf("hand after Opt in the upkeep and the draw step = %d cards, want %d", got, want)
	}
}

// TestAlhammarretsArchiveDoublesADrawInAnOpponentsDrawStep checks "in each of your draw steps": Opt's card, the first one its caster draws in an opponent's draw step, is two.
func TestAlhammarretsArchiveDoublesADrawInAnOpponentsDrawStep(t *testing.T) {
	t.Parallel()

	library := []string{"Island", "Island", "Island", "Island", "Island", "Island"}
	g := mustGameAt(t, engine.Start{
		Turn: 4, Active: 1, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Opt"}, Library: engine.NewLibrary(library...)}, {Life: 20, Library: engine.NewLibrary(library...)}},
		Battlefield: []engine.Permanent{{Card: "Alhammarret's Archive"}, {Card: "Island"}},
	})

	mustPassTo(t, g, 4, model.StepDraw)
	mustPass(t, g, 1)
	mustCastAndResolve(t, g, "Opt")

	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("hand after Opt in the opponent's draw step = %d cards, want %d", got, want)
	}
}
