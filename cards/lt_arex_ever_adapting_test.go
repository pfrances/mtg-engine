package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestLtArexIsAsBigAsItsControllersDifferentlyNamedLands checks "Lt. Arex's power and toughness are each equal to the number of differently named lands you control.":
// two Forests are one name, and an opponent's lands don't count.
func TestLtArexIsAsBigAsItsControllersDifferentlyNamedLands(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Lt. Arex, Ever-Adapting"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Island"}, {Card: "Swamp", Owner: 1, EnteredUnder: 1},
		},
	})

	arex := mustPermanentNamed(t, g, 0, "Lt. Arex, Ever-Adapting")
	if arex.Power != 2 || arex.Toughness != 2 {
		t.Errorf("Lt. Arex is %d/%d, want 2/2", arex.Power, arex.Toughness)
	}
}

// TestLtArexDrawsThreeAndPutsLandsOntoTheBattlefieldTapped checks "When Lt. Arex enters, draw three cards. You may put up to three land cards from your hand
// onto the battlefield tapped.": of the four land cards then in hand, three at most, and no card that isn't a land.
func TestLtArexDrawsThreeAndPutsLandsOntoTheBattlefieldTapped(t *testing.T) {
	t.Parallel()

	s := searchStart("Lt. Arex, Ever-Adapting", "Swamp", "Grizzly Bears", "Plains", "Mountain")
	s.Players[0].Hand = append(s.Players[0].Hand, "Swamp", "Swamp")
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Forest"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"})
	var asked [][2]int
	g := mustGameChoosingAt(t, takingMost{asked: &asked}, s)

	mustCastFromHandAndResolve(t, g)

	if want := [][2]int{{0, 3}}; !slices.Equal(asked, want) {
		t.Errorf("asked to put at least and at most %v, want %v", asked, want)
	}
	lands := g.Permanents(0)[8:]
	if len(lands) != 3 {
		t.Fatalf("%q entered after Lt. Arex, want three lands", names(g, lands))
	}
	for _, id := range lands {
		if land, _ := g.Object(id); !land.Tapped {
			t.Errorf("%s entered untapped, want tapped", land.Name)
		}
	}
	if got := len(g.Hand(0)); got != 2 {
		t.Errorf("len(Hand(0)) = %d, want 2: Grizzly Bears and the fourth land", got)
	}
}

// takingMost chooses as many cards to put onto the battlefield as it may, the first ones, adding to asked at least and at most how many, and makes every other
// choice as [engine.DefaultChooser] does.
type takingMost struct {
	engine.DefaultChooser

	asked *[][2]int
}

func (p takingMost) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action != model.ActionPutOntoBattlefield {
		return p.DefaultChooser.Choose(v, c)
	}
	*p.asked = append(*p.asked, [2]int{c.Least, c.Most})
	for i := range c.Most {
		chosen = append(chosen, i)
	}
	return chosen, true
}
