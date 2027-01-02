package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_35a_MadnessExilesADiscardAndTriggersForThatExileAlone checks 702.35a: "if a player would discard this card, that player discards it, but exiles it",
// and "when this card is exiled this way".
func TestRule702_35a_MadnessExilesADiscardAndTriggersForThatExileAlone(t *testing.T) {
	t.Parallel()

	abilities := model.Madness(model.Cost{}, 1)
	static, isStatic := abilities[0].(model.Static)
	trigger, isTrigger := abilities[1].(model.TriggeredAbility)
	if !isStatic || !isTrigger {
		t.Fatalf("abilities of %T and %T, want a static one and a triggered one", abilities[0], abilities[1])
	}
	r := mustReplacement(t, static)
	discard := model.ProposedZoneChange{Object: 1, From: model.ZoneHand, To: model.ZoneGraveyard, Discard: model.DiscardCauseCost}
	if !r.Applies(board{}, discard) {
		t.Error("Applies() of a discard = false, want true")
	}
	if r.Applies(board{}, model.ProposedZoneChange{Object: 1, From: model.ZoneHand, To: model.ZoneGraveyard}) {
		t.Error("Applies() of a move that is no discard = true, want false")
	}
	exiled := r.Modify(asking{}, discard)
	if exiled.To != model.ZoneExile || !exiled.ExiledThisWay {
		t.Errorf("To = %v, ExiledThisWay = %t, want exile and true", exiled.To, exiled.ExiledThisWay)
	}
	for _, tt := range []struct {
		name  string
		event model.Discarded
		want  int
	}{
		{name: "exiled_this_way", event: model.Discarded{Object: 1, To: model.ZoneExile, ExiledThisWay: true}, want: 1},
		{name: "exiled_another_way", event: model.Discarded{Object: 1, To: model.ZoneExile}},
		{name: "another_card", event: model.Discarded{Object: 2, To: model.ZoneExile, ExiledThisWay: true}},
	} {
		if got := len(trigger.Triggers(board{}, model.Batch{Events: []model.Event{tt.event}})); got != tt.want {
			t.Errorf("%s: triggered %d times, want %d", tt.name, got, tt.want)
		}
	}
}
