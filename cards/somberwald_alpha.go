package cards

import "mtg-engine/model"

func somberwaldAlpha() *model.OracleCard {
	return creatureCard(face("Somberwald Alpha", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesBlocked(model.A(creatureYouControl())), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{b.Attacker}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(1, green)},
				Effect: model.On(model.TargetPermanent(creatureYouControl()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: keywords(model.KeywordTrample)}}})
				}),
			},
		},
	}))
}
