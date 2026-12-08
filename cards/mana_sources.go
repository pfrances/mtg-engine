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
	return model.Permanent(model.CopiableValues{
		Name: name, Supertypes: model.NewSupertypeSet(model.SupertypeBasic), Types: model.NewTypeSet(model.CardTypeLand), Subtypes: model.ListOf(name),
		Abilities: []model.Ability{
			model.AddsMana(one(color)),
		},
	})
}

func plains() *model.OracleCard   { return basicLandCard("Plains", model.ColorWhite) }
func island() *model.OracleCard   { return basicLandCard("Island", model.ColorBlue) }
func swamp() *model.OracleCard    { return basicLandCard("Swamp", model.ColorBlack) }
func mountain() *model.OracleCard { return basicLandCard("Mountain", model.ColorRed) }
func forest() *model.OracleCard   { return basicLandCard("Forest", model.ColorGreen) }

// {T}: Add {C}{C}. Ancient Tomb deals 2 damage to you.
func ancientTomb() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Ancient Tomb", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 2}, Damage: 2},
		},
	})
}

func manaRock(name string, generic int, ability model.ManaAbility) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, ManaCost: cost(generic), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			ability,
		},
	})
}

// {T}: Add {U}.
func seatOfTheSynod() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Seat of the Synod", Oracle: "{T}: Add {U}.", Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeLand),
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorBlue)),
		},
	})
}

// {T}: Add {C}{C}.
func solRing() *model.OracleCard {
	return manaRock("Sol Ring", 1, model.AddsMana(model.Mana{model.ColorColorless: 2}))
}

// {T}: Add one mana of any color in your commander's color identity.
func arcaneSignet() *model.OracleCard {
	return manaRock("Arcane Signet", 2, model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindCommanderIdentity})
}

// Lands you control have "{T}: Add one mana of any color."
// {T}: Add one mana of any color.
func chromaticLantern() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Chromatic Lantern", ManaCost: cost(3), Types: model.NewTypeSet(model.CardTypeArtifact),
		Oracle: "Lands you control have \"{T}: Add one mana of any color.\"\n{T}: Add one mana of any color.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Controller: model.ControllerYou}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor}}},
			}},
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	})
}

// {T}: Add {C}.
// {T}: This land deals 1 damage to target attacking creature. Activate only during the end of combat step.
// Left out: the damage ability, as the engine has no restriction to the end of combat step.
func desert() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Desert", Types: model.NewTypeSet(model.CardTypeLand), Subtypes: model.ListOf("Desert"),
		Oracle: "{T}: Add {C}.\n{T}: This land deals 1 damage to target attacking creature. Activate only during the end of combat step.",
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
		},
	})
}

// {T}: Add one mana of any color that a land an opponent controls could produce.
func fellwarStone() *model.OracleCard {
	return manaRock("Fellwar Stone", 2, model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindOpponentLandColor})
}

// This land enters tapped unless you control an Island.
// {T}: Add {U}.
// {2}{U}{U}, {T}: Scry 2.
func castleVantress() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Castle Vantress", Types: model.NewTypeSet(model.CardTypeLand),
		Oracle:       "This land enters tapped unless you control an Island.\n{T}: Add {U}.\n{2}{U}{U}, {T}: Scry 2.",
		Replacements: []model.Replacement{model.EntersTappedUnless("This land enters tapped unless you control an Island.", model.ObjectFilter{Subtypes: model.ListOf("Island")})},
		Abilities: []model.Ability{
			model.AddsMana(one(blue)),
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: cost(2, blue, blue), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Scry(ctx.You(), 2) }),
			},
		},
	})
}
