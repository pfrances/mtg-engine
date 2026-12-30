package cards

import (
	"math/bits"

	"mtg-engine/model"
)

func occultEpiphany() *model.OracleCard {
	return model.Instant(face("Occult Epiphany", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(ctx.X(), ctx.You())
			var types model.TypeSet
			for _, discarded := range ctx.Discard(model.Discarding{N: ctx.X()}, ctx.You()) {
				if !discarded.To.IsHidden() { // a card discarded into a hidden zone unrevealed has no card type (701.9c)
					types |= ctx.Object(discarded.Became).Types
				}
			}
			ctx.CreateTokens(spiritToken(), bits.OnesCount16(uint16(types)))
		})}},
	}))
}
