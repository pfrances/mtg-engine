package cards

import "mtg-engine/model"

func dayOfJudgment() *model.OracleCard {
	return model.Sorcery(face("Day of Judgment", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: destroyAll(creature())}},
	}))
}
