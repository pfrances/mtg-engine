package cards

import (
	"slices"

	"mtg-engine/model"
)

func archangelAvacyn() *model.OracleCard {
	archangel := model.Permanent(face("Archangel Avacyn", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlash, model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(youControl(nonAngel(creature())))), model.Do(func(ctx model.Ctx) {
				avacyn := ctx.Source()
				ctx.CreateDelayedTrigger(model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), model.Do(func(ctx model.Ctx) { ctx.Transform(avacyn) })))
			})).Paragraph(4),
		},
	}))
	purifier := model.Permanent(face("Avacyn, the Purifier", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Whenever(model.Transforms(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Damage(ctx.Source(), 3, slices.Concat(model.RecipientObjects(ctx.Permanents(another(creature()))...), model.RecipientPlayers(ctx.Opponents()...))...)
			})).Paragraph(2),
		},
	}))
	return model.PartlyWired(model.NonmodalDFC(archangel, purifier), "its enters ability, \"creatures you control gain indestructible until end of turn\": the engine has no grant to creatures until end of turn")
}
