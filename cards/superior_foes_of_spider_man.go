package cards

import (
	"slices"

	"mtg-engine/model"
)

func superiorFoesOfSpiderMan() *model.OracleCard {
	atLeastFour := where(model.ObjectFilter{}, func(_ model.View, o model.Object) bool { return o.ManaValue() >= 4 })
	return model.Permanent(face("Superior Foes of Spider-Man", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(atLeastFour)), model.Do(func(ctx model.Ctx) {
				if len(ctx.UnseenTopCards(ctx.You(), 1)) == 0 || !ctx.May(ctx.You(), model.Purpose{Action: model.ActionExile}) {
					return
				}
				exiled := model.Became(ctx.ExileTop(1, ctx.You()))
				ctx.Link(exiled...)
				ctx.Create(model.ForAsLongAs(lastLinked(exiled)), model.Continuous{Rules: playFromExile(model.TheseObjects(exiled))})
			})).Paragraph(2),
		},
	}))
}

// lastLinked reports, until the source of the ability exiles another card, whether these are the cards it exiled last.
func lastLinked(cards []model.ObjectID) func(v model.View) bool {
	return func(v model.View) bool {
		linked := v.Linked()
		return len(linked) > 0 && slices.Contains(cards, linked[len(linked)-1])
	}
}
