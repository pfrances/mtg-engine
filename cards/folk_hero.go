package cards

import "mtg-engine/model"

func folkHero() *model.OracleCard {
	commanderCreatures := youOwn(commander())
	commanderCreatures.Types = creature().Types
	sharingATypeWithIt := model.ObjectFilter{Where: func(v model.View, spell model.Object) bool {
		return model.ShareCreatureType(spell.Subtypes, v.Object(v.Source()).Subtypes)
	}}
	return model.Permanent(face("Folk Hero", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: commanderCreatures},
				Mods: []model.Mod{model.GrantAbility{Ability: model.Whenever(model.Cast(model.You(), model.A(sharingATypeWithIt)),
					model.Do(drawACard)).TriggersOnceEachTurn()}},
			}},
		},
	}))
}
