package cards

import "mtg-engine/model"

const (
	elf, warrior, scout, rogue = "Elf", "Warrior", "Scout", "Rogue" // creature types (205.3m) several cards share
	white, blue, black         = model.ColorWhite, model.ColorBlue, model.ColorBlack
	red, green                 = model.ColorRed, model.ColorGreen
)

// creatureCard returns the creature of the characteristics.
func creatureCard(v model.CopiableValues) *model.OracleCard {
	v.Types |= model.NewTypeSet(model.CardTypeCreature)
	return model.Permanent(v)
}

func keywords(k ...model.Keyword) model.KeywordSet { return model.NewKeywordSet(k...) }

func merfolkOfThePearlTrident() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Merfolk of the Pearl Trident", ManaCost: cost(0, blue), Subtypes: model.ListOf("Merfolk"), Power: 1, Toughness: 1,
	})
}

func glistenerElf() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Glistener Elf", ManaCost: cost(0, green), Subtypes: model.ListOf(phyrexian, elf, warrior),
		Keywords: keywords(model.KeywordInfect), Power: 1, Toughness: 1,
	})
}

// {T}: Add {G}.
func llanowarElves() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Llanowar Elves", ManaCost: cost(0, green), Subtypes: model.ListOf(elf, druid),
		Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{green: 1}),
		},
	})
}

func serraAngel() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Serra Angel", ManaCost: cost(3, white, white), Subtypes: model.ListOf("Angel"),
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance), Power: 4, Toughness: 4,
	})
}

func giantSpider() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Giant Spider", ManaCost: cost(3, green), Subtypes: model.ListOf("Spider"), Keywords: keywords(model.KeywordReach), Power: 2, Toughness: 4,
	})
}

func vampireNighthawk() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Vampire Nighthawk", ManaCost: cost(1, black, black), Subtypes: model.ListOf("Vampire", "Shaman"),
		Keywords: keywords(model.KeywordFlying, model.KeywordDeathtouch, model.KeywordLifelink), Power: 2, Toughness: 3,
	})
}

func typhoidRats() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Typhoid Rats", ManaCost: cost(0, black), Subtypes: model.ListOf("Rat"), Keywords: keywords(model.KeywordDeathtouch), Power: 1, Toughness: 1,
	})
}

func pestilentSyphoner() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Pestilent Syphoner", ManaCost: cost(1, black), Subtypes: model.ListOf(phyrexian, "Insect"),
		Keywords: keywords(model.KeywordFlying), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Toxic(1)},
	})
}

func youthfulKnight() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Youthful Knight", ManaCost: cost(1, white), Subtypes: model.ListOf(human, "Knight"), Keywords: keywords(model.KeywordFirstStrike), Power: 2, Toughness: 1,
	})
}

func fencingAce() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Fencing Ace", ManaCost: cost(1, white), Subtypes: model.ListOf(human, "Soldier"), Keywords: keywords(model.KeywordDoubleStrike), Power: 1, Toughness: 1,
	})
}

func colossalDreadmaw() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Colossal Dreadmaw", ManaCost: cost(4, green, green), Subtypes: model.ListOf("Dinosaur"), Keywords: keywords(model.KeywordTrample), Power: 6, Toughness: 6,
	})
}

func boggartBrute() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Boggart Brute", ManaCost: cost(2, red), Subtypes: model.ListOf("Goblin", warrior), Keywords: keywords(model.KeywordMenace), Power: 3, Toughness: 2,
	})
}

// Infect. This creature can't be blocked.
func blightedAgent() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Blighted Agent", ManaCost: cost(1, blue), Subtypes: model.ListOf(phyrexian, human, rogue),
		Oracle:   "Infect (This creature deals damage to creatures in the form of -1/-1 counters and to players in the form of poison counters.)\nThis creature can't be blocked.",
		Keywords: keywords(model.KeywordInfect), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{}}}}},
		},
	})
}

// Toxic 1. Skrelv, Defector Mite can't block.
// {W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn.
// It can't be blocked by creatures of that color this turn.
func skrelvDefectorMite() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Skrelv, Defector Mite", ManaCost: cost(0, white), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Oracle: "Toxic 1 (Players dealt combat damage by this creature also get a poison counter.)\nSkrelv can't block.\n{W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn. It can't be blocked by creatures of that color this turn. ({W/P} can be paid with either {W} or 2 life.)",
		Types:  model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf(phyrexian, "Mite"),
		Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBlock{}}}}},
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Phyrexian: model.Mana{white: 1}}, Tap: true},
				Effect: model.On(model.TargetPermanent(another(creatureYouControl())), func(ctx model.Ctx, targets []model.ObjectID) {
					color := ctx.ChooseColor(ctx.You(), model.Purpose{}) // 608.2d: chosen as the ability resolves, once for all its effects
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(targets),
						Mods:    []model.Mod{model.GrantAbility{Ability: model.Toxic(1)}, model.GrantAbility{Ability: model.HexproofFrom(color)}},
						Rules:   []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{By: model.ObjectFilter{Colors: model.NewColors(color)}}}},
					})
				}),
			},
		},
	})
}

