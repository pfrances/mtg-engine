package cards

import "mtg-engine/model"

func diregrafColossus() *model.OracleCard {
	const enters = "This creature enters with a +1/+1 counter on it for each Zombie card in your graveyard."
	return creatureCard(face("Diregraf Colossus", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: enters, This: true,
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneBattlefield },
				Modify: func(r model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					zombies := len(r.Graveyard(m.Controller, zombie()))
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+zombies)
					return m
				},
			}}}}},
			model.Whenever(model.Cast(model.You(), model.A(zombie())), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokensAs(model.Entering{Tapped: true}, zombieToken(), 1)
			})).Paragraph(2),
		},
	}))
}
