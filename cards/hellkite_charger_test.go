package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestHellkiteChargerPaysToUntapTheAttackersForAnotherCombat checks "Whenever this creature attacks, you may pay {5}{R}{R}. If you do, untap all attacking
// creatures and after this phase, there is an additional combat phase.".
func TestHellkiteChargerPaysToUntapTheAttackersForAnotherCombat(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		chooser engine.Chooser
		tapped  []bool // Hellkite Charger, Hill Giant, and a tapped Grizzly Bears that doesn't attack
		combats int
	}{
		{name: "paid", tapped: []bool{false, false, true}, combats: 2},
		{name: "declined", chooser: decliner{declined: []model.Action{model.ActionPayMana}}, tapped: []bool{true, true, true}, combats: 1},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := permanentsNamed("Hellkite Charger", "Hill Giant")
			permanents = append(permanents, engine.Permanent{Card: "Grizzly Bears", Tapped: true})
			g := mustGameChoosingAt(t, tc.chooser, mainPhase(nil, append(permanents, lands("Mountain", 7)...)...))
			mustPassTo(t, g, g.Turn(), model.StepDeclareAttackers)
			mustDeclareAttackers(t, g, model.Attack{Attacker: g.Permanents(0)[0], Defender: 1}, model.Attack{Attacker: g.Permanents(0)[1], Defender: 1})

			mustResolveStack(t, g)

			tapped := []bool{
				mustPermanentNamed(t, g, 0, "Hellkite Charger").Tapped,
				mustPermanentNamed(t, g, 0, "Hill Giant").Tapped,
				mustPermanentNamed(t, g, 0, "Grizzly Bears").Tapped,
			}
			if !slices.Equal(tapped, tc.tapped) {
				t.Errorf("tapped = %v, want %v", tapped, tc.tapped)
			}
			if got := combatsFrom(t, g); got != tc.combats {
				t.Errorf("combat phases = %d, want %d", got, tc.combats)
			}
		})
	}
}

// combatsFrom plays the turn out, attacking no more, and returns how many combat phases it had, the one under way included.
func combatsFrom(t *testing.T, g *engine.Game) int {
	t.Helper()

	turn, combats, before := g.Turn(), 1, g.Step()
	for range 200 {
		if g.Turn() != turn {
			return combats
		}
		if step := g.Step(); step != before {
			if step == model.StepBeginningOfCombat {
				combats++
			}
			before = step
		}
		var err error
		switch q, _ := g.Question(); q.Kind {
		case engine.QuestionKindAttackers:
			err = g.DeclareAttackers(q.Player, nil)
		case engine.QuestionKindBlockers:
			err = g.DeclareBlockers(q.Player, nil)
		case engine.QuestionKindPriority, engine.QuestionKindChoice:
			mustPass(t, g, waitedOn(g))
		}
		if err != nil {
			t.Fatalf("declaring nothing: %v", err)
		}
	}
	t.Fatal("the turn didn't end")
	return 0
}
