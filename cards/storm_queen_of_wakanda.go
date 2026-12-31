package cards

import "mtg-engine/model"

func stormQueenOfWakanda() *model.OracleCard {
	power := func(ctx model.Ctx) int { return max(0, ctx.Object(ctx.Source()).Power) } // 107.1b
	flier := creature()
	flier.Keywords = keywords(model.KeywordFlying)
	return creatureCard(face("Storm, Queen of Wakanda", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.On(model.TargetPermanent(another(attackingCreature())), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.AddKeywords{Keywords: keywords(model.KeywordFlying)},
					model.ModifyPT{PT: model.Fixed(model.PT{Power: power(ctx)})},
				}})
			})).Paragraph(2),
			model.WheneverThat(model.Attacks(model.A(flier), model.You()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				return model.Do(func(ctx model.Ctx) {
					if attack, ok := attacks.First(); ok {
						ctx.Damage(ctx.Source(), power(ctx), model.RecipientObject(attack.Attacker))
					}
				})
			}).Paragraph(3),
		},
	}))
}
