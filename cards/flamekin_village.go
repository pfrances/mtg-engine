package cards

import "mtg-engine/model"

func flamekinVillage() *model.OracleCard {
	return model.Permanent(face("Flamekin Village", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnlessYouReveal("As this land enters, you may reveal an Elemental card from your hand. If you don't, this land enters tapped.", model.ObjectFilter{Subtypes: model.ListOf("Elemental")}),
			model.AddsMana(one(red)),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(0, red), Tap: true},
				Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					gainUntilEndOfTurn(ctx, model.KeywordHaste, targets...)
				}),
			},
		},
	}))
}
