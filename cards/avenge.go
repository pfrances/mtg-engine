package cards

import (
	"slices"

	"mtg-engine/model"
)

func avenge() *model.OracleCard {
	attackedYou := func(v model.View, _ model.AnnouncedCasting) bool {
		return slices.ContainsFunc(v.OpponentsIncludingLeft(), func(p model.PlayerID) bool { return v.AttackedDuringLastTurn(p, v.You()) })
	}
	return model.Sorcery(face("Avenge", model.CopiableValues{
		Cast: model.CostsLessIf(2, attackedYou),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			destroyed := ctx.Destroy(ctx.Permanents(creature())...)
			ctx.GainLife(len(destroyed), ctx.You())
		})}},
	}))
}
