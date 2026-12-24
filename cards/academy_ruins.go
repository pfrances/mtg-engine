package cards

import "mtg-engine/model"

func academyRuins() *model.OracleCard {
	return model.Permanent(face("Academy Ruins", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorColorless)),
			model.ActivatedAbility{Cost: model.Cost{Mana: cost(1, blue), Tap: true}, Effect: model.On(model.TargetCardIn(model.ZoneGraveyard, youOwn(artifact())),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, targets...)
				})},
		},
	}))
}
