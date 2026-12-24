package cards_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

func TestOwnTheDayUntapsWhatAttackedForLessAndAddsACombat(t *testing.T) {
	t.Parallel()

	s := battlefrontStart("Hill Giant")
	s.Players[0].Hand = []string{"Own the Day"}
	s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Grizzly Bears", Tapped: true})
	for range 4 { // two short of its mana cost
		s.Battlefield = append(s.Battlefield, engine.Permanent{Card: "Mountain"})
	}
	g := mustGameAt(t, s)
	mustAttackBoth(t, g)
	mustPassTo(t, g, 3, model.StepPostcombatMain)
	for _, id := range g.Permanents(0) {
		if g.Name(id) == "Mountain" {
			if err := g.TapForMana(0, id, engine.ManaChoice{}); err != nil {
				t.Fatalf("TapForMana(0, Mountain) returned unexpected error: %v", err)
			}
		}
	}
	mustCastFromHandAndResolve(t, g)

	for i, want := range []bool{false, false, true} {
		id := g.Permanents(0)[i]
		if got, ok := g.IsTapped(id); !ok || got != want {
			t.Errorf("%s tapped = %t, want %t", g.Name(id), got, want)
		}
	}
	mustPassTo(t, g, 3, model.StepBeginningOfCombat)
}
