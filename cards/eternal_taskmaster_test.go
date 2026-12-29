package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEternalTaskmasterEntersTapped checks "This creature enters tapped.".
func TestEternalTaskmasterEntersTapped(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, mainPhase([]string{"Eternal Taskmaster"}, swamps(2)...))

	mustCastAndResolve(t, g, "Eternal Taskmaster")

	if !mustPermanent(t, g, mustPermanentNamed(t, g, 0, "Eternal Taskmaster").ID).Tapped {
		t.Error("Eternal Taskmaster is untapped, want it tapped")
	}
}

// TestEternalTaskmasterPaysToReturnACreatureCardAsItAttacks checks "Whenever this creature attacks, you may pay {2}{B}. If you do, return target creature card
// from your graveyard to your hand.".
func TestEternalTaskmasterPaysToReturnACreatureCardAsItAttacks(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		lands     int
		graveyard string
		chooser   engine.Chooser
		hand      []string
	}{
		{"paid", 3, "Hill Giant", nil, []string{"Hill Giant"}},
		{"too little mana", 2, "Hill Giant", nil, nil},
		{"declined", 3, "Hill Giant", decliner{declined: []model.Action{model.ActionPayMana}}, nil},
		{"no creature card", 3, "Island", nil, nil},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := mainPhase(nil, with(swamps(tc.lands), "Eternal Taskmaster")...)
			s.Players[0].Graveyard = []string{tc.graveyard}
			g := mustGameChoosingAt(t, tc.chooser, s)

			mustAttackWithFirstAndResolve(t, g)

			if got := names(g, g.Hand(0)); !slices.Equal(got, tc.hand) {
				t.Errorf("Hand(0) = %q, want %q", got, tc.hand)
			}
		})
	}
}
