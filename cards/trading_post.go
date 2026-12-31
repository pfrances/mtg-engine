package cards

import "mtg-engine/model"

func tradingPost() *model.OracleCard {
	return model.Permanent(face("Trading Post", model.CopiableValues{
		Abilities: []model.Ability{
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true, Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}}, Effect: youGainLife(4)},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true, Life: 1}, Effect: model.Do(func(ctx model.Ctx) { ctx.CreateTokens(goatToken(), 1) })},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(artifact())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) })},
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1), Tap: true, SacrificeN: model.NamedCost{N: 1, Filter: new(artifact())}}, Effect: model.Do(drawACard)},
		},
	}))
}

// goatToken is a 0/1 white Goat creature token.
func goatToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Goat Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Goat"), Toughness: 1,
		ColorIndicator: model.NewColors(model.ColorWhite),
	})
}
