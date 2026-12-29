package cards

import "mtg-engine/model"

// What several cards say of the Swamps you control.

// swampsYouControl is "the number of Swamps you control".
func swampsYouControl(v model.View) int {
	return len(v.Permanents(youControl(landOfType("Swamp"))))
}

// corrupting is "[this] deals X damage to target [what matches] and you gain X life, where X is the number of Swamps you control".
func corrupting(name string, f model.ObjectFilter) *model.OracleCard {
	return model.Instant(face(name, model.CopiableValues{
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(f), func(ctx model.Ctx, targets []model.ObjectID) {
			x := swampsYouControl(ctx)
			ctx.Damage(ctx.Source(), x, model.RecipientObject(targets[0]))
			ctx.GainLife(x, ctx.You())
		})}},
	}))
}
