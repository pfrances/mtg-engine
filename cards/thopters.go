package cards

import "mtg-engine/model"

func thopterToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Thopter Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Thopter"),
		Power: 1, Toughness: 1, Keywords: model.NewKeywordSet(model.KeywordFlying),
	})
}

// createAThopter is "create a 1/1 colorless Thopter artifact creature token with flying".
func createAThopter(ctx model.Ctx) { ctx.CreateTokens(thopterToken(), 1) }
