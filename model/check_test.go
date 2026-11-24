package model_test

import (
	"testing"

	"mtg-engine/model"
)

// draw is "at the beginning of your upkeep, draw a card", as its type describes it.
type draw struct {
	model.BeginningOfYour[model.Upkeep]
}

func (draw) Resolve(ctx model.Ctx, _ model.StepBegan) { ctx.Draw(1, ctx.You()) }

// drawIn is draw functioning in the zones.
type drawIn struct {
	draw

	zones []model.Zone
}

func (d drawIn) FunctionsIn() []model.Zone { return d.zones }

// drawTargeting is draw with the target.
type drawTargeting struct {
	draw

	target model.TargetSpec
}

func (d drawTargeting) Targets() []model.TargetSpec { return []model.TargetSpec{d.target} }

// drawOn is draw with another trigger condition.
type drawOn[T any] struct {
	model.Whenever[T]

	condition model.TriggerCondition[T]
}

func (d drawOn[T]) Condition() model.TriggerCondition[T] { return d.condition }
func (drawOn[T]) Resolve(ctx model.Ctx, _ T)             { ctx.Draw(1, ctx.You()) }

func on[T any](condition model.TriggerCondition[T]) model.TriggeredAbility {
	return model.NewTriggeredAbility(drawOn[T]{condition: condition})
}

// anything is any object.
type anything struct{}

func (anything) Filter() model.ObjectFilter { return model.ObjectFilter{} }

// drawNow is the spell ability "draw a card".
type drawNow struct{ model.Spell }

func (drawNow) Resolve(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }

// drawTo is drawNow with the target.
type drawTo struct {
	drawNow

	target model.TargetSpec
}

func (d drawTo) Targets() []model.TargetSpec { return []model.TargetSpec{d.target} }

func creature(triggered ...model.TriggeredAbility) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Test Creature", Types: model.NewTypeSet(model.CardTypeCreature), Triggered: triggered})
}

// TestCheckRejectsWhatIsNotACard checks that a card is rejected when the rules know none like it: without a face (the zero value) or a name (201.1),
// with card types that don't fit (110.4, 308.1), with an ability that lacks a part (113.3a, 603.1, 603.4) or has one twice, functions in no zone (113.6), or with a negative number (107.1b).
func TestCheckRejectsWhatIsNotACard(t *testing.T) {
	t.Parallel()

	var spell model.SpellAbility = drawNow{}
	named := model.CopiableValues{Name: "Test Spell"}
	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "creature", card: creature()},
		{name: "instant", card: model.Instant(named, spell)},
		{
			name: "kindred_sorcery",
			card: model.Sorcery(model.CopiableValues{Name: "Test Kindred", Types: model.NewTypeSet(model.CardTypeKindred)}, spell),
		},
		{name: "triggered_ability", card: creature(model.NewTriggeredAbility(drawIn{zones: []model.Zone{model.ZoneGraveyard}}))},
		{name: "nil", wantErr: true},
		{name: "no_face", card: &model.OracleCard{}, wantErr: true},
		{name: "no_name", card: model.Instant(model.CopiableValues{}, spell), wantErr: true},
		{name: "no_types", card: model.Permanent(named), wantErr: true},
		{
			name: "permanent_of_an_instant", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeInstant)}),
		},
		{
			name: "instant_creature", wantErr: true,
			card: model.Instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature)}, spell),
		},
		{name: "instant_sorcery", card: model.Instant(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeSorcery)}, spell), wantErr: true},
		{name: "unknown_type", card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeCreature) | 1<<14}), wantErr: true},
		{name: "values_of_an_instant", card: model.Permanent(model.Instant(named, spell).Front()), wantErr: true},
		{name: "no_spell_ability", card: model.Instant(named, nil), wantErr: true},
		{name: "pointer_to_a_spell_ability", card: model.Instant(named, &drawNow{}), wantErr: true},
		{name: "nil_spell_ability", card: model.Instant(named, (*drawNow)(nil)), wantErr: true},
		{name: "no_kind_of_target", card: model.Sorcery(named, drawTo{}), wantErr: true},
		{name: "zero_triggered_ability", card: creature(model.TriggeredAbility{}), wantErr: true},
		{name: "nil_triggered_ability", card: creature(model.NewTriggeredAbility[model.Triggered[int]](nil)), wantErr: true},
		{name: "nil_pointer_to_a_triggered_ability", card: creature(model.NewTriggeredAbility((*draw)(nil))), wantErr: true},
		{name: "zero_trigger_condition", card: creature(on(model.TriggerCondition[int]{})), wantErr: true},
		{name: "each_of_no_match", card: creature(on(model.Each[model.StepBegan](nil))), wantErr: true},
		{name: "each_that_of_no_match", card: creature(on(model.EachThat[model.StepBegan, int](nil))), wantErr: true},
		{name: "once_per_nothing", card: creature(on(model.OncePer[model.StepBegan, int](nil))), wantErr: true},
		{name: "in_groups_of_nothing", card: creature(on(model.InGroups[model.StepBegan, int, int](nil))), wantErr: true},
		{name: "wording_of_a_pointer", card: creature(on(model.Dies[*anything]{}.Condition())), wantErr: true},
		{name: "wording_of_an_interface", card: creature(on(model.Dies[model.Filter]{}.Condition())), wantErr: true},
		{name: "functions_in_no_zone", card: creature(model.NewTriggeredAbility(drawIn{zones: []model.Zone{0}})), wantErr: true},
		{name: "functions_in_zone_9", card: creature(model.NewTriggeredAbility(drawIn{zones: []model.Zone{model.ZoneExile, 9}})), wantErr: true},
		{name: "triggers_from_zone_9", card: creature(on(draw{}.Condition().TriggeringFrom(model.Zone(9)))), wantErr: true},
		{name: "triggered_ability_with_no_kind_of_target", card: creature(model.NewTriggeredAbility(drawTargeting{})), wantErr: true},
		{
			name: "negative_mana", wantErr: true,
			card: model.Instant(model.CopiableValues{Name: "Test Spell", ManaCost: model.ManaCost{Generic: -1}}, spell),
		},
		{
			name: "empty_subtype", wantErr: true,
			card: model.Permanent(model.CopiableValues{Name: "Test Card", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("")}),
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
