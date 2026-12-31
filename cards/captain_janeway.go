package cards

import "mtg-engine/model"

func captainJanewayEndgame() *model.OracleCard {
	officers := model.OneOrMore(model.ObjectFilter{Subtypes: model.ListOf("Officer")}).ControlledBy(model.You())
	return creatureCard(face("Captain Janeway, Endgame", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(officers, model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.CreateTokens(officerToken(), 1)
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), TapUntapped: model.NamedCost{N: 1, Filter: new(creature())}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
						Scope: model.TheseObjects{ctx.Source()}, Mod: model.CantBeBlocked{},
					}}})
				}),
			},
		},
	}))
}
