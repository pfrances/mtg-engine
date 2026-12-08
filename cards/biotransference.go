package cards

import "mtg-engine/model"

// Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the battlefield.
// Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token.
// (Warhammer 40,000 Commander.)
func biotransference() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Biotransference", ManaCost: cost(2, black, black), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "Creatures you control are artifacts in addition to their other types. The same is true for creature spells you control and creature cards you own that aren't on the battlefield.\n" +
			"Whenever you cast an artifact spell, you lose 1 life and create a 2/2 black Necron Warrior artifact creature token.",
		Statics: model.Statics{Layered: []model.Continuous{{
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
		}}},
		Triggered: []model.TriggeredAbility{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)})), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.You())
				ctx.CreateTokens(necronWarriorToken(), 1)
			})).Paragraph(2),
		},
	})
}

// necronWarriorToken is the Necron Warrior token: a 2/2 black Necron Warrior artifact creature token.
func necronWarriorToken() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Necron Warrior Token", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Subtypes: model.ListOf("Necron", "Warrior"),
		Power: 2, Toughness: 2, ColorIndicator: model.NewColors(model.ColorBlack),
	})
}
