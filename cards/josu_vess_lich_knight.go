package cards

import "mtg-engine/model"

func josuVessLichKnight() *model.OracleCard {
	kicked := func(v model.View, _ model.List[model.EnteredZone]) bool {
		return v.Object(v.Source()).OptionalPaid.Kicked > 0
	}
	return creatureCard(face("Josu Vess, Lich Knight", model.CopiableValues{
		Keywords:      keywords(model.KeywordMenace),
		OptionalCosts: []model.OptionalCost{model.Kicker(cost(5, black))},
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()).If(kicked), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(zombieKnightToken(), 8) })).Paragraph(3),
		},
	}))
}

// zombieKnightToken is a 2/2 black Zombie Knight creature token with menace.
func zombieKnightToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Zombie Knight Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeZombie, "Knight"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack), Keywords: keywords(model.KeywordMenace),
	})
}
