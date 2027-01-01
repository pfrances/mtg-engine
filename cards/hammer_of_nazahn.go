package cards

import "mtg-engine/model"

func hammerOfNazahn() *model.OracleCard {
	equipment := youControl(model.ObjectFilter{Subtypes: model.ListOf("Equipment")})
	return model.Permanent(face("Hammer of Nazahn", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Enters(model.A(thisOr(equipment))), func(entered model.List[model.EnteredZone]) model.Effect {
				return model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
					equipped, ok := entered.First()
					if ok && len(targets) > 0 && ctx.May(ctx.You(), model.Purpose{Action: model.ActionAttach}) {
						ctx.Attach(equipped.Object, targets[0])
					}
				})
			}).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})},
					model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)},
				},
			}},
			model.Equip(model.Cost{Mana: cost(4)}),
		},
	}))
}
