package cards

import "mtg-engine/model"

func hazoretsMonument() *model.OracleCard {
	return model.Permanent(face("Hazoret's Monument", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, creatureSpellYouCast(red))}}}},
			model.Whenever(model.Cast(model.You(), model.A(creature())), model.Do(mayDiscardThenDraw)).Paragraph(2),
		},
	}))
}

// mayDiscardThenDraw is "you may discard a card. If you do, draw a card." (118.12).
func mayDiscardThenDraw(ctx model.Ctx) {
	if len(ctx.Hand(ctx.You(), model.ObjectFilter{})) > 0 && ctx.MayPay(ctx.You(), model.Purpose{Action: model.ActionDiscard}) {
		ctx.Discard(model.Discarding{N: 1}, ctx.You())
		drawACard(ctx)
	}
}
