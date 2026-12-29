package cards

import "mtg-engine/model"

func lilianaDeathsMajesty() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Liliana, Death's Majesty", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				createAZombie(ctx)
				ctx.Mill(2, ctx.You())
			})),
			model.LoyaltyAbility(-3, model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{ThatIs: []model.Mod{model.AddSubtypes{Subtypes: model.ListOf(subtypeZombie)}}}, targets...)
			})),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(nonZombie(creature()))...)
			})),
		},
	})), "the creature its −3 returns being black in addition to its other colors: the engine has no color-changing effect (#136)")
}
