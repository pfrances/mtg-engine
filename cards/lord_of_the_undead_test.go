package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestLordOfTheUndeadGivesOtherZombieCreaturesPlusOne checks "Other Zombie creatures get +1/+1.", whoever controls them.
func TestLordOfTheUndeadGivesOtherZombieCreaturesPlusOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Lord of the Undead", "Khenra Eternal", "Grizzly Bears")...))

	for _, tc := range []struct {
		player model.PlayerID
		name   string
		pt     [2]int
	}{
		{0, "Khenra Eternal", [2]int{3, 3}},
		{0, "Lord of the Undead", [2]int{2, 2}},
		{0, "Grizzly Bears", [2]int{2, 2}},
		{1, "Severed Legion", [2]int{3, 3}},
	} {
		if got := ptOf(t, g, tc.player, tc.name); got != tc.pt {
			t.Errorf("player %d's %s is %v, want %v", tc.player, tc.name, got, tc.pt)
		}
	}
}

// TestLordOfTheUndeadReturnsAZombieCardFromYourGraveyard checks "{1}{B}, {T}: Return target Zombie card from your graveyard to your hand.".
func TestLordOfTheUndeadReturnsAZombieCardFromYourGraveyard(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Lord of the Undead", "Swamp", "Swamp")...)
	s.Players[0].Graveyard = []string{"Severed Legion", "Grizzly Bears"}
	s.Players[1].Graveyard = []string{"Khenra Eternal"}
	g := mustGameAt(t, s)
	lord := mustPermanentNamed(t, g, 0, "Lord of the Undead").ID

	targets := g.ActivationOptions(0, lord, listedAbility(t, g, lord, 0), engine.CastChoices{}).Modes[0].Targets[0].Candidates
	if len(targets) != 1 || targets[0].Object != mustCardIn(t, g, 0, "Severed Legion") {
		t.Fatalf("the ability can target %v, want your Severed Legion alone", targets)
	}
	mustActivate(t, g, "Lord of the Undead", 1, targetingObject(targets[0].Object))
	mustResolveStack(t, g)

	if got := names(g, g.Hand(0)); !slices.Equal(got, []string{"Severed Legion"}) {
		t.Errorf("Hand(0) = %q, want Severed Legion", got)
	}
	if got := mustObject(t, g, g.Hand(0)[0]).Zone; got != model.ZoneHand {
		t.Errorf("Severed Legion's zone = %v, want the hand", got)
	}
}
