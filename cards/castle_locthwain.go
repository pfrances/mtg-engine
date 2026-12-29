package cards

import "mtg-engine/model"

func castleLocthwain() *model.OracleCard {
	return model.Permanent(face("Castle Locthwain", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnless("This land enters tapped unless you control a Swamp.", landOfType("Swamp")),
			model.AddsMana(one(black)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, black, black), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					drawACard(ctx)
					ctx.LoseLife(len(ctx.Hand(ctx.You(), model.ObjectFilter{})), ctx.You())
				}),
			},
		},
	}))
}
