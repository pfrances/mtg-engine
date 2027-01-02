package cards_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// vandalblastGame is a game in which player 0 has Vandalblast, five Mountains and Sol Ring, and player 1 Mind Stone, Darksteel Myr and,
// if hexproof, Padeem, Consul of Innovation, which gives their artifacts hexproof.
func vandalblastGame(t *testing.T, hexproof bool) *engine.Game {
	t.Helper()

	s := engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players:     []engine.PlayerStart{{Life: 20, Hand: []string{"Vandalblast"}}, {Life: 20}},
		Battlefield: permanentsNamed("Mountain", "Mountain", "Mountain", "Mountain", "Mountain", "Sol Ring"),
	}
	theirs := []string{"Mind Stone", "Darksteel Myr"}
	if hexproof {
		theirs = append(theirs, "Padeem, Consul of Innovation")
	}
	for _, name := range theirs {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: 1, EnteredUnder: 1})
	}
	return mustGameAt(t, s)
}

// TestVandalblastDestroysTargetArtifactYouDontControl checks "Destroy target artifact you don't control.".
func TestVandalblastDestroysTargetArtifactYouDontControl(t *testing.T) {
	t.Parallel()

	g := vandalblastGame(t, false)
	target := func(p model.PlayerID, name string) engine.CastChoices {
		return engine.CastChoices{Targets: [][]model.Target{{model.TargetObject(mustPermanentNamed(t, g, p, name).ID)}}}
	}
	if err := g.CastSpell(0, g.Hand(0)[0], target(0, "Sol Ring")); err == nil {
		t.Fatal("CastSpell() targeting your own artifact returned no error")
	}
	if err := g.CastSpell(0, g.Hand(0)[0], target(1, "Mind Stone")); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Mind Stone"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q", got, want)
	}
}

// TestVandalblastOverloadedDestroysEachArtifactYouDontControl checks "Overload {4}{R}" (702.96): "target" reads "each", so it destroys every artifact its
// controller doesn't control, hexproof ones too, as it targets none (702.96b).
func TestVandalblastOverloadedDestroysEachArtifactYouDontControl(t *testing.T) {
	t.Parallel()

	g := vandalblastGame(t, true)
	overload := engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindOverload}}
	if err := g.CastSpell(0, g.Hand(0)[0], overload); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	if got, want := names(g, g.Graveyard(1)), []string{"Mind Stone"}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(1) = %q, want %q: Darksteel Myr is indestructible", got, want)
	}
	mustPermanentNamed(t, g, 0, "Sol Ring")
}

// TestVandalblastTargetsOnlyAnArtifact checks "target artifact".
func TestVandalblastTargetsOnlyAnArtifact(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Vandalblast"}, engine.Permanent{Card: "Mountain"}, engine.Permanent{Card: "Hill Giant", Owner: 1, EnteredUnder: 1}))
	giant := model.TargetObject(mustPermanentNamed(t, g, 1, "Hill Giant").ID)

	if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{{giant}}}); err == nil {
		t.Error("CastSpell() targeting a creature returned no error")
	}
}

// TestVandalblastOverloadCostsFiveMana checks "{4}{R}": four Mountains don't pay it.
func TestVandalblastOverloadCostsFiveMana(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Vandalblast"}, lands("Mountain", 4)...))
	overload := engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindOverload}}

	if err := g.CastSpell(0, g.Hand(0)[0], overload); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("CastSpell() error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}
