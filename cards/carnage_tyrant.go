package cards

import "mtg-engine/model"

func carnageTyrant() *model.OracleCard {
	return creatureCard(face("Carnage Tyrant", model.CopiableValues{
		Keywords:     keywords(model.KeywordTrample, model.KeywordHexproof),
		Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
	}))
}
