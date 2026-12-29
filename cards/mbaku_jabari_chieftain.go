package cards

import "mtg-engine/model"

func mbakuJabariChieftain() *model.OracleCard {
	return model.Permanent(face("M'Baku, Jabari Chieftain", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd).If(func(v model.View, _ model.StepBegan) bool { return thereIsNoMonarch(v) }),
				model.On(model.TargetOpponent(), func(ctx model.Ctx, opponents []model.PlayerID) { ctx.BecomeMonarch(opponents[0]) })).Paragraph(1),
			model.WheneverThat(model.Attacks(model.A(creature()), model.AnOpponent()).If(func(v model.View, attacks model.List[model.AttackerDeclared]) bool {
				a, _ := attacks.First()
				monarch, ok := v.Monarch()
				return ok && monarch == a.Defending
			}), model.DoThat(func(ctx model.Ctx, attacks model.List[model.AttackerDeclared]) {
				a, _ := attacks.First()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{a.Attacker}, Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}, model.AddKeywords{Keywords: keywords(model.KeywordTrample)},
				}})
			})).Paragraph(2),
		},
	}))
}
