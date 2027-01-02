package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_105a_DethroneSeesThePlayerWithTheMostLife checks 702.105a: dethrone triggers as its creature attacks a player no other has more life than, a player who
// left the game not counted (800.4), and never on a planeswalker.
func TestRule702_105a_DethroneSeesThePlayerWithTheMostLife(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		players  []model.PlayerID
		life     map[model.PlayerID]int
		attacked model.Recipient
		want     int
	}{
		{name: "tied_for_most", players: []model.PlayerID{0, 1, 2}, life: map[model.PlayerID]int{0: 20, 1: 30, 2: 30}, attacked: model.RecipientPlayer(1), want: 1},
		{name: "less_than_another", players: []model.PlayerID{0, 1, 2}, life: map[model.PlayerID]int{0: 20, 1: 25, 2: 30}, attacked: model.RecipientPlayer(1)},
		{name: "less_than_one_who_left", players: []model.PlayerID{0, 1}, life: map[model.PlayerID]int{0: 20, 1: 25, 2: 30}, attacked: model.RecipientPlayer(1), want: 1},
		{name: "a_planeswalker", players: []model.PlayerID{0, 1}, life: map[model.PlayerID]int{0: 20, 1: 30}, attacked: model.RecipientObject(5)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := board{players: tt.players, life: tt.life}
			attack := model.AttackerDeclared{Attacker: 1, Attacked: tt.attacked}
			if got := len(model.Dethrone().Triggers(view, model.Batch{Events: []model.Event{attack}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}
