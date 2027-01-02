package cards

import "mtg-engine/model"

func vanishingVerse() *model.OracleCard {
	return model.Instant(face("Vanishing Verse", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(monocolored(model.ObjectFilter{})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
			})},
		},
	}))
}

// monocolored is what the filter says, "monocolored": exactly one color (105.2a).
func monocolored(f model.ObjectFilter) model.ObjectFilter {
	return where(f, func(_ model.View, o model.Object) bool { return o.Colors.Count() == 1 })
}
