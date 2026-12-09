package cards

import "mtg-engine/model"

// Deathtouch. Whenever a creature you control with deathtouch deals combat damage to a player, that player gets two poison counters.
func fynnTheFangbearer() *model.OracleCard {
	return model.Permanent(face("Fynn, the Fangbearer", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordDeathtouch),
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.A(withDeathtouch(creatureYouControl())), model.APlayer()), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				d, _ := dealt.First()
				player, _ := d.To.Player()
				ctx.GetCounters(model.CounterKindPoison, 2, player)
			})).Paragraph(2),
		},
	}))
}
