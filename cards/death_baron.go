package cards

import "mtg-engine/model"

func deathBaron() *model.OracleCard {
	theDead := where(youControl(model.ObjectFilter{}), func(v model.View, o model.Object) bool {
		return o.Subtypes.Has("Skeleton") || o.Subtypes.Has(subtypeZombie) && o.ID != v.Source()
	})
	return creatureCard(face("Death Baron", model.CopiableValues{
		Abilities: []model.Ability{getsPlusOnePlusOneAndHas(theDead, model.KeywordDeathtouch)},
	}))
}
