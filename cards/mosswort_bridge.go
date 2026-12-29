package cards

import "mtg-engine/model"

func mosswortBridge() *model.OracleCard {
	return model.Permanent(face("Mosswort Bridge", model.CopiableValues{
		Abilities: []model.Ability{
			model.Hideaway(4).Paragraph(1),
			model.EntersTapped(),
			model.AddsMana(one(green)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, green), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					if totalPower(ctx, ctx.Permanents(youControl(creature()))) < 10 {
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
