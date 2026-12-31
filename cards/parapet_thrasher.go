package cards

import (
	"slices"

	"mtg-engine/model"
)

func parapetThrasher() *model.OracleCard {
	dealsCombatDamage := model.DealCombatDamage(model.OneOrMore(dragon()).ControlledBy(model.You()), model.AnOpponent())
	return creatureCard(face("Parapet Thrasher", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.WheneverThat(dealsCombatDamage, func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				opponent, _ := damage.To.Player()
				return model.ChooseOne(
					model.NewMode("Destroy target artifact that opponent controls.",
						model.On(model.TargetPermanent(controlledBy(opponent, artifact())), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })),
					model.NewMode("This creature deals 4 damage to each other opponent.",
						model.Do(func(ctx model.Ctx) {
							others := slices.DeleteFunc(ctx.Opponents(), func(p model.PlayerID) bool { return p == opponent })
							ctx.Damage(ctx.Source(), 4, model.RecipientPlayers(others...)...)
						})),
					model.NewMode("Exile the top card of your library. You may play it this turn.",
						model.Do(func(ctx model.Ctx) {
							exiled := model.Became(ctx.ExileTop(1, ctx.You()))
							ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: playFromExile(model.TheseObjects(exiled))})
						})),
				).NotChosenThisTurn()
			}).Paragraph(2),
		},
	}))
}
