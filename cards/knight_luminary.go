package cards

import "mtg-engine/model"

func knightLuminary() *model.OracleCard {
	return model.Permanent(face("Knight Luminary", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), human, "Soldier"), 1)
			})).Paragraph(1),
		},
		Own: model.CastRules{Permissions: []model.CastPermission{model.Warp(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1}})}},
	}))
}
