package cards

import "mtg-engine/model"

func chaosWarp() *model.OracleCard {
	return model.Instant(face("Chaos Warp", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, id := range targets {
					owner := ctx.Object(id).Owner
					ctx.PutIntoLibrary(model.LibraryPlacement{}, id)
					ctx.Shuffle(owner) // even if a commander went to the command zone instead (701.24c)
					if card, ok := revealTopCard(ctx, owner); ok && permanentCard(model.ObjectFilter{}).Matches(ctx, ctx.Object(card)) {
						ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, card)
					}
				}
			})},
		},
	}))
}

// revealTopCard has the player reveal, and returns, the top card of the player's library after a permanent was shuffled into it: a token shuffled in stays there until state-based actions are performed,
// after the spell has resolved (704.5d), and is no card (108.2b).
func revealTopCard(ctx model.Ctx, p model.PlayerID) (model.ObjectID, bool) {
	for _, id := range ctx.UnseenTopCards(p, 2) {
		if !ctx.Object(id).Token {
			ctx.Reveal(id)
			return id, true
		}
	}
	return 0, false
}
