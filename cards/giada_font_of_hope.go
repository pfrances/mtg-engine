package cards

import "mtg-engine/model"

func giadaFontOfHope() *model.OracleCard {
	mana := model.AddsMana(one(white))
	mana.Terms = model.ManaTerms{Only: angelSpells}
	return creatureCard(face("Giada, Font of Hope", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
		Abilities: []model.Ability{
			// Herself entering she gives no counter: only an ability of an entering permanent that affects it alone applies then (614.12).
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Each other Angel you control enters with an additional +1/+1 counter on it for each Angel you already control.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Controller == v.You() && angel().Matches(v, v.Object(m.Object))
				},
				Modify: func(v model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					angels := len(v.Permanents(youControl(angel())))
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+angels)
					return m
				},
			}}}}},
			mana,
		},
	}))
}

// angelSpells is "Spend this mana only to cast an Angel spell.".
func angelSpells(_ model.View, use model.ManaUse) bool {
	return use.Spell != nil && use.Spell.Subtypes.Has(subtypeAngel)
}
