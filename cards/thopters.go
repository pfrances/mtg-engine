package cards

import "mtg-engine/model"

func thopterToken() model.Token {
	return model.CreatureToken(1, 1, 0, "Thopter").Also(model.CardTypeArtifact).With(model.KeywordFlying)
}

// createAThopter is "create a 1/1 colorless Thopter artifact creature token with flying".
func createAThopter(ctx model.Ctx) { ctx.CreateTokens(thopterToken(), 1) }
