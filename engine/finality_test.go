package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule122_1h_APermanentWithFinalityCountersThatWouldBePutIntoAGraveyardIsExiled checks 122.1h: Rout destroys the Legionnaire with two finality counters, which make one
// replacement effect and have it exiled, and the Bears, which have none, go to the graveyard.
func TestRule122_1h_APermanentWithFinalityCountersThatWouldBePutIntoAGraveyardIsExiled(t *testing.T) {
	t.Parallel()

	s := startInMainPhase(engine.Permanent{Card: "Porcelain Legionnaire", Counters: model.CountersOf(model.CounterKindFinality, 2)}, engine.Permanent{Card: "Grizzly Bears"})
	s.Players[0].Hand = []string{"Rout"}
	g := mustStartAt(t, engine.Config{}, s)
	for range 5 {
		engine.AddMana(g, 0, model.ColorWhite)
	}

	mustCast(t, g, 0, "Rout")
	passAll(t, g)

	if got, want := names(g, g.Exile()), []string{"Porcelain Legionnaire"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
	if got, want := names(g, g.Graveyard(0)), []string{"Grizzly Bears", "Rout"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule122_1h_AFinalityCounterReplacesNoOtherMove checks 122.1h: a permanent with a finality counter returned to its owner's hand goes there.
func TestRule122_1h_AFinalityCounterReplacesNoOtherMove(t *testing.T) {
	t.Parallel()

	g := mustStartAt(t, engine.Config{}, startInMainPhase(
		engine.Permanent{Card: "Porcelain Legionnaire", Counters: model.CountersOf(model.CounterKindFinality, 1)}, engine.Permanent{Card: "Aether Spellbomb"}))
	legionnaire, spellbomb := g.Permanents(0)[0], g.Permanents(0)[1]
	engine.AddMana(g, 0, model.ColorBlue)

	if err := g.ActivateAbility(0, spellbomb, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(legionnaire))}); err != nil {
		t.Fatalf("ActivateAbility(0, Aether Spellbomb, Porcelain Legionnaire) returned unexpected error: %v", err)
	}
	passAll(t, g)

	if got, want := names(g, g.Hand(0)), []string{"Porcelain Legionnaire"}; !slices.Equal(got, want) {
		t.Errorf("Hand(0) = %q, want %q", got, want)
	}
}
