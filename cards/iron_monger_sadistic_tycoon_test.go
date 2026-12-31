package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestIronMongerPutsACounterOnEachVillainYouControlAsACreatureYouControlConnives checks "Whenever a creature you control connives, put a +1/+1 counter on each Villain
// you control.": on itself and on Kang, but not on the Bears, nor on the opponent's Villain.
func TestIronMongerPutsACounterOnEachVillainYouControlAsACreatureYouControlConnives(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "Kang, Temporal Tyrant"}, {Card: "Iron Monger, Sadistic Tycoon"}, {Card: "Grizzly Bears"}, {Card: "Prowler, Clawed Thief", Owner: 1, EnteredUnder: 1},
		},
	})

	mustAttackWithFirstAndResolve(t, g)

	for name, want := range map[string]int{"Kang, Temporal Tyrant": 1, "Iron Monger, Sadistic Tycoon": 1, "Grizzly Bears": 0} {
		if got := mustPermanentNamed(t, g, 0, name).Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
			t.Errorf("+1/+1 counters on %s = %d, want %d", name, got, want)
		}
	}
	if got := mustPermanentNamed(t, g, 1, "Prowler, Clawed Thief").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on the opponent's Prowler = %d, want 0", got)
	}
}

// TestIronMongerDoesntTriggerAsAnOpponentsCreatureConnives checks "a creature you control".
func TestIronMongerDoesntTriggerAsAnOpponentsCreatureConnives(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Library: engine.NewLibrary("Forest")}},
		Battlefield: []engine.Permanent{
			{Card: "Iron Monger, Sadistic Tycoon", Owner: 1, EnteredUnder: 1}, {Card: "Kang, Temporal Tyrant"},
		},
	})
	kang := g.Permanents(0)[0]
	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: kang, Defender: 1})
	mustResolveStack(t, g)

	if got := mustPermanentNamed(t, g, 1, "Iron Monger, Sadistic Tycoon").Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters on the opponent's Iron Monger = %d, want 0", got)
	}
}
