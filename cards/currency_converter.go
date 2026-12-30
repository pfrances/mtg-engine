package cards

import (
	"slices"

	"mtg-engine/model"
)

func currencyConverter() *model.OracleCard {
	return model.Permanent(face("Currency Converter", model.CopiableValues{
		Abilities: []model.Ability{
			model.WheneverThat(model.Discards(model.You(), model.A(model.ObjectFilter{})), mayExileThatCard).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: cost(2), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					ctx.Discard(model.Discarding{N: 1}, ctx.You())
				}),
			},
			model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: model.Do(convertAnExiledCard)},
		},
	}))
}

// mayExileThatCard is "you may exile that card from your graveyard", the card linked to the artifact (607.2a). One no longer there is left where it is (400.7).
func mayExileThatCard(discarded model.List[model.Discarded]) model.Effect {
	return model.Do(func(ctx model.Ctx) {
		card, ok := discarded.First()
		if !ok || !slices.Contains(ctx.Graveyard(ctx.You(), model.ObjectFilter{}), card.Object) || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionExile}) {
			return
		}
		ctx.Link(model.Became(ctx.Exile(card.Object))...)
	})
}

// convertAnExiledCard is "Put a card exiled with this artifact into its owner's graveyard. If it's a land card, create a Treasure token. If it's a nonland card,
// create a 2/2 black Rogue creature token.".
func convertAnExiledCard(ctx model.Ctx) {
	card, ok := ctx.Choose(ctx.You(), model.Purpose{}, ctx.Linked())
	if !ok {
		return
	}
	token := rogueToken()
	if ctx.Object(card).Types.Has(model.CardTypeLand) {
		token = model.TreasureToken()
	}
	ctx.PutIntoGraveyard(card)
	ctx.CreateTokens(token, 1)
}

// rogueToken is a "2/2 black Rogue creature token".
func rogueToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Rogue Token", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Rogue"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack),
	})
}
