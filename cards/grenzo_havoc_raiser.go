package cards

import "mtg-engine/model"

func grenzoHavocRaiser() *model.OracleCard {
	return model.Permanent(face("Grenzo, Havoc Raiser", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.DealCombatDamage(model.A(creatureYouControl()), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.ChooseOne(
					model.NewMode("Goad target creature that player controls.",
						model.On(model.TargetPermanent(controlledBy(player, creature())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })),
					model.NewMode("Exile the top card of that player's library. Until end of turn, you may cast that card and you may spend mana as though it were mana of any color to cast that spell.",
						model.Do(func(ctx model.Ctx) {
							exiled := model.Became(ctx.ExileTop(1, player))
							ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
								Scope: model.TheseObjects(exiled),
								Mod:   model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Spend: model.SpendAsThoughAnyColor},
							}}})
						})),
				)
			}).Paragraph(1),
		},
	}))
}
