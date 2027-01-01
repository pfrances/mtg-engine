package cards

import "mtg-engine/model"

func biotransference() *model.OracleCard {
	return model.Permanent(face("Biotransference", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{
					Zones: model.NewZoneSet(model.ZoneLibrary, model.ZoneHand, model.ZoneBattlefield, model.ZoneGraveyard, model.ZoneStack, model.ZoneExile, model.ZoneCommand),
					Filter: model.ObjectFilter{
						Types: model.NewTypeSet(model.CardTypeCreature),
						Where: func(v model.View, o model.Object) bool {
							if o.Zone == model.ZoneBattlefield || o.Zone == model.ZoneStack {
								return o.Controller == v.You()
							}
							return o.Owner == v.You()
						},
					},
				},
				Mods: []model.Mod{model.AddTypes{Types: model.NewTypeSet(model.CardTypeArtifact)}},
			}},
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)})), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.You())
				ctx.CreateTokens(necronWarriorToken(), 1)
			})).Paragraph(2),
		},
	}))
}

func necronWarriorToken() model.Token {
	return model.CreatureToken(2, 2, model.NewColors(model.ColorBlack), "Necron", "Warrior").Also(model.CardTypeArtifact)
}
