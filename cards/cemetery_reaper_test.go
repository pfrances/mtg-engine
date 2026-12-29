package cards_test

import (
	"slices"
	"testing"
)

// TestCemeteryReaperGivesOtherZombieCreaturesYouControlPlusOne checks "Other Zombie creatures you control get +1/+1.".
func TestCemeteryReaperGivesOtherZombieCreaturesYouControlPlusOne(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, with(theirs("Severed Legion"), "Cemetery Reaper", "Khenra Eternal", "Grizzly Bears")...))

	if got := ptOf(t, g, 0, "Khenra Eternal"); got != [2]int{3, 3} {
		t.Errorf("Khenra Eternal is %v, want [3 3]", got)
	}
	if got := ptOf(t, g, 0, "Cemetery Reaper"); got != [2]int{2, 2} {
		t.Errorf("Cemetery Reaper is %v, want [2 2]", got)
	}
	if got := ptOf(t, g, 0, "Grizzly Bears"); got != [2]int{2, 2} {
		t.Errorf("Grizzly Bears is %v, want [2 2]", got)
	}
	if got := ptOf(t, g, 1, "Severed Legion"); got != [2]int{2, 2} {
		t.Errorf("the opponent's Severed Legion is %v, want [2 2]", got)
	}
}

// TestCemeteryReaperExilesACreatureCardFromAGraveyardAndCreatesAZombie checks "{2}{B}, {T}: Exile target creature card from a graveyard. Create a 2/2 black
// Zombie creature token.".
func TestCemeteryReaperExilesACreatureCardFromAGraveyardAndCreatesAZombie(t *testing.T) {
	t.Parallel()

	s := mainPhase(nil, permanentsNamed("Cemetery Reaper", "Swamp", "Swamp", "Swamp")...)
	s.Players[1].Graveyard = []string{"Hill Giant", "Sol Ring"}
	g := mustGameAt(t, s)

	reaper := mustPermanentNamed(t, g, 0, "Cemetery Reaper").ID
	if err := g.ActivateAbility(0, reaper, 1, targetingObject(mustCardIn(t, g, 1, "Sol Ring"))); err == nil {
		t.Error("ActivateAbility(targeting Sol Ring, no creature card) returned no error, want one")
	}
	mustActivate(t, g, "Cemetery Reaper", 1, targetingObject(mustCardIn(t, g, 1, "Hill Giant")))
	mustResolveStack(t, g)

	if got := names(g, g.Exile()); !slices.Equal(got, []string{"Hill Giant"}) {
		t.Errorf("Exile() = %q, want Hill Giant", got)
	}
	if got := countNamed(g, 0, "Zombie Token"); got != 1 {
		t.Errorf("player 0 has %d Zombie tokens, want 1", got)
	}
}
