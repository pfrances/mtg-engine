package cards

import "mtg-engine/model"

func warleadersCall() *model.OracleCard {
	return model.Permanent(face("Warleader's Call", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: creatureYouControl()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
			model.Whenever(model.Enters(model.A(creatureYouControl())), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(ctx.Opponents()...)...)
			})).Paragraph(2),
		},
	}))
}
