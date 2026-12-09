package cards

import "mtg-engine/model"

// Flying, vigilance
// When Shiko enters, exile target nonland card with mana value 3 or less from your graveyard. Copy it, then you may cast the copy without paying its mana cost.
// (A copy of a permanent spell becomes a token.)
func shikoParagonOfTheWay() *model.OracleCard {
	target := where(youOwn(nonland()), func(_ model.View, o model.Object) bool { return o.ManaValue() <= 3 })
	return model.Permanent(face("Shiko, Paragon of the Way", model.CopiableValues{
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, target), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, exiled := range model.Became(ctx.Exile(targets...)) {
					ctx.MayCastWithoutPaying(ctx.CopyCard(exiled), model.AtLeast(0)) // "Copy it, then you may cast the copy" (707.12)
				}
			})).Paragraph(2),
		},
	}))
}
