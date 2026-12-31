package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const storm = "Storm, Queen of Wakanda"

// TestStormLiftsAnotherAttacker checks "Flying" and "Whenever Storm attacks, until end of turn, another target attacking creature gains flying and gets +X/+0, where X
// is Storm's power.".
func TestStormLiftsAnotherAttacker(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, permanentsNamed(storm, "Grizzly Bears", "Hill Giant")...))

	mustAttackWith(t, g, []string{storm, "Grizzly Bears"}, []model.PlayerID{1, 1})
	mustResolveStack(t, g)

	if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{6, 2}; got != want {
		t.Errorf("Grizzly Bears is %v, want %v", got, want)
	}
	if !mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordFlying) || !mustPermanentNamed(t, g, 0, storm).Keywords.Has(model.KeywordFlying) {
		t.Error("Grizzly Bears and Storm don't both fly")
	}
	if got, want := powerToughness(t, g, "Hill Giant"), [2]int{3, 3}; got != want {
		t.Errorf("Hill Giant, which doesn't attack, is %v, want %v", got, want)
	}
	mustPassTo(t, g, 4, model.StepUpkeep)
	if got, want := powerToughness(t, g, "Grizzly Bears"), [2]int{2, 2}; got != want || mustPermanentNamed(t, g, 0, "Grizzly Bears").Keywords.Has(model.KeywordFlying) {
		t.Errorf("Grizzly Bears on the next turn is %v, want %v without flying", got, want)
	}
}

// TestStormStrikesTheFlyersThatAttackYou checks "Whenever a creature with flying attacks you, Storm deals damage equal to her power to that creature.".
func TestStormStrikesTheFlyersThatAttackYou(t *testing.T) {
	t.Parallel()

	s := threePlayers(with(append(theirs("Steel Hellkite", "Grizzly Bears"), engine.Permanent{Card: "Serra Angel", Owner: 1, EnteredUnder: 1}), storm)...)
	pumped := &s.Battlefield[0]                                            // Storm
	pumped.Counters = model.CountersOf(model.CounterKindPlusOnePlusOne, 1) // 5 damage, so "her power" is read
	s.Active = 1
	g := mustGameAt(t, s)
	mustPassTo(t, g, 3, model.StepDeclareAttackers)

	theirs := g.Permanents(1) // the Hellkite and the Bears, then the Angel
	mustDeclareAttackersOf(t, g, 1,
		model.Attack{Attacker: theirs[0], Defender: 0},
		model.Attack{Attacker: theirs[1], Defender: 0},
		model.Attack{Attacker: theirs[2], Defender: 2})
	mustResolveStack(t, g)

	if got := names(g, g.Graveyard(1)); len(got) != 1 || got[0] != "Steel Hellkite" {
		t.Errorf("Graveyard(1) = %q, want the flyer that attacked you", got)
	}
	mustPermanentNamed(t, g, 1, "Grizzly Bears")
	mustPermanentNamed(t, g, 1, "Serra Angel")
}
