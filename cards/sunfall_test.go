package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestSunfallExilesAllCreaturesAndIncubatesThatMany checks "Exile all creatures. Incubate X, where X is the number of creatures exiled this way.": the Incubator
// transforms into a Phyrexian with those counters (701.53).
func TestSunfallExilesAllCreaturesAndIncubatesThatMany(t *testing.T) {
	t.Parallel()

	battlefield := append(lands("Plains", 7), permanentsNamed("Grizzly Bears")...)
	battlefield = append(battlefield, engine.Permanent{Card: "Llanowar Elves", Token: true}, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1})
	g := mustGameAt(t, mainPhase([]string{"Sunfall"}, battlefield...))

	mustCastAndResolve(t, g, "Sunfall")

	if got := len(g.Permanents(1)); got != 0 {
		t.Errorf("player 1 controls %q, want nothing", names(g, g.Permanents(1)))
	}
	incubator := mustPermanentNamed(t, g, 0, "Incubator Token")
	if got := incubator.Counters.Of(model.CounterKindPlusOnePlusOne); got != 3 || incubator.Types.Has(model.CardTypeCreature) {
		t.Fatalf("the Incubator has %d counters, creature %t, want 3 and not a creature", got, incubator.Types.Has(model.CardTypeCreature))
	}

	mustActivateAndResolve(t, g, "Incubator Token", 0)

	phyrexian := mustPermanent(t, g, incubator.ID)
	if phyrexian.Name != "Phyrexian Token" || !phyrexian.Types.Has(model.CardTypeCreature) || phyrexian.Power != 3 || phyrexian.Toughness != 3 || !phyrexian.Transformed {
		t.Errorf("the Incubator transformed into %s %d/%d, transformed %t, want a transformed 3/3 Phyrexian Token", phyrexian.Name, phyrexian.Power, phyrexian.Toughness, phyrexian.Transformed)
	}
}

// TestSunfallIncubatesZeroWithoutCreatures checks that the Incubator is created with no counter.
func TestSunfallIncubatesZeroWithoutCreatures(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Sunfall"}, lands("Plains", 5)...))

	mustCastAndResolve(t, g, "Sunfall")

	if got := countNamed(g, 0, "Incubator Token"); got != 1 {
		t.Errorf("player 0 controls %q, want an Incubator", names(g, g.Permanents(0)))
	}
}
