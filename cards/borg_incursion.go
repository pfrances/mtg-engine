package cards

import "mtg-engine/model"

func borgIncursion() *model.OracleCard {
	return model.Instant(face("Borg Incursion", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(borgToken(), 2)
				color := ctx.ChooseColor(ctx.You(), model.Purpose{})
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.TheseObjects(ctx.Permanents(artifactCreatureYouControl())),
					Mods:    []model.Mod{model.GrantAbility{Ability: protectionFromColor(color)}},
				})
			})},
		},
	}))
}
