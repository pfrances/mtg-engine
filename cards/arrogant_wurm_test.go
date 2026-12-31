package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestArrogantWurmDiscardedForHandSizeIsCastForItsMadnessCost checks 702.35a, 514.1: discarded in its controller's cleanup step, Arrogant Wurm is cast for
// {2}{G} and enters as the 4/4 with trample.
func TestArrogantWurmDiscardedForHandSizeIsCastForItsMadnessCost(t *testing.T) {
	t.Parallel()

	g := mustGameAt(t, engine.Start{
		Turn: 2, Step: model.StepEnd,
		Players: []engine.PlayerStart{
			{Life: 20, Hand: []string{"Arrogant Wurm", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest", "Forest"}, Library: engine.NewLibrary("Forest")},
			{Life: 20, Library: engine.NewLibrary("Forest")},
		},
		Battlefield: []engine.Permanent{{Card: "Forest"}, {Card: "Forest"}, {Card: "Forest"}},
	})

	mustPassTo(t, g, 3, model.StepUpkeep)

	got := g.Permanents(0)
	i := slices.IndexFunc(got, func(id model.ObjectID) bool { return mustObject(t, g, id).Name == "Arrogant Wurm" })
	if i < 0 {
		t.Fatalf("Permanents(0) = %q, want Arrogant Wurm among them", names(g, got))
	}
	if o, _ := g.Object(got[i]); mustObject(t, g, got[i]).Power != 4 || mustObject(t, g, got[i]).Toughness != 4 || !o.Keywords.Has(model.KeywordTrample) {
		t.Errorf("Arrogant Wurm = %d/%d with trample %v, want a 4/4 with trample", mustObject(t, g, got[i]).Power, mustObject(t, g, got[i]).Toughness, o.Keywords.Has(model.KeywordTrample))
	}
}
