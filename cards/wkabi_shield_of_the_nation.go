package cards

import "mtg-engine/model"

func wkabiShieldOfTheNation() *model.OracleCard {
	bigArtifact := youControlA(withManaValue(artifact(), model.AtLeast(4)))
	attack := model.Attacks(model.OneOrMore(youOwn(commander())).ControlledBy(model.You())).If(func(v model.View, _ model.List[model.AttackerDeclared]) bool {
		return bigArtifact(v)
	})
	return creatureCard(face("W'Kabi, Shield of the Nation", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(attack, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(rhinoToken(), 1) })).Paragraph(2),
		},
	}))
}

// rhinoToken is a 4/4 green Rhino creature token with trample.
func rhinoToken() model.Token {
	return model.CreatureToken(4, 4, model.NewColors(model.ColorGreen), "Rhino").With(model.KeywordTrample)
}
