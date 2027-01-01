package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// arranging keeps, of what it is asked to, the first of its names offered, and records who is asked.
type arranging struct {
	keep  []string
	asked *[]model.PlayerID
}

func (a arranging) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action != model.ActionSacrifice {
		return engine.DefaultChooser{}.Choose(v, c)
	}
	*a.asked = append(*a.asked, c.Player)
	for _, name := range a.keep {
		i := slices.IndexFunc(c.Options, func(o choices.Option) bool { return o.Kind == choices.OptionKindObject && nameOf(v, o.Object) == name })
		if i >= 0 {
			return []int{i}, true
		}
	}
	return engine.DefaultChooser{}.Choose(v, c)
}

// TestTragicArroganceKeepsOneOfEachTypeOfEachPlayerByYourChoice checks "For each player, you choose from among the permanents that player controls an
// artifact, a creature, an enchantment, and a planeswalker. Then each player sacrifices all other nonland permanents they control.".
func TestTragicArroganceKeepsOneOfEachTypeOfEachPlayerByYourChoice(t *testing.T) {
	t.Parallel()

	theirs := opponents("Sol Ring", "Gilded Lotus", "Grizzly Bears", "Colossal Dreadmaw", "Glorious Anthem", "Liliana, the Last Hope", "Mountain")
	s := mainPhase([]string{"Tragic Arrogance"}, append(append(theirs, lands("Plains", 5)...), permanentsNamed("Hill Giant", "Serra Angel")...)...)
	s.Battlefield[5].Counters = model.CountersOf(model.CounterKindLoyalty, 3)
	var asked []model.PlayerID
	g := mustGameChoosingAt(t, arranging{keep: []string{"Gilded Lotus", "Colossal Dreadmaw", "Serra Angel"}, asked: &asked}, s)

	mustCastAndResolve(t, g, "Tragic Arrogance")

	want := []string{"Gilded Lotus", "Colossal Dreadmaw", "Glorious Anthem", "Liliana, the Last Hope", "Mountain"}
	if got := names(g, g.Permanents(1)); !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
	want = []string{"Plains", "Plains", "Plains", "Plains", "Plains", "Serra Angel"}
	if got := names(g, g.Permanents(0)); !slices.Equal(got, want) {
		t.Errorf("Permanents(0) = %q, want %q", got, want)
	}
	if slices.ContainsFunc(asked, func(p model.PlayerID) bool { return p != 0 }) {
		t.Errorf("players asked = %v, want only player 0", asked)
	}
}

// TestTragicArroganceMayKeepOnePermanentForTwoTypes checks that an artifact creature can be both the artifact and the creature chosen.
func TestTragicArroganceMayKeepOnePermanentForTwoTypes(t *testing.T) {
	t.Parallel()

	s := mainPhase([]string{"Tragic Arrogance"}, append(lands("Plains", 5), opponents("Darksteel Myr", "Grizzly Bears", "Sol Ring")...)...)
	var asked []model.PlayerID
	g := mustGameChoosingAt(t, arranging{keep: []string{"Darksteel Myr"}, asked: &asked}, s)

	mustCastAndResolve(t, g, "Tragic Arrogance")

	if got, want := names(g, g.Permanents(1)), []string{"Darksteel Myr"}; !slices.Equal(got, want) {
		t.Errorf("Permanents(1) = %q, want %q", got, want)
	}
}
