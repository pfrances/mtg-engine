package cards_test

import (
	"testing"

	"mtg-engine/model"
)

const photon = "Photon, Mighty Marvel"

// TestPhotonKeepsTheManaOfItsCombatDamageUntilEndOfTurn checks "Flying" and "Whenever Photon deals combat damage to a player, add that much mana of any one
// color. Until end of turn, you don't lose this mana as steps and phases end.".
func TestPhotonKeepsTheManaOfItsCombatDamageUntilEndOfTurn(t *testing.T) {
	t.Parallel()

	g := mustGameChoosingAt(t, paintingWith(model.ColorGreen), mainPhase(nil, permanentsNamed(photon)...))
	if !mustPermanentNamed(t, g, 0, photon).Keywords.Has(model.KeywordFlying) {
		t.Errorf("%s doesn't have flying", photon)
	}

	mustAttackWith(t, g, []string{photon}, []model.PlayerID{1})
	mustPassTo(t, g, 3, model.StepEnd)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorGreen]; got != 2 {
		t.Errorf("Player(0).ManaPool[Green] at the end step = %d, want 2", got)
	}

	mustPassTo(t, g, 4, model.StepUpkeep)

	if got := mustPlayer(t, g, 0).ManaPool[model.ColorGreen]; got != 0 {
		t.Errorf("Player(0).ManaPool[Green] next turn = %d, want 0", got)
	}
}
