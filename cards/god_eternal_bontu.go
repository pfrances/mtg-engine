package cards

import (
	"slices"

	"mtg-engine/model"
)

func godEternalBontu() *model.OracleCard {
	diesOrIsExiled := model.Each(func(v model.View, left model.LeftZone) bool {
		return left.Object == v.Source() && left.From == model.ZoneBattlefield && (left.To == model.ZoneGraveyard || left.To == model.ZoneExile)
	})
	return creatureCard(face("God-Eternal Bontu", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(sacrificeAnyNumberOfOtherPermanentsAndDrawThatMany)).Paragraph(2),
			model.WheneverThat(diesOrIsExiled, model.DoThat(func(ctx model.Ctx, left model.LeftZone) {
				if ctx.May(ctx.You(), model.Purpose{Action: model.ActionPutOnTop}) {
					ctx.PutIntoLibrary(model.LibraryPlacement{At: model.NthFromTop(3)}, left.Became)
				}
			})).Paragraph(3),
		},
	}))
}

// sacrificeAnyNumberOfOtherPermanentsAndDrawThatMany is "sacrifice any number of other permanents, then draw that many cards".
func sacrificeAnyNumberOfOtherPermanentsAndDrawThatMany(ctx model.Ctx) {
	others := another(model.ObjectFilter{})
	among := ctx.Permanents(youControl(others))
	chosen := ctx.ChooseSome(ctx.You(), model.Purpose{Action: model.ActionSacrifice}, 0, len(among), among)
	those := where(others, func(_ model.View, o model.Object) bool { return slices.Contains(chosen, o.ID) })
	ctx.Draw(len(ctx.SacrificeChosen(len(chosen), those, ctx.You())), ctx.You())
}
