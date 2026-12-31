package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const ironMan = "Iron Man, Armored Avenger"

// TestIronManPutsACounterOnTargetCreatureAsYouDraw checks "Flying" and "Whenever you draw a card, put a +1/+1 counter on target creature.".
func TestIronManPutsACounterOnTargetCreatureAsYouDraw(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, targeting{"Grizzly Bears"}, mainPhase([]string{"Opt"}, with(lands("Island", 1), ironMan, "Grizzly Bears")...))

	mustCastFromHandAndResolve(t, g)

	if got := powerToughness(t, g, "Grizzly Bears"); got != [2]int{3, 3} {
		t.Errorf("Grizzly Bears = %v, want [3 3]", got)
	}
	if !mustPermanentNamed(t, g, 0, ironMan).Keywords.Has(model.KeywordFlying) {
		t.Error("Iron Man doesn't fly")
	}
}

// TestIronManGivesOtherAttackingModifiedCreaturesFlying checks "Whenever Iron Man attacks, other attacking modified creatures gain flying until end of turn.".
func TestIronManGivesOtherAttackingModifiedCreaturesFlying(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase(nil, modifiedCreatures(ironMan)...))
	attackers := []string{ironMan, "Grizzly Bears", "Hill Giant", "Mother of Runes", "Elvish Mystic", "Merfolk of the Pearl Trident"}

	turnAttacking(t, g, attackers)

	for name, want := range map[string]bool{
		"Grizzly Bears": true, "Hill Giant": true, "Mother of Runes": true, "Elvish Mystic": false, "Merfolk of the Pearl Trident": false, "Typhoid Rats": false,
	} {
		if got := mustPermanentNamed(t, g, 0, name).Keywords.Has(model.KeywordFlying); got != want {
			t.Errorf("%s flies = %t, want %t", name, got, want)
		}
	}
}

// modifiedCreatures returns the permanents of the modification tests (700.9): the leader, then creatures of player 0 with a counter (Grizzly Bears), an Equipment
// (Hill Giant), an Aura of theirs (Mother of Runes), an Aura of an opponent's (Elvish Mystic), nothing (Merfolk of the Pearl Trident), and a counter but not attacking (Typhoid Rats).
func modifiedCreatures(leader string) []engine.Permanent {
	perms := permanentsNamed(leader, "Grizzly Bears", "Hill Giant", "Mother of Runes", "Elvish Mystic", "Merfolk of the Pearl Trident", "Typhoid Rats",
		"Lightning Greaves", "Fire Whip", "Holy Mantle")
	counter := model.Counters{}.With(model.CounterKindPlusOnePlusOne, 1)
	perms[1].Counters, perms[6].Counters = counter, counter
	perms[7].AttachedTo, perms[8].AttachedTo, perms[9].AttachedTo = 3, 4, 5
	perms[9].Owner, perms[9].EnteredUnder = 1, 1
	return perms
}

// turnAttacking has player 0 attack player 1 with the creatures, and resolves what that triggers.
func turnAttacking(t *testing.T, g *engine.Game, creatures []string) {
	t.Helper()

	mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
	attacks := make([]model.Attack, len(creatures))
	for i, name := range creatures {
		attacks[i] = model.Attack{Attacker: mustPermanentNamed(t, g, 0, name).ID, Defender: 1}
	}
	mustDeclareAttackers(t, g, attacks...)
	mustResolveStack(t, g)
}

// TestIronManIgnoresAnOpponentsDraw checks "Whenever you draw a card".
func TestIronManIgnoresAnOpponentsDraw(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, ironMan))

	mustOpponentCastAndResolve(t, g)

	if got := mustPermanentNamed(t, g, 0, ironMan).Counters.Of(model.CounterKindPlusOnePlusOne); got != 0 {
		t.Errorf("+1/+1 counters = %d, want 0", got)
	}
}
