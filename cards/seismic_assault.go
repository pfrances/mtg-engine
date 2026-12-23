package cards

import "mtg-engine/model"

func seismicAssault() *model.OracleCard {
	return model.Permanent(face("Seismic Assault", model.CopiableValues{
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}}},
			Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), 2, targets...)
			}),
		}},
	}))
}
