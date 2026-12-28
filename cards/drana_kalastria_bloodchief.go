package cards

import "mtg-engine/model"

func dranaKalastriaBloodchief() *model.OracleCard {
	return creatureCard(face("Drana, Kalastria Bloodchief", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{X: 1, Symbols: model.Mana{black: 2}}},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					x := ctx.X()
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Toughness: -x})}}})
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: x})}}})
				}),
			},
		},
	}))
}
