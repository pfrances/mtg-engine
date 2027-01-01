package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule400_1_EachPlayerHasTheirOwnLibraryHandAndGraveyard checks 400.1: the other zones are shared by all players.
func TestRule400_1_EachPlayerHasTheirOwnLibraryHandAndGraveyard(t *testing.T) {
	t.Parallel()

	tests := []struct {
		zone   model.Zone
		shared bool
	}{
		{zone: model.ZoneLibrary},
		{zone: model.ZoneHand},
		{zone: model.ZoneGraveyard},
		{zone: model.ZoneBattlefield, shared: true},
		{zone: model.ZoneStack, shared: true},
		{zone: model.ZoneExile, shared: true},
		{zone: model.ZoneCommand, shared: true},
	}
	for _, tc := range tests {
		if got := tc.zone.IsShared(); got != tc.shared {
			t.Errorf("Zone(%d).IsShared() = %t, want %t", tc.zone, got, tc.shared)
		}
	}
}

// TestRule400_2_OnlyTheLibraryAndTheHandAreHidden checks 400.2.
func TestRule400_2_OnlyTheLibraryAndTheHandAreHidden(t *testing.T) {
	t.Parallel()

	tests := []struct {
		zone   model.Zone
		hidden bool
	}{
		{zone: model.ZoneLibrary, hidden: true},
		{zone: model.ZoneHand, hidden: true},
		{zone: model.ZoneGraveyard},
		{zone: model.ZoneBattlefield},
		{zone: model.ZoneStack},
		{zone: model.ZoneExile},
		{zone: model.ZoneCommand},
	}
	for _, tc := range tests {
		if got := tc.zone.IsHidden(); got != tc.hidden {
			t.Errorf("Zone(%d).IsHidden() = %t, want %t", tc.zone, got, tc.hidden)
		}
	}
}
