package cards

// PROTOTYPE (explore/cast-pipeline): the cards that permit or prohibit casting, one for each kind of rule the pipeline has to hold, in one file to be thrown away.
// Each has the Oracle text, and only what casting needs of it: what else it does is left out where the engine has nothing for it, and said so.

import (
	"mtg-engine/model"
)

func mana(generic int, colors ...model.Color) model.ManaCost {
	m := model.ManaCost{Generic: generic}
	for _, c := range colors {
		m.Symbols[c]++
	}
	return m
}

func yourOpponentCasts(v model.View, c model.Casting) bool {
	return model.AnOpponent().Matches(v, c.Player)
}

func sorcerySpell(_ model.View, c model.Casting) bool {
	return c.Spell.Types.Has(model.CardTypeSorcery)
}

func noncreatureSpell(_ model.View, c model.Casting) bool {
	return !c.Spell.Types.Has(model.CardTypeCreature)
}

// Companion — Each permanent card in your starting deck has mana value 2 or less. (left out)
// Lifelink
// Once during each of your turns, you may cast a permanent spell with mana value 2 or less from your graveyard.
// PROTOTYPE: {W/B} is {W} and {B} here, the model having no hybrid mana; the mana value is the same.
func lurrusOfTheDreamDen() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lurrus of the Dream-Den", ManaCost: mana(1, model.ColorWhite, model.ColorBlack),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Cat", "Nightmare"), Power: 3, Toughness: 2, Keywords: model.NewKeywordSet(model.KeywordLifelink),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true,
				Spells:    func(_ model.View, c model.Casting) bool { return c.Spell.Types.IsPermanent() },
				ManaValue: model.Always(model.AtMost(2)),
			}}}}},
		},
	})
}

// Flying
// Once during each of your turns, you may cast an instant or sorcery spell from your graveyard. If a spell cast this way would be put into your graveyard, exile it instead.
func kessDissidentMage() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Kess, Dissident Mage", ManaCost: mana(1, model.ColorBlue, model.ColorBlack, model.ColorRed),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf(human, "Wizard"), Power: 3, Toughness: 4, Keywords: model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneGraveyard, PerTurn: 1, OnYourTurn: true, ExileInstead: true,
				Spells: func(_ model.View, c model.Casting) bool {
					return c.Spell.Types.Has(model.CardTypeInstant) || c.Spell.Types.Has(model.CardTypeSorcery)
				},
			}}}}},
		},
	})
}

// You may look at the top card of your library any time. (left out)
// You may play lands and cast spells from the top of your library. If you cast a spell this way, pay life equal to its mana value rather than pay its mana cost.
// {T}, Sacrifice ten nonland permanents: Each opponent loses 10 life. (left out)
// Playing a land from the top of the library is free: the life is for a spell's cost only, and the land counts as the turn's land drop (305.2).
func bolassCitadel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Bolas's Citadel", ManaCost: mana(3, model.ColorBlack, model.ColorBlack, model.ColorBlack),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneLibrary, Spells: model.AnySpell,
				Instead: model.CostFromAnotherEffect(func(spell model.Object) model.Cost { return model.Cost{Life: spell.ManaValue()} }),
			}}, {Mod: model.LandPermission{From: model.ZoneLibrary, Lands: model.AnyCard}}}}},
		},
	})
}

// You may cast spells from your hand without paying their mana costs.
func omniscience() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Omniscience", ManaCost: mana(7, model.ColorBlue, model.ColorBlue, model.ColorBlue), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(),
			}}}}},
		},
	})
}

// Trample (the engine has no trample)
// Play with the top card of your library revealed. (left out)
// You may cast creature spells from the top of your library.
func garruksHorde() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Garruk's Horde", ManaCost: mana(5, model.ColorGreen, model.ColorGreen),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Beast"), Power: 7, Toughness: 7,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From:   model.ZoneLibrary,
				Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) },
			}}}}},
		},
	})
}

// Spectacle {R} (left out)
// Exile the top two cards of your library. Until the end of your next turn, you may play those cards.
func lightUpTheStage() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{Name: "Light Up the Stage", ManaCost: mana(2, model.ColorRed),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				exiled := model.Became(ctx.ExileTop(2, ctx.You()))
				those := model.TheseObjects(exiled)
				ctx.Create(model.UntilEndOfYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{
					{Scope: those, Mod: model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell}},
					{Scope: those, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // "play": lands too
				}})
			})},
		},
	})
}

