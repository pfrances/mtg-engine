package cards

import (
	"slices"

	"mtg-engine/model"
)

func spinerockKnoll() *model.OracleCard {
	return model.Permanent(face("Spinerock Knoll", model.CopiableValues{
		Abilities: []model.Ability{
			model.Hideaway(4).Paragraph(1),
			model.EntersTapped(),
			model.AddsMana(one(red)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, red), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					if !slices.ContainsFunc(ctx.OpponentsIncludingLeft(), func(p model.PlayerID) bool { return ctx.DamageDealtTo(p) >= 7 }) {
						return
					}
					for _, id := range ctx.Linked() {
						ctx.MayPlayWithoutPaying(id)
					}
				}),
			},
		},
	}))
}
