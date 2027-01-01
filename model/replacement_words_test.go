package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule616_1_AProposedEventAffectsThePermanentItWouldHappenToOrThePlayer checks 616.1: the controller of the affected object, or the affected player, orders the effects,
// so an event on a permanent names it alone, and one on a player the player alone.
func TestRule616_1_AProposedEventAffectsThePermanentItWouldHappenToOrThePlayer(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		event interface {
			Affected() (model.ObjectID, model.PlayerID)
		}
		object model.ObjectID
		player model.PlayerID
	}{
		{name: "counters_on_a_permanent", event: model.ProposedCounters{Putter: 1, Object: 5, Player: 2}, object: 5},
		{name: "counters_on_a_player", event: model.ProposedCounters{Putter: 1, Player: 2}, player: 2},
		{name: "damage_to_a_permanent", event: model.ProposedDamage{Source: 9, To: model.RecipientObject(5), Amount: 1}, object: 5},
		{name: "damage_to_a_player", event: model.ProposedDamage{Source: 9, To: model.RecipientPlayer(2), Amount: 1}, player: 2},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if object, player := tc.event.Affected(); object != tc.object || player != tc.player {
				t.Errorf("Affected() = %d, %d, want %d, %d", object, player, tc.object, tc.player)
			}
		})
	}
}
