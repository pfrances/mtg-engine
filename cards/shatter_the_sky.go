package cards

import (
	"slices"

	"mtg-engine/model"
)

func shatterTheSky() *model.OracleCard {
	return model.Sorcery(face("Shatter the Sky", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				powerful := ctx.Permanents(withPowerAtLeast(creature(), 4))
				draws := slices.DeleteFunc(ctx.Players(), func(p model.PlayerID) bool {
					return !slices.ContainsFunc(powerful, func(id model.ObjectID) bool { return ctx.Object(id).Controller == p })
				})
				ctx.Draw(1, draws...)
				ctx.Destroy(ctx.Permanents(creature())...)
			})},
		},
	}))
}
