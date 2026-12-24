package cards

import (
	"slices"

	"mtg-engine/model"
)

func fracturedIdentity() *model.OracleCard {
	return model.Sorcery(face("Fractured Identity", model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeLand)}),
			func(ctx model.Ctx, targets []model.ObjectID) {
				for _, target := range targets {
					controller := ctx.Object(target).Controller
					ctx.Exile(target)
					others := slices.DeleteFunc(ctx.Players(), func(p model.PlayerID) bool { return p == controller })
					ctx.CreateTokenCopies(target, nil, others...)
				}
			})}},
	}))
}
