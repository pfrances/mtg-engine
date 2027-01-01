package cards

import "mtg-engine/model"

func ladyLokiAgentOfChaos() *model.OracleCard {
	instantSorceryOrVillain := model.ObjectFilter{Where: func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeInstant) || o.Types.Has(model.CardTypeSorcery) || o.Subtypes.Has("Villain")
	}}
	return model.Permanent(face("Lady Loki, Agent of Chaos", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.CastNth(model.You(), 1, instantSorceryOrVillain), model.DoThat(func(ctx model.Ctx, casts model.List[model.SpellCast]) {
				cast, _ := casts.First()
				value := ctx.Object(cast.Spell).ManaValue()
				ctx.Exile(cast.Spell)
				_, found := exileFromTopUntil(ctx, ctx.You(), func(o model.Object) bool { return !o.Types.Has(model.CardTypeLand) })
				if found == 0 {
					return
				}
				difference := value - ctx.Object(found).ManaValue()
				ctx.Damage(ctx.Source(), max(difference, -difference), model.RecipientPlayers(ctx.Opponents()...)...)
				ctx.MayCastWithoutPaying(found, model.AtLeast(0))
			})).Paragraph(1),
		},
	}))
}
