package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestMaturationChamberCreatesABorgForEachChargeCounterItGotFromArtifactSpells(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Sol Ring", "Sol Ring", "Grizzly Bears"}}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Maturation Chamber"}},
	}
	for range 6 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameAt(t, s)
	chamber := g.Permanents(0)[0]
	for range 3 {
		mustCastFromHandAndResolve(t, g)
	}

	o, _ := g.Object(chamber)
	if got, want := o.Counters.Of(model.CounterKindCharge), 2; got != want {
		t.Fatalf("charge counters on Maturation Chamber = %d, want %d: one for each Sol Ring, none for the Bears", got, want)
	}
	if err := g.ActivateAbility(0, chamber, 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, Maturation Chamber) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	got := names(g, g.Permanents(0))
	if want := []string{"Borg Token", "Borg Token"}; !slices.Equal(got[len(got)-2:], want) {
		t.Errorf("Permanents(0) = %q, want two Borg tokens last", got)
	}
}

func TestMaturationChamberActivatesOnlyAsASorcery(t *testing.T) {
	t.Parallel()

	s := engine.Start{
		Turn: 3, Step: model.StepUpkeep,
		Players:     []engine.PlayerStart{{Life: 20}, {Life: 20}},
		Battlefield: []engine.Permanent{{Card: "Maturation Chamber"}},
	}
	for range 4 {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Forest"})
	}
	g := mustGameAt(t, s)

	if err := g.ActivateAbility(0, g.Permanents(0)[0], 1, engine.CastChoices{}); err == nil {
		t.Errorf("ActivateAbility(0, Maturation Chamber) in the upkeep returned no error")
	}
}
