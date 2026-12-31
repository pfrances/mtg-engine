package cards

import (
	"slices"

	"mtg-engine/model"
)

func dragonhawkFatesTempest() *model.OracleCard {
	exileAndPlay := model.Do(func(ctx model.Ctx) {
		x := len(ctx.Permanents(youControl(withPowerAtLeast(creature(), 4))))
		those := model.Became(ctx.ExileTop(x, ctx.You()))
		ctx.Link(those...)
		ctx.Create(model.UntilYourNextEndStep, model.Continuous{Rules: playFromExile(model.TheseObjects(those))})
		ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) {
			// "Those cards that are still exiled": one that has left exile since is a new object, which isn't linked (400.7, 607.2a).
			linked := ctx.Linked()
			still := 0
			for _, id := range those {
				if slices.Contains(linked, id) {
					still++
				}
			}
			ctx.Damage(ctx.Source(), 2*still, model.RecipientPlayers(ctx.Opponents()...)...)
		})))
	})
	return creatureCard(face("Dragonhawk, Fate's Tempest", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), exileAndPlay).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), exileAndPlay).Paragraph(2),
		},
	}))
}
