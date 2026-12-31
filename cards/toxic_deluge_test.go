package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// delugeChooser is [engine.DefaultChooser], which announces x as the value of X and keeps the values offered for it, and then the abilities
// of the permanent offered for mana the first time.
type delugeChooser struct {
	engine.DefaultChooser

	x              int
	mana           model.ObjectID
	values, offers []int
}

func (d *delugeChooser) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionChooseX {
		for _, o := range c.Options {
			d.values = append(d.values, o.Number)
		}
		return []int{slices.Index(d.values, d.x)}, true
	}
	if c.Purpose.Action == model.ActionActivateMana && d.values != nil && d.offers == nil { // the first mana Toxic Deluge is paid with, after its X
		for _, o := range c.Options {
			if o.Object == d.mana {
				d.offers = append(d.offers, o.Number)
			}
		}
	}
	return d.DefaultChooser.Choose(v, c)
}

// cascadeIntoDeluge is a game in which player 0, at that life, is about to cast Bloodbraid Elf with four lands, Toxic Deluge on top of their library, and control the permanents too.
func cascadeIntoDeluge(t *testing.T, chooser engine.Chooser, life int, others ...engine.Permanent) *engine.Game {
	t.Helper()

	return mustGameChoosingAt(t, chooser, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: life, Hand: []string{"Bloodbraid Elf"}, Library: engine.NewLibrary("Island", "Toxic Deluge")},
			{Life: 20},
		},
		Battlefield: append(permanentsNamed("Mountain", "Mountain", "Forest", "Forest"), others...),
	})
}

// TestToxicDelugeCastByCascadeHasItsCasterChooseX checks "As an additional cost to cast this spell, pay X life.": cast by cascade, its controller announces X, up to their
// life (107.3a, 119.4), pays it, and creatures get -X/-X.
func TestToxicDelugeCastByCascadeHasItsCasterChooseX(t *testing.T) {
	t.Parallel()

	chooser := &delugeChooser{x: 2}
	g := cascadeIntoDeluge(t, chooser, 3, opponents("Grizzly Bears")...)

	mustCastFromHandAndResolve(t, g)

	if want := []int{0, 1, 2, 3}; !slices.Equal(chooser.values, want) {
		t.Errorf("X offered = %v, want %v", chooser.values, want)
	}
	if got := mustPlayer(t, g, 0).Life; got != 1 {
		t.Errorf("Life(0) = %d, want 1: 2 life paid of 3", got)
	}
	if got := g.Permanents(1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want Grizzly Bears dead of -2/-2", names(g, got))
	}
}

// TestToxicDelugeCastByCascadeKeepsItsXLifeFromTheMana checks 119.4, 601.2g: taxed {1} by Thalia, its caster is offered Spire of Industry's mana that costs 1 life only if
// the X life stays payable besides.
func TestToxicDelugeCastByCascadeKeepsItsXLifeFromTheMana(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		x    int
		// colored is whether the abilities of Spire of Industry offered include its second, which costs 1 life.
		colored bool
	}{
		{name: "a life to spare", x: 3, colored: true},
		{name: "no life to spare", x: 4},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			chooser := &delugeChooser{x: tc.x}
			others := append(permanentsNamed("Spire of Industry", "Swiftfoot Boots"), opponents("Thalia, Guardian of Thraben")...)
			g := cascadeIntoDeluge(t, chooser, 4, others...)
			chooser.mana = mustPermanentNamed(t, g, 0, "Spire of Industry").ID

			mustCastFromHandAndResolve(t, g)

			if got := slices.Contains(chooser.offers, 1); got != tc.colored || !slices.Contains(chooser.offers, 0) {
				t.Errorf("abilities of Spire of Industry offered for the {1} = %v, want the one costing life among them = %t", chooser.offers, tc.colored)
			}
			if got := mustPlayer(t, g, 0).Life; got != 4-tc.x {
				t.Errorf("Life(0) = %d, want %d: the X life paid, and none for the mana", got, 4-tc.x)
			}
		})
	}
}
