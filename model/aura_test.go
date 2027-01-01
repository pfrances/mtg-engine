package model_test

import (
	"slices"
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/model"
)

// TestRule702_6a_EquipAttachesToTargetCreatureYouControl checks 702.6a, 602.5d: "Equip [cost]" is "[Cost]: Attach this permanent to target creature you control.
// Activate only as a sorcery.", an equip ability with one target.
func TestRule702_6a_EquipAttachesToTargetCreatureYouControl(t *testing.T) {
	t.Parallel()

	cost := model.Cost{Mana: model.Generic(8)} // Colossus Hammer
	got := model.Equip(cost)

	if want := (shape{cost: cost, keyword: model.KeywordEquip, sorcery: true}); shapeOf(got) != want {
		t.Errorf("Equip() = %+v, want %+v", shapeOf(got), want)
	}
	instances := got.Effect.Announcement().TargetInstances([]int{0})
	if len(instances) != 1 || len(instances[0].AnyOf) != 1 {
		t.Fatalf("Equip() has the targets %+v, want one instance of one kind", instances)
	}
	if least, most := instances[0].Number(watching{}); least != 1 || most != 1 {
		t.Errorf("Number() = %d, %d, want 1, 1", least, most)
	}
	spec := instances[0].AnyOf[0]
	if spec.Kind != model.TargetKindPermanent {
		t.Errorf("Equip() targets kind %d, want a permanent", spec.Kind)
	}
	creature := model.Object{ID: 2, Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature)}
	theirs, artifact := creature, creature
	theirs.Controller, artifact.Types = 1, model.NewTypeSet(model.CardTypeArtifact)
	tests := []struct {
		name   string
		object model.Object
		want   bool
	}{
		{name: "your_creature", object: creature, want: true},
		{name: "an_opponents_creature", object: theirs},
		{name: "your_artifact", object: artifact},
	}
	for _, tc := range tests {
		if got := spec.Filter.Matches(watching{}, tc.object); got != tc.want {
			t.Errorf("%s: Matches() = %t, want %t", tc.name, got, tc.want)
		}
	}
	ctx := &recordingCtx{}
	got.Effect.Resolve(ctx, []int{0}, [][]model.Target{{model.TargetObject(2)}}, nil)
	if want := []string{"attach 1 to 2"}; !slices.Equal(ctx.actions, want) {
		t.Errorf("Resolve() did %q, want %q", ctx.actions, want)
	}
}

// TestRule702_5a_EnchantCreatureAllowsCreaturesAlone checks 702.5a: "Enchant creature" restricts the Aura to creatures, whoever controls them.
func TestRule702_5a_EnchantCreatureAllowsCreaturesAlone(t *testing.T) {
	t.Parallel()

	enchant := model.EnchantCreature()
	tests := []struct {
		name  string
		types model.TypeSet
		want  bool
	}{
		{name: "creature", types: model.NewTypeSet(model.CardTypeCreature), want: true},
		{name: "artifact_creature", types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), want: true},
		{name: "planeswalker", types: model.NewTypeSet(model.CardTypePlaneswalker)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			o := model.Object{ID: 2, Kind: model.ObjectKindPermanent, Types: tc.types, Controller: 1}
			if got := enchant.Matches(watching{}, o); got != tc.want {
				t.Errorf("Matches() = %t, want %t", got, tc.want)
			}
		})
	}
}

// TestRule702_103b_ABestowedSpellBecomesAnAuraWithEnchantCreature checks 702.103a, 702.103b: "Bestow [cost]" is an alternative cost, and a spell cast for it
// becomes an Aura enchantment, in place of its card types and subtypes, and gains enchant creature.
func TestRule702_103b_ABestowedSpellBecomesAnAuraWithEnchantCreature(t *testing.T) {
	t.Parallel()

	cost := model.Cost{Mana: model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorGreen: 1}}}
	got := model.Bestow(cost)

	if got.Kind() != model.AlternativeCostKindBestow || got.Cost(model.Object{}) != cost {
		t.Errorf("Bestow() = %v, %+v, want bestow, %+v", got.Kind(), got.Cost(model.Object{}), cost)
	}
	want := []model.Mod{
		model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura)}},
		model.AddEnchant{Enchants: *model.EnchantCreature()},
	}
	if diff := cmp.Diff(want, got.Becomes(), cmp.AllowUnexported(model.List[string]{}, model.Numbers{})); diff != "" {
		t.Errorf("Becomes() mismatch (-want +got):\n%s", diff)
	}
}
