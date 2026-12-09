package cards

import "mtg-engine/model"

// Flying.
// If you would proliferate, proliferate twice instead.
// {1}{U/P}{U/P}, Remove three counters from among other artifacts, creatures, and planeswalkers you control: Put an indestructible counter on Tekuthal.
func tekuthalInquiryDominus() *model.OracleCard {
	return model.Permanent(face("Tekuthal, Inquiry Dominus", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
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
						Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypePlaneswalker), Another: true, Controller: model.You(),
					}},
				},
				Effect: model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindIndestructible, 1, ctx.Source()) }),
			},
		},
	}))
}
