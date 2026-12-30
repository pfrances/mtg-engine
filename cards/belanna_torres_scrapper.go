package cards

import "mtg-engine/model"

func belannaTorresScrapper() *model.OracleCard {
	return creatureCard(face("B'Elanna Torres, Scrapper", model.CopiableValues{
		Keywords: keywords(model.KeywordVigilance, model.KeywordTrample),
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Surveil(ctx.You(), 2)
					if !revealsAnArtifact(ctx) || len(ctx.Draw(1, ctx.You())) == 0 {
						ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, ctx.Source())
					}
				}),
			},
		},
	}))
}

// revealsAnArtifact has you reveal the top card of your library if you choose to, and reports whether an artifact card was revealed (701.20a).
func revealsAnArtifact(ctx model.Ctx) bool {
	if len(ctx.UnseenTopCards(ctx.You(), 1)) == 0 || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionReveal}) {
		return false
	}
	return ctx.Object(revealTop(ctx, ctx.You(), 1)[0]).Types.Has(model.CardTypeArtifact)
}
