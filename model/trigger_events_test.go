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
