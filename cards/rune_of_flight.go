package cards

import "mtg-engine/model"

// Enchant permanent
// When this Aura enters, draw a card.
// As long as enchanted permanent is a creature, it has flying.
// As long as enchanted permanent is an Equipment, it has "Equipped creature has flying.".
func runeOfFlight() *model.OracleCard {
	flying := []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordFlying)}}
	enchanted := func(f model.ObjectFilter) model.Matching {
		f.AttachedToSource = true
		return model.Matching{Filter: f}
	}
	return model.Permanent(model.CopiableValues{
		Name: "Rune of Flight", ManaCost: mana(1, model.ColorBlue),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeAura, "Rune"),
		Oracle: "Enchant permanent\nWhen this Aura enters, draw a card.\nAs long as enchanted permanent is a creature, it has flying.\n" +
			"As long as enchanted permanent is an Equipment, it has \"Equipped creature has flying.\"",
		Enchant: &model.ObjectFilter{}, // any permanent: what an Aura is attached to is on the battlefield (303.4a)
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
			model.Static{Effect: model.Continuous{Objects: enchanted(creature()), Mods: flying}},
			model.Static{Effect: model.Continuous{
				Objects: enchanted(model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeEquipment)}),
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: flying}}}},
			}},
		},
	})
}
