package cards

import "mtg-engine/model"

// Shiko, Paragon of the Way {2}{U}{R}{W} (Legendary Creature — Spirit Dragon, 4/5):
// Flying, vigilance
// When Shiko enters, exile target nonland card with mana value 3 or less from your graveyard. Copy it, then you may cast the copy without paying its mana cost.
// (A copy of a permanent spell becomes a token.)
func shikoParagonOfTheWay() *model.OracleCard {
	target := where(nonland(), func(v model.View, o model.Object) bool { return o.Owner == v.You() && o.ManaValue() <= 3 })
	return model.Permanent(model.CopiableValues{
		Name: "Shiko, Paragon of the Way", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1, model.ColorRed: 1, model.ColorWhite: 1}, Generic: 2},
		Oracle:     "Flying, vigilance\nWhen Shiko enters, exile target nonland card with mana value 3 or less from your graveyard. Copy it, then you may cast the copy without paying its mana cost. (A copy of a permanent spell becomes a token.)",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Spirit", "Dragon"), Power: 4, Toughness: 5,
		Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, target), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, exiled := range model.Became(ctx.Exile(targets...)) {
					ctx.MayCastWithoutPaying(ctx.CopyCard(exiled), model.AtLeast(0)) // "Copy it, then you may cast the copy" (707.12)
				}
			})).Paragraph(2),
		},
	})
}
