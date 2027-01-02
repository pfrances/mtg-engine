package cards

import "mtg-engine/model"

func kangPrime() *model.OracleCard {
	suspendTheNextNonland := model.Do(func(ctx model.Ctx) {
		if _, found := exileFromTopUntil(ctx, ctx.You(), func(o model.Object) bool { return !o.Types.Has(model.CardTypeLand) }); found != 0 {
			putTimeCountersAndGainSuspend(ctx, found)
		}
	})
	return creatureCard(face("Kang Prime", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			// "Enters or attacks" is two trigger events, so two abilities of one paragraph (603.2).
			model.Whenever(model.Enters(model.This()), suspendTheNextNonland).Paragraph(2),
			model.Whenever(model.Attacks(model.This()), suspendTheNextNonland).Paragraph(2),
		},
	}))
}
