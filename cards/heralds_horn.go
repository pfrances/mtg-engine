package cards

import "mtg-engine/model"

func heraldsHorn() *model.OracleCard {
	return model.Permanent(face("Herald's Horn", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters(chooseType),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(1, yourCreatureSpellsOfChosenType)}}}},
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				top := ctx.LookAtTop(ctx.You(), 1)
				if len(top) == 0 {
					return
				}
				if !ofChosenType(creature()).Matches(ctx, ctx.Object(top[0])) || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}) {
					return
				}
				ctx.Reveal(top...)
				ctx.PutIntoHand(top...)
			})).Paragraph(3),
		},
	}))
}

// yourCreatureSpellsOfChosenType is "creature spells you cast of the chosen type".
func yourCreatureSpellsOfChosenType(v model.View, c model.AnnouncedCasting) bool {
	return c.Player == v.You() && ofChosenType(creature()).Matches(v, c.Spell)
}
