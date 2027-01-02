package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestGraspOfFateExilesOnePermanentOfEachOpponentUntilItLeaves checks "When this enchantment enters, for each opponent, exile up to one target nonland permanent
// that player controls until this enchantment leaves the battlefield.", its controller's own creature and an opponent's land left alone.
func TestGraspOfFateExilesOnePermanentOfEachOpponentUntilItLeaves(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grasp of Fate", "Beast Within"}}, {Life: 20}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Plains", "Forest", "Forest", "Forest", "Grizzly Bears"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Hill Giant", Owner: 2, EnteredUnder: 2}),
	})

	mustCastAndResolve(t, g, "Grasp of Fate")

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears", "Hill Giant"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %v, want %v", got, want)
	}
	mustPermanentNamed(t, g, 0, "Grizzly Bears")
	mustCast(t, g, "Beast Within", model.TargetObject(mustPermanentNamed(t, g, 0, "Grasp of Fate").ID))
	mustResolveStack(t, g)
	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	mustPermanentNamed(t, g, 2, "Hill Giant")
}

// TestGraspOfFateLeavesAPermanentThatAnotherOpponentTookControlOf checks "that player controls" as the ability resolves (608.2b): the Llanowar Elves targeted
// as player 2's are no longer a legal target once player 1 controls them, though player 1 is an opponent too.
func TestGraspOfFateLeavesAPermanentThatAnotherOpponentTookControlOf(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grasp of Fate"}}, {Life: 20, Hand: []string{"Archmage's Charm"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Plains"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1}, engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Island", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Llanowar Elves", Owner: 2, EnteredUnder: 2}),
	})
	mustCast(t, g, "Grasp of Fate")
	passRound(t, g) // Grasp of Fate resolves, and its ability goes on the stack
	mustPass(t, g, 0)
	elves := model.TargetObject(mustPermanentNamed(t, g, 2, "Llanowar Elves").ID)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{Modes: []int{2}, Targets: [][]model.Target{{elves}}}); err != nil {
		t.Fatalf("CastSpell(1, Archmage's Charm) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Exile()), []string{"Grizzly Bears"}; !slices.Equal(got, want) {
		t.Fatalf("Exile() = %v, want %v", got, want)
	}
	mustPermanentNamed(t, g, 1, "Llanowar Elves")
}

// TestGraspOfFateTakesAPermanentAsItsControllersWhoeverOwnsIt checks "that player controls": the Llanowar Elves player 2 controls count as theirs, though player 1 owns them.
func TestGraspOfFateTakesAPermanentAsItsControllersWhoeverOwnsIt(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, allTargets{}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{"Grasp of Fate"}}, {Life: 20}, {Life: 20}},
		Battlefield: append(permanentsNamed("Plains", "Plains", "Plains"),
			engine.Permanent{Card: "Grizzly Bears", Owner: 1, EnteredUnder: 1},
			engine.Permanent{Card: "Llanowar Elves", Owner: 1, EnteredUnder: 2}),
	})

	mustCastAndResolve(t, g, "Grasp of Fate")

	got := slices.Sorted(slices.Values(names(g, g.Exile())))
	if want := []string{"Grizzly Bears", "Llanowar Elves"}; !slices.Equal(got, want) {
		t.Errorf("Exile() = %q, want %q", got, want)
	}
}
