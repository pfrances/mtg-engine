package cards

import "mtg-engine/model"

func worfDefiantCommander() *model.OracleCard {
	return creatureCard(face("Worf, Defiant Commander", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.CreateTokens(klingonWarriorToken(), 1) })).Paragraph(1),
			model.Whenever(model.PlayerAttacks(model.You()), model.Do(func(ctx model.Ctx) {
				exiled := model.Became(ctx.ExileTop(opponentsAttacked(ctx), ctx.You()))
				those := model.TheseObjects(exiled)
				ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{
					{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
					{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // "play": lands too
				}})
			})).Paragraph(2),
		},
	}))
}
