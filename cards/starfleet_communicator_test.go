package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

func TestStarfleetCommunicatorIsCopiedAsItIsCast(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Starfleet Communicator"}}, {Life: 20}},
		Battlefield: permanentsNamed("Forest", "Forest", "Forest"),
	})

	mustCastFromHandAndResolve(t, g)

	var tokens, cards int
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == "Starfleet Communicator" {
			if o.Token {
				tokens++
			} else {
				cards++
			}
		}
	}
	if tokens != 1 || cards != 1 {
		t.Errorf("Starfleet Communicators = %d tokens and %d cards, want 1 of each", tokens, cards)
	}
}

func TestStarfleetCommunicatorDrawsAndPutsLandsForTheOtherCreaturesWithACommunicator(t *testing.T) {
	t.Parallel()

	g := mustAttackWithACommunicator(t, mostLands{})

	if got, want := len(g.Hand(0)), 0; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d: the 2 cards drawn are both put onto the battlefield", got, want)
	}
	var tapped int
	for _, id := range g.Permanents(0) {
		if o, ok := g.Object(id); ok && o.Name == "Forest" && o.Tapped {
			tapped++
		}
	}
	if tapped != 2 {
		t.Errorf("tapped Forests = %d, want 2, one for Hill Giant and one for Mother of Runes", tapped)
	}
}

func TestStarfleetCommunicatorLetsTheLandsStayInHand(t *testing.T) {
	t.Parallel()

	g := mustAttackWithACommunicator(t, noLands{})

	if got, want := len(g.Hand(0)), 2; got != want {
		t.Errorf("len(Hand(0)) = %d, want %d: no land has to be put onto the battlefield", got, want)
	}
}

func TestStarfleetCommunicatorEquipsForOneMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: permanentsNamed("Starfleet Communicator", "Grizzly Bears", "Forest"),
	})
	communicator := mustPermanentNamed(t, g, 0, "Starfleet Communicator")
	bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")

	if err := g.ActivateAbility(0, communicator.ID, 2, engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(bears.ID)}}}); err != nil {
		t.Fatalf("ActivateAbility(0, Starfleet Communicator) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 0, "Starfleet Communicator").AttachedTo; got != bears.ID {
		t.Errorf("Starfleet Communicator is attached to %d, want %d", got, bears.ID)
	}
}

// mustAttackWithACommunicator is a game in which player 0 has attacked with Grizzly Bears that have a Communicator, two other creatures of theirs having one too, and
// the attack's trigger has resolved.
func mustAttackWithACommunicator(t *testing.T, c engine.Chooser) *engine.Game {
	t.Helper()

	g := mustGameChoosingAt(t, c, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest", "Forest", "Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Grizzly Bears"}, {Card: "Hill Giant"}, {Card: "Mother of Runes"}, {Card: "Grizzly Bears"}, // with no Communicator
			{Card: "Hill Giant", Owner: 1, EnteredUnder: 1},
			{Card: "Starfleet Communicator", AttachedTo: 1},                                                  // the attacking Bears
			{Card: "Starfleet Communicator", AttachedTo: 2}, {Card: "Starfleet Communicator", AttachedTo: 2}, // one creature, counted once
			{Card: "Starfleet Communicator", AttachedTo: 3},
			{Card: "Starfleet Communicator", AttachedTo: 5}, // not a creature you control
			{Card: "Lightning Greaves", AttachedTo: 4},      // no Communicator
		},
	})
	passRound(t, g) // precombat main
	passRound(t, g) // beginning of combat
	mustAttack(t, g, g.Permanents(0)[0])
	mustResolveStack(t, g)
	return g
}

// mostLands is a Chooser that puts as many cards onto the battlefield as it may, and chooses as [engine.DefaultChooser] does otherwise.
type mostLands struct{}

func (mostLands) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionPutOntoBattlefield {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	chosen := make([]int, c.Most)
	for i := range chosen {
		chosen[i] = i
	}
	return chosen, true
}

// noLands is a Chooser that puts no card onto the battlefield when it may, and chooses as [engine.DefaultChooser] does otherwise.
type noLands struct{}

func (noLands) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionPutOntoBattlefield {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	return nil, true
}
