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

// TestRule506_5_ExaltedTriggersForACreatureOfYoursAttackingAlone checks 702.83a and 506.5: a creature attacks alone if no other creature is declared as an attacker.
func TestRule506_5_ExaltedTriggersForACreatureOfYoursAttackingAlone(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	view := board{objects: map[model.ObjectID]model.Object{
		2: {Types: creature, Controller: 0},
		3: {Types: creature, Controller: 0},
		4: {Types: creature, Controller: 1},
	}}
	for _, tt := range []struct {
		name      string
		attackers []model.ObjectID
		want      int
	}{
		{name: "alone", attackers: []model.ObjectID{2}, want: 1},
		{name: "with_another", attackers: []model.ObjectID{2, 3}},
		{name: "an_opponents_creature", attackers: []model.ObjectID{4}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var events []model.Event
			for _, id := range tt.attackers {
				events = append(events, model.AttackerDeclared{Attacker: id, Attacked: model.RecipientPlayer(1)})
			}
			if got := len(model.Exalted().Triggers(view, model.Batch{Events: events})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}