// When this creature enters, exile another target creature or artifact until this creature leaves the battlefield.
// You may cast that card for as long as it remains exiled, and mana of any type can be spent to cast that spell.
// PROTOTYPE: the card doesn't come back as Hostage Taker leaves; "for as long as it remains exiled" is the exiled object itself (400.7).
func hostageTaker() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Hostage Taker", ManaCost: mana(2, model.ColorBlue, model.ColorBlack),
		Oracle: "When this creature enters, exile another target creature or artifact until this creature leaves the battlefield. You may cast that card for as long as it remains exiled, and mana of any type can be spent to cast that spell.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Pirate"), Power: 2, Toughness: 3,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(another(artifactOrCreature())), func(ctx model.Ctx, targets []model.ObjectID) {
				exiled := model.Became(ctx.Exile(targets...))
				ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
					Scope: model.TheseObjects(exiled),
					Mod:   model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, AnyMana: true},
				}}})
			})).Paragraph(1),
		},
	})
}

// You may cast spells as though they had flash.
func vedalkenOrrery() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Vedalken Orrery", ManaCost: mana(4), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}}},
		},
	})
}

// You may cast spells this turn as though they had flash.
// Draw a card.
func borneUponAWind() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Borne Upon a Wind", ManaCost: mana(1, model.ColorBlue),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: model.AnySpell}}}})
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

// Flash
// Creature cards you own that aren't on the battlefield have flash.
// Each opponent can cast spells only any time they could cast a sorcery.
func teferiMageOfZhalfir() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Teferi, Mage of Zhalfir", ManaCost: mana(2, model.ColorBlue, model.ColorBlue, model.ColorBlue),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf(human, "Wizard"), Power: 3, Toughness: 4, Keywords: model.NewKeywordSet(model.KeywordFlash),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{
					Zones: model.NewZoneSet(model.ZoneLibrary, model.ZoneHand, model.ZoneGraveyard, model.ZoneStack, model.ZoneExile, model.ZoneCommand),
					Filter: model.ObjectFilter{
						Types: model.NewTypeSet(model.CardTypeCreature),
						Where: func(v model.View, o model.Object) bool { return o.Owner == v.You() },
					},
				},
				Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlash)}},
			}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && !c.SorceryTiming },
				Text:   "Each opponent can cast spells only any time they could cast a sorcery.",
			}}}}},
		},
	})
}

// You may cast this spell as though it had flash if you pay {2} more to cast it.
// Destroy all creatures. They can't be regenerated.
func rout() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name: "Rout", ManaCost: mana(3, model.ColorWhite, model.ColorWhite),
		OptionalCosts: []model.OptionalCost{{Extra: mana(2), AsThoughFlash: true}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Destroy(ctx.Permanents(creature())...) })},
		},
	})
}

// Each opponent can cast spells only any time they could cast a sorcery.
// +1: Until your next turn, you may cast sorcery spells as though they had flash.
// −3: Return up to one target artifact, creature, or enchantment to its owner's hand. Draw a card.
func teferiTimeRaveler() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Teferi, Time Raveler", ManaCost: mana(1, model.ColorWhite, model.ColorBlue),
		Oracle: "Each opponent can cast spells only any time they could cast a sorcery.\n" +
			"+1: Until your next turn, you may cast sorcery spells as though they had flash.\n" +
			"−3: Return up to one target artifact, creature, or enchantment to its owner's hand. Draw a card.",
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes: model.ListOf("Teferi"), Loyalty: 4,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && !c.SorceryTiming },
				Text:   "Each opponent can cast spells only any time they could cast a sorcery.",
			}}}}},
			model.LoyaltyAbility(1, model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AsThoughFlash{Spells: sorcerySpell}}}})
			})),
			model.LoyaltyAbility(-3, model.On(model.UpTo(1, model.TargetPermanent(model.ObjectFilter{
				Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment),
			})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ReturnToHand(targets...)
				ctx.Draw(1, ctx.You())
			})),
		},
	})
}

// Cast this spell only before the combat damage step.
// Target creature gains trample and gets +X/+0 until end of turn, where X is its power. At the beginning of the next end step, destroy that creature if it attacked this turn.
// PROTOTYPE: only the +X/+0, the engine having no trample.
func berserk() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name: "Berserk", ManaCost: mana(0, model.ColorGreen),
		Own: model.CastRules{Prohibitions: []model.CastProhibition{{
			Spells: func(_ model.View, c model.Casting) bool { return c.Step >= model.StepCombatDamage },
			Text:   "Cast this spell only before the combat damage step.",
		}}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creature()), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, t := range targets {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{t}, Mods: []model.Mod{model.ModifyPT{PT: model.PT{Power: ctx.Object(t).Power}}}})
				}
			})},
		},
	})
}

