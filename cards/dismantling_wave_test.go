package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// waveStart is a start of three players in which player 0 holds Dismantling Wave with eight Plains, and each player has artifacts and enchantments.
func waveStart() engine.Start {
	s := threePlayers(permanentsNamed("Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Plains", "Mind Stone", "Monologue Tax", "Grizzly Bears")...)
	s.Players[0].Hand = []string{"Dismantling Wave"}
	s.Battlefield = append(s.Battlefield, theirs("Grizzly Bears")...)
	for p := model.PlayerID(1); p <= 2; p++ {
		for _, name := range []string{"Mind Stone", "Monologue Tax"} {
			s.Battlefield = append(s.Battlefield, engine.Permanent{Card: name, Owner: p, EnteredUnder: p})
		}
	}
	return s
}

// TestDismantlingWaveDestroysOnePermanentOfEachOpponent checks "For each opponent, destroy up to one target artifact or enchantment that player controls.".
func TestDismantlingWaveDestroysOnePermanentOfEachOpponent(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, waveStart())
	target := func(p model.PlayerID, name string) model.Target {
		return model.Target{Object: mustPermanentNamed(t, g, p, name).ID, Player: p} // of the opponent it is that of
	}
	cast := func(targets ...model.Target) error {
		return g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{Targets: [][]model.Target{targets}})
	}

	for name, illegal := range map[string][]model.Target{
		"your own artifact":      {target(0, "Mind Stone")},
		"two of one opponent's":  {target(1, "Mind Stone"), target(1, "Monologue Tax")},
		"an opponent's creature": {target(1, "Grizzly Bears")},
	} {
		if err := cast(illegal...); err == nil {
			t.Fatalf("CastSpell targeting %s returned no error", name)
		}
	}
	if err := cast(target(1, "Mind Stone"), target(2, "Monologue Tax")); err != nil {
		t.Fatalf("CastSpell(0, Dismantling Wave) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for p, want := range []int{2, 1, 1} {
		p := model.PlayerID(p)
		if got := countNamed(g, p, "Mind Stone") + countNamed(g, p, "Monologue Tax"); got != want {
			t.Errorf("player %d's artifacts and enchantments = %d, want %d", p, got, want)
		}
	}
}

// TestDismantlingWaveCycledDestroysAllArtifactsAndEnchantments checks "Cycling {6}{W}{W}" and "When you cycle this card, destroy all artifacts and
// enchantments.".
func TestDismantlingWaveCycledDestroysAllArtifactsAndEnchantments(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, waveStart())

	if err := g.ActivateAbility(0, g.Hand(0)[0], 1, engine.CastChoices{}); err != nil {
		t.Fatalf("ActivateAbility(0, cycling) returned unexpected error: %v", err)
	}
	mustResolveStack(t, g)

	for p := range model.PlayerID(3) {
		if got := countNamed(g, p, "Mind Stone") + countNamed(g, p, "Monologue Tax"); got != 0 {
			t.Errorf("player %d's artifacts and enchantments = %d, want 0", p, got)
		}
	}
	if got := [3]int{countNamed(g, 0, "Grizzly Bears"), len(g.Hand(0)), countNamed(g, 0, "Plains")}; got != [3]int{1, 1, 8} {
		t.Errorf("your Bears, hand and Plains = %v, want [1 1 8]", got)
	}
}
