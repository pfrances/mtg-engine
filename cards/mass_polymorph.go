package cards

import "mtg-engine/model"

func massPolymorph() *model.OracleCard {
	return model.Sorcery(face("Mass Polymorph", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			putThatManyCreatureCardsOntoTheBattlefield(ctx, exileYourCreatures(ctx))
		})}},
	}))
}
