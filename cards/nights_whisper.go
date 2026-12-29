package cards

import "mtg-engine/model"

func nightsWhisper() *model.OracleCard {
	return model.Sorcery(face("Night's Whisper", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				youDrawAndLose(ctx, 2)
			})},
		},
	}))
}
