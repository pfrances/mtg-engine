package cards

import "mtg-engine/model"

func minionOfTheMighty() *model.OracleCard {
	packTactics := func(v model.View, _ model.List[model.AttackerDeclared]) bool {
		return powerOf(v.AttackersThisCombat(v.You())) >= 6
	}
	dragonCreatureCard := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypeDragon)}
	return creatureCard(face("Minion of the Mighty", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()).If(packTactics), model.Do(func(ctx model.Ctx) {
				if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), dragonCreatureCard)); ok {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true, Attacking: true}, card)
				}
			})).Paragraph(2),
		},
	}))
}
