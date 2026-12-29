package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestUndeadWarchiefGivesZombieCreaturesYouControlPlusTwoPlusOne checks "Zombie creatures you control get +2/+1.", itself included.
func TestUndeadWarchiefGivesZombieCreaturesYouControlPlusTwoPlusOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Undead Warchief", "Khenra Eternal", "Grizzly Bears")...))

	for _, tc := range []struct {
		player model.PlayerID
		name   string
		pt     [2]int
	}{
		{0, "Undead Warchief", [2]int{3, 2}},
		{0, "Khenra Eternal", [2]int{4, 3}},
		{0, "Grizzly Bears", [2]int{2, 2}},
		{1, "Severed Legion", [2]int{2, 2}},
	} {
		if got := ptOf(t, g, tc.player, tc.name); got != tc.pt {
			t.Errorf("player %d's %s is %v, want %v", tc.player, tc.name, got, tc.pt)
		}
	}
}

// TestUndeadWarchiefMakesZombieSpellsYouCastCostOneLess checks "Zombie spells you cast cost {1} less to cast.".
func TestUndeadWarchiefMakesZombieSpellsYouCastCostOneLess(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		caster  model.PlayerID
		card    string
		generic int
	}{
		{0, "Severed Legion", 0},
		{0, "Grizzly Bears", 1},
		{1, "Severed Legion", 1},
	} {
		s := mainPhase(nil, permanentsNamed("Undead Warchief")...)
		s.Active = tc.caster
		s.Players[tc.caster].Hand = []string{tc.card}
		g := mustGameAt(t, s)

		total, err := g.CastCost(tc.caster, g.Hand(tc.caster)[0], engine.CastChoices{})
		if err != nil {
			t.Fatalf("CastCost(%d, %s) returned unexpected error: %v", tc.caster, tc.card, err)
		}
		if got := total.Cost.Mana.Generic; got != tc.generic {
			t.Errorf("player %d casts %s for %d generic mana, want %d", tc.caster, tc.card, got, tc.generic)
		}
	}
}
