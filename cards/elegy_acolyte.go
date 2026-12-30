package cards

import "mtg-engine/model"

func elegyAcolyte() *model.OracleCard {
	warped := model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.AlternativeCost == model.AlternativeCostKindWarp }}
	void := func(v model.View, _ model.StepBegan) bool {
		return v.PermanentsLeft(nonland()) > 0 || v.SpellsCast(warped) > 0
	}
	return model.Permanent(face("Elegy Acolyte", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Whenever(model.DealCombatDamage(model.OneOrMore(creature()).ControlledBy(model.You()), model.APlayer()), model.Do(func(ctx model.Ctx) {
				youDrawAndLose(ctx, 1)
			})).Paragraph(2),
			model.Whenever(model.BeginningOf(model.You(), model.StepEnd).If(void), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(robotToken(), 1)
			})).Paragraph(3),
		},
	}))
}
