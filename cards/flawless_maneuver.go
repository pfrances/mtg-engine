package cards

import "mtg-engine/model"

func flawlessManeuver() *model.OracleCard {
	return model.Instant(face("Flawless Maneuver", model.CopiableValues{
		AlternativeCosts: []model.AlternativeCost{model.WithoutPayingManaCost().If(func(v model.View) bool {
			return len(v.Permanents(commanderYouControl())) > 0
		})},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(ctx.Permanents(creatureYouControl())), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordIndestructible)}}})
			})},
		},
	}))
}
