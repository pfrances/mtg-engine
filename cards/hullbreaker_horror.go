package cards

import "mtg-engine/model"

// Flash
// This spell can't be countered.
// Whenever you cast a spell, choose up to one —
// • Return target spell you don't control to its owner's hand.
// • Return target nonland permanent to its owner's hand.
func hullbreakerHorror() *model.OracleCard {
	bounce := func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) }
	return model.Permanent(model.CopiableValues{
		Name: "Hullbreaker Horror", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}, Generic: 5},
		Oracle: "Flash\nThis spell can't be countered.\nWhenever you cast a spell, choose up to one —\n• Return target spell you don't control to its owner's hand.\n• Return target nonland permanent to its owner's hand.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Kraken", "Horror"), Power: 7, Toughness: 8,
		Keywords: model.NewKeywordSet(model.KeywordFlash), Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{})), model.ChooseUpToOne(
				model.NewMode("Return target spell you don't control to its owner's hand.", model.On(model.TargetSpell(youDontControl(model.ObjectFilter{})), bounce)),
				model.NewMode("Return target nonland permanent to its owner's hand.", model.On(model.TargetPermanent(nonland()), bounce)),
			)).Paragraph(3),
		},
	})
}
