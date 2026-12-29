package cards

import "mtg-engine/model"

func monstrousOnslaught() *model.OracleCard {
	return model.Sorcery(face("Monstrous Onslaught", model.CopiableValues{
		Abilities: []model.Ability{
			// X is the greatest power as you cast it, which is when the division and the targets are announced (601.2d): any number is up to X, at least 1 damage each.
			model.SpellAbility{Effect: model.OnDivided(greatestPower, model.UpTo(greatestPower, model.AsRecipient(model.TargetPermanent(creature()))),
				func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })},
		},
	}))
}
