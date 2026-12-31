package cards

import "mtg-engine/model"

func akromaAngelOfFury() *model.OracleCard {
	return creatureCard(face("Akroma, Angel of Fury", model.CopiableValues{
		Keywords:     keywords(model.KeywordFlying, model.KeywordTrample),
		Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
		Abilities: []model.Ability{
			protectionFromColor(model.ColorWhite),
			protectionFromColor(model.ColorBlue),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, red)},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects([]model.ObjectID{ctx.Source()}),
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
					})
				}),
			},
			model.Morph(cost(3, red, red, red)),
		},
	}))
}
