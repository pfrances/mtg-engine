package engine_test

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// draw is a trigger condition.
func draw() engine.TriggerCondition[model.StepBegan] { return trigger.BeginningOfYour(model.StepDraw) }

func holds(engine.View, model.StepBegan) bool { return true }

func creature(triggered ...engine.TriggeredAbility) *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{Name: "Test Creature", Types: model.NewTypeSet(model.CardTypeCreature), Triggered: triggered})
}

func nothing(engine.Ctx) {}

// TestCheckRejectsWhatIsNotACard checks that a card is rejected when the rules know none like it: without a face (the zero value) or a name (201.1),
// with card types that don't fit (110.4, 308.1), with an ability that lacks a part (113.3a, 603.1, 603.4) or has one twice, functions in no zone (113.6), or with a negative number (107.1b).
func TestCheckRejectsWhatIsNotACard(t *testing.T) {
	t.Parallel()

	spell := engine.NewSpellAbility(nothing)
	named := engine.CopiableValues{Name: "Test Spell"}
	tests := []struct {
		name    string
		card    *engine.OracleCard
		wantErr bool
	}{
		{name: "creature", card: creature()},
		{name: "instant", card: engine.Instant(named, spell)},
		{
			name: "kindred_sorcery",
			card: engine.Sorcery(engine.CopiableValues{Name: "Test Kindred", Types: model.NewTypeSet(model.CardTypeKindred)}, spell),
		},
		{name: "triggered_ability", card: creature(engine.Whenever(draw().If(holds), nothing).FunctioningIn(model.ZoneGraveyard))},
		{name: "nil", wantErr: true},
		{name: "no_face", card: &engine.OracleCard{}, wantErr: true},
		{name: "no_name", card: engine.Instant(engine.CopiableValues{}, spell), wantErr: true},
		{name: "no_types", card: engine.Permanent(named), wantErr: true},
		{
			name: "permanent_of_an_instant", wantErr: true,
			card: engine.Permanent(engine.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeInstant)}),
		},
		{
			name: "instant_creature", wantErr: true,
			card: engine.Instant(engine.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature)}, spell),
		},
		{name: "instant_sorcery", card: engine.Instant(engine.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeSorcery)}, spell), wantErr: true},
		{name: "unknown_type", card: engine.Permanent(engine.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature) | 1<<14}), wantErr: true},
		{name: "values_of_an_instant", card: engine.Permanent(engine.Instant(named, spell).Front()), wantErr: true},
		{name: "no_spell_ability", card: engine.Instant(named, engine.SpellAbility{}), wantErr: true},
		{name: "no_instructions", card: engine.Sorcery(named, engine.NewSpellAbility(nil)), wantErr: true},
		{name: "no_kind_of_target", card: engine.Sorcery(named, spell.Targeting(engine.TargetSpec{})), wantErr: true},
		{name: "zero_triggered_ability", card: creature(engine.TriggeredAbility{}), wantErr: true},
		{name: "zero_trigger_condition", card: creature(engine.Whenever(engine.TriggerCondition[int]{}, nothing)), wantErr: true},
		{name: "each_of_no_match", card: creature(engine.Whenever(engine.Each[model.StepBegan](nil), nothing)), wantErr: true},
		{name: "each_that_of_no_match", card: creature(engine.Whenever(engine.EachThat[model.StepBegan, int](nil), nothing)), wantErr: true},
		{name: "once_per_nothing", card: creature(engine.Whenever(engine.OncePer[model.StepBegan, int](nil), nothing)), wantErr: true},
		{name: "in_groups_of_nothing", card: creature(engine.Whenever(engine.InGroups[model.StepBegan, int, int](nil), nothing)), wantErr: true},
		{name: "no_effect", card: creature(engine.Whenever(draw(), nil)), wantErr: true},
		{name: "no_effect_that", card: creature(engine.WheneverThat(draw(), nil)), wantErr: true},
		{name: "if_nothing", card: creature(engine.Whenever(draw().If(nil), nothing)), wantErr: true},
		{name: "if_twice", card: creature(engine.Whenever(draw().If(holds).If(holds), nothing)), wantErr: true},
		{name: "if_of_no_condition", card: creature(engine.Whenever(engine.TriggerCondition[model.StepBegan]{}.If(holds), nothing)), wantErr: true},
		{name: "functions_nowhere", card: creature(engine.Whenever(draw(), nothing).FunctioningIn()), wantErr: true},
		{name: "functions_in_no_zone", card: creature(engine.Whenever(draw(), nothing).FunctioningIn(model.Zone(0))), wantErr: true},
		{name: "functions_in_zone_9", card: creature(engine.Whenever(draw(), nothing).FunctioningIn(model.ZoneExile, model.Zone(9))), wantErr: true},
		{name: "triggers_from_zone_9", card: creature(engine.Whenever(draw().TriggeringFrom(model.Zone(9)), nothing)), wantErr: true},
		{
			name: "zones_stated_twice", wantErr: true,
			card: creature(engine.Whenever(draw(), nothing).FunctioningIn(model.ZoneExile).FunctioningIn(model.ZoneGraveyard)),
		},
		{
			name: "targets_given_twice", wantErr: true,
			card: creature(engine.Whenever(draw(), nothing).Targeting(engine.TargetSpec{Kind: model.TargetKindPlayer}).Targeting(engine.TargetSpec{Kind: model.TargetKindSpell})),
		},
		{name: "triggered_ability_with_no_kind_of_target", card: creature(engine.Whenever(draw(), nothing).Targeting(engine.TargetSpec{})), wantErr: true},
		{
			name: "negative_mana", wantErr: true,
			card: engine.Instant(engine.CopiableValues{Name: "Test Spell", ManaCost: model.ManaCost{Generic: -1}}, spell),
		},
		{
			name: "empty_subtype", wantErr: true,
			card: engine.Permanent(engine.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("")}),
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := tc.card.Check(); (err != nil) != tc.wantErr {
				t.Errorf("Check() = %v, want error presence = %t", err, tc.wantErr)
			}
		})
	}
}
