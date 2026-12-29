package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestOrAndPlayerOrRefuseATargetForEachOpponent checks that one instance of the word "target" of either kind isn't built from a target for each opponent,
// which would leave one of the two parts' say on the number of targets and their owners unheard (#491).
func TestOrAndPlayerOrRefuseATargetForEachOpponent(t *testing.T) {
	t.Parallel()

	one := func() model.Targets[model.ObjectID] {
		return model.TargetCardIn(model.ZoneGraveyard, model.ObjectFilter{})
	}
	each := model.UpToOneForEachOpponent(one())
	objects := func(model.Ctx, []model.ObjectID) {}
	for name, effect := range map[string]model.Effect{
		"first of Or":  model.On(model.Or(each, one()), objects),
		"second of Or": model.On(model.Or(one(), each), objects),
		"of PlayerOr":  model.On(model.PlayerOr(model.TargetAPlayer(), each), func(model.Ctx, []model.Recipient) {}),
	} {
		if err := instant(model.CopiableValues{Name: "Test Spell"}, effect).Check(); err == nil {
			t.Errorf("%s: Check() = nil, want an error", name)
		}
	}
}
