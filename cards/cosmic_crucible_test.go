package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// inTurn chooses the colors in turn as it is asked for one, and as [engine.DefaultChooser] does otherwise.
type inTurn struct {
	colors []model.Color
	asked  *int
}

func (c inTurn) Choose(v engine.PlayerView, q choices.Choice) ([]int, bool) {
	if q.Purpose.Action != model.ActionChooseColor {
		return engine.DefaultChooser{}.Choose(v, q)
	}
	color := c.colors[*c.asked%len(c.colors)]
	*c.asked++
	return paintingWith(color).Choose(v, q)
}

// TestCosmicCrucibleAddsFourManaInAnyCombinationOfColorsAtItsControllersFirstMainPhase checks "At the beginning of your first main phase, add four mana in any
// combination of colors.", not at the second main phase nor in an opponent's turn.
func TestCosmicCrucibleAddsFourManaInAnyCombinationOfColorsAtItsControllersFirstMainPhase(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Cosmic Crucible")...)
	s.Step = model.StepDraw
	g := mustGameChoosingAt(t, inTurn{[]model.Color{model.ColorRed, model.ColorBlue}, new(int)}, s)

	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustResolveStack(t, g)

	pool := mustPlayer(t, g, 0).ManaPool
	if pool[model.ColorRed] != 2 || pool[model.ColorBlue] != 2 {
		t.Errorf("ManaPool = %v, want two red and two blue", pool)
	}
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) in the second main phase = %d, want 0", got)
	}
	mustPassTo(t, g, 4, model.StepPrecombatMain)
	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) in an opponent's first main phase = %d, want 0", got)
	}
}

// TestCosmicCrucibleCopiesANoncreatureSpellOnceEachTurnWithNewTargets checks "Whenever you cast a noncreature spell, you may copy it. You may choose new targets
// for the copy. Do this only once each turn.".
func TestCosmicCrucibleCopiesANoncreatureSpellOnceEachTurnWithNewTargets(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase([]string{"Lightning Bolt", "Lightning Bolt"}, with(theirs("Grizzly Bears"), "Cosmic Crucible", "Mountain", "Mountain")...))

	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)
	mustCast(t, g, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, g)

	if got := countNamed(g, 1, "Grizzly Bears"); got != 0 {
		t.Errorf("Grizzly Bears permanents = %d, want 0: the copy took it as its new target", got)
	}
	if got := mustPlayer(t, g, 1).Life; got != 14 {
		t.Errorf("Life(1) = %d, want 14: two Bolts, one copy elsewhere", got)
	}
}

// TestCosmicCrucibleNeitherCopiesADeclinedSpellNorACreatureSpell checks the "may" and the "noncreature" of its second ability.
func TestCosmicCrucibleNeitherCopiesADeclinedSpellNorACreatureSpell(t *testing.T) {
	t.Parallel()

	declined := mustGameChoosingAt(t, decliner{declined: []model.Action{model.ActionCopy}}, mainPhase([]string{"Lightning Bolt"}, permanentsNamed("Cosmic Crucible", "Mountain")...))
	mustCast(t, declined, "Lightning Bolt", model.TargetPlayer(1))
	mustResolveStack(t, declined)
	if got := mustPlayer(t, declined, 1).Life; got != 17 {
		t.Errorf("Life(1) = %d, want 17", got)
	}

	creature := mustGameAt(t, mainPhase([]string{"Grizzly Bears"}, with(lands("Forest", 2), "Cosmic Crucible")...))
	mustResolveStack(t, creature) // the mana of the main phase
	mustCastAndResolve(t, creature, "Grizzly Bears")
	if got := countNamed(creature, 0, "Grizzly Bears"); got != 1 {
		t.Errorf("Grizzly Bears permanents = %d, want 1", got)
	}
}

// TestCosmicCrucibleCopiesNoOpponentsSpell checks "Whenever you cast".
func TestCosmicCrucibleCopiesNoOpponentsSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Lightning Bolt", []string{"Mountain"}, "Cosmic Crucible"))

	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetPlayer(0)}}}); err != nil {
		t.Fatalf("CastSpell(1, Lightning Bolt) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got := lifeOfEach(g); got[0] != 17 || got[1] != 20 {
		t.Errorf("life = %v, want 17 and 20", got)
	}
}
