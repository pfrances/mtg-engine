package model_test

import (
	"testing"

	"mtg-engine/model"
)

// anchoredCard is a permanent with a triggered ability anchored to Khans, with the Oracle text.
func anchoredCard(oracle string) *model.OracleCard {
	upkeep := model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }))
	return model.Permanent(model.CopiableValues{
		Name: "Test Siege", Types: model.NewTypeSet(model.CardTypeEnchantment), Oracle: oracle,
		Abilities: []model.Ability{model.ChooseWordAsEnters("As this enchantment enters, choose Khans or Dragons.", "Khans", "Dragons"), model.Anchored("Khans", upkeep)},
	})
}

// TestRule614_12c_AnAnchoredTriggeredAbilitysTextIsTheLineOfItsWord checks 614.12c, 113.2c: the ability a word marks is the line of that word.
func TestRule614_12c_AnAnchoredTriggeredAbilitysTextIsTheLineOfItsWord(t *testing.T) {
	t.Parallel()

	card := anchoredCard("As this enchantment enters, choose Khans or Dragons.\n• Khans — Draw.\n• Dragons — Don't.")

	static, _ := card.Front().Abilities[1].(model.Static)
	grant, _ := static.Effect.Mods[0].(model.GrantAbility)
	granted, _ := grant.Ability.(model.TriggeredAbility)
	if got, want := granted.String(), "• Khans — Draw."; got != want {
		t.Errorf("String() of the anchored ability = %q, want %q", got, want)
	}
	if err := card.Check(); err != nil {
		t.Errorf("Check() returned unexpected error: %v", err)
	}
}

// TestRule614_12c_AnAbilityAnchoredToAWordOfNoLineIsRefused checks 614.12c: each ability a word marks is preceded by that word.
func TestRule614_12c_AnAbilityAnchoredToAWordOfNoLineIsRefused(t *testing.T) {
	t.Parallel()

	if err := anchoredCard("• Mardu — Draw.").Check(); err == nil {
		t.Error("Check() returned no error")
	}
}
