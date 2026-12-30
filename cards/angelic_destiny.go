package cards

import "mtg-engine/model"

func angelicDestiny() *model.OracleCard {
	enchanted := model.ObjectFilter{AttachedToSource: true}
	enchant := creature()
	return model.Permanent(face("Angelic Destiny", model.CopiableValues{
		Enchant: &enchant,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: enchanted}, Mods: []model.Mod{
				model.ModifyPT{PT: model.Fixed(model.PT{Power: 4, Toughness: 4})},
				model.AddKeywords{Keywords: keywords(model.KeywordFlying, model.KeywordFirstStrike)},
				model.AddSubtypes{Subtypes: model.ListOf(subtypeAngel)},
			}}},
			// This card is the new object the Aura becomes as it is put into the graveyard (400.7f).
			model.Whenever(model.Dies(model.A(enchanted)), model.Do(func(ctx model.Ctx) {
				if card, ok := ctx.Became(ctx.Source()); ok {
					ctx.ReturnToHand(card)
				}
			})).Paragraph(3),
		},
	}))
}
