package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestHeraldsHornDiscountsCreatureSpellsOfTheTypeChosen checks "Creature spells you cast of the chosen type cost {1} less to cast.".
func TestHeraldsHornDiscountsCreatureSpellsOfTheTypeChosen(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Herald's Horn", "Grizzly Bears", "Grizzly Bears"})
	start.Battlefield = []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}}
	g := mustGameChoosingAt(t, naming("Bear"), start)
	mustCastAndResolve(t, g, "Herald's Horn")

	mustCastAndResolve(t, g, "Grizzly Bears")
	mustCastAndResolve(t, g, "Grizzly Bears") // {G} each, the two Forests left
	if got := permanentsCount(g, "Grizzly Bears"); got != 2 {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 2", got)
	}
}

// TestHeraldsHornPutsACreatureCardOfTheTypeChosenOnTopIntoItsControllersHand checks "At the beginning of your upkeep, look at the top card of your library.
// If it's a creature card of the chosen type, you may reveal it and put it into your hand.".
func TestHeraldsHornPutsACreatureCardOfTheTypeChosenOnTopIntoItsControllersHand(t *testing.T) {
	t.Parallel()

	for top, want := range map[string]int{"Grizzly Bears": 1, "Merfolk of the Pearl Trident": 0} {
		g := mustGameChoosingAt(t, naming("Bear"), chosenTypeStart([]string{"Herald's Horn"}, "Forest", top))
		mustCastAndResolve(t, g, "Herald's Horn")

		mustPassTo(t, g, 5, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != want {
			t.Errorf("with %s on top, cards in hand = %d, want %d", top, got, want)
		}
	}
}

// decliningToPutIntoHand names the Bear type, and declines to put a card into its player's hand.
type decliningToPutIntoHand struct{}

func (decliningToPutIntoHand) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionPutIntoHand {
		return []int{}, true
	}
	return naming("Bear").Choose(v, c)
}

// TestHeraldsHornLeavesTheCardOnTop checks that its controller "may" reveal the card, and that an empty library has none to look at.
func TestHeraldsHornLeavesTheCardOnTop(t *testing.T) {
	t.Parallel()

	for name, library := range map[string][]string{"declined": {"Forest", "Grizzly Bears"}, "empty library": nil} {
		g := mustGameChoosingAt(t, decliningToPutIntoHand{}, chosenTypeStart([]string{"Herald's Horn"}, library...))
		mustCastAndResolve(t, g, "Herald's Horn")

		mustPassTo(t, g, 5, model.StepUpkeep)
		mustResolveStack(t, g)

		if got := len(g.Hand(0)); got != 0 {
			t.Errorf("%s: cards in hand = %d, want 0", name, got)
		}
	}
}

// TestHeraldsHornLeavesAnOpponentsSpellsAlone checks that only the spells "you cast" cost less.
func TestHeraldsHornLeavesAnOpponentsSpellsAlone(t *testing.T) {
	t.Parallel()

	start := chosenTypeStart([]string{"Herald's Horn"})
	start.Players[1].Hand = []string{"Grizzly Bears"}
	start.Battlefield = append(start.Battlefield, engine.Permanent{Card: "Forest", Owner: 1, EnteredUnder: 1})
	g := mustGameChoosingAt(t, naming("Bear"), start)
	mustCastAndResolve(t, g, "Herald's Horn")

	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("CastSpell(1, Grizzly Bears) with one Forest returned no error, want one")
	}
}
