package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule603_6a_OnlyAMoveToTheBattlefieldIsEntering checks 603.6a: "enters" is a zone change whose destination is the battlefield.
func TestRule603_6a_OnlyAMoveToTheBattlefieldIsEntering(t *testing.T) {
	t.Parallel()

	ability := model.Whenever(model.Enters(model.This()), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name string
		to   model.Zone
		want int
	}{
		{name: "onto_the_battlefield", to: model.ZoneBattlefield, want: 1},
		{name: "into_a_graveyard", to: model.ZoneGraveyard},
		{name: "into_exile", to: model.ZoneExile},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			entered := model.EnteredZone{Object: 1, From: model.ZoneHand, To: tt.to}
			if got := len(ability.Triggers(view, model.Batch{Events: []model.Event{entered}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule700_4_OnlyAPermanentPutIntoAGraveyardDies checks 700.4 and 603.6c: a permanent that dies went from the battlefield to a graveyard, and one that leaves the
// battlefield went from it anywhere.
func TestRule700_4_OnlyAPermanentPutIntoAGraveyardDies(t *testing.T) {
	t.Parallel()

	dies := model.Whenever(model.Dies(model.This()), model.Do(nothing))
	leaves := model.Whenever(model.LeavesTheBattlefield(model.This()), model.Do(nothing))
	view := board{}
	for _, tt := range []struct {
		name         string
		from, to     model.Zone
		dies, leaves int
	}{
		{name: "battlefield_to_graveyard", from: model.ZoneBattlefield, to: model.ZoneGraveyard, dies: 1, leaves: 1},
		{name: "battlefield_to_exile", from: model.ZoneBattlefield, to: model.ZoneExile, leaves: 1},
		{name: "hand_to_graveyard", from: model.ZoneHand, to: model.ZoneGraveyard},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			events := model.Batch{Events: []model.Event{model.LeftZone{Object: 1, From: tt.from, To: tt.to}}}
			if got := len(dies.Triggers(view, events)); got != tt.dies {
				t.Errorf("dies triggered %d times, want %d", got, tt.dies)
			}
			if got := len(leaves.Triggers(view, events)); got != tt.leaves {
				t.Errorf("leaves the battlefield triggered %d times, want %d", got, tt.leaves)
			}
		})
	}
}
