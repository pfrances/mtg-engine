package cards

import "mtg-engine/model"

func horta() *model.OracleCard {
	return model.Permanent(face("Horta", model.CopiableValues{
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Abilities: []model.Ability{model.Typecycling(model.Cost{Mana: model.ManaCost{Generic: 2}}, basicLand())},
	}))
}
