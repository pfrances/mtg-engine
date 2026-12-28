package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule118_3_ACostRemovingCountersOfAKindIsNotPaidWithCountersOfAnother checks 118.3: a player can't pay a cost without the resources to pay it fully,
// and charge counters are none to remove +1/+1 counters with.
func TestRule118_3_ACostRemovingCountersOfAKindIsNotPaidWithCountersOfAnother(t *testing.T) {
	t.Parallel()

	remover := model.Permanent(model.CopiableValues{
		Name: "Test Remover", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost:   model.Cost{RemoveCountersAmong: model.CountersAmongCost{N: 2, Kind: model.CounterKindPlusOnePlusOne, Filter: &model.ObjectFilter{Controller: model.You()}}},
			Effect: gainLife(1),
		}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, remover)}, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Test Remover"},
		engine.Permanent{Card: "Grizzly Bears", Counters: model.CountersOf(model.CounterKindCharge, 3)}))
	id, bears := g.Permanents(0)[0], g.Permanents(0)[1]

	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{}); err == nil {
		t.Errorf("ActivateAbility(0, Test Remover) with charge counters only returned no error, want one")
	}

	engine.PutCounters(g, bears, model.CounterKindPlusOnePlusOne, 2)
	if err := g.ActivateAbility(0, id, 0, engine.CastChoices{}); err != nil {
		t.Errorf("ActivateAbility(0, Test Remover) with two +1/+1 counters returned unexpected error: %v", err)
	}
}
