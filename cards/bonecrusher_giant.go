package cards

import "mtg-engine/model"

func bonecrusherGiant() *model.OracleCard {
	giant := model.Permanent(face("Bonecrusher Giant", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesTheTargetOf(model.This(), model.A(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, targeted model.List[model.BecameTarget]) {
				e, _ := targeted.First()
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(ctx.Object(e.Of).Controller))
			})).Paragraph(1),
		},
	}))
	stomp := model.Instant(face("Stomp", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 2, targets...) })},
		},
	}))
	return model.PartlyWired(model.Adventurer(giant, stomp), "Stomp's \"Damage can't be prevented this turn\": the engine prevents no damage yet")
}
