package model_test

import (
	"testing"

	"mtg-engine/model"
)

// never is a trigger condition that never occurs, determining a T.
func never[T any](model.View, model.List[model.Event]) []model.Occurrence[T] { return nil }

func creature(triggered ...model.TriggeredAbility) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Test Creature", Types: model.NewTypeSet(model.CardTypeCreature), Triggered: triggered})
}

func nothing(model.Ctx) {}

// TestCheckRejectsWhatIsNotACard checks that a card is rejected when the rules know none like it: without a face (the zero value) or a name (201.1),
// with card types that don't fit (110.4, 308.1), with an ability that lacks a part (113.3a, 603.1), or with a negative number (107.1b);
// and when what a trigger condition determines could change while the ability is on the stack.
func TestCheckRejectsWhatIsNotACard(t *testing.T) {
	t.Parallel()

	spell := model.NewSpellAbility(nothing)
	named := model.CopiableValues{Name: "Test Spell"}
	type list struct{ Players model.List[model.PlayerID] }
	type slice struct{ Players []model.PlayerID }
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
		{name: "determines_an_event", card: creature(model.Whenever(never[model.DamageDealt], func(model.Ctx, model.DamageDealt) {}))},
		{name: "determines_a_list", card: creature(model.Whenever(never[list], func(model.Ctx, list) {}))},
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
		{name: "no_spell_ability", card: model.Instant(named, model.SpellAbility{}), wantErr: true},
		{name: "no_instructions", card: model.Sorcery(named, model.NewSpellAbility(nil)), wantErr: true},
		{name: "no_kind_of_target", card: model.Sorcery(named, spell.Targeting(model.TargetSpec{})), wantErr: true},
		{name: "nil_triggered_ability", card: creature(nil), wantErr: true},
		{name: "no_trigger_condition", card: creature(model.Whenever(nil, func(model.Ctx, int) {})), wantErr: true},
		{name: "no_effect", card: creature(model.Whenever(never[int], nil)), wantErr: true},
		{name: "zero_triggered_ability", card: creature(model.Triggered[int]{}), wantErr: true},
		{name: "determines_a_pointer", card: creature(model.Whenever(never[*int], func(model.Ctx, *int) {})), wantErr: true},
		{name: "determines_a_slice", card: creature(model.Whenever(never[slice], func(model.Ctx, slice) {})), wantErr: true},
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
