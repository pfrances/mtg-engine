package cards

import "mtg-engine/model"

func puppetMasterStringPuller() *model.OracleCard {
	goaded := creature()
	goaded.Goaded = true
	return model.Permanent(face("Puppet Master, String Puller", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.You()), model.On(model.TargetPermanent(anOpponentControls(creature())),
				func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Goad(targets...)
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBlock{}}}})
				})).Paragraph(1),
			model.Whenever(model.DealCombatDamage(model.OneOrMore(goaded), model.AnOpponent()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(2),
		},
	}))
}
