package cards

import "mtg-engine/model"

func mutilate() *model.OracleCard {
	return model.Sorcery(face("Mutilate", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			x := swampsYouControl(ctx)
			ctx.Create(model.UntilEndOfTurn, model.Continuous{
				Objects: model.TheseObjects(ctx.Permanents(creature())),
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}},
			})
		})}},
	}))
}
