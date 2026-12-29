package cards

import "mtg-engine/model"

func lilianasReaver() *model.OracleCard {
	return creatureCard(face("Liliana's Reaver", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				d, _ := dealt.First()
				player, _ := d.To.Player()
				ctx.Discard(model.Discarding{N: 1}, player)
				ctx.CreateTokensAs(model.Entering{Tapped: true}, zombieToken(), 1)
			})).Paragraph(2),
		},
	}))
}
