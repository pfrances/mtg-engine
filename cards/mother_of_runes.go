package cards

import "mtg-engine/model"

func motherOfRunes() *model.OracleCard {
	return creatureCard(face("Mother of Runes", model.CopiableValues{
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Tap: true},
			Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
				color := ctx.ChooseColor(ctx.You(), model.Purpose{}) // 608.2d: chosen as the ability resolves
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(targets),
					Mods:    []model.Mod{model.GrantAbility{Ability: protectionFromColor(color)}},
				})
			}),
		}},
	}))
}
