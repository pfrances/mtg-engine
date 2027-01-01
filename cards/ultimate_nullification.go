package cards

import "mtg-engine/model"

func ultimateNullification() *model.OracleCard {
	legendaryCreature := creature()
	legendaryCreature.Supertypes = model.NewSupertypeSet(model.SupertypeLegendary)
	return model.Sorcery(face("Ultimate Nullification", model.CopiableValues{
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &legendaryCreature}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				exiled := ctx.Permanents(creature())
				for _, p := range ctx.Players() {
					exiled = append(exiled, ctx.Graveyard(p, model.ObjectFilter{})...)
				}
				ctx.Exile(exiled...)
				ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, ctx.Source())
			})},
		},
	}))
}
