package cards

import "mtg-engine/model"

func tchakaVenerableKing() *model.OracleCard {
	artifactOrLand := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeArtifact) || o.Types.Has(model.CardTypeLand)
	})
	return creatureCard(face("T'Chaka, Venerable King", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				var found []model.ObjectID
				for _, id := range model.Became(ctx.Mill(3, ctx.You())) {
					if artifactOrLand.Matches(ctx, ctx.Object(id)) {
						found = append(found, id)
					}
				}
				if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutIntoHand}, found); ok {
					ctx.PutIntoHand(card)
				}
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost:      model.Cost{Mana: model.Generic(3), ExileFromGraveyard: true},
				Condition: youControlYourCommander,
				Effect:    model.Do(becomeMonarch),
			},
		},
	}))
}
