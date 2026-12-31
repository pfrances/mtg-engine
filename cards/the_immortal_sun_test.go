package cards_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestTheImmortalSunForbidsLoyaltyAbilities checks "Players can't activate planeswalkers' loyalty abilities.": its controller's too, and a creature's ability is activated all the same.
func TestTheImmortalSunForbidsLoyaltyAbilities(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest")}, {Life: 20}},
		Battlefield: []engine.Permanent{
			{Card: "The Immortal Sun"},
			{Card: "Teferi, Time Raveler", Counters: model.CountersOf(model.CounterKindLoyalty, 4)},
			{Card: "Llanowar Elves"},
		},
	})
	teferi := mustPermanentNamed(t, g, 0, "Teferi, Time Raveler").ID

	if err := g.ActivateAbility(0, teferi, 1, engine.CastChoices{}); !errors.Is(err, engine.ErrCantActivate) {
		t.Errorf("ActivateAbility(0, Teferi) = %v, want %v", err, engine.ErrCantActivate)
	}
	if err := g.TapForMana(0, mustPermanentNamed(t, g, 0, "Llanowar Elves").ID, engine.ManaChoice{}); err != nil {
		t.Errorf("activating Llanowar Elves' mana ability returned unexpected error: %v", err)
	}
}

// TestTheImmortalSunDrawsReducesAndPumps checks "At the beginning of your draw step, draw an additional card. / Spells you cast cost {1} less to cast. / Creatures you control get +1/+1.".
func TestTheImmortalSunDrawsReducesAndPumps(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20, Library: engine.NewLibrary("Forest", "Forest"), Hand: []string{"Grizzly Bears"}}, {Life: 20}},
		Battlefield: append(permanentsNamed("Forest"), engine.Permanent{Card: "The Immortal Sun"}),
	})

	mustPassTo(t, g, 3, model.StepDraw)
	mustResolveStack(t, g)
	if got := len(g.Hand(0)); got != 3 {
		t.Errorf("after the draw step, len(Hand(0)) = %d, want 3", got)
	}

	mustPassTo(t, g, 3, model.StepPrecombatMain)
	mustCast(t, g, "Grizzly Bears")
	mustResolveStack(t, g)

	if bears := mustPermanentNamed(t, g, 0, "Grizzly Bears"); bears.Power != 3 || bears.Toughness != 3 {
		t.Errorf("Grizzly Bears is %d/%d, want 3/3", bears.Power, bears.Toughness)
	}
}

// TestTheImmortalSunReducesAndPumpsOnlyYours checks "Spells you cast" and "Creatures you control": an opponent's creature isn't pumped, and their spell costs no less.
func TestTheImmortalSunReducesAndPumpsOnlyYours(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 3, Active: 1, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20}, {Life: 20, Hand: []string{"Grizzly Bears"}}},
		Battlefield: []engine.Permanent{
			{Card: "The Immortal Sun"},
			{Card: "Forest", Owner: 1, EnteredUnder: 1},
			{Card: "Serra Angel", Owner: 1, EnteredUnder: 1},
		},
	})

	if got := mustPermanentNamed(t, g, 1, "Serra Angel").Power; got != 4 {
		t.Errorf("the opponent's Serra Angel power = %d, want 4", got)
	}
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Errorf("CastSpell(1, Grizzly Bears) with one Forest returned no error, want one")
	}
}
