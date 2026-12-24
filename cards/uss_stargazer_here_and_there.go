package cards

import "mtg-engine/model"

func ussStargazerHereAndThere() *model.OracleCard {
	const stargazer = "U.S.S. Stargazer, Here and There"
	exileAtEndOfCombat := func(ctx model.Ctx) {
		created := ctx.CreateTokensAs(model.Entering{Tapped: true, Attacking: true}, spacecraftIllusionToken(), 1)
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepEndOfCombat), model.Do(func(ctx model.Ctx) { ctx.Exile(created...) })))
	}
	return model.Permanent(face(stargazer, model.CopiableValues{
		Abilities: append([]model.Ability{model.Station()}, model.Stations(model.StationSymbol{
			N: 6, Keywords: model.NewKeywordSet(model.KeywordFlying), PT: ptBox(stargazer),
			Abilities: []model.Ability{model.Whenever(model.Attacks(model.This()), model.Do(exileAtEndOfCombat)).Paragraph(3)},
		})...),
	}))
}

// spacecraftIllusionToken is a "4/3 colorless Spacecraft Illusion artifact creature token with flying".
func spacecraftIllusionToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Spacecraft Illusion Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Spacecraft", "Illusion"),
		Power: 4, Toughness: 3, Keywords: keywords(model.KeywordFlying),
	})
}
