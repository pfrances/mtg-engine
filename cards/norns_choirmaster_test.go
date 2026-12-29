package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// choirStart is a start of a Commander game with Norn's Choirmaster and a Grizzly Bears with a +1/+1 counter on it, the players' commanders those given.
func choirStart(yours, theirs string, permanents ...engine.Permanent) engine.Start {
	bears := engine.Permanent{Card: "Grizzly Bears", Counters: model.CountersOf(model.CounterKindPlusOnePlusOne, 1)}
	return marshalStart(yours, theirs, append(permanents, engine.Permanent{Card: "Norn's Choirmaster"}, bears)...)
}

func wantBearsCounters(t *testing.T, g *engine.Game, want int) {
	t.Helper()

	if got := mustPermanentNamed(t, g, 0, "Grizzly Bears").Counters.Of(model.CounterKindPlusOnePlusOne); got != want {
		t.Errorf("Grizzly Bears has %d +1/+1 counters, want %d", got, want)
	}
}

// choirAttack has the creature attack player 1 and resolves what that triggers.
func choirAttack(t *testing.T, g *engine.Game, name string) {
	t.Helper()

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	mustDeclareAttackers(t, g, model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1})
	mustResolveStack(t, g)
}

// TestNornsChoirmasterProliferatesAsACommanderYouControlAttacks checks "Whenever a commander you control enters or attacks, proliferate.": not as another
// creature does.
func TestNornsChoirmasterProliferatesAsACommanderYouControlAttacks(t *testing.T) {
	t.Parallel()

	start := choirStart("Tobias Andrion", "Lyra Dawnbringer", engine.Permanent{Card: "Tobias Andrion"})
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, start)
	choirAttack(t, g, "Tobias Andrion")
	wantBearsCounters(t, g, 2)

	g = mustGameOfFormatAt(t, model.FormatCommander, nil, choirStart("Tobias Andrion", "Lyra Dawnbringer"))
	choirAttack(t, g, "Norn's Choirmaster")
	wantBearsCounters(t, g, 1)
}

// TestNornsChoirmasterProliferatesAsACommanderYouControlEnters checks "enters".
func TestNornsChoirmasterProliferatesAsACommanderYouControlEnters(t *testing.T) {
	t.Parallel()

	lands := permanentsNamed("Plains", "Island", "Island", "Island", "Plains", "Plains")
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, choirStart("Tobias Andrion", "Lyra Dawnbringer", lands...))

	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell() returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantBearsCounters(t, g, 2)
}

// TestNornsChoirmasterDoesNothingAsAnOpponentsCommanderEnters checks "you control".
func TestNornsChoirmasterDoesNothingAsAnOpponentsCommanderEnters(t *testing.T) {
	t.Parallel()

	s := choirStart("Lyra Dawnbringer", "Tobias Andrion")
	s.Active = 1
	for _, land := range []string{"Plains", "Island", "Island", "Island", "Plains"} {
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: land, Owner: 1, EnteredUnder: 1})
	}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

	if err := g.CastSpell(1, g.CommandZone(1)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantBearsCounters(t, g, 1)
}

// TestNornsChoirmasterDoesNothingForAnOpponentsCommander checks "you control".
func TestNornsChoirmasterDoesNothingForAnOpponentsCommander(t *testing.T) {
	t.Parallel()

	s := choirStart("Lyra Dawnbringer", "Tobias Andrion")
	s.Active = 1
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Tobias Andrion", Owner: 1, EnteredUnder: 1})
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

	mustPassTo(t, g, 3, model.StepDeclareAttackers)
	attacker := mustPermanentNamed(t, g, 1, "Tobias Andrion").ID
	if err := g.DeclareAttackers(1, []model.Attack{{Attacker: attacker, Defender: 0}}); err != nil {
		t.Fatalf("DeclareAttackers(1) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	wantBearsCounters(t, g, 1)
}

// TestNornsChoirmasterDoesNothingAsAnotherCreatureEnters checks "a commander".
func TestNornsChoirmasterDoesNothingAsAnotherCreatureEnters(t *testing.T) {
	t.Parallel()

	s := choirStart("Tobias Andrion", "Lyra Dawnbringer", permanentsNamed("Forest", "Forest")...)
	s.Players[0].Hand = []string{"Grizzly Bears"}
	g := mustGameOfFormatAt(t, model.FormatCommander, nil, s)

	mustCastAndResolve(t, g, "Grizzly Bears")

	wantBearsCounters(t, g, 1)
}
