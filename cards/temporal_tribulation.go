package cards

import "mtg-engine/model"

func temporalTribulation() *model.OracleCard {
	twoOfYours := model.Exactly(2, model.TargetPermanent(youControl(model.ObjectFilter{})))
	return model.Instant(face("Temporal Tribulation", model.CopiableValues{
		Own:       model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(5, model.ColorBlue)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(twoOfYours, exileUntilNextEndStep)}},
	}))
}
