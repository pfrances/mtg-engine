package cards

import "mtg-engine/model"

// +1: Create a 2/2 black Zombie creature token. Mill two cards.
// −3: Return target creature card from your graveyard to the battlefield. That creature is a black Zombie in addition to its other colors and types.
// (The creature isn't black: the engine has no color-changing effects; TODO(#136).)
// −7: Destroy all non-Zombie creatures.
func lilianaDeathsMajesty() *model.OracleCard {
	zombie := model.ListOf("Zombie")
	return model.Permanent(model.CopiableValues{
		Name: "Liliana, Death's Majesty", ManaCost: cost(3, black, black),
		Oracle: "+1: Create a 2/2 black Zombie creature token. Mill two cards.\n" +
			"−3: Return target creature card from your graveyard to the battlefield. That creature is a black Zombie in addition to its other colors and types.\n" +
			"−7: Destroy all non-Zombie creatures.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Liliana"), Loyalty: 5,
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(zombieToken(), 1)
				ctx.Mill(2, ctx.You())
			})),
			model.LoyaltyAbility(-3, model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(creature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefieldThatIs([]model.Mod{model.AddSubtypes{Subtypes: zombie}}, targets...)
			})),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(nonZombie(creature()))...)
			})),
		},
	})
}

// zombieToken is the Zombie token: a 2/2 black Zombie creature token.
func zombieToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zombie Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Zombie"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack),
	})
}