// Your opponents can't cast spells from anywhere other than their hands.
func drannithMagistrate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Drannith Magistrate", ManaCost: mana(1, model.ColorWhite),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Wizard"), Power: 1, Toughness: 3,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && c.From != model.ZoneHand },
				Text:   "Your opponents can't cast spells from anywhere other than their hands.",
			}}}}},
		},
	})
}

// Your opponents can't cast spells with even mana values. (Zero is even.)
// Your opponents can't block with creatures with even mana values.
func voidWinnower() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Void Winnower", ManaCost: mana(9),
		Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Eldrazi"), Power: 11, Toughness: 9,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells:    yourOpponentCasts,
				ManaValue: model.Always(model.Even()),
				Text:      "Your opponents can't cast spells with even mana values.",
			}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: anOpponentControls(model.ObjectFilter{
					Types: model.NewTypeSet(model.CardTypeCreature),
					Where: func(_ model.View, o model.Object) bool { return o.ManaValue()%2 == 0 },
				})},
				Mod: model.CantBlock{},
			}}}},
		},
	})
}

// Noncreature spells with mana value 4 or greater can't be cast.
// Noncreature spells with {X} in their mana costs can't be cast.
func gaddockTeeg() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Gaddock Teeg", ManaCost: mana(0, model.ColorGreen, model.ColorWhite),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Kithkin", "Advisor"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells:    noncreatureSpell,
				ManaValue: model.Always(model.AtLeast(4)),
				Text:      "Noncreature spells with mana value 4 or greater can't be cast.",
			}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return noncreatureSpell(v, c) && c.Spell.ManaCost.X > 0 },
				Text:   "Noncreature spells with {X} in their mana costs can't be cast.",
			}}}}},
		},
	})
}

// Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls.
// Whenever an opponent casts a spell, if no mana was spent to cast it, counter that spell. (Left out.)
func laviniaAzoriusRenegade() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Lavinia, Azorius Renegade", ManaCost: mana(0, model.ColorWhite, model.ColorBlue),
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf(human, "Soldier"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return yourOpponentCasts(v, c) && noncreatureSpell(v, c) },
				ManaValue: func(v model.View, c model.Casting) model.Numbers {
					lands := 0
					for _, id := range v.Permanents(land()) {
						if v.Object(id).Controller == c.Player {
							lands++
						}
					}
					return model.AtLeast(lands + 1)
				},
				Text: "Each opponent can't cast noncreature spells with mana value greater than the number of lands that player controls.",
			}}}}},
		},
	})
}

// Each player can't cast more than one spell each turn.
func ruleOfLaw() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Rule of Law", ManaCost: mana(2, model.ColorWhite), Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells: func(v model.View, c model.Casting) bool { return v.SpellsCast(c.Player) >= 1 },
				Text:   "Each player can't cast more than one spell each turn.",
			}}}}},
		},
	})
}

// Your opponents can't cast spells this turn.
func silence() *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Silence", ManaCost: mana(0, model.ColorWhite),
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{
					Mod: model.CastProhibition{Spells: yourOpponentCasts, Text: "Your opponents can't cast spells this turn."},
				}}})
			})},
		},
	})
}

// During your turn, your opponents can't cast spells or activate abilities of artifacts, creatures, or enchantments.
func grandAbolisher() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Grand Abolisher", ManaCost: mana(0, model.ColorWhite, model.ColorWhite),
		Oracle: "During your turn, your opponents can't cast spells or activate abilities of artifacts, creatures, or enchantments.",
		Types:  model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(human, "Cleric"), Power: 2, Toughness: 2,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Mod: model.CastProhibition{
					Spells: func(v model.View, c model.Casting) bool { return c.Active == v.You() && yourOpponentCasts(v, c) },
					Text:   "During your turn, your opponents can't cast spells.",
				}},
				{
					Scope: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature, model.CardTypeEnchantment)}},
					Mod: model.ActivationProhibition{
						Activations: func(v model.View, a model.Activation) bool {
							return a.Active == v.You() && model.AnOpponent().Matches(v, a.Player)
						},
						Text: "During your turn, your opponents can't activate abilities of artifacts, creatures, or enchantments.",
					},
				},
			}}},
		},
	})
}

// As long as this artifact is untapped, each spell that would cost less than three mana to cast costs three mana to cast.
func trinisphere() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Trinisphere", ManaCost: mana(3), Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.TotalCostEffect{
				Spells:  func(v model.View, _ model.Casting) bool { return !v.Object(v.Source()).Tapped },
				Minimum: 3,
			}}}}},
		},
	})
}
