package cards

import "mtg-engine/model"

// Silver Surfer, Galactus's Herald, a colorless commander for the deck construction tests: its color identity is empty (903.4).
func silverSurferGalactussHerald() *model.OracleCard {
	return creatureCard(face("Silver Surfer, Galactus's Herald", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				searchForNamedCard(ctx, ctx.You(), "Galactus, Devourer of Worlds")
			})).Paragraph(2),
			model.WheneverThat(model.DealCombatDamage(model.This(), model.APlayer()), func(dealt model.List[model.CombatDamage]) model.Effect {
				damage, _ := dealt.First()
				player, _ := damage.To.Player()
				return model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.AttacksPlayerIfAble{Player: player}}}})
				})
			}).Paragraph(3),
		},
	}))
}
