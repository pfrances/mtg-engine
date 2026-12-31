package cards

import "mtg-engine/model"

func misterFantasticReedRichards() *model.OracleCard {
	return creatureCard(face("Mister Fantastic, Reed Richards", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.OneOrMore(token(model.ObjectFilter{})).ControlledBy(model.You())), model.Do(mayDrawACard)).Paragraph(2),
		},
	}))
}
