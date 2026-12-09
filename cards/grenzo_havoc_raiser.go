package cards

import "mtg-engine/model"

// Whenever a creature you control deals combat damage to a player, choose one —
// • Goad target creature that player controls.
// • Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.
func grenzoHavocRaiser() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Grenzo, Havoc Raiser", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.A(creatureYouControl()), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.ChooseOne(
					model.NewMode("Goad target creature that player controls.",
						model.On(model.TargetPermanent(controlledBy(player, creature())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })),
					model.NewMode("Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.",
						model.Do(func(ctx model.Ctx) { ctx.ExileTop(1, player) })),
				)
			}).Paragraph(1),
		},
	})), "the permission to cast the card its second mode exiles, which stays exiled")
}
