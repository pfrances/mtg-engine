package cards

import "mtg-engine/model"

func witchsCottage() *model.OracleCard {
	entersUntapped := model.Each(func(v model.View, e model.EnteredZone) bool {
		return e.Object == v.Source() && e.To == model.ZoneBattlefield && !v.Object(e.Object).Tapped
	})
	return model.Permanent(face("Witch's Cottage", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(black)), // the intrinsic ability of its Swamp land type (305.6)
			model.EntersTappedUnlessYouControl("This land enters tapped unless you control three or more other Swamps.", 3, landOfType("Swamp")),
			model.Whenever(entersUntapped, model.On(creatureCardInYourGraveyard(), func(ctx model.Ctx, cards []model.ObjectID) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOnTop}) {
					ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, cards...)
				}
			})).Paragraph(3),
		},
	}))
}
