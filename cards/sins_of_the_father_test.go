package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// atLastPlayer chooses the last player offered as a target.
type atLastPlayer struct{ engine.DefaultChooser }

func (a atLastPlayer) Choose(v engine.PlayerView, c choices.Choice) ([]int, bool) {
	if c.Purpose.Action == model.ActionTarget {
		return []int{len(c.Options) - 1}, true
	}
	return a.DefaultChooser.Choose(v, c)
}

// TestSinsOfTheFatherSacrificesMakesKlingonsAndExilesAGraveyard checks its three chapters: "Each opponent sacrifices a nontoken creature of their choice.", "For each
// opponent, you create a 2/1 red Klingon Warrior creature token with haste." and "Exile target player's graveyard. Each opponent loses life equal to the number of
// creature cards exiled this way.".
func TestSinsOfTheFatherSacrificesMakesKlingonsAndExilesAGraveyard(t *testing.T) {
	t.Parallel()

	islands := []string{"Island", "Island", "Island", "Island"}
	g := mustGameChoosingAt(t, atLastPlayer{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Sins of the Father"}, Library: engine.NewLibrary(islands...)},
			{Life: 20, Library: engine.NewLibrary(islands...)},
			{Life: 20, Library: engine.NewLibrary(islands...), Graveyard: []string{"Grizzly Bears", "Hill Giant", "Island"}},
		},
		Battlefield: append(permanentsNamed("Swamp", "Swamp", "Swamp", "Mountain", "Mountain", "Ferocious Colonist"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1, Token: true},
			engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}),
	})

	mustCastFromHandAndResolve(t, g)
	mustResolveStack(t, g)

	if got := names(g, g.Permanents(1)); !slices.Equal(got, []string{"Grizzly Bears"}) {
		t.Errorf("Permanents(1) = %q, want the token alone", got)
	}
	if got := names(g, g.Permanents(0)); !slices.Contains(got, "Ferocious Colonist") {
		t.Errorf("Permanents(0) = %q, want your own creature kept", got)
	}

	mustPassTo(t, g, 6, model.StepPrecombatMain)
	mustResolveStack(t, g)

	tokens := slices.DeleteFunc(names(g, g.Permanents(0)), func(n string) bool { return n != "Klingon Warrior Token" })
	if len(tokens) != 2 {
		t.Errorf("player 0 has %d Klingon Warrior tokens, want 2", len(tokens))
	}

	mustPassTo(t, g, 9, model.StepPrecombatMain)
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(2)); len(got) != 0 {
		t.Errorf("Graveyard(2) = %q, want it exiled", got)
	}
	if got, want := lifeOfEach(g), []int{20, 18, 18}; !slices.Equal(got, want) {
		t.Errorf("life = %v, want %v", got, want)
	}
}
