package cards

import "mtg-engine/model"

func assimilateTheWounded() *model.OracleCard {
	return model.Instant(face("Assimilate the Wounded", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.UpToOneForEachOpponent(model.TargetCardIn(model.ZoneGraveyard, diedThisTurn(creature()))),
				func(ctx model.Ctx, cards []model.ObjectID) { assimilate(ctx, cards...) })},
		},
	}))
}
