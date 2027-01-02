package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_34a_AFlashbackSpellIsExiledWhereverItWouldGo checks 702.34a: the replacement applies to every move but one to exile.
func TestRule702_34a_AFlashbackSpellIsExiledWhereverItWouldGo(t *testing.T) {
	t.Parallel()

	replaces := model.Flashback(model.Cost{}).Instead.Replaces()
	if len(replaces) != 1 {
		t.Fatalf("%d replacements, want 1", len(replaces))
	}
	for _, to := range []model.Zone{model.ZoneGraveyard, model.ZoneHand, model.ZoneLibrary} {
		move := model.ProposedZoneChange{Object: 1, From: model.ZoneStack, To: to}
		if !replaces[0].Applies(board{}, move) {
			t.Errorf("Applies() of a move to zone %v = false, want true", to)
		}
		if got := replaces[0].Modify(asking{}, move).To; got != model.ZoneExile {
			t.Errorf("a move to zone %v is made one to zone %v, want exile", to, got)
		}
	}
	if replaces[0].Applies(board{}, model.ProposedZoneChange{Object: 1, From: model.ZoneStack, To: model.ZoneExile}) {
		t.Error("Applies() of a move to exile = true, want false")
	}
}
