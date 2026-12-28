package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule502_3_AnEffectUntapsPermanentsInEachOtherPlayersUntapStep checks 502.3: an effect may have permanents untap during another player's untap step,
// with those of the active player.
func TestRule502_3_AnEffectUntapsPermanentsInEachOtherPlayersUntapStep(t *testing.T) {
	t.Parallel()

	clock := model.Permanent(model.CopiableValues{
		Name: "Test Clock", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}},
			Mod:   model.UntapsInOtherUntapSteps{},
		}}}}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, clock)}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Test Clock", Tapped: true},
		engine.Permanent{Card: "Grizzly Bears", Tapped: true}))
	artifact, bears := g.Permanents(0)[0], g.Permanents(0)[1]

	mustPassUntil(t, g, 4, model.StepUpkeep) // player 1's untap step

	if isTapped(g, artifact) {
		t.Errorf("Tapped(Test Clock) = true in the other player's turn, want false")
	}
	if !isTapped(g, bears) {
		t.Errorf("Tapped(Grizzly Bears) = false in the other player's turn, want true: no effect untaps it then")
	}
}
