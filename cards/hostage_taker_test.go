package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHostageTakerReturnsTheCardAsItLeaves checks "exile another target creature or artifact until Hostage Taker leaves the battlefield": as Beast Within destroys it,
// the Grizzly Bears return to the battlefield under their owner's control (610.3, 610.3c).
func TestHostageTakerReturnsTheCardAsItLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Hostage Taker", "Beast Within"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{
			{Card: "Island"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})

	mustCastFromHandAndResolve(t, g)

	taker := mustPermanentNamed(t, g, 0, "Hostage Taker").ID
	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(taker)}}}); err != nil {
		t.Fatalf("CastSpell(0, Beast Within) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want it empty", names(g, got))
	}
}

// TestHostageTakerPhasedOutKeepsTheCardExiled checks 610.3, 702.26d: Hostage Taker, phased out by Brokers Confluence, hasn't left the battlefield, so the Grizzly Bears
// it exiled stay in exile.
func TestHostageTakerPhasedOutKeepsTheCardExiled(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Hostage Taker", "Brokers Confluence"}},
			{Life: 20},
		},
		Battlefield: []engine.Permanent{
			{Card: "Island"}, {Card: "Swamp"}, {Card: "Swamp"}, {Card: "Swamp"},
			{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}, {Card: "Plains"}, {Card: "Island"},
			{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
		},
	})
	mustCastFromHandAndResolve(t, g)
	taker := mustPermanentNamed(t, g, 0, "Hostage Taker").ID

	const proliferate, phaseOut = 0, 1
	choices := engine.CastChoices{Modes: []int{proliferate, proliferate, phaseOut}, Targets: [][]model.Target{{model.TargetObject(taker)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], choices); err != nil {
		t.Fatalf("CastSpell(0, Brokers Confluence) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if o, _ := g.Object(taker); !o.PhasedOut {
		t.Fatalf("Object(Hostage Taker).PhasedOut = false, want Brokers Confluence to have phased it out")
	}
	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %v, want %v", got, want)
	}
}
