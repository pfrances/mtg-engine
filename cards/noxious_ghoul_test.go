package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestNoxiousGhoulShrinksNonZombiesAsItOrAnotherZombieEnters checks "Whenever this creature or another Zombie enters, all non-Zombie creatures get -1/-1
// until end of turn.".
func TestNoxiousGhoulShrinksNonZombiesAsItOrAnotherZombieEnters(t *testing.T) {
	t.Parallel()

	lands := []string{"Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp", "Swamp"}
	g := mustGameAt(t, mainPhase([]string{"Noxious Ghoul", "Severed Legion"}, with(theirs("Hill Giant"), lands...)...))

	mustCastAndResolve(t, g, "Noxious Ghoul")

	if got := ptOf(t, g, 1, "Hill Giant"); got != [2]int{2, 2} {
		t.Fatalf("Hill Giant is %v as the Ghoul enters, want [2 2]", got)
	}
	if got := ptOf(t, g, 0, "Noxious Ghoul"); got != [2]int{3, 3} {
		t.Errorf("Noxious Ghoul is %v, want [3 3]", got)
	}

	mustCastAndResolve(t, g, "Severed Legion")

	if got := ptOf(t, g, 1, "Hill Giant"); got != [2]int{1, 1} {
		t.Errorf("Hill Giant is %v as another Zombie enters, want [1 1]", got)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := ptOf(t, g, 1, "Hill Giant"); got != [2]int{3, 3} {
		t.Errorf("Hill Giant is %v in the next turn, want [3 3]", got)
	}
}

// TestNoxiousGhoulSeesEveryZombieAndNoOtherCreatureEnter checks whose entry triggers it: a Zombie of an opponent's, not a creature that is no Zombie.
func TestNoxiousGhoulSeesEveryZombieAndNoOtherCreatureEnter(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		card string
		want [2]int
	}{
		{"Severed Legion", [2]int{2, 2}},
		{"Grizzly Bears", [2]int{3, 3}},
	} {
		s := mainPhase(nil, with([]engine.Permanent{{Card: "Hill Giant"}}, "Noxious Ghoul")...)
		s.Active = 1
		s.Players[1].Hand = []string{tc.card}
		s.Battlefield = append(s.Battlefield, theirs("Swamp", "Swamp", "Forest")...)
		g := mustGameAt(t, s)

		if err := g.CastSpell(1, g.Hand(1)[0], engine.CastChoices{}); err != nil {
			t.Fatalf("CastSpell(1, %s) returned unexpected error: %v", tc.card, err)
		}
		mustResolveStack(t, g)

		if got := ptOf(t, g, 0, "Hill Giant"); got != tc.want {
			t.Errorf("Hill Giant is %v after an opponent casts %s, want %v", got, tc.card, tc.want)
		}
	}
}

// TestNoxiousGhoulThatIsNoZombieShrinksNonZombiesAsItEnters checks "this creature": the Ghoul assimilated enters as a Borg and no Zombie, and shrinks itself too.
func TestNoxiousGhoulThatIsNoZombieShrinksNonZombiesAsItEnters(t *testing.T) {
	t.Parallel()

	g := assimilated(t, "Noxious Ghoul")

	if got := ptOf(t, g, 0, "Noxious Ghoul"); got != [2]int{3, 3} {
		t.Errorf("Noxious Ghoul is %v with its +1/+1 counter, want [3 3]", got)
	}
}
