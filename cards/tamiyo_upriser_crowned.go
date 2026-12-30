package cards

import "mtg-engine/model"

func tamiyoUpriserCrowned() *model.OracleCard {
	return model.Permanent(face("Tamiyo, Upriser Crowned", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordDoubleStrike, model.KeywordHaste),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(becomeMonarch)).Paragraph(2),
			model.WheneverThat(model.While(youreTheMonarch, model.DealCombatDamage(model.OneOrMore(creature()), model.You())), model.DoThat(func(ctx model.Ctx, dealt model.List[model.CombatDamage]) {
				var creatures []model.ObjectID
				for d := range dealt.All {
					creatures = append(creatures, d.Source)
				}
				ctx.Tap(creatures...)
				ctx.PutCounters(model.CounterKindStun, 1, creatures...)
			})).Paragraph(3),
		},
	}))
}
