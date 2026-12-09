package cards

import "mtg-engine/model"

// Flying.
// If you would proliferate, proliferate twice instead.
// {1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal.
func tekuthalInquiryDominus() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Tekuthal, Inquiry Dominus", ManaCost: cost(2, blue, blue),
		Oracle:     "Flying\nIf you would proliferate, proliferate twice instead.\n{1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal. ({U/P} can be paid with either {U} or 2 life.)",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(phyrexian, "Horror"),
		Keywords: keywords(model.KeywordFlying), Power: 3, Toughness: 5,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.ProliferateReplacement{
				Text:    "If you would proliferate, proliferate twice instead.",
				Applies: func(v model.View, e model.ProposedProliferate) bool { return e.Player == v.You() },
				Modify: func(_ model.View, e model.ProposedProliferate) model.ProposedProliferate {
					e.Times *= 2
					return e
				},
			}}}}},
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana: model.ManaCost{Generic: 1, Phyrexian: model.Mana{model.ColorBlue: 2}},
					RemoveCountersAmong: model.CountersAmongCost{N: 3, Filter: &model.ObjectFilter{
						Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypePlaneswalker), Another: true, Controller: model.ControllerYou,
					}},
				},
				Effect: model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindIndestructible, 1, ctx.Source()) }),
			},
		},
	})
}
