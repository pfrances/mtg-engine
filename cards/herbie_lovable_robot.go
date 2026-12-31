package cards

import "mtg-engine/model"

// youveCastANoncreatureSpell is the intervening "if you've cast a noncreature spell this turn" (603.4).
func youveCastANoncreatureSpell[T any](v model.View, _ T) bool {
	return v.SpellsCast(youControl(noncreature())) > 0
}

func herbieLovableRobot() *model.OracleCard {
	return creatureCard(face("H.E.R.B.I.E., Lovable Robot", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepBeginningOfCombat).If(youveCastANoncreatureSpell[model.StepBegan]), model.Do(func(ctx model.Ctx) {
				ctx.Surveil(ctx.You(), 1)
			})).Paragraph(2),
			model.AddsMana(one(model.ColorColorless)),
			model.ManaAbility{Cost: model.Cost{Mana: cost(1), Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}
