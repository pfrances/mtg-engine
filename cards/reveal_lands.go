package cards

import "mtg-engine/model"

// revealLand returns the land "As this land enters, you may reveal a [typ] or [orType] card from your hand. If you don't, this land enters tapped.
// {T}: Add [first] or [second]".
func revealLand(name, entersTapped, typ, orType string, first, second model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnlessYouReveal(entersTapped, model.ObjectFilter{Subtypes: model.ListOf(typ, orType)}),
			model.AddsMana(one(first)),
			model.AddsMana(one(second)),
		},
	}))
}