func gladecoverScout() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Gladecover Scout", ManaCost: cost(0, green), Subtypes: model.ListOf(elf, scout), Keywords: keywords(model.KeywordHexproof), Power: 1, Toughness: 1,
	})
}

func simicSkySwallower() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Simic Sky Swallower", ManaCost: cost(5, green, blue), Subtypes: model.ListOf("Leviathan"),
		Keywords: keywords(model.KeywordFlying, model.KeywordTrample, model.KeywordShroud), Power: 6, Toughness: 6,
	})
}

func darksteelMyr() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Darksteel Myr", ManaCost: cost(3), Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Myr"),
		Keywords: keywords(model.KeywordIndestructible), Power: 0, Toughness: 1,
	})
}

// Trample. Toxic 1. Whenever Bloated Contaminator deals combat damage to a player, proliferate.
func bloatedContaminator() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Bloated Contaminator", ManaCost: cost(2, green), Subtypes: model.ListOf(phyrexian, "Beast"),
		Oracle:   "Trample\nToxic 1 (Players dealt combat damage by this creature also get a poison counter.)\nWhenever this creature deals combat damage to a player, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Keywords: keywords(model.KeywordTrample), Power: 4, Toughness: 4,
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(model.Ctx.Proliferate)).Paragraph(3),
		},
	})
}

// Flying. {T}: Add one mana of any color.
func birdsOfParadise() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Birds of Paradise", ManaCost: cost(0, green), Subtypes: model.ListOf("Bird"), Keywords: keywords(model.KeywordFlying),
		Power: 0, Toughness: 1,
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	})
}

func hillGiant() *model.OracleCard {
	return creatureCard(model.CopiableValues{Name: "Hill Giant", ManaCost: cost(3, red), Subtypes: model.ListOf("Giant"), Power: 3, Toughness: 3})
}

// When Ezuri enters, you may pay {3}. If you do, proliferate twice. Whenever you proliferate, draw a card.
func ezuriStalkerOfSpheres() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Ezuri, Stalker of Spheres", ManaCost: cost(2, green, blue), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Oracle:   "When Ezuri enters, you may pay {3}. If you do, proliferate twice.\nWhenever you proliferate, draw a card.",
		Subtypes: model.ListOf(phyrexian, elf, warrior), Power: 3, Toughness: 3,
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(3)) {
					ctx.Proliferate()
					ctx.Proliferate()
				}
			})).Paragraph(1),
			model.Whenever(model.Proliferate(model.You()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	})
}

func tobiasAndrion() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Tobias Andrion", ManaCost: cost(3, white, blue), Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Subtypes: model.ListOf(human, "Advisor"), Power: 4, Toughness: 4,
	})
}

// Infect. When Ichor Rats enters, each player gets a poison counter.
func ichorRats() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Ichor Rats", ManaCost: cost(1, black, black), Subtypes: model.ListOf(phyrexian, "Rat"), Keywords: keywords(model.KeywordInfect), Power: 2, Toughness: 1,
		Oracle: "Infect (This creature deals damage to creatures in the form of -1/-1 counters and to players in the form of poison counters.)\nWhen this creature enters, each player gets a poison counter.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GetCounters(model.CounterKindPoison, 1, ctx.Players()...) })).Paragraph(2),
		},
	})
}

// Landfall — Whenever a land you control enters, proliferate.
func evolutionSage() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Evolution Sage", ManaCost: cost(2, green), Subtypes: model.ListOf(elf, druid), Power: 3, Toughness: 2,
		Oracle: "Landfall — Whenever a land you control enters, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	})
}

// Whenever you cast a noncreature spell, proliferate.
func fluxChanneler() *model.OracleCard {
	return creatureCard(model.CopiableValues{
		Name: "Flux Channeler", ManaCost: cost(2, blue), Subtypes: model.ListOf(human, "Wizard"), Power: 2, Toughness: 2,
		Oracle: "Whenever you cast a noncreature spell, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)})), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	})
}
