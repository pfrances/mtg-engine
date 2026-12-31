package cards

import "mtg-engine/model"

func vibraniumStrikeGauntlets() *model.OracleCard {
	return model.Permanent(face("Vibranium Strike Gauntlets", model.CopiableValues{
		Keywords: keywords(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Attach(ctx.Source(), targets[0])
			})).Paragraph(2),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 3})},
					model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
					model.GrantAbility{Ability: model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(drawACard))},
				},
			}},
			model.Equip(model.Cost{Mana: cost(3)}),
		},
	}))
}
