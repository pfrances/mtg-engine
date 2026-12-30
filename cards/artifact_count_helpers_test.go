package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
)

// plates returns n Darksteel Plates of player 0, artifacts that make no mana.
func plates(n int) []engine.Permanent {
	return permanentsNamed(slices.Repeat([]string{"Darksteel Plate"}, n)...)
}

// assertAffinityForArtifacts checks that the card, whose cost is the colored mana the lands give and generic mana, is cast with that many artifacts of its caster
// and not with one fewer, an opponent's not counting.
func assertAffinityForArtifacts(t *testing.T, card string, generic int, lands ...string) {
	t.Helper()

	for _, test := range []struct {
		name          string
		yours, theirs int
		cast          bool
	}{
		{name: "enough artifacts", yours: generic, cast: true},
		{name: "one artifact too few", yours: generic - 1, cast: false},
		{name: "the last artifact an opponent's", yours: generic - 1, theirs: 1, cast: false},
	} {
		permanents := append(plates(test.yours), permanentsNamed(lands...)...)
		for range test.theirs {
			permanents = append(permanents, engine.Permanent{Card: "Darksteel Plate", Owner: 1, EnteredUnder: 1})
		}
		g := mustGameAt(t, mainPhase([]string{card}, permanents...))

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("%s: CastSpell(0, %s) returned error %v, want a cast spell: %t", test.name, card, err, test.cast)
		}
	}
}

// assertArtifactSpellsCostOneLess checks "Artifact spells you cast cost {1} less to cast." on the card: it takes {1} off an artifact spell alone, of its controller alone.
func assertArtifactSpellsCostOneLess(t *testing.T, card string) {
	t.Helper()

	for _, test := range []struct {
		name  string
		start engine.Start
		cast  bool
	}{
		{name: "an artifact spell", start: mainPhase([]string{"Hedron Archive"}, with(forests(3), card)...), cast: true},
		{name: "a spell that is no artifact", start: mainPhase([]string{"Hill Giant"}, with(permanentsNamed("Mountain", "Mountain", "Mountain"), card)...), cast: false},
	} {
		g := mustGameAt(t, test.start)

		err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{})

		if got := err == nil; got != test.cast {
			t.Errorf("%s: CastSpell() returned error %v, want a cast spell: %t", test.name, err, test.cast)
		}
	}

	s := opponentsTurn("Hedron Archive", []string{"Mountain", "Mountain", "Mountain"}, card)
	g := mustGameAt(t, s)
	if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err == nil {
		t.Error("an opponent cast Hedron Archive for {3}, want it to cost {4}")
	}
}

// assertOtherArtifactCreaturesYouControlGetPlusOnePlusOne checks "Other artifact creatures you control get +1/+1." on the card, whose own power and toughness
// stay the ones given.
func assertOtherArtifactCreaturesYouControlGetPlusOnePlusOne(t *testing.T, card string, own [2]int) {
	t.Helper()

	g := mustGameAt(t, mainPhase(nil, append(permanentsNamed(card, "Silver Myr", "Grizzly Bears"), engine.Permanent{Card: "Silver Myr", Owner: 1, EnteredUnder: 1})...))

	for name, want := range map[string][2]int{card: own, "Silver Myr": {2, 2}, "Grizzly Bears": {2, 2}} {
		if got := powerToughness(t, g, name); got != want {
			t.Errorf("%s is %v, want %v", name, got, want)
		}
	}
	theirs := mustObject(t, g, g.Permanents(1)[0])
	if got := [2]int{theirs.Power, theirs.Toughness}; got != [2]int{1, 1} {
		t.Errorf("an opponent's Silver Myr is %v, want [1 1]", got)
	}
}
