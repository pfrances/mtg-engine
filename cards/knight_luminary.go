package cards

import "mtg-engine/model"

func knightLuminary() *model.OracleCard {
	return model.Permanent(face("Knight Luminary", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.Permanent(model.CopiableValues{
					Name: "Human Soldier Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Soldier"), Power: 1, Toughness: 1,
					ColorIndicator: model.NewColors(model.ColorWhite),
				}), 1)
			})).Paragraph(1),
		},
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}})}},
	}))
}
