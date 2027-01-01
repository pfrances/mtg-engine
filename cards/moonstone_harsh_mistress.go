package cards

import "mtg-engine/model"

func moonstoneHarshMistress() *model.OracleCard {
	return creatureCard(face("Moonstone, Harsh Mistress", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Discards(model.You(), model.A(model.ObjectFilter{})), mayExileThatCardToPlay(model.UntilEndOfYourNextTurn)).Paragraph(2),
		},
	}))
}
