package cards

import (
	"slices"

	"mtg-engine/model"
)

func duplicant() *model.OracleCard {
	// "A card exiled with this creature is a creature card": the one it takes its characteristics from, "the last creature card exiled with it" (607.2a).
	imprinted := func(v model.View) (model.Object, bool) {
		for _, id := range slices.Backward(v.Linked()) {
			if o := v.Object(id); o.Zone == model.ZoneExile && isCreatureCard(o) {
				return o, true
			}
		}
		return model.Object{}, false
	}
	exile := model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Nontoken: true}), func(ctx model.Ctx, targets []model.ObjectID) {
		if ctx.May(ctx.You(), model.Purpose{Action: model.ActionExile}) {
			ctx.Link(model.Became(ctx.Exile(targets...))...)
		}
	})
	return creatureCard(face("Duplicant", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), exile).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: where(this(), func(v model.View, _ model.Object) bool {
					_, ok := imprinted(v)
					return ok
				})},
				Mods: []model.Mod{
					model.SetCreatureTypes{Types: model.Dynamic(func(v model.View, _ model.Object) model.List[string] {
						card, _ := imprinted(v)
						return creatureTypesOf(card)
					})},
					model.AddSubtypes{Subtypes: model.ListOf("Shapeshifter")}, // "It's still a Shapeshifter."
					model.SetPT{PT: model.Dynamic(func(v model.View, _ model.Object) model.PT {
						card, _ := imprinted(v)
						return model.PT{Power: card.Power, Toughness: card.Toughness}
					})},
				},
			}},
		},
	}))
}

// creatureTypesOf returns the creature types of the object (205.3m).
func creatureTypesOf(o model.Object) model.List[string] {
	var types []string
	for s := range o.Subtypes.All {
		if model.IsCreatureType(s) {
			types = append(types, s)
		}
	}
	return model.ListOf(types...)
}
