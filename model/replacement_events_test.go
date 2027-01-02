package model_test

import (
	"testing"

	"mtg-engine/model"
)

// mustReplacement returns the replacement of a zone change that a card's own static ability generates.
func mustReplacement(t *testing.T, ability model.Static) model.Replacement[model.ProposedZoneChange] {
	t.Helper()
	if len(ability.Effect.Replacements) != 1 {
		t.Fatalf("%d replacement effects, want 1", len(ability.Effect.Replacements))
	}
	r, ok := ability.Effect.Replacements[0].Effect.(model.Replacement[model.ProposedZoneChange])
	if !ok {
		t.Fatalf("replacement effect of %T, want one of a zone change", ability.Effect.Replacements[0].Effect)
	}
	return r
}

// TestRule614_1c_EntersTappedUnlessCountsForThePlayerItEntersUnder checks 614.1c: "unless you control two or more", "two or fewer" and "you have two or more
// opponents" are read for the player the land would enter under the control of, who may not be the player the view is of.
func TestRule614_1c_EntersTappedUnlessCountsForThePlayerItEntersUnder(t *testing.T) {
	t.Parallel()

	atLeast := model.EntersTappedUnlessYouControl("text", 2, model.ObjectFilter{})
	atMost := model.EntersTappedUnlessYouControlAtMost("text", 1, model.ObjectFilter{})
	opponents := model.EntersTappedUnlessOpponents("text", 2)
	for _, tt := range []struct {
		name       string
		ability    model.Static
		controller model.PlayerID
		players    []model.PlayerID
		want       bool
	}{
		{name: "has_two_permanents", ability: atLeast, controller: 1},
		{name: "has_one_permanent", ability: atLeast, controller: 0, want: true},
		{name: "has_at_most_one_permanent", ability: atMost, controller: 0},
		{name: "has_more_than_one_permanent", ability: atMost, controller: 1, want: true},
		{name: "has_two_opponents", ability: opponents, controller: 1, players: []model.PlayerID{0, 1, 2}},
		{name: "has_one_opponent", ability: opponents, controller: 1, players: []model.PlayerID{0, 1}, want: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := board{players: tt.players, objects: map[model.ObjectID]model.Object{2: {Controller: 0}, 3: {Controller: 1}, 4: {Controller: 1}}, permanents: []model.ObjectID{2, 3, 4}}
			move := model.ProposedZoneChange{Object: 1, To: model.ZoneBattlefield, Controller: tt.controller}
			if got := mustReplacement(t, tt.ability).Applies(view, move); got != tt.want {
				t.Errorf("Applies() = %t, want %t", got, tt.want)
			}
		})
	}
}
