package cards

import "mtg-engine/model"

func sharedAnimosity() *model.OracleCard {
	return model.Permanent(face("Shared Animosity", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Attacks(model.A(creatureYouControl())), model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
				a, _ := attacks.First()
				it, sharing := ctx.Object(a.Attacker), 0 // as it last was, if it is gone (608.2h)
				for _, id := range ctx.Permanents(attackingCreature()) {
					if id != a.Attacker && model.ShareCreatureType(it.Subtypes, ctx.Object(id).Subtypes) {
						sharing++
					}
				}
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{a.Attacker}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: sharing})}}})
			})).Paragraph(1),
		},
	}))
}
