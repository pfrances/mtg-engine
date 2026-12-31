package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRequiredOtherTargetsAreRefused checks #491: "other" targets are refused where they could leave no legal choice, which the engine doesn't handle yet.
func TestRequiredOtherTargetsAreRefused(t *testing.T) {
	t.Parallel()

	ignore := func(model.Ctx, []model.Recipient, []model.Recipient) {}
	for _, tc := range []struct {
		name   string
		second model.Targets[model.Recipient]
		want   bool
	}{
		{name: "up to two", second: model.UpTo(2, model.AnyTarget()), want: true},
		{name: "one", second: model.AnyTarget()},
	} {
		effect := model.OnTwo(model.AnyTarget(), model.Other(tc.second), ignore)

		card := model.Instant(model.CopiableValues{Name: "Test Bolt", Types: model.NewTypeSet(model.CardTypeInstant), Abilities: []model.Ability{model.SpellAbility{Effect: effect}}})
		if err := card.Check(); (err == nil) != tc.want {
			t.Errorf("Check() of %s other targets = %v, want legal %t", tc.name, err, tc.want)
		}
	}
}
