package cards

import "mtg-engine/model"

func vibraniumMiningMech() *model.OracleCard {
	return model.Permanent(face("Vibranium Mining Mech", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(createTappedVibranium)).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), model.Do(createTappedVibranium)).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects{ctx.Source()},
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
					})
				}),
			},
			model.Crew(2),
		},
	}))
}
