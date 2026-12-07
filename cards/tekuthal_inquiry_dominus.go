package cards

import "mtg-engine/model"

// Flying.
// If you would proliferate, proliferate twice instead.
// {1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal.
// (Only the first two paragraphs are modeled.)
// TODO(#84): the activated ability needs a cost that removes counters chosen from among several permanents as it is activated, and keyword counters (122.1b).
func tekuthalInquiryDominus() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Tekuthal, Inquiry Dominus", ManaCost: cost(2, blue, blue),
		Oracle:     "Flying\nIf you would proliferate, proliferate twice instead.\n{1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal. ({U/P} can be paid with either {U} or 2 life.)",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Horror"),
		Keywords: keywords(model.KeywordFlying), Power: 3, Toughness: 5,
		Statics: model.Statics{ProliferateReplacements: []model.EventReplacement[model.ProposedProliferate]{{
			Text:    "If you would proliferate, proliferate twice instead.",
			Applies: func(v model.View, e model.ProposedProliferate) bool { return e.Player == v.You() },
			Modify: func(_ model.View, e model.ProposedProliferate) model.ProposedProliferate {
				e.Times *= 2
				return e
			},
		}}},
	})
}
