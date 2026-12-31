package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestCrypticCommandDoesTheTwoModesChosen checks "Choose two — Counter target spell. Return target permanent to its owner's hand. Tap all creatures your
// opponents control. Draw a card." (700.2): each mode in one of the two pairs.
func TestCrypticCommandDoesTheTwoModesChosen(t *testing.T) {
	t.Parallel()

	s := func() engine.Start {
		return engine.Start{
			Turn: 3, Step: model.StepPrecombatMain,
			Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grizzly Bears", "Cryptic Command"}, Library: engine.NewLibrary("Island")}, {Life: 20}},
			Battlefield: append(permanentsNamed("Island", "Island", "Island", "Island", "Forest", "Forest", "Grizzly Bears", "Llanowar Elves"),
				engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
		}
	}
	cast := func(t *testing.T, g *engine.Game, choices engine.CastChoices) {
		t.Helper()

		if err := g.CastSpell(0, mustInHand(t, g, "Cryptic Command"), choices); err != nil {
			t.Fatalf("CastSpell(0, Cryptic Command) returned unexpected error: %v", err)
		}
		mustResolveStack(t, g)
	}
	t.Run("one_mode_is_refused", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, s())

		err := g.CastSpell(0, mustInHand(t, g, "Cryptic Command"), engine.CastChoices{Modes: []int{3}})

		if err == nil {
			t.Error("CastSpell(0, Cryptic Command, one mode) returned no error, want one: two modes are chosen")
		}
	})
	t.Run("counter_and_draw", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, s())
		mustCast(t, g, "Grizzly Bears")

		cast(t, g, engine.CastChoices{Modes: []int{0, 3}, Targets: [][]model.Target{{model.TargetObject(g.Stack()[0])}}})

		if got := permanentsCount(g, "Grizzly Bears"); got != 1 {
			t.Errorf("%d Grizzly Bears on the battlefield, want the one there before", got)
		}
		if got, want := names(g, g.Hand(0)), []string{"Island"}; !slices.Equal(got, want) {
			t.Errorf("Hand(0) = %q, want %q", got, want)
		}
	})
	t.Run("return_and_tap", func(t *testing.T) {
		t.Parallel()

		g := mustGameAt(t, s())
		bears := mustPermanentNamed(t, g, 0, "Grizzly Bears")

		cast(t, g, engine.CastChoices{Modes: []int{1, 2}, Targets: [][]model.Target{{model.TargetObject(bears.ID)}}})

		if got := permanentsCount(g, "Grizzly Bears"); got != 0 {
			t.Errorf("%d Grizzly Bears on the battlefield, want none", got)
		}
		if got, want := names(g, g.Hand(0)), []string{"Grizzly Bears", "Grizzly Bears"}; !slices.Equal(got, want) {
			t.Errorf("Hand(0) = %q, want %q: the permanent returned joins the card there", got, want)
		}
		if mustPermanentNamed(t, g, 0, "Llanowar Elves").Tapped {
			t.Error("Llanowar Elves is tapped, want untapped: only the opponents' creatures are tapped")
		}
		if giant := mustPermanentNamed(t, g, 1, "Hill Giant"); !giant.Tapped {
			t.Error("Hill Giant is untapped, want tapped")
		}
		if got, want := tappedOf(t, g, "Island"), []bool{true, true, true, true}; !slices.Equal(got, want) {
			t.Errorf("Islands tapped = %v, want %v: they paid for it", got, want)
		}
	})
}
