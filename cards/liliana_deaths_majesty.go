package cards

import "mtg-engine/model"

func lilianaDeathsMajesty() *model.OracleCard {
	zombie := model.ListOf("Zombie")
	return model.PartlyWired(model.Permanent(face("Liliana, Death's Majesty", model.CopiableValues{
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(zombieToken(), 1)
				ctx.Mill(2, ctx.You())
			})),
			model.LoyaltyAbility(-3, model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{ThatIs: []model.Mod{model.AddSubtypes{Subtypes: zombie}}}, targets...)
			})),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(nonZombie(creature()))...)
			})),
		},
	})), "the creature its −3 returns being black in addition to its other colors: the engine has no color-changing effect (#136)")
}

func zombieToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zombie Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Zombie"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack),
	})
}
