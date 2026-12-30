package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestCultivatePutsOneOfTheTwoBasicLandsFoundOntoTheBattlefieldTappedAndTheOtherIntoHand checks "Search your library for up to two basic land cards, reveal those cards,
// put one onto the battlefield tapped and the other into your hand, then shuffle.": the caster chooses which goes where, and Dryad Arbor, a land that isn't basic, isn't found.
func TestCultivatePutsOneOfTheTwoBasicLandsFoundOntoTheBattlefieldTappedAndTheOtherIntoHand(t *testing.T) {
	t.Parallel()

	var asked [][3]int
	g := mustGameChoosingAt(t, battlefieldPicker{name: "Swamp", asked: &asked}, searchStart("Cultivate", "Dryad Arbor", "Plains", "Swamp"))

	mustCastFromHandAndResolve(t, g)

	// The replay of the act asks no one: its answers are given.
	if got, want := asked, [][3]int{{0, 1, 1}}; !slices.Equal(got, want) {
		t.Errorf("asked which land goes onto the battlefield (player, least, most) %v, want %v", got, want)
	}
	lands := g.Permanents(0)
	if got, want := names(g, lands), []string{"Forest", "Forest", "Forest", "Swamp"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if !mustPermanent(t, g, lands[3]).Tapped {
		t.Error("Object(Swamp).Tapped = false, want true")
	}
	if got, want := names(g, g.Hand(0)), []string{"Plains"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
	if got, want := names(g, g.Library(0)), []string{"Dryad Arbor"}; !slices.Equal(got, want) {
		t.Errorf("Library(0) = %q, want %q", got, want)
	}
}

// TestCultivateFindingOneBasicLandPutsItOntoTheBattlefield checks the ruling that the one basic land card found, when only one is, is put onto the battlefield tapped,
// and none goes into the hand.
func TestCultivateFindingOneBasicLandPutsItOntoTheBattlefield(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, searchStart("Cultivate", "Dryad Arbor", "Plains"))

	mustCastFromHandAndResolve(t, g)

	lands := g.Permanents(0)
	if got, want := names(g, lands), []string{"Forest", "Forest", "Forest", "Plains"}; !slices.Equal(got, want) {
		t.Fatalf("Permanents(0) = %q, want %q", got, want)
	}
	if !mustPermanent(t, g, lands[3]).Tapped {
		t.Error("Object(Plains).Tapped = false, want true")
	}
	if got := g.Hand(0); len(got) != 0 {
		t.Errorf("Hand(0) = %q, want no card", names(g, got))
	}
}

// TestCultivateFindingNothingStillShuffles checks "then shuffle" (701.24a): a library with no basic land card in it is shuffled all the same.
func TestCultivateFindingNothingStillShuffles(t *testing.T) {
	t.Parallel()

	library := []string{"Sol Ring", "Grizzly Bears", "Counterspell", "Dismember", "Farseek", "Rout", "Silence", "Berserk"}
	g := mustGameAt(t, searchStart("Cultivate", library...))

	mustCastFromHandAndResolve(t, g)

	shuffled := names(g, g.Library(0))
	if slices.Equal(shuffled, library) {
		t.Errorf("Library(0) = %q, want it shuffled", shuffled)
	}
	slices.Sort(shuffled)
	slices.Sort(library)
	if !slices.Equal(shuffled, library) {
		t.Errorf("Library(0) holds %q, want %q", shuffled, library)
	}
}

// battlefieldPicker chooses the card of the name to put onto the battlefield, adding to asked who is asked and to choose at least and at most how many,
// and makes every other choice as [engine.DefaultChooser] does.
type battlefieldPicker struct {
	engine.DefaultChooser

	name  string
	asked *[][3]int
}

func (p battlefieldPicker) Choose(v engine.PlayerView, c choices.Choice) (chosen []int, now bool) {
	if c.Purpose.Action == model.ActionPutOntoBattlefield {
		*p.asked = append(*p.asked, [3]int{int(c.Player), c.Least, c.Most})
		return []int{slices.IndexFunc(c.Options, func(o choices.Option) bool { return nameOf(v, o.Object) == p.name })}, true
	}
	return p.DefaultChooser.Choose(v, c)
}
