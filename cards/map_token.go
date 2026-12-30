package cards

import "mtg-engine/model"

// mapToken is the Map token (111.10s): a colorless Map artifact token with "{1}, {T}, Sacrifice this token: Target creature you control explores. Activate only as a sorcery.".
func mapToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Map Token", Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Map"),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:         model.Cost{Mana: model.Generic(1), Tap: true, SacrificeSelf: true},
				SorcerySpeed: true,
				Effect:       model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Explore(targets[0]) }),
			},
		},
	})
}
