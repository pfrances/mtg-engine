package cards

import "mtg-engine/model"

func metallicMimic() *model.OracleCard {
	return creatureCard(face("Metallic Mimic", model.CopiableValues{
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters("As this creature enters, choose a creature type."),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
				Mods:    []model.Mod{model.AddChosenType{}},
			}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Each other creature you control of the chosen type enters with an additional +1/+1 counter on it.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Object != v.Source() && m.Controller == v.You() && ofChosenType(creature()).Matches(v, v.Object(m.Object))
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+1)
					return m
				},
			}}}}},
		},
	}))
}
