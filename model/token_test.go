package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule111_4_ATokenIsNamedAfterItsSubtypes checks 111.4: a token whose effect gives it no name is named its subtypes plus "Token", and one it names
// has that name.
func TestRule111_4_ATokenIsNamedAfterItsSubtypes(t *testing.T) {
	t.Parallel()

	red := model.NewColors(model.ColorRed)
	for want, token := range map[string]model.Token{
		"Kobold Token":         model.CreatureToken(0, 1, red, "Kobold"),
		"Elf Druid Token":      model.CreatureToken(1, 1, model.NewColors(model.ColorGreen), "Elf", "Druid"),
		"Jace Token":           model.NewToken(model.NewTypeSet(model.CardTypePlaneswalker), model.NewColors(model.ColorBlue), "Jace"),
		"Kobolds of Kher Keep": model.CreatureToken(0, 1, red, "Kobold").Named("Kobolds of Kher Keep"),
	} {
		if got := token.Values().Name; got != want {
			t.Errorf("Name = %q, want %q", got, want)
		}
	}
}

// TestRule111_3_ATokenHasTheCharacteristicsItsEffectDefines checks 111.3: the types, colors, power, toughness, subtypes and keywords a token is given are
// its copiable values, a printed color that no mana cost gives kept as its color indicator (204), and each addition leaves the token it is made from as it was.
func TestRule111_3_ATokenHasTheCharacteristicsItsEffectDefines(t *testing.T) {
	t.Parallel()

	white := model.NewColors(model.ColorWhite)
	creature := model.CreatureToken(1, 2, white, "Thopter")
	thopter := creature.Also(model.CardTypeArtifact).With(model.KeywordFlying)

	v := thopter.Values()
	if v.Types != model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature) || v.Power != 1 || v.Toughness != 2 || v.ColorIndicator != white ||
		!v.Subtypes.Has("Thopter") || v.Keywords != model.NewKeywordSet(model.KeywordFlying) || v.ManaCost != (model.ManaCost{}) {
		t.Errorf("Values() = %+v, want a 1/2 white Thopter artifact creature with flying and no mana cost", v.Characteristics)
	}
	if got := creature.Values(); got.Types != model.NewTypeSet(model.CardTypeCreature) || got.Keywords != 0 {
		t.Errorf("Values() of the token it is made from = %+v, want a creature without keywords", got.Characteristics)
	}
}

// TestRule111_10_AnEffectAddsToAToken checks 111.10, 113.2c: abilities added to a token come after those it has, their text as new paragraphs of its
// Oracle text, which each ability's paragraph counts in, and leave the token it is made from as it was. Keywords add to those it has too.
func TestRule111_10_AnEffectAddsToAToken(t *testing.T) {
	t.Parallel()

	gainsLife := model.Whenever(model.Dies(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }))
	draws := model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })}
	first := model.CreatureToken(1, 1, 0, "Spirit").WithAbilities("{T}: Draw a card.", draws)
	both := first.WithAbilities("When this token dies, you gain 1 life.", gainsLife.Paragraph(2))

	if err := both.Check(); err != nil {
		t.Fatalf("Check() = %v, want nil", err)
	}
	v := both.Values()
	if want := "{T}: Draw a card.\nWhen this token dies, you gain 1 life."; v.Oracle != want || len(v.Abilities) != 2 {
		t.Errorf("Oracle %q with %d abilities, want %q with 2", v.Oracle, len(v.Abilities), want)
	}
	if got := v.Abilities[1].(model.TriggeredAbility).String(); got != "When this token dies, you gain 1 life." {
		t.Errorf("String() of the added ability = %q, want its paragraph", got)
	}
	relic := model.NewToken(model.NewTypeSet(model.CardTypeArtifact), 0, "Vibranium").With(model.KeywordIndestructible).With(model.KeywordFlying)
	if got, want := relic.Values().Keywords, model.NewKeywordSet(model.KeywordIndestructible, model.KeywordFlying); got != want {
		t.Errorf("Keywords of a token given one keyword then another = %v, want %v", got, want)
	}
	if _, ok := v.Abilities[0].(model.ActivatedAbility); !ok {
		t.Errorf("first ability is a %T, want the one it had", v.Abilities[0])
	}
	if got := first.Values(); len(got.Abilities) != 1 || got.Oracle != "{T}: Draw a card." {
		t.Errorf("Values() of the token it is made from = %q with %d abilities, want its own alone", got.Oracle, len(got.Abilities))
	}
}

// TestRule111_3_CheckRefusesWhatNoTokenCanBe checks what [model.Token.Check] refuses: a token without a name, as 111.4 names one after its subtypes and
// one with neither is a definition that forgot its name (201.1), an empty subtype, a card type that isn't one, no permanent type or an instant or sorcery
// one (110.4, 111.5), an Aura, which the engine doesn't create yet (#206), and an ability no object can have.
func TestRule111_3_CheckRefusesWhatNoTokenCanBe(t *testing.T) {
	t.Parallel()

	artifact := model.NewTypeSet(model.CardTypeArtifact)
	// The one spell ability an instant or sorcery has (113.3a), so that nothing but its type is wrong with it.
	spell := model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}
	for name, token := range map[string]model.Token{
		"zero_value":               {},
		"neither_name_nor_subtype": model.CreatureToken(1, 1, 0),
		"empty_subtype":            model.CreatureToken(1, 1, 0, ""),
		"unknown_card_type":        model.NewToken(artifact, 0, "Relic").Also(model.CardType(15)),
		"no_card_type":             model.NewToken(0, 0, "Relic"),
		"kindred_alone":            model.NewToken(model.NewTypeSet(model.CardTypeKindred), 0, "Elf"),
		"instant":                  model.NewToken(model.NewTypeSet(model.CardTypeInstant), 0, "Relic"),
		"instant_artifact":         model.NewToken(artifact, 0, "Relic").Also(model.CardTypeInstant).WithAbilities("", spell),
		"sorcery_artifact":         model.NewToken(artifact, 0, "Relic").Also(model.CardTypeSorcery).WithAbilities("", spell),
		"aura":                     model.NewToken(model.NewTypeSet(model.CardTypeEnchantment), 0, model.SubtypeAura).Named("Royal"),
		"artifact_with_a_spell":    model.NewToken(artifact, 0, "Relic").WithAbilities("", spell),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := token.Check(); err == nil {
				t.Errorf("Check() = nil, want an error")
			}
		})
	}
}

// TestRule110_4_CheckAcceptsAPermanentToken checks 110.4, 111.4: a kindred artifact token is a permanent, and a creature token with no subtype
// that its effect names has a name.
func TestRule110_4_CheckAcceptsAPermanentToken(t *testing.T) {
	t.Parallel()

	for name, token := range map[string]model.Token{
		"kindred_artifact":        model.NewToken(model.NewTypeSet(model.CardTypeArtifact), 0, "Elf").Also(model.CardTypeKindred),
		"named_without_a_subtype": model.CreatureToken(1, 1, 0).Named("Test Token"),
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if err := token.Check(); err != nil {
				t.Errorf("Check() = %v, want nil", err)
			}
		})
	}
}
