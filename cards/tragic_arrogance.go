package cards

import (
	"slices"

	"mtg-engine/model"
)

func tragicArrogance() *model.OracleCard {
	return model.Sorcery(face("Tragic Arrogance", model.CopiableValues{
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				kept := chooseOneOfEachTypePerPlayer(ctx, model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment, model.CardTypePlaneswalker)
				theRest := where(nonland(), func(_ model.View, o model.Object) bool { return !slices.Contains(kept, o.ID) })
				ctx.SacrificeChosen(len(ctx.Permanents(theRest)), theRest, ctx.Players()...)
			})},
		},
	}))
}

// chooseOneOfEachTypePerPlayer has you choose, for each player, a permanent of each type among those they control, the same one for two types if you like, and returns them all.
func chooseOneOfEachTypePerPlayer(ctx model.Ctx, types ...model.CardType) []model.ObjectID {
	var chosen []model.ObjectID
	for _, p := range ctx.Players() {
		for _, cardType := range types {
			ofType := where(controlledBy(p, model.ObjectFilter{}), func(_ model.View, o model.Object) bool { return o.Types.Has(cardType) })
			if id, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionSacrifice}, ctx.Permanents(ofType)); ok {
				chosen = append(chosen, id)
			}
		}
	}
	return chosen
}
