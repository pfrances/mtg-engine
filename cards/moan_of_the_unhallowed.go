package cards

import "mtg-engine/model"

func moanOfTheUnhallowed() *model.OracleCard {
	return model.Sorcery(face("Moan of the Unhallowed", model.CopiableValues{
		Own:       model.CastRules{Permissions: []model.CastPermission{model.Flashback(model.Cost{Mana: cost(5, black, black)})}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(createTwoZombies)}},
	}))
}
