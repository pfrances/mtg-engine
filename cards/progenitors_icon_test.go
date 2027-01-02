package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestProgenitorsIconLetsTheNextSpellOfTheTypeHaveFlash checks "{T}: The next spell of the chosen type you cast this turn can be cast as though it had flash." (611.2f, 702.8a):
// one cast at a time it couldn't be, and only one.
func TestProgenitorsIconLetsTheNextSpellOfTheTypeHaveFlash(t *testing.T) {
	t.Parallel()

	g := mustIconGame(t, "Grizzly Bears", "Grizzly Bears")
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	g.PassPriority() // player 1, whose turn it is
	mustActivateAndResolve(t, g, "Progenitor's Icon", 2)
	g.PassPriority()

	mustCastAndResolve(t, g, "Grizzly Bears")
	g.PassPriority()
	err := g.CastSpell(0, mustInHand(t, g, "Grizzly Bears"), engine.CastChoices{})

	if got := permanentsCount(g, "Grizzly Bears"); got != 1 || err == nil {
		t.Errorf("Grizzly Bears on the battlefield = %d, want 1, and a second one refused: CastSpell() returned %v", got, err)
	}
}

// TestProgenitorsIconIsUsedUpByASpellThatDidntNeedFlash checks that the next spell of the type is that one even if it could be cast without it (611.2f),
// and that a spell of another type isn't it.
func TestProgenitorsIconIsUsedUpByASpellThatDidntNeedFlash(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		first string
		want  bool
	}{
		{name: "of the type", first: "Grizzly Bears"},
		{name: "of another type", first: "Merfolk of the Pearl Trident", want: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := mustIconGame(t, tc.first, "Grizzly Bears")
			mustPassTo(t, g, 5, model.StepPrecombatMain)
			mustActivateAndResolve(t, g, "Progenitor's Icon", 2)
			mustCastAndResolve(t, g, tc.first)
			mustPassTo(t, g, 5, model.StepBeginningOfCombat)

			err := g.CastSpell(0, mustInHand(t, g, "Grizzly Bears"), engine.CastChoices{})

			if got := err == nil; got != tc.want {
				t.Errorf("CastSpell(Grizzly Bears) at combat returned %v, want a cast spell: %t", err, tc.want)
			}
		})
	}
}

// TestProgenitorsIconPermissionEndsWithTheTurn checks "this turn": unused, it gives nothing flash in a later turn.
func TestProgenitorsIconPermissionEndsWithTheTurn(t *testing.T) {
	t.Parallel()

	g := mustIconGame(t, "Grizzly Bears")
	mustPassTo(t, g, 5, model.StepPrecombatMain)
	mustActivateAndResolve(t, g, "Progenitor's Icon", 2)
	mustPassTo(t, g, 6, model.StepPrecombatMain)
	g.PassPriority() // player 1, whose turn it is

	err := g.CastSpell(0, mustInHand(t, g, "Grizzly Bears"), engine.CastChoices{})

	if !errors.Is(err, engine.ErrCantCastNow) {
		t.Errorf("CastSpell(Grizzly Bears) on the opponent's turn = %v, want %v", err, engine.ErrCantCastNow)
	}
}

// mustIconGame returns a game in which player 0 has cast Progenitor's Icon, choosing Bear, with the other cards of the names in their hand.
func mustIconGame(t *testing.T, hand ...string) *engine.Game {
	t.Helper()

	start := chosenTypeStart(append([]string{"Progenitor's Icon"}, hand...), "Island", "Island")
	g := mustGameChoosingAt(t, naming("Bear"), start)
	mustCastAndResolve(t, g, "Progenitor's Icon")
	return g
}
