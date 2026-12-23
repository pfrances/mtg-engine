package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule114_1_AnEmblemHasAbilitiesTheEnginePlays checks 114.1 and 114.4: an emblem has one or more abilities, which function in the command zone.
func TestRule114_1_AnEmblemHasAbilitiesTheEnginePlays(t *testing.T) {
	t.Parallel()

	atEndStep := model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {}))
	for _, tc := range []struct {
		name   string
		emblem model.Emblem
		valid  bool
	}{
		{name: "a triggered ability", emblem: model.NewEmblem("", atEndStep), valid: true},
		{name: "no ability", emblem: model.NewEmblem("")},
		{name: "an ability that states its zones", emblem: model.NewEmblem("", atEndStep.FunctioningIn(model.ZoneCommand))},
		{name: "a triggered ability that isn't one", emblem: model.NewEmblem("", model.TriggeredAbility{})},
		{name: "a text whose ability says no paragraph", emblem: model.NewEmblem("At the beginning of your end step, draw a card.", atEndStep)},
		{name: "paragraphs out of order", emblem: model.NewEmblem("First.\nSecond.", atEndStep.Paragraph(2), atEndStep.Paragraph(1))},
		{name: "a paragraph past the text", emblem: model.NewEmblem("", atEndStep.Paragraph(1))},
		{name: "a keyword", emblem: model.NewEmblem("", model.ParameterizedKeyword{})},
		{name: "an activated ability", emblem: model.NewEmblem("", model.ActivatedAbility{Effect: model.Do(func(model.Ctx) {})})},
	} {
		if err := tc.emblem.Check(); (err == nil) != tc.valid {
			t.Errorf("Check() of an emblem with %s = %v, want valid %t", tc.name, err, tc.valid)
		}
	}
}
