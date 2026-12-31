package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestPromiseOfLoyaltyKeepsOneCreatureOfEachPlayerWithAVowCounter checks "Each player puts a vow counter on a creature they control and sacrifices the rest. Each of those
// creatures can't attack you or planeswalkers you control for as long as it has a vow counter on it." (101.4, 508.1c, 611.2b).
func TestPromiseOfLoyaltyKeepsOneCreatureOfEachPlayerWithAVowCounter(t *testing.T) {
	t.Parallel()

	battlefield := permanentsNamed("Grizzly Bears", "Hill Giant", "Plains", "Plains", "Plains", "Plains", "Plains")
	for _, name := range []string{"Serra Angel", "Grizzly Bears"} {
		battlefield = append(battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Promise of Loyalty"}},
		{Life: 20, Library: engine.NewLibrary("Plains")},
		{Life: 20},
	}})

	mustCastFromHandAndResolve(t, g)

	var vowed []string
	for _, p := range []model.PlayerID{0, 1} {
		for _, id := range g.Permanents(p) {
			if o, _ := g.Object(id); o.Types.Has(model.CardTypeCreature) {
				vowed = append(vowed, o.Name)
				if got := mustObject(t, g, id).Counters.Of(model.CounterKindVow); got != 1 {
					t.Errorf("Object(%s).Counters.Of(CounterKindVow) = %d, want 1", o.Name, got)
				}
			}
		}
	}
	if want := []string{"Grizzly Bears", "Serra Angel"}; !slices.Equal(vowed, want) {
		t.Fatalf("creatures left = %v, want %v", vowed, want)
	}

	mustPassTo(t, g, 4, model.StepDeclareAttackers)
	angel := mustPermanentNamed(t, g, 1, "Serra Angel").ID
	if want := []model.Attack{{Attacker: angel, Defender: 2}}; !slices.Equal(g.AttackOptions(1), want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v: Serra Angel can't attack player 0", g.AttackOptions(1), want)
	}
}

// TestPromiseOfLoyaltyLetsACreatureAttackYouOnceItsVowCounterIsRemoved checks "for as long as it has a vow counter on it" (611.2b): Heartless Act removes the counter.
func TestPromiseOfLoyaltyLetsACreatureAttackYouOnceItsVowCounterIsRemoved(t *testing.T) {
	t.Parallel()

	battlefield := permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Swamp")
	battlefield = append(battlefield, engine.Permanent{Card: "Serra Angel", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Promise of Loyalty", "Heartless Act"}},
		{Life: 20, Library: engine.NewLibrary("Plains")},
	}})
	mustCastFromHandAndResolve(t, g)
	angel := mustPermanentNamed(t, g, 1, "Serra Angel").ID

	removeCounters := engine.CastChoices{Modes: []int{1}, Targets: [][]model.Target{{model.TargetObject(angel)}}}
	if err := g.CastSpell(0, g.Hand(0)[0], removeCounters); err != nil {
		t.Fatalf("CastSpell(0, Heartless Act) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)
	mustPassTo(t, g, 4, model.StepDeclareAttackers)

	if want := []model.Attack{{Attacker: angel, Defender: 0}}; !slices.Equal(g.AttackOptions(1), want) {
		t.Errorf("AttackOptions(1) = %+v, want %+v", g.AttackOptions(1), want)
	}
}

// TestPromiseOfLoyaltyHasEachPlayerPutTheirOwnVowCounter checks "Each player puts a vow counter" (122.6a): player 1's Vorinclex doubles the counter they put
// and halves to none the one player 0 puts.
func TestPromiseOfLoyaltyHasEachPlayerPutTheirOwnVowCounter(t *testing.T) {
	t.Parallel()

	battlefield := permanentsNamed("Grizzly Bears", "Plains", "Plains", "Plains", "Plains", "Plains")
	battlefield = append(battlefield, engine.Permanent{Card: "Vorinclex, Monstrous Raider", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, engine.Start{Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield, Players: []engine.PlayerStart{
		{Life: 20, Hand: []string{"Promise of Loyalty"}},
		{Life: 20},
	}})

	mustCastFromHandAndResolve(t, g)

	for p, want := range []int{0, 2} {
		name := []string{"Grizzly Bears", "Vorinclex, Monstrous Raider"}[p]
		if got := mustObject(t, g, mustPermanentNamed(t, g, model.PlayerID(p), name).ID).Counters.Of(model.CounterKindVow); got != want {
			t.Errorf("Object(%s).Counters.Of(CounterKindVow) = %d, want %d", name, got, want)
		}
	}
}
