package cards

import "mtg-engine/model"

func hiddenHideout() *model.OracleCard {
	withACounter := creatureYouControl()
	withACounter.Where = func(_ model.View, o model.Object) bool { return !o.Counters.IsZero() }
	return model.Permanent(face("Hidden Hideout", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTapped(),
			addsCommanderIdentityColor(),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.On(model.TargetPermanent(withACounter), func(ctx model.Ctx, targets []model.ObjectID) {
					gainUntilEndOfTurn(ctx, model.KeywordLifelink, targets...)
				}),
			},
		},
	}))
}
