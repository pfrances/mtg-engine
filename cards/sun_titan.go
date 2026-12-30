package cards

import "mtg-engine/model"

func sunTitan() *model.OracleCard {
	cheapPermanent := where(permanentCard(youOwn(model.ObjectFilter{})), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 3 })
	giveBack := mayPutOntoTheBattlefield(model.TargetCardIn(model.ZoneGraveyard, cheapPermanent))
	return creatureCard(face("Sun Titan", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), giveBack).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), giveBack).Paragraph(2),
		},
	}))
}
