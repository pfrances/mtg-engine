package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard checks 608.2c, 608.2n: an instant spell resolving follows its instructions in order
// (Steady Progress: proliferate, then draw a card), then is put into its owner's graveyard.
func TestRule608_2c_InstantFollowsItsInstructionsThenGoesToTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.GivePoisonCounters(g, 1, 1)
	hand := len(g.Hand(0))
	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)

	passAll(g)

	if got := g.PoisonCounters(1); got != 2 {
		t.Errorf("PoisonCounters(1) after Steady Progress proliferated = %d, want 2", got)
	}
	if got, want := len(g.Hand(0)), hand+1; got != want {
		t.Errorf("len(Hand(0)) after Steady Progress resolved = %d, want %d: it drew a card", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Steady Progress"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule601_2c_SpellTargetsWhatItsCasterChooses checks 601.2c, 115.1a, 608.2c: the caster of Swords to Plowshares chooses its target as they cast it,
// and as it resolves it exiles that creature, whose controller gains life equal to its power.
func TestRule601_2c_SpellTargetsWhatItsCasterChooses(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 2, "Grizzly Bears")

	spell := mustCastWith(t, g, 0, "Swords to Plowshares", engine.CastChoices{Targets: []engine.Target{engine.TargetObject(bears)}}, engine.ColorWhite)

	if got, want := g.Targets(spell), []engine.Target{engine.TargetObject(bears)}; !slices.Equal(got, want) {
		t.Errorf("Targets(Swords to Plowshares) = %v, want %v", got, want)
	}
	passAll(g)
	if got := permanentNames(g, 1); len(got) != 0 {
		t.Errorf("Permanents(1) = %q, want empty: Grizzly Bears is exiled", got)
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got := g.Life(1); got != 42 {
		t.Errorf("Life(1) = %d, want 42: its controller gains life equal to its power", got)
	}
	if got := permanentNames(g, 2); len(got) != 1 {
		t.Errorf("Permanents(2) = %q, want the Grizzly Bears that wasn't targeted", got)
	}
}
