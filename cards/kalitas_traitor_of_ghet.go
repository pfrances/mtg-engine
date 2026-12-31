package cards

import "mtg-engine/model"

const subtypeVampire = "Vampire" // a creature type (205.3m)

func kalitasTraitorOfGhet() *model.OracleCard {
	anothersNontoken := anOpponentControls(nontoken(creature()))
	sacrificed := another(model.ObjectFilter{Subtypes: model.ListOf(subtypeVampire, subtypeZombie)})
	return creatureCard(face("Kalitas, Traitor of Ghet", model.CopiableValues{
		Keywords: keywords(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a nontoken creature an opponent controls would die, instead exile that card and create a 2/2 black Zombie creature token.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return wouldDie(m) && anothersNontoken.Matches(v, v.Object(m.Object))
				},
				Modify: func(r model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					m.Creates = append(m.Creates, model.TokenCreation{Player: r.You(), Token: zombieToken(), Count: 1})
					return m
				},
			}}}}},
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, black), SacrificeN: model.NamedCost{N: 1, Filter: &sacrificed}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.PutCounters(model.CounterKindPlusOnePlusOne, 2, ctx.Source()) }),
			},
		},
	}))
}
