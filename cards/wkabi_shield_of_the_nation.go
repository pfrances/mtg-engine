package cards

import "mtg-engine/model"

func wkabiShieldOfTheNation() *model.OracleCard {
	bigArtifact := youControlA(withManaValueAtLeast(artifact(), 4))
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
func rhinoToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Rhino Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Rhino"),
		Power: 4, Toughness: 4, ColorIndicator: model.NewColors(model.ColorGreen), Keywords: keywords(model.KeywordTrample),
	})
}
