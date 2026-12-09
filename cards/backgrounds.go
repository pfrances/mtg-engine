package cards

import "mtg-engine/model"

func jaheiraFriendOfTheForest() *model.OracleCard {
	return creatureCard(face("Jaheira, Friend of the Forest", model.CopiableValues{
		Partners: []model.PartnerAbility{model.ChooseABackground()},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Token: true, Controller: model.You()}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.AddsMana(one(green))}},
			}},
		},
	}))
}

func raisedByGiants() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Raised by Giants", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature),
					Where: func(v model.View, o model.Object) bool { return o.Commander && o.Owner == v.You() },
				}},
				Mods: []model.Mod{model.SetPT{PT: model.Fixed(model.PT{Power: 10, Toughness: 10})}},
			}},
		},
	})), "the Giant type it gives commander creatures: no layered effect adds a subtype (#93)")
}
