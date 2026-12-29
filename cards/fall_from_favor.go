package cards

import "mtg-engine/model"

func fallFromFavor() *model.OracleCard {
	enchanted := model.ObjectFilter{AttachedToSource: true}
	// With no monarch the static ability does nothing (726.5).
	ofAPlayerWhoIsntTheMonarch := where(enchanted, func(v model.View, o model.Object) bool {
		monarch, ok := v.Monarch()
		return ok && o.Controller != monarch
	})
	target := creature()
	return model.Permanent(face("Fall from Favor", model.CopiableValues{
		Enchant: &target,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Tap(ctx.Object(ctx.Source()).AttachedTo)
				becomeMonarch(ctx)
			})).Paragraph(2),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: ofAPlayerWhoIsntTheMonarch}, Mod: model.DoesntUntap{}}}}},
		},
	}))
}
