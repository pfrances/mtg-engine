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

// landFace is a face that is a land with the abilities, then "{T}: Add" the color.
func landFace(name string, color model.Color, abilities ...model.Ability) *model.OracleCard {
	return model.Permanent(face(name, model.CopiableValues{
		Abilities: append(abilities, model.AddsMana(one(color))),
	}))
}

func plains() *model.OracleCard   { return basicLandCard("Plains", model.ColorWhite) }
func island() *model.OracleCard   { return basicLandCard("Island", model.ColorBlue) }
func swamp() *model.OracleCard    { return basicLandCard("Swamp", model.ColorBlack) }
func mountain() *model.OracleCard { return basicLandCard("Mountain", model.ColorRed) }
func forest() *model.OracleCard   { return basicLandCard("Forest", model.ColorGreen) }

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

func seatOfTheSynod() *model.OracleCard {
	return model.Permanent(face("Seat of the Synod", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(one(model.ColorBlue)),
		},
	}))
}

func solRing() *model.OracleCard {
	return manaRock("Sol Ring", model.AddsMana(model.Mana{model.ColorColorless: 2}))
}

func arcaneSignet() *model.OracleCard {
	return manaRock("Arcane Signet", addsCommanderIdentityColor())
}

// addsCommanderIdentityColor is "{T}: Add one mana of any color in your commander's color identity." (903.4).
func addsCommanderIdentityColor() model.ManaAbility {
	return model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindCommanderIdentity}
}

// addsAnyColorForCreatureSpells is "{T}: Add one mana of any color. Spend this mana only to cast a creature spell.".
func addsAnyColorForCreatureSpells() model.ManaAbility {
	return model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor, Terms: model.ManaTerms{
		Only: func(v model.View, use model.ManaUse) bool {
			return use.Spell != nil && creature().Matches(v, *use.Spell)
		},
	}}
}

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

func fellwarStone() *model.OracleCard {
	return manaRock("Fellwar Stone", model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindOpponentLandColor})
}

func breedingPool() *model.OracleCard {
	return model.Permanent(face("Breeding Pool", model.CopiableValues{
		// the intrinsic abilities of its Forest and Island land types (305.6), then its own.
		Abilities: []model.Ability{
			model.AddsMana(one(green)),
			model.AddsMana(one(blue)),
			model.EntersTappedUnlessYouPayLife("As this land enters, you may pay 2 life. If you don't, it enters tapped.", 2),
		},
	}))
}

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

// addOneManaOfAnyColor adds one mana of a color its controller chooses to their pool, as it resolves.
func addOneManaOfAnyColor(ctx model.Ctx) { addOneMana(ctx, model.ManaTerms{}) }

// addOneManaOfAnyColorUntilEndOfTurn is addOneManaOfAnyColor for mana that isn't lost as steps and phases end.
func addOneManaOfAnyColorUntilEndOfTurn(ctx model.Ctx) {
	addOneMana(ctx, model.ManaTerms{UntilEndOfTurn: true})
}

func addOneMana(ctx model.Ctx, terms model.ManaTerms) {
	color := ctx.ChooseColor(ctx.You(), model.Purpose{})
	ctx.AddMana(ctx.You(), one(color), terms)
}
