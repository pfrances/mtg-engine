package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule114_1_AnEmblemHasAbilitiesTheEnginePlays checks 114.1 and 114.4: an emblem has one or more abilities, which function in the command zone.
func TestRule114_1_AnEmblemHasAbilitiesTheEnginePlays(t *testing.T) {
	t.Parallel()

	atEndStep := model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(model.Ctx) {}))
	static := func(effect model.Continuous) model.Static { return model.Static{Effect: effect} }
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	bigger := static(model.Continuous{Objects: creatures, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
	activated := func(cost model.Cost) model.ActivatedAbility {
		return model.ActivatedAbility{Cost: cost, Effect: model.Do(func(model.Ctx) {})}
	}
	inExile := bigger
	inExile.Zones = model.NewZoneSet(model.ZoneExile)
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
		{name: "a static ability", emblem: model.NewEmblem("", bigger), valid: true},
		{name: "a static ability that states its zones", emblem: model.NewEmblem("", inExile)},
		{name: "a characteristic-defining ability", emblem: model.NewEmblem("", model.PowerAndToughnessEqualTo(func(model.View) int { return 1 }))},
		{name: "a static ability with a condition and a replacement effect", emblem: model.NewEmblem("", model.Static{
			Condition: func(model.View) bool { return true },
			Effect:    model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage("Test text.", func(model.View, model.ProposedDamage) bool { return true })}}},
		})},
		{name: "a static ability without its scope", emblem: model.NewEmblem("", static(model.Continuous{Mods: bigger.Effect.Mods}))},
		{name: "a rule about casting that isn't one", emblem: model.NewEmblem("", static(model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{Spells: model.AnySpell}}}}))},
		{name: "an activated ability", emblem: model.NewEmblem("", activated(model.Cost{TapUntapped: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}})), valid: true},
		{name: "an activated ability that isn't one", emblem: model.NewEmblem("", model.ActivatedAbility{})},
		{name: "a loyalty ability", emblem: model.NewEmblem("", model.LoyaltyAbility(0, model.Do(func(model.Ctx) {})))},
		{name: "a cost that taps the emblem", emblem: model.NewEmblem("", activated(model.Cost{Tap: true}))},
		{name: "a cost that sacrifices the emblem", emblem: model.NewEmblem("", activated(model.Cost{SacrificeSelf: true}))},
		{name: "a cost that puts counters on the emblem", emblem: model.NewEmblem("", activated(model.Cost{PutCounters: model.CounterCost{Kind: model.CounterKindCharge, N: 1}}))},
		{name: "a cost that discards the emblem", emblem: model.NewEmblem("", activated(model.Cost{DiscardSelf: true}))},
		{name: "unearth", emblem: model.NewEmblem("", model.Unearth(model.Cost{}))},
		{name: "a cost that exiles the emblem from a graveyard", emblem: model.NewEmblem("", activated(model.Cost{ExileFromGraveyard: true}))},
	} {
		if err := tc.emblem.Check(); (err == nil) != tc.valid {
			t.Errorf("Check() of an emblem with %s = %v, want valid %t", tc.name, err, tc.valid)
		}
	}
}
