package cards

import "mtg-engine/model"

// Enchant creature
// When this Aura enters, if enchanted creature has flying, this Aura deals 2 damage to that creature and this Aura gains "Enchanted creature loses flying.".
func earthbind() *model.OracleCard {
	enchantedFlies := func(v model.View) bool {
		creature := v.Object(v.Source()).AttachedTo
		return creature != 0 && v.Object(creature).Keywords.Has(model.KeywordFlying)
	}
	losesFlying := model.Static{Effect: model.Continuous{
		Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
		Mods:    []model.Mod{model.LoseKeywords{Keywords: keywords(model.KeywordFlying)}},
	}}
	return model.Permanent(model.CopiableValues{
		Name: "Earthbind", ManaCost: mana(0, model.ColorRed),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura),
		Oracle: "Enchant creature\nWhen this Aura enters, if enchanted creature has flying, this Aura deals 2 damage to that creature and " +
			"this Aura gains \"Enchanted creature loses flying.\"",
		Enchant: model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Whenever(
				model.Enters(model.This()).If(func(v model.View, _ model.List[model.EnteredZone]) bool { return enchantedFlies(v) }),
				model.Do(func(ctx model.Ctx) {
					ctx.Damage(ctx.Source(), 2, model.RecipientObject(ctx.Object(ctx.Source()).AttachedTo))
					ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.GrantAbility{Ability: losesFlying}}})
				})).Paragraph(1),
		},
	})
}
