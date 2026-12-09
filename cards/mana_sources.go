package cards

import "mtg-engine/model"

// cost returns the mana cost of the generic mana and the colored symbols, a color as often as it has a symbol.
func cost(generic int, symbols ...model.Color) model.ManaCost {
	c := model.ManaCost{Generic: generic}
	for _, s := range symbols {
		c.Symbols[s]++
	}
	return c
}

// one returns one mana of the color.
func one(color model.Color) (m model.Mana) {
	m[color] = 1
	return m
}

// basicLandCard returns the basic land of the name, which has the land type of its name (305.6) and so the intrinsic ability "{T}: Add [its mana symbol]".
func basicLandCard(name string, color model.Color) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(color)),
		},
	}))
}

func plains() *model.OracleCard   { return basicLandCard("Plains", model.ColorWhite) }
func island() *model.OracleCard   { return basicLandCard("Island", model.ColorBlue) }
func swamp() *model.OracleCard    { return basicLandCard("Swamp", model.ColorBlack) }
func mountain() *model.OracleCard { return basicLandCard("Mountain", model.ColorRed) }
func forest() *model.OracleCard   { return basicLandCard("Forest", model.ColorGreen) }

// {T}: Add {C}{C}. Ancient Tomb deals 2 damage to you.
func ancientTomb() *model.OracleCard {
	return model.Permanent(face("Ancient Tomb", model.CopiableValues{
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 2}, Damage: 2},
		},
	}))
}

func manaRock(name string, ability model.ManaAbility) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: []model.Ability{
			ability,
		},
	}))
}

// {T}: Add {U}.
func seatOfTheSynod() *model.OracleCard {
	return model.Permanent(face("Seat of the Synod", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorBlue)),
		},
	}))
}

// {T}: Add {C}{C}.
func solRing() *model.OracleCard {
	return manaRock("Sol Ring", model.AddsMana(model.Mana{model.ColorColorless: 2}))
}

// {T}: Add one mana of any color in your commander's color identity.
func arcaneSignet() *model.OracleCard {
	return manaRock("Arcane Signet", model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindCommanderIdentity})
}

// Lands you control have "{T}: Add one mana of any color."
// {T}: Add one mana of any color.
func chromaticLantern() *model.OracleCard {
	return model.Permanent(face("Chromatic Lantern", model.CopiableValues{
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Controller: model.You()}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}}},
			}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}

// {T}: Add {C}.
// {T}: This land deals 1 damage to target attacking creature. Activate only during the end of combat step.
func desert() *model.OracleCard {
	return model.PartlyWired(model.Permanent(face("Desert", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	})), "its damage ability: the engine has no restriction of an activation to the end of combat step")
}

// {T}: Add one mana of any color that a land an opponent controls could produce.
func fellwarStone() *model.OracleCard {
	return manaRock("Fellwar Stone", model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindOpponentLandColor})
}

// This land enters tapped unless you control an Island.
// {T}: Add {U}.
// {2}{U}{U}, {T}: Scry 2.
func castleVantress() *model.OracleCard {
	return model.Permanent(face("Castle Vantress", model.CopiableValues{
		Abilities: []model.Ability{
			model.EntersTappedUnless("This land enters tapped unless you control an Island.", model.ObjectFilter{Subtypes: model.ListOf("Island")}),
			model.AddsMana(one(blue)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, blue, blue), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }),
			},
		},
	}))
}
