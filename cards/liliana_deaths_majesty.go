package cards

import "mtg-engine/model"

func lilianaDeathsMajesty() *model.OracleCard {
	return model.Permanent(face("Liliana, Death's Majesty", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				createAZombie(ctx)
				ctx.Mill(2, ctx.You())
			})),
			model.LoyaltyAbility(-3, model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{ThatIs: []model.Mod{model.AddColors{Colors: model.NewColors(black)}, model.AddSubtypes{Subtypes: model.ListOf(subtypeZombie)}}}, targets...)
			})),
			model.LoyaltyAbility(-7, destroyAll(nonZombie(creature()))),
		},
	}))
}
