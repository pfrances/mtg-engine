package cards

import "mtg-engine/model"

func professionalFaceBreaker() *model.OracleCard {
	return creatureCard(face("Professional Face-Breaker", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(2),
			model.ActivatedAbility{
				Cost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Subtypes: model.ListOf("Treasure")}}},
				Effect: model.Do(func(ctx model.Ctx) {
					those := model.TheseObjects(model.Became(ctx.ExileTop(1, ctx.You())))
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{
						{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
						{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // "play": lands too
					}})
				}),
			},
		},
	}))
}
