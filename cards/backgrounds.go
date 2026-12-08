package cards

import "mtg-engine/model"

// Tokens you control have "{T}: Add {G}."
// Choose a Background (You can have a Background as a second commander.)
func jaheiraFriendOfTheForest() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Jaheira, Friend of the Forest", ManaCost: cost(2, green), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Subtypes: model.ListOf(human, elf, druid),
		Oracle: "Tokens you control have \"{T}: Add {G}.\"\nChoose a Background (You can have a Background as a second commander.)",
		Power:  2, Toughness: 3,
		Partners: []model.PartnerAbility{model.ChooseABackground()},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Token: true, Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.AddsMana(one(green))}},
			}},
		},
	})
}

// Commander creatures you own have base power and toughness 10/10 and are Giants in addition to their other types.
//
// TODO(#93): the Giant type, which no layered effect adds a subtype with.
func raisedByGiants() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Raised by Giants", ManaCost: cost(5, green), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types: model.NewTypeSet(model.CardTypeEnchantment), Subtypes: model.ListOf(model.SubtypeBackground),
		Oracle: "Commander creatures you own have base power and toughness 10/10 and are Giants in addition to their other types.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature),
					Where: func(v model.View, o model.Object) bool { return o.Commander && o.Owner == v.You() },
				}},
				Mods: []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 10, Toughness: 10})}},
			}},
		},
	})
}
