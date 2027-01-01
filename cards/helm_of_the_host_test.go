package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHelmOfTheHostCopiesTheEquippedCreatureAtCombat checks "At the beginning of combat on your turn, create a token that's a copy of equipped creature, except
// the token isn't legendary. That token gains haste." and "Equip {5}".
func TestHelmOfTheHostCopiesTheEquippedCreatureAtCombat(t *testing.T) {
	t.Parallel()

	const helm, equip, legend = "Helm of the Host", 1, "Tobias Andrion"
	short := mustGameAt(t, mainPhase(nil, with(lands("Forest", 4), helm, legend)...))
	assertCantEquip(t, short, helm, equip, legend)

	g := mustGameAt(t, mainPhase(nil, with(lands("Forest", 5), helm, legend)...))
	mustActivateAndResolve(t, g, helm, equip, model.TargetObject(mustPermanentNamed(t, g, 0, legend).ID))

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if got := countNamed(g, 0, legend); got != 2 {
		t.Fatalf("%s permanents = %d, want 2: the token isn't legendary", legend, got)
	}
	var hasty int
	for _, id := range g.Permanents(0) {
		if o := mustObject(t, g, id); o.Name == legend && o.Keywords.Has(model.KeywordHaste) {
			hasty++
		}
	}
	if hasty != 1 {
		t.Errorf("%s permanents with haste = %d, want the token alone", legend, hasty)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	mustPassTo(t, g, 4, model.StepBeginningOfCombat)
	mustResolveStack(t, g)
	if got := countNamed(g, 0, legend); got != 2 {
		t.Errorf("%s permanents after an opponent's beginning of combat = %d, want 2", legend, got)
	}
	hasty = 0
	for _, id := range g.Permanents(0) {
		if o := mustObject(t, g, id); o.Name == legend && o.Keywords.Has(model.KeywordHaste) {
			hasty++
		}
	}
	if hasty != 1 {
		t.Errorf("%s permanents with haste on the next turn = %d, want the token still", legend, hasty)
	}
}

// TestHelmOfTheHostMakesNoTokenUnattached checks "equipped creature": none while it equips nothing.
func TestHelmOfTheHostMakesNoTokenUnattached(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed("Helm of the Host", "Grizzly Bears")...))

	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
	mustResolveStack(t, g)

	if got := len(g.Permanents(0)); got != 2 {
		t.Errorf("len(Permanents(0)) = %d, want 2", got)
	}
}

// assertCantEquip checks that player 0 can't activate the equip ability of that index of the Equipment on the creature.
func assertCantEquip(t *testing.T, g *engine.Game, equipment string, ability int, creature string) {
	t.Helper()

	target := model.TargetObject(mustPermanentNamed(t, g, 0, creature).ID)
	assertCantActivate(t, g, equipment, ability, engine.CastChoices{Targets: [][]model.Target{{target}}})
}
