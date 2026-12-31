package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const namor = "Namor, Atlantean King"

// TestNamorCreatesAMerfolkForANoncreatureSpell checks "Flying" and "Whenever you cast a noncreature spell, create a 1/1 blue Merfolk creature token.".
func TestNamorCreatesAMerfolkForANoncreatureSpell(t *testing.T) {
	t.Parallel()

	for spell, want := range map[string]int{"Opt": 1, "Grizzly Bears": 0} {
		g := mustGameAt(t, mainPhase([]string{spell}, with(lands("Island", 1), namor, "Forest", "Forest")...))
		mustCastFromHandAndResolve(t, g)

		if got := countNamed(g, 0, "Merfolk Token"); got != want {
			t.Errorf("Merfolk after %s = %d, want %d", spell, got, want)
		}
		if !mustPermanentNamed(t, g, 0, namor).Keywords.Has(model.KeywordFlying) {
			t.Error("Namor doesn't fly")
		}
	}
}

// TestNamorPumpsTheOthersAttackingAPlayerWithMoreLife checks "Whenever Namor attacks a player who has more life than you, other creatures you control attacking that
// player get +2/+0 until end of turn.".
func TestNamorPumpsTheOthersAttackingAPlayerWithMoreLife(t *testing.T) {
	t.Parallel()

	for life, want := range map[int]int{21: 4, 20: 2} {
		s := threePlayers(permanentsNamed(namor, "Grizzly Bears", "Hill Giant")...)
		s.Players[1].Life, s.Players[2].Life = life, 30
		g := mustGameAt(t, s)

		mustPassTo(t, g, 3, model.StepDeclareAttackers)
		mustDeclareAttackers(t, g,
			model.Attack{Attacker: mustPermanentNamed(t, g, 0, namor).ID, Defender: 1},
			model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Grizzly Bears").ID, Defender: 1},
			model.Attack{Attacker: mustPermanentNamed(t, g, 0, "Hill Giant").ID, Defender: 2})
		mustResolveStack(t, g)

		got := [3]int{powerToughness(t, g, namor)[0], powerToughness(t, g, "Grizzly Bears")[0], powerToughness(t, g, "Hill Giant")[0]}
		if got != [3]int{2, want, 3} {
			t.Errorf("at %d life: powers of Namor, the Bears and the Giant = %v, want [2 %d 3]", life, got, want)
		}
	}
}

// TestNamorIgnoresAnOpponentsNoncreatureSpell checks "you cast".
func TestNamorIgnoresAnOpponentsNoncreatureSpell(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, opponentsTurn("Opt", []string{"Island"}, namor))

	mustOpponentCastAndResolve(t, g)

	if got := countNamed(g, 0, "Merfolk Token"); got != 0 {
		t.Errorf("Merfolk = %d, want 0", got)
	}
}
