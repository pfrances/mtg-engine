package cards

import "mtg-engine/model"

func buriedRuin() *model.OracleCard {
	return model.Permanent(face("Buried Ruin", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(2), Tap: true, SacrificeSelf: true}, Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(artifact())),
				func(ctx model.Ctx, cards []model.ObjectID) { ctx.ReturnToHand(cards...) })},
		},
	}))
}
