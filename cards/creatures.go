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
	return creatureCard(face("Merfolk of the Pearl Trident", model.CopiableValues{}))
}

func glistenerElf() *model.OracleCard {
	return creatureCard(face("Glistener Elf", model.CopiableValues{
		Keywords: keywords(model.KeywordInfect),
	}))
}

// {T}: Add {G}.
func llanowarElves() *model.OracleCard {
	return creatureCard(face("Llanowar Elves", model.CopiableValues{
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{green: 1}),
		},
	}))
}

func serraAngel() *model.OracleCard {
	return creatureCard(face("Serra Angel", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordVigilance),
	}))
}

func giantSpider() *model.OracleCard {
	return creatureCard(face("Giant Spider", model.CopiableValues{
		Keywords: keywords(model.KeywordReach),
	}))
}

func vampireNighthawk() *model.OracleCard {
	return creatureCard(face("Vampire Nighthawk", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordDeathtouch, model.KeywordLifelink),
	}))
}

func typhoidRats() *model.OracleCard {
	return creatureCard(face("Typhoid Rats", model.CopiableValues{
		Keywords: keywords(model.KeywordDeathtouch),
	}))
}

func pestilentSyphoner() *model.OracleCard {
	return creatureCard(face("Pestilent Syphoner", model.CopiableValues{
		Keywords:  keywords(model.KeywordFlying),
		Abilities: []model.Ability{model.Toxic(1)},
	}))
}

func youthfulKnight() *model.OracleCard {
	return creatureCard(face("Youthful Knight", model.CopiableValues{
		Keywords: keywords(model.KeywordFirstStrike),
	}))
}

func fencingAce() *model.OracleCard {
	return creatureCard(face("Fencing Ace", model.CopiableValues{
		Keywords: keywords(model.KeywordDoubleStrike),
	}))
}

func colossalDreadmaw() *model.OracleCard {
	return creatureCard(face("Colossal Dreadmaw", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
	}))
}

func boggartBrute() *model.OracleCard {
	return creatureCard(face("Boggart Brute", model.CopiableValues{
		Keywords: keywords(model.KeywordMenace),
	}))
}

// Infect. This creature can't be blocked.
func blightedAgent() *model.OracleCard {
	return creatureCard(face("Blighted Agent", model.CopiableValues{
		Keywords: keywords(model.KeywordInfect),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: this()}, Mod: model.CantBeBlocked{}}}}},
		},
	}))
}

// Toxic 1. Skrelv, Defector Mite can't block.
// {W/P}, {T}: Choose a color. Another target creature you control gains toxic 1 and hexproof from that color until end of turn.
// It can't be blocked by creatures of that color this turn.
func skrelvDefectorMite() *model.OracleCard {
	return creatureCard(face("Skrelv, Defector Mite", model.CopiableValues{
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
	}))
}

func gladecoverScout() *model.OracleCard {
	return creatureCard(face("Gladecover Scout", model.CopiableValues{
		Keywords: keywords(model.KeywordHexproof),
	}))
}

func simicSkySwallower() *model.OracleCard {
	return creatureCard(face("Simic Sky Swallower", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying, model.KeywordTrample, model.KeywordShroud),
	}))
}

func darksteelMyr() *model.OracleCard {
	return creatureCard(face("Darksteel Myr", model.CopiableValues{
		Keywords: keywords(model.KeywordIndestructible),
	}))
}

// Trample. Toxic 1. Whenever Bloated Contaminator deals combat damage to a player, proliferate.
func bloatedContaminator() *model.OracleCard {
	return creatureCard(face("Bloated Contaminator", model.CopiableValues{
		Keywords: keywords(model.KeywordTrample),
		Abilities: []model.Ability{
			model.Toxic(1),
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), model.Do(model.Ctx.Proliferate)).Paragraph(3),
		},
	}))
}

// Flying. {T}: Add one mana of any color.
func birdsOfParadise() *model.OracleCard {
	return creatureCard(face("Birds of Paradise", model.CopiableValues{
		Keywords: keywords(model.KeywordFlying),
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	}))
}

func hillGiant() *model.OracleCard {
	return creatureCard(face("Hill Giant", model.CopiableValues{}))
}

// When Ezuri enters, you may pay {3}. If you do, proliferate twice. Whenever you proliferate, draw a card.
func ezuriStalkerOfSpheres() *model.OracleCard {
	return creatureCard(face("Ezuri, Stalker of Spheres", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				if ctx.MayPayMana(ctx.You(), cost(3)) {
					ctx.Proliferate()
					ctx.Proliferate()
				}
			})).Paragraph(1),
			model.Whenever(model.Proliferate(model.You()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	}))
}

func tobiasAndrion() *model.OracleCard {
	return creatureCard(face("Tobias Andrion", model.CopiableValues{}))
}

// Infect. When Ichor Rats enters, each player gets a poison counter.
func ichorRats() *model.OracleCard {
	return creatureCard(face("Ichor Rats", model.CopiableValues{
		Keywords: keywords(model.KeywordInfect),
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GetCounters(model.CounterKindPoison, 1, ctx.Players()...) })).Paragraph(2),
		},
	}))
}

// Landfall — Whenever a land you control enters, proliferate.
func evolutionSage() *model.OracleCard {
	return creatureCard(face("Evolution Sage", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.A(youControl(land()))), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	}))
}

// Whenever you cast a noncreature spell, proliferate.
func fluxChanneler() *model.OracleCard {
	return creatureCard(face("Flux Channeler", model.CopiableValues{
		Abilities: []model.Ability{
			model.Whenever(model.Cast(model.You(), model.A(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature)})), model.Do(model.Ctx.Proliferate)).Paragraph(1),
		},
	}))
}
