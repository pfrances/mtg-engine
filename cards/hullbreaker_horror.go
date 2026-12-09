package cards

import "mtg-engine/model"

// Flash
// This spell can't be countered.
// Whenever you cast a spell, choose up to one —
// • Return target spell you don't control to its owner's hand.
// • Return target nonland permanent to its owner's hand.
func hullbreakerHorror() *model.OracleCard {
	bounce := func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) }
	return model.Permanent(face("Hullbreaker Horror", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlash), Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.ChooseUpToOne(
				model.NewMode("Return target spell you don't control to its owner's hand.", model.On(model.TargetSpell(youDontControl(model.ObjectFilter{})), bounce)),
				model.NewMode("Return target nonland permanent to its owner's hand.", model.On(model.TargetPermanent(nonland()), bounce)),
			)).Paragraph(3),
		},
	}))
}
