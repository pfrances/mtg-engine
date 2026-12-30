package cards

import "mtg-engine/model"

func padeemConsulOfInnovation() *model.OracleCard {
	return creatureCard(face("Padeem, Consul of Innovation", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: youControl(artifact())},
				Mods:    []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordHexproof)}},
			}},
			model.Whenever(
				model.BeginningOf(model.You(), model.StepUpkeep).If(func(v model.View, _ model.StepBegan) bool { return youControlTheGreatestArtifact(v) }),
				model.Do(drawACard),
			).Paragraph(2),
		},
	}))
}

// youControlTheGreatestArtifact is "you control the artifact with the greatest mana value or tied for the greatest mana value" (202.3).
func youControlTheGreatestArtifact(v model.View) bool {
	greatest, yours := -1, false
	for _, id := range v.Permanents(artifact()) {
		o := v.Object(id)
		switch mv := o.ManaValue(); {
		case mv > greatest:
			greatest, yours = mv, o.Controller == v.You()
		case mv == greatest:
			yours = yours || o.Controller == v.You()
		}
	}
	return yours
}
