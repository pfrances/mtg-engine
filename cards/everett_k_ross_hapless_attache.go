package cards

import "mtg-engine/model"

func everettKRossHaplessAttache() *model.OracleCard {
	twoOrMore := func(_ model.View, attacks model.List[model.AttackerDeclared]) bool { return attacks.Len() >= 2 }
	return creatureCard(face("Everett K. Ross, Hapless Attaché", model.CopiableValues{
		Abilities: []model.Ability{
			commanderCreaturesYouControlGet(1, model.KeywordLifelink),
			model.Whenever(model.PlayerAttacks(model.AnOpponent(), model.You()).If(twoOrMore), model.Do(drawACard)).Paragraph(2),
		},
	}))
}
