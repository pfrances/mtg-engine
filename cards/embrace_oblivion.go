package cards

import "mtg-engine/model"

func embraceOblivion() *model.OracleCard {
	sacrifice := artifactOrCreature()
	return model.Sorcery(face("Embrace Oblivion", model.CopiableValues{
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrifice}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
				return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Spacecraft")
			})), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })},
		},
	}))
}
