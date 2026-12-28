package cards

import "mtg-engine/model"

func giantSpaceAmoeba() *model.OracleCard {
	return creatureCard(face("Giant Space Amoeba", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(model.Attacks(model.This()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				attack, _ := attacks.First()
				return model.On(model.TargetPermanent(controlledBy(attack.Defending, creature())), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -3})}}})
					ctx.CreateTokenCopies(ctx.Source(), nil) // as it last was if it left (608.2h)
				})
			}).Paragraph(2),
		},
	}))
}
