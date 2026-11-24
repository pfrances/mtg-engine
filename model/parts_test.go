package model_test

import (
	"testing"

	"mtg-engine/model"
)

// misspelt has a target, as its author believes.
type misspelt struct{ draw }

func (misspelt) Target() []model.TargetSpec { return nil }

// misspeltSpell has a target, as its author believes.
type misspeltSpell struct{ drawNow }

func (misspeltSpell) Target() []model.TargetSpec { return nil }

// helped has a method of its own that isn't a part.
type helped struct{ draw }

func (helped) amount() int { return 2 }

func (h helped) Resolve(ctx model.Ctx, _ model.StepBegan) { ctx.Draw(h.amount(), ctx.You()) }

// inUpkeep is the trigger condition "at the beginning of your upkeep", deeper than what it is embedded beside.
type inUpkeep struct {
	model.BeginningOfYour[model.Upkeep]
}

// twice has two trigger conditions: the compiler takes that of the end step, the shallower one.
type twice struct {
	inUpkeep
	model.BeginningOfYour[model.EndStep]
}

func (twice) Resolve(ctx model.Ctx, _ model.StepBegan) { ctx.Draw(1, ctx.You()) }

// drawing and losing are effects, losing the deeper one.
type drawing struct{}

func (drawing) Resolve(ctx model.Ctx, _ model.StepBegan) { ctx.Draw(1, ctx.You()) }

type losing struct{ losingOne }

type losingOne struct{}

func (losingOne) Resolve(ctx model.Ctx, _ model.StepBegan) { ctx.LoseLife(1, ctx.You()) }

// loses is an ability whose effect is losing.
type loses struct {
	model.BeginningOfYour[model.Upkeep]
	losing
}

// twoEffects has two effects: the compiler takes drawing, the shallower one.
type twoEffects struct {
	model.BeginningOfYour[model.Upkeep]
	drawing
	losing //nolint:unused // which the linter sees too
}

// twoSpells embeds two spell abilities, one deeper.
type twoSpells struct {
	model.Spell
	drawDeeper
}

type drawDeeper struct{ drawNow }

func (twoSpells) Resolve(model.Ctx) {}

// TestCheckRejectsWhatEmbeddingHides checks that an ability is rejected when a method of its type is no part of one, as a misspelt part, which overrides nothing (603.1, 113.3a),
// or when its type embeds two values for one part, of which Go takes the shallower: a triggered ability has a trigger condition and an effect (113.3c).
func TestCheckRejectsWhatEmbeddingHides(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		card    *model.OracleCard
		wantErr bool
	}{
		{name: "helper", card: creature(model.NewTriggeredAbility(helped{}))},
		{name: "embedded_effect", card: creature(model.NewTriggeredAbility(loses{}))},
		{name: "misspelt", card: creature(model.NewTriggeredAbility(misspelt{})), wantErr: true},
		{name: "misspelt_in_a_spell", card: model.Instant(model.CopiableValues{Name: "Test Spell"}, misspeltSpell{}), wantErr: true},
		{name: "two_trigger_conditions", card: creature(model.NewTriggeredAbility(twice{})), wantErr: true},
		{name: "two_effects", card: creature(model.NewTriggeredAbility(twoEffects{})), wantErr: true},
		{name: "two_spell_abilities", card: model.Instant(model.CopiableValues{Name: "Test Spell"}, twoSpells{}), wantErr: true},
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
