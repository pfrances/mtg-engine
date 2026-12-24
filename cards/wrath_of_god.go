package cards

import "mtg-engine/model"

// wrathOfGod destroys all creatures. That they can't be regenerated says nothing here, as the engine has no regeneration (701.19).
func wrathOfGod() *model.OracleCard {
	return model.Sorcery(face("Wrath of God", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(creature())...) })}},
	}))
}
