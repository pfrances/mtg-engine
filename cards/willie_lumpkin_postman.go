package cards

import "mtg-engine/model"

func willieLumpkinPostman() *model.OracleCard {
	return creatureCard(face("Willie Lumpkin, Postman", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{}}}}},
			model.WheneverThat(model.DealCombatDamage(model.This(), model.AnOpponent()), model.DoThat(drawWithThatPlayer)).Paragraph(2),
		},
	}))
}

// drawWithThatPlayer is "you draw a card and that player may draw a card. If they do, that player can't attack you or permanents you control during their next turn.".
func drawWithThatPlayer(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
	drawACard(ctx)
	for d := range dealt.All {
		p, _ := d.To.Player()
		if !ctx.May(p, model.Purpose{Action: model.ActionDraw}) {
			continue
		}
		ctx.Draw(1, p)
		ctx.Create(model.UntilEndOfNextTurnOf(p), model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: controlledBy(p, creature())}, Mod: model.CantAttackYou{}}}})
	}
}
