package cards

import "mtg-engine/model"

func locutusTheOneWhoSpeaks() *model.OracleCard {
	discard := model.ActivatedAbility{
		Cost: model.Cost{Mana: cost(0, model.ColorWhite, model.ColorBlack), DiscardSelf: true},
		Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Damage(ctx.Source(), 2, model.RecipientObjects(targets...)...)
			ctx.GainLife(2, ctx.You())
		}),
	}
	return creatureCard(face("Locutus, the One Who Speaks", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: artifactCreatureYouControl()},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
			discard,
		},
	}))
}
