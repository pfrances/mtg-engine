// Package testcards holds the fixture cards of the engine's tests: real printed cards, written for the tests and changed with them alone,
// so that a change to a card of package cards leaves a test of a rule as it was (docs/testing.md).
package testcards

import (
	"slices"
	"strings"

	"mtg-engine/model"
)

// All returns every fixture card, built anew by each call.
func All() []*model.OracleCard {
	return []*model.OracleCard{
		basicLand("Plains", model.Mana{model.ColorWhite: 1}, "({T}: Add {W}.)"),
		basicLand("Island", model.Mana{model.ColorBlue: 1}, "({T}: Add {U}.)"),
		basicLand("Swamp", model.Mana{model.ColorBlack: 1}, "({T}: Add {B}.)"),
		basicLand("Mountain", model.Mana{model.ColorRed: 1}, "({T}: Add {R}.)"),
		basicLand("Forest", model.Mana{model.ColorGreen: 1}, "({T}: Add {G}.)"),
		shiko(),
		vanillaCreature("Grizzly Bears", "Bear", model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}}, 2, 2),
		vanillaCreature("Hill Giant", "Giant", model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}}, 3, 3),
		creature("Typhoid Rats", "Rat", model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}}, 1, 1, model.KeywordDeathtouch,
			"Deathtouch (Any amount of damage this deals to a creature is enough to destroy it.)"),
		darksteelMyr(),
		tobiasAndrion(),
		zulaportCutthroat(),
		gloriousAnthem(),
		controlMagic(),
		turnToFrog(),
		transguildCourier(),
		anger(),
		akromaAngelOfFury(),
		palaceJailer(),
		archangelOfTithes(),
		embraceOblivion(),
		supernaturalStamina(),
		exploration(),
		exquisiteBlood(),
		bloodletterOfAclazotz(),
		azusaLostButSeeking(),
		explore(),
		growthSpiral(),
		macetailHystrodon(),
		horta(),
		relentlessDrednok(),
		reconstructedThopter(),
		dissentersDeliverance(),
		lightningGreaves(),
		suppressionField(),
		trainingGrounds(),
		cultivate(),
		omniscience(),
		krosanDrover(),
		walkingBallista(),
		voidWinnower(),
		strokeOfGenius(),
		toxicDeluge(),
		drana(),
		linvala(),
		doorToNothingness(),
		timeWarp(),
		lilianaTheLastHope(),
		celestialConvergence(),
		platinumAngel(),
		exoticOrchard(),
		humility(),
		bloodTyrant(),
		royalTrooper(),
		loyalSentry(),
		somberwaldAlpha(),
		gloomSower(),
		jadeAvenger(),
		benalishCavalry(),
		cavalryMaster(),
		crawGiant(),
		khenraEternal(),
		seiferBalambRival(),
		serraInquisitors(),
		swampMosquito(),
		giantSpider(),
		chromaticOrrery(),
		carefulStudy(),
		mindRot(),
		megrim(),
		maraudingMako(),
		nivMizzetTheFiremind(),
		drPulaskiCynicalClinician(),
		libraryOfLeng(),
		surlyBadgersaur(),
		fieryTemper(),
		arrogantWurm(),
		restInPeace(),
		burningInquiry(),
		deliriumSkeins(),
		thrillOfPossibility(),
		seismicAssault(),
		chameleonMasterOfDisguise(),
		actOfTreason(),
		augurOfAutumn(),
		garruksHorde(),
		combatCelebrant(),
		chronomanticEscape(),
		birdsOfParadise(),
		ancientTomb(),
		spireOfIndustry(),
		porcelainLegionnaire(),
		hopeCharm(),
		teferisProtection(),
		shatterskullSmashing(),
		lumenClassFrigate(),
		rout(),
		exsanguinate(),
		arcaneSignet(),
		azoriusSignet(),
		wallOfOmens(),
		bloodrockCyclops(),
		propaganda(),
		ghostlyPrison(),
		windbornMuse(),
		disruptDecorum(),
		tetheredGriffin(),
		brokersConfluence(),
		cryptbreaker(),
		cultivatorsCaravan(),
		whirlerRogue(),
		nyxbornRollicker(),
		vraskaBetrayalsSting(),
		historyOfBenalia(),
		summonChocoMog(),
		theEldestReborn(),
		loveSongOfNightAndDay(),
		steadyProgress(),
		fireWhip(),
		vorinclexMonstrousRaider(),
		infinityFormula(),
		portTown(),
		kurnSonOfMogh(),
		duelistsHeritage(),
		vanquishersBanner(),
		metallicMimic(),
		alhammarretsArchive(),
		bitterTriumph(),
		creature("Severed Legion", "Zombie", model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 2}}, 2, 2, model.KeywordFear,
			"Fear (This creature can't be blocked except by artifact creatures and/or black creatures.)"),
		bogWraith(),
		runeOfFlight(),
		filterLand("Fetid Heath", model.HybridSymbolWB),
		filterLand("Mystic Gate", model.HybridSymbolWU),
		filterLand("Sunken Ruins", model.HybridSymbolUB),
		filterLand("Cascade Bluffs", model.HybridSymbolUR),
		goldlustTriad(),
		goForTheThroat(),
		misleadingSignpost(),
		bladeOfSelves(),
		opt(),
		hostageTaker(),
		shieldmatesBlessing(),
		eerieInterference(),
		serrasEmissary(),
		unstableMoleculeSuit(),
		fleecemaneLion(),
		aetherSpellbomb(),
	}
}

// basicLand returns the basic land of the name, which has the land type of its name (305.6) and so the intrinsic ability "{T}: Add [its mana symbol]".
func basicLand(name string, mana model.Mana, oracle string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       name,
		Supertypes: model.NewSupertypeSet(model.SupertypeBasic),
		Types:      model.NewTypeSet(model.CardTypeLand),
		Subtypes:   model.ListOf(name),
		Oracle:     oracle,
		Abilities:  []model.Ability{model.AddsMana(mana)},
	})
}

// filterLand returns the land of the name that has "{T}: Add {C}." and the three abilities whose cost is one hybrid mana symbol and {T}, one for each two mana of its halves.
func filterLand(name string, symbol model.HybridSymbol) *model.OracleCard {
	halves := symbol.Halves()
	paid := model.Cost{Tap: true}
	paid.Mana.Hybrid[symbol] = 1
	abilities := []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 1})}
	for _, pair := range [][2]model.Color{{halves[0], halves[0]}, {halves[0], halves[1]}, {halves[1], halves[1]}} {
		var mana model.Mana
		mana[pair[0]]++
		mana[pair[1]]++
		abilities = append(abilities, model.ManaAbility{Cost: paid, Kind: model.ManaAbilityKindFixed, Mana: mana})
	}
	symbols := [...]string{model.ColorWhite: "{W}", model.ColorBlue: "{U}", model.ColorBlack: "{B}", model.ColorRed: "{R}"}
	first, second := symbols[halves[0]], symbols[halves[1]]
	return model.Permanent(model.CopiableValues{
		Name:      name,
		Types:     model.NewTypeSet(model.CardTypeLand),
		Oracle:    "{T}: Add {C}.\n" + strings.ReplaceAll(first+second, "}{", "/") + ", {T}: Add " + first + first + ", " + first + second + ", or " + second + second + ".",
		Abilities: abilities,
	})
}

// vanillaCreature returns the creature card of the name that has no ability.
func vanillaCreature(name, subtype string, cost model.ManaCost, power, toughness int) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      name,
		ManaCost:  cost,
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf(subtype),
		Power:     power,
		Toughness: toughness,
	})
}

// creature returns the creature card of the name that has the keyword and no other ability.
func creature(name, subtype string, cost model.ManaCost, power, toughness int, keyword model.Keyword, oracle string) *model.OracleCard {
	c := model.CopiableValues{
		Name:      name,
		ManaCost:  cost,
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf(subtype),
		Power:     power,
		Toughness: toughness,
		Keywords:  model.NewKeywordSet(keyword),
		Oracle:    oracle,
	}
	return model.Permanent(c)
}

func bogWraith() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Bog Wraith",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Wraith"),
		Power:     3,
		Toughness: 3,
		Oracle:    "Swampwalk (This creature can't be blocked as long as defending player controls a Swamp.)",
		Abilities: []model.Ability{model.Landwalk(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Subtypes: model.ListOf("Swamp")})},
	})
}

func darksteelMyr() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Darksteel Myr",
		ManaCost:  model.ManaCost{Generic: 3},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Myr"),
		Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordIndestructible),
		Oracle:    "Indestructible (Damage and effects that say \"destroy\" don't destroy this creature. If its toughness is 0 or less, it still dies.)",
	})
}

func tobiasAndrion() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Tobias Andrion",
		ManaCost:   model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Advisor"),
		Power:      4,
		Toughness:  4,
	})
}

func zulaportCutthroat() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:      "Zulaport Cutthroat",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Rogue", "Ally"),
		Power:     1,
		Toughness: 1,
		Oracle:    "Whenever this creature or another creature you control dies, each opponent loses 1 life and you gain 1 life.",
		Abilities: []model.Ability{
			model.Whenever(model.Dies(model.A(yours)), model.Do(func(ctx model.Ctx) {
				ctx.LoseLife(1, ctx.Opponents()...)
				ctx.GainLife(1, ctx.You())
			})).Paragraph(1),
		},
	})
}

func gloriousAnthem() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:     "Glorious Anthem",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 2}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Creatures you control get +1/+1.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: yours}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}},
		},
	})
}

func controlMagic() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Control Magic",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 2}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf("Aura"),
		Oracle:   "Enchant creature\nYou control enchanted creature.",
		Enchant:  model.EnchantCreature(),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.GainControl{}}}},
		},
	})
}

func turnToFrog() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Turn to Frog",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Until end of turn, target creature loses all abilities and becomes a blue Frog with base power and toughness 1/1.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetCreatureTypes{Types: model.Fixed(model.ListOf("Frog"))},
					model.SetColors{Colors: model.NewColors(model.ColorBlue)},
					model.LoseAll{},
					model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})},
				}})
			})},
		},
	})
}

func transguildCourier() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Transguild Courier",
		ManaCost:  model.ManaCost{Generic: 4},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Golem"),
		Power:     3,
		Toughness: 3,
		Oracle:    "Transguild Courier is all colors.",
		Abilities: []model.Ability{
			model.Static{
				Effect: model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
					Mods:    []model.Mod{model.SetColors{Colors: model.NewColors(model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen)}},
				},
				CharacteristicDefining: true,
			},
		},
	})
}

func embraceOblivion() *model.OracleCard {
	sacrifice := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature)}
	creatureOrSpacecraft := model.ObjectFilter{Where: func(_ model.View, o model.Object) bool {
		return o.Types.Has(model.CardTypeCreature) || o.Subtypes.Has("Spacecraft")
	}}
	return model.Sorcery(model.CopiableValues{
		Name:           "Embrace Oblivion",
		ManaCost:       model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:          model.NewTypeSet(model.CardTypeSorcery),
		Oracle:         "As an additional cost to cast this spell, sacrifice an artifact or creature.\nDestroy target creature or Spacecraft.",
		AdditionalCost: model.Cost{SacrificeN: model.NamedCost{N: 1, Filter: &sacrifice}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(creatureOrSpacecraft), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})},
		},
	})
}

func supernaturalStamina() *model.OracleCard {
	returns := model.WheneverThat(model.Dies(model.This()), model.DoThat(func(ctx model.Ctx, died model.List[model.LeftZone]) {
		if left, ok := died.First(); ok {
			ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}, Tapped: true}, left.Became)
		}
	}))
	return model.Instant(model.CopiableValues{
		Name:     "Supernatural Stamina",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Until end of turn, target creature gets +2/+0 and gains \"When this creature dies, return it to the battlefield tapped under its owner's control.\"",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}, model.GrantAbility{Ability: returns},
				}})
			})},
		},
	})
}

func exploration() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Exploration",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "You may play an additional land on each of your turns.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalLandPlays{Players: model.You(), N: 1}}}}},
		},
	})
}

func exquisiteBlood() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Exquisite Blood",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 4},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Whenever an opponent loses life, you gain that much life.",
		Abilities: []model.Ability{
			model.WheneverThat(model.LosesLife(model.AnOpponent()), func(lost model.LostLife) model.Effect {
				return model.Do(func(ctx model.Ctx) { ctx.GainLife(lost.Amount, ctx.You()) })
			}).Paragraph(1),
		},
	})
}

func bloodletterOfAclazotz() *model.OracleCard {
	const text = "If an opponent would lose life during your turn, they lose twice that much life instead."
	return model.Permanent(model.CopiableValues{
		Name:      "Bloodletter of Aclazotz",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorBlack: 3}, Generic: 1},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Vampire", "Demon"),
		Power:     2,
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\n" + text + " (Damage causes loss of life.)",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeLoss]{
				Text: text,
				Applies: func(v model.View, e model.ProposedLifeLoss) bool {
					return v.ActivePlayer() == v.You() && model.AnOpponent().Matches(v, e.Player)
				},
				Modify: func(_ model.Replacing, e model.ProposedLifeLoss) model.ProposedLifeLoss {
					e.Amount *= 2
					return e
				},
			}}}}},
		},
	})
}

func azusaLostButSeeking() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Azusa, Lost but Seeking",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 2},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Monk"),
		Power:      1,
		Toughness:  2,
		Oracle:     "You may play two additional lands on each of your turns.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalLandPlays{Players: model.You(), N: 2}}}}},
		},
	})
}

func explore() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Explore",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "You may play an additional land this turn.\nDraw a card.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.AdditionalLandPlays{Players: model.You(), N: 1}}}})
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

func growthSpiral() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Growth Spiral",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Draw a card. You may put a land card from your hand onto the battlefield.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				lands := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}
				if chosen, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, ctx.Hand(ctx.You(), lands)); ok {
					ctx.PutOntoBattlefield(model.Entering{}, chosen)
				}
			})},
		},
	})
}

func relentlessDrednok() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Relentless Drednok",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Robot"),
		Power:     1,
		Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordLifelink),
		Oracle:    "Lifelink\n{2}{B}, Exile this card from your graveyard: You draw a card and lose 1 life.",
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Mana: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}}, ExileFromGraveyard: true},
			Effect: model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
			}),
		}},
	})
}

func reconstructedThopter() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Reconstructed Thopter",
		ManaCost:  model.ManaCost{Generic: 3},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Thopter"),
		Power:     2,
		Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nUnearth {2} ({2}: Return this card from your graveyard to the battlefield. It gains haste. Exile it at the beginning of the next end step or if it would leave the battlefield. Unearth only as a sorcery.)",
		Abilities: []model.Ability{model.Unearth(model.Cost{Mana: model.ManaCost{Generic: 2}})},
	})
}

func macetailHystrodon() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Macetail Hystrodon",
		ManaCost:  model.ManaCost{Generic: 6, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Beast"),
		Power:     4,
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordFirstStrike, model.KeywordHaste),
		Oracle:    "First strike, haste\nCycling {3} ({3}, Discard this card: Draw a card.)",
		Abilities: []model.Ability{model.Cycling(model.Cost{Mana: model.ManaCost{Generic: 3}})},
	})
}

func horta() *model.OracleCard {
	basicLand := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Supertypes: model.NewSupertypeSet(model.SupertypeBasic)}
	return model.Permanent(model.CopiableValues{
		Name:      "Horta",
		ManaCost:  model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorRed: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Elemental"),
		Power:     7,
		Toughness: 6,
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Oracle:    "Trample\nBasic landcycling {2} ({2}, Discard this card: Search your library for a basic land card, reveal it, put it into your hand, then shuffle.)",
		Abilities: []model.Ability{model.Typecycling(model.Cost{Mana: model.ManaCost{Generic: 2}}, basicLand)},
	})
}

func dissentersDeliverance() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Dissenter's Deliverance",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Destroy target artifact.\nCycling {G} ({G}, Discard this card: Draw a card.)",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})},
			model.Cycling(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}}}),
		},
	})
}

func lightningGreaves() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Lightning Greaves",
		ManaCost: model.ManaCost{Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Subtypes: model.ListOf("Equipment"),
		Oracle:   "Equipped creature has haste and shroud. (It can't be the target of spells or abilities.)\nEquip {0}",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste, model.KeywordShroud)}}}},
			model.Equip(model.Cost{}),
		},
	})
}

func suppressionField() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Suppression Field",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Activated abilities cost {2} more to activate unless they're mana abilities.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.ActivationCostEffect{CostChange: model.CostChange{Generic: 2}}}}}},
		},
	})
}

func trainingGrounds() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:     "Training Grounds",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Activated abilities of creatures you control cost {2} less to activate. This effect can't reduce the mana in that cost to less than one mana.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: yours},
				Mod:   model.ActivationCostEffect{CostChange: model.CostChange{Generic: -2, LeastMana: 1}},
			}}}},
		},
	})
}

func cultivate() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Cultivate",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Search your library for up to two basic land cards, reveal those cards, put one onto the battlefield tapped and the other into your hand, then shuffle.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				basicLands := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand), Supertypes: model.NewSupertypeSet(model.SupertypeBasic)}
				found := ctx.Search(ctx.You(), 2, basicLands)
				ctx.Reveal(found...)
				if onto, ok := ctx.Choose(ctx.You(), model.Purpose{Action: model.ActionPutOntoBattlefield}, found); ok {
					ctx.PutOntoBattlefield(model.Entering{Tapped: true}, onto)
					ctx.PutIntoHand(slices.DeleteFunc(found, func(id model.ObjectID) bool { return id == onto })...)
				}
				ctx.Shuffle(ctx.You())
			})},
		},
	})
}

func omniscience() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Omniscience",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 3}, Generic: 7},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "You may cast spells from your hand without paying their mana costs.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From: model.ZoneHand, Spells: model.AnySpell, Instead: model.WithoutPayingManaCost(),
			}}}}},
		},
	})
}

func krosanDrover() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Krosan Drover",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}, Generic: 3},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Elf"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Creature spells you cast with mana value 6 or greater cost {2} less to cast.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CostLess(2, func(v model.View, c model.AnnouncedCasting) bool {
				return c.Player == v.You() && c.Spell.Types.Has(model.CardTypeCreature) && c.Spell.ManaValue() >= 6
			})}}}},
		},
	})
}

func royalTrooper() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Royal Trooper",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Soldier"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Whenever this creature blocks, it gets +2/+2 until end of turn.",
		Abilities: []model.Ability{
			model.Whenever(model.Blocks(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})}}})
			})).Paragraph(1),
		},
	})
}

func walkingBallista() *model.OracleCard {
	return model.PartlyWired(model.Permanent(model.CopiableValues{
		Name:     "Walking Ballista",
		ManaCost: model.ManaCost{X: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes: model.ListOf("Construct"),
		Oracle:   "This creature enters with X +1/+1 counters on it.\n{4}: Put a +1/+1 counter on this creature.\nRemove a +1/+1 counter from this creature: It deals 1 damage to any target.",
	}), "entering with X +1/+1 counters, and its two activated abilities: only its cost is modeled")
}

func voidWinnower() *model.OracleCard {
	opponents := func(v model.View, c model.Casting) bool { return model.AnOpponent().Matches(v, c.Player) }
	even := model.ObjectFilter{Controller: model.AnOpponent(), Types: model.NewTypeSet(model.CardTypeCreature), ManaValue: model.Even()}
	return model.Permanent(model.CopiableValues{
		Name:      "Void Winnower",
		ManaCost:  model.ManaCost{Generic: 9},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Eldrazi"),
		Power:     11,
		Toughness: 9,
		Oracle:    "Your opponents can't cast spells with even mana values. (Zero is even.)\nYour opponents can't block with creatures with even mana values.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastProhibition{
				Spells:    opponents,
				ManaValue: model.Always(model.Even()),
				Text:      "Your opponents can't cast spells with even mana values.",
			}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: even}, Mod: model.CantBlock{}}}}},
		},
	})
}

func strokeOfGenius() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Stroke of Genius",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 2, X: 1},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Target player draws X cards.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.Draw(ctx.X(), players...) })},
		},
	})
}

func toxicDeluge() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:           "Toxic Deluge",
		ManaCost:       model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 2},
		Types:          model.NewTypeSet(model.CardTypeSorcery),
		Oracle:         "As an additional cost to cast this spell, pay X life.\nAll creatures get -X/-X until end of turn.",
		AdditionalCost: model.Cost{XLife: 1},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				x := ctx.X()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
					Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -x, Toughness: -x})}}})
			})},
		},
	})
}

func drana() *model.OracleCard {
	const black = model.ColorBlack
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name:       "Drana, Kalastria Bloodchief",
		ManaCost:   model.ManaCost{Symbols: model.Mana{black: 2}, Generic: 3},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Vampire", "Shaman"),
		Power:      4,
		Toughness:  4,
		Keywords:   model.NewKeywordSet(model.KeywordFlying),
		Oracle:     "Flying\n{X}{B}{B}: Target creature gets -0/-X until end of turn and Drana gets +X/+0 until end of turn.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{X: 1, Symbols: model.Mana{black: 2}}},
				Effect: model.On(model.TargetPermanent(creatures), func(ctx model.Ctx, targets []model.ObjectID) {
					x := ctx.X()
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Toughness: -x})}}})
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: x})}}})
				}),
			},
		},
	})
}

func linvala() *model.OracleCard {
	theirs := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}
	return model.Permanent(model.CopiableValues{
		Name:       "Linvala, Keeper of Silence",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 2},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Angel"),
		Power:      3,
		Toughness:  4,
		Keywords:   model.NewKeywordSet(model.KeywordFlying),
		Oracle:     "Flying\nActivated abilities of creatures your opponents control can't be activated.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: theirs},
				Mod:   model.ActivationProhibition{Text: "Activated abilities of creatures your opponents control can't be activated."},
			}}}},
		},
	})
}

func doorToNothingness() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Door to Nothingness",
		ManaCost: model.ManaCost{Generic: 5},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "This artifact enters tapped.\n{W}{W}{U}{U}{B}{B}{R}{R}{G}{G}, {T}, Sacrifice this artifact: Target player loses the game.",
		Abilities: []model.Ability{
			model.EntersTapped(),
			model.ActivatedAbility{
				Cost: model.Cost{
					Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2, model.ColorBlue: 2, model.ColorBlack: 2, model.ColorRed: 2, model.ColorGreen: 2}},
					Tap:  true, SacrificeSelf: true,
				},
				Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) { ctx.LoseGame(targets...) }),
			},
		},
	})
}

func timeWarp() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Time Warp",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}, Generic: 3},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Target player takes an extra turn after this one.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, targets []model.PlayerID) {
				for _, p := range targets {
					ctx.TakeExtraTurn(p)
				}
			})},
		},
	})
}

func lilianaTheLastHope() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name:       "Liliana, the Last Hope",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}, Generic: 1},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes:   model.ListOf("Liliana"),
		Loyalty:    3,
		Oracle:     "+1: Up to one target creature gets -2/-1 until your next turn.\n−2: Mill two cards, then you may return a creature card from your graveyard to your hand.\n−7: You get an emblem with \"At the beginning of your end step, create X 2/2 black Zombie creature tokens, where X is two plus the number of Zombies you control.\"",
		Abilities: []model.Ability{
			model.LoyaltyAbility(1, model.On(model.UpTo(1, model.TargetPermanent(creatures)), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: -2, Toughness: -1})}}})
			})),
			model.LoyaltyAbility(-2, model.Do(func(ctx model.Ctx) {
				ctx.Mill(2, ctx.You())
				if card, ok := ctx.MayChoose(ctx.You(), model.Purpose{Action: model.ActionReturnToHand}, ctx.Graveyard(ctx.You(), creatures)); ok {
					ctx.ReturnToHand(card)
				}
			})),
			model.LoyaltyAbility(-7, model.Do(func(ctx model.Ctx) { ctx.GetEmblem(ctx.You(), lilianaTheLastHopeEmblem()) })),
		},
	})
}

func lilianaTheLastHopeEmblem() model.Emblem {
	const text = "At the beginning of your end step, create X 2/2 black Zombie creature tokens, where X is two plus the number of Zombies you control."
	zombie := model.CreatureToken(2, 2, model.NewColors(model.ColorBlack), "Zombie")
	return model.NewEmblem(text, model.Whenever(model.BeginningOf(model.You(), model.StepEnd), model.Do(func(ctx model.Ctx) {
		zombies := ctx.Permanents(model.ObjectFilter{Subtypes: model.ListOf("Zombie"), Controller: model.You()})
		ctx.CreateTokens(zombie, 2+len(zombies))
	})).Paragraph(1))
}

func celestialConvergence() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Celestial Convergence",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "This enchantment enters with seven omen counters on it.\nAt the beginning of your upkeep, remove an omen counter from this enchantment. If there are no omen counters on this enchantment, the player with the highest life total wins the game. If two or more players are tied for highest life total, the game is a draw.",
		Abilities: []model.Ability{
			model.EntersWithCounters("This enchantment enters with seven omen counters on it.", model.CounterKindOmen, 7),
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				ctx.RemoveCounters(model.CounterKindOmen, 1, ctx.Source())
				if ctx.Object(ctx.Source()).Counters.Of(model.CounterKindOmen) > 0 {
					return
				}
				players := ctx.Players()
				most := ctx.Life(players[0])
				for _, p := range players {
					most = max(most, ctx.Life(p))
				}
				leaders := slices.DeleteFunc(players, func(p model.PlayerID) bool { return ctx.Life(p) < most })
				if len(leaders) > 1 {
					ctx.DrawGame()
					return
				}
				ctx.WinGame(leaders[0])
			})).Paragraph(2),
		},
	})
}

func humility() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Humility",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "All creatures lose all abilities and have base power and toughness 1/1.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}},
				Mods:    []model.Mod{model.LoseAll{}, model.SetPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}},
		},
	})
}

func platinumAngel() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Platinum Angel",
		ManaCost:  model.ManaCost{Generic: 7},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Angel"),
		Power:     4,
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nYou can't lose the game and your opponents can't win the game.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{
				{Mod: model.CantLoseGame{Players: model.You()}},
				{Mod: model.CantWinGame{Players: model.AnOpponent()}},
			}}},
		},
	})
}

func bloodTyrant() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Blood Tyrant",
		ManaCost:  model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1, model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Vampire"),
		Power:     5,
		Toughness: 5,
		Keywords:  model.NewKeywordSet(model.KeywordFlying, model.KeywordTrample),
		Oracle:    "Flying, trample\nAt the beginning of your upkeep, each player loses 1 life. Put a +1/+1 counter on this creature for each 1 life lost this way.\nWhenever a player loses the game, put five +1/+1 counters on this creature.",
		Abilities: []model.Ability{
			model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
				lost := ctx.LoseLife(1, ctx.Players()...)
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, lost, ctx.Source())
			})).Paragraph(2),
			model.Whenever(model.LoseTheGame(model.APlayer()), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 5, ctx.Source())
			})).Paragraph(3),
		},
	})
}

func loyalSentry() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Loyal Sentry",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Soldier"),
		Power:     1,
		Toughness: 1,
		Oracle:    "When this creature blocks a creature, destroy that creature and this creature.",
		Abilities: []model.Ability{
			model.WheneverThat(model.Blocks(model.This(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.Destroy(b.Attacker, ctx.Source())
			})).Paragraph(1),
		},
	})
}

func somberwaldAlpha() *model.OracleCard {
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:      "Somberwald Alpha",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Wolf"),
		Power:     3,
		Toughness: 2,
		Oracle:    "Whenever a creature you control becomes blocked, it gets +1/+1 until end of turn.\n{1}{G}: Target creature you control gains trample until end of turn. (It can deal excess combat damage to the player or planeswalker it's attacking.)",
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesBlocked(model.A(yours)), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{b.Attacker}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}})
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}}},
				Effect: model.On(model.TargetPermanent(yours), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordTrample)}}})
				}),
			},
		},
	})
}

func jadeAvenger() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Jade Avenger",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Frog", "Samurai"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Bushido 2 (Whenever this creature blocks or becomes blocked, it gets +2/+2 until end of turn.)",
		Abilities: []model.Ability{model.Bushido(2).Paragraph(1)},
	})
}

func benalishCavalry() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Benalish Cavalry",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Knight"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Flanking (Whenever a creature without flanking blocks this creature, the blocking creature gets -1/-1 until end of turn.)",
		Abilities: []model.Ability{model.Flanking().Paragraph(1)},
	})
}

func cavalryMaster() *model.OracleCard {
	others := model.ObjectFilter{
		Types: model.NewTypeSet(model.CardTypeCreature), Keywords: model.NewKeywordSet(model.KeywordFlanking), Another: true, Controller: model.You(),
	}
	return model.Permanent(model.CopiableValues{
		Name:      "Cavalry Master",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Knight"),
		Power:     3,
		Toughness: 3,
		Oracle: "Flanking (Whenever a creature without flanking blocks this creature, the blocking creature gets -1/-1 until end of turn.)\n" +
			"Other creatures you control with flanking have flanking. (Each instance of flanking triggers separately.)",
		Abilities: []model.Ability{
			model.Flanking().Paragraph(1),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: others}, Mods: []model.Mod{model.GrantAbility{Ability: model.Flanking()}}}},
		},
	})
}

func crawGiant() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Craw Giant",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 4}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Giant"),
		Power:     6,
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Oracle:    "Trample\nRampage 2 (Whenever this creature becomes blocked, it gets +2/+2 until end of turn for each creature blocking it beyond the first.)",
		Abilities: []model.Ability{model.Rampage(2).Paragraph(2)},
	})
}

func khenraEternal() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Khenra Eternal",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Zombie", "Jackal", "Warrior"),
		Power:     2,
		Toughness: 2,
		Oracle:    "Afflict 1 (Whenever this creature becomes blocked, defending player loses 1 life.)",
		Abilities: []model.Ability{model.Afflict(1).Paragraph(1)},
	})
}

func seiferBalambRival() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name:       "Seifer, Balamb Rival",
		ManaCost:   model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1, model.ColorRed: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Mercenary"),
		Power:      4,
		Toughness:  3,
		Keywords:   model.NewKeywordSet(model.KeywordFirstStrike),
		Oracle: "First strike\nWhenever you attack a player, goad target creature that player controls.\n" +
			"Whenever a creature attacking one of your opponents becomes blocked by two or more creatures, that attacking creature gains deathtouch until end of turn.",
		Abilities: []model.Ability{
			model.WheneverThat(model.PlayerAttacks(model.You(), model.APlayer()), func(attacks model.List[model.AttackerDeclared]) model.Effect {
				a, _ := attacks.First()
				theirs := creatures
				theirs.Controller = model.ThatPlayer(a.Defending)
				return model.On(model.TargetPermanent(theirs), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Goad(targets...) })
			}).Paragraph(2),
			model.WheneverThat(
				model.Attacking(model.AnOpponent(), model.BecomesBlockedByAtLeast(model.A(creatures), 2, creatures)),
				model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
					b, _ := blocks.First()
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects{b.Attacker}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordDeathtouch)}},
					})
				}),
			).Paragraph(3),
		},
	})
}

func gloomSower() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Gloom Sower",
		ManaCost:  model.ManaCost{Generic: 5, Symbols: model.Mana{model.ColorBlack: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Horror"),
		Power:     8,
		Toughness: 6,
		Oracle:    "Whenever this creature becomes blocked by a creature, that creature's controller loses 2 life and you gain 2 life.",
		Abilities: []model.Ability{
			model.WheneverThat(model.BecomesBlocked(model.This(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.DoThat(func(ctx model.Ctx, blocks model.List[model.BlockerDeclared]) {
				b, _ := blocks.First()
				ctx.LoseLife(2, ctx.Object(b.Blocker).Controller)
				ctx.GainLife(2, ctx.You())
			})).Paragraph(1),
		},
	})
}

func serraInquisitors() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Serra Inquisitors",
		ManaCost:  model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Cleric"),
		Power:     3,
		Toughness: 3,
		Oracle:    "Whenever this creature blocks or becomes blocked by one or more black creatures, this creature gets +2/+0 until end of turn.",
		Abilities: []model.Ability{
			model.Whenever(model.BlocksOrBecomesBlocked(model.This(), model.OneOrMore(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Colors: model.NewColors(model.ColorBlack)})), model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{ctx.Source()}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2})}}})
			})).Paragraph(1),
		},
	})
}

func swampMosquito() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Swamp Mosquito",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Insect"),
		Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nWhenever this creature attacks and isn't blocked, defending player gets a poison counter. (A player with ten or more poison counters loses the game.)",
		Abilities: []model.Ability{
			model.WheneverThat(model.AttacksAndIsntBlocked(model.This()), model.DoThat(func(ctx model.Ctx, attacks model.List[model.BecameUnblocked]) {
				a, _ := attacks.First()
				ctx.GetCounters(model.CounterKindPoison, 1, a.Defending)
			})).Paragraph(2),
		},
	})
}

func giantSpider() *model.OracleCard {
	return creature("Giant Spider", "Spider", model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1}}, 2, 4, model.KeywordReach,
		"Reach (This creature can block creatures with flying.)")
}

func chromaticOrrery() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Chromatic Orrery",
		ManaCost:   model.ManaCost{Generic: 7},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeArtifact),
		Oracle:     "You may spend mana as though it were mana of any color.\n{T}: Add {C}{C}{C}{C}{C}.\n{5}, {T}: Draw a card for each color among permanents you control.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.SpendMana{Players: model.You(), AsThough: model.SpendAsThoughAnyColor}}}}},
			model.AddsMana(model.Mana{model.ColorColorless: 5}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.Generic(5), Tap: true},
				Effect: model.Do(func(ctx model.Ctx) {
					var colors model.Colors
					for _, id := range ctx.Permanents(model.ObjectFilter{Controller: model.You()}) {
						colors |= ctx.Object(id).Colors
					}
					ctx.Draw(colors.Count(), ctx.You())
				}),
			},
		},
	})
}

func carefulStudy() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Careful Study",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Draw two cards, then discard two cards.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(2, ctx.You())
			ctx.Discard(model.Discarding{N: 2}, ctx.You())
		})}},
	})
}

func mindRot() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Mind Rot",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Target player discards two cards.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
			ctx.Discard(model.Discarding{N: 2}, players...)
		})}},
	})
}

func megrim() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Megrim",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Whenever an opponent discards a card, this enchantment deals 2 damage to that player.",
		Abilities: []model.Ability{model.WheneverThat(model.Discards(model.AnOpponent(), model.A(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, discarded model.List[model.Discarded]) {
			for d := range discarded.All {
				ctx.Damage(ctx.Source(), 2, model.RecipientPlayer(d.Player))
			}
		})).Paragraph(1)},
	})
}

func maraudingMako() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Marauding Mako",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Shark", "Pirate"),
		Power:     1,
		Toughness: 1,
		Oracle:    "Whenever you discard one or more cards, put that many +1/+1 counters on this creature.\nCycling {2} ({2}, Discard this card: Draw a card.)",
		Abilities: []model.Ability{
			model.WheneverThat(model.Discards(model.You(), model.OneOrMore(model.ObjectFilter{})), model.DoThat(func(ctx model.Ctx, discarded model.List[model.Discarded]) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, discarded.Len(), ctx.Source())
			})).Paragraph(1),
			model.Cycling(model.Cost{Mana: model.ManaCost{Generic: 2}}),
		},
	})
}

func nivMizzetTheFiremind() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Niv-Mizzet, the Firemind",
		ManaCost:   model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 2, model.ColorRed: 2}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Dragon", "Wizard"),
		Power:      4,
		Toughness:  4,
		Keywords:   model.NewKeywordSet(model.KeywordFlying),
		Oracle:     "Flying\nWhenever you draw a card, Niv-Mizzet deals 1 damage to any target.\n{T}: Draw a card.",
		Abilities: []model.Ability{
			model.Whenever(model.Draws(model.You()), model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), 1, targets...)
			})).Paragraph(2),
			model.ActivatedAbility{
				Cost:   model.Cost{Tap: true},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) }),
			},
		},
	})
}

func drPulaskiCynicalClinician() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Dr. Pulaski, Cynical Clinician",
		ManaCost:   model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Doctor"),
		Power:      2,
		Toughness:  2,
		Oracle:     "Seek out — Whenever you draw your second card each turn, you gain 4 life.",
		Abilities: []model.Ability{
			model.Whenever(model.DrawsNthCard(model.You(), 2), model.Do(func(ctx model.Ctx) { ctx.GainLife(4, ctx.You()) })).Paragraph(1),
		},
	})
}

func libraryOfLeng() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Library of Leng",
		ManaCost: model.ManaCost{Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "You have no maximum hand size.\nIf an effect causes you to discard a card, discard it, but you may put it on top of your library instead of into your graveyard.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.NoMaximumHandSize{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If an effect causes you to discard a card, discard it, but you may put it on top of your library instead of into your graveyard.",
				May:  model.ActionPutDiscardOnTop,
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.Discard == model.DiscardCauseEffect && m.To == model.ZoneGraveyard && v.Object(m.Object).Owner == v.You()
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To, m.Position = model.ZoneLibrary, model.LibraryPositionTop
					return m
				},
			}}}}},
		},
	})
}

func surlyBadgersaur() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Surly Badgersaur",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Badger", "Dinosaur"),
		Power:     3,
		Toughness: 3,
		Oracle:    "Whenever you discard a creature card, put a +1/+1 counter on this creature.\nWhenever you discard a land card, create a Treasure token. (It's an artifact with \"{T}, Sacrifice this token: Add one mana of any color.\")\nWhenever you discard a noncreature, nonland card, this creature fights up to one target creature you don't control.",
		Abilities: []model.Ability{
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), model.Do(func(ctx model.Ctx) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Source())
			})).Paragraph(1),
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)})), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.TreasureToken(), 1)
			})).Paragraph(2),
			model.Whenever(model.Discards(model.You(), model.A(model.ObjectFilter{ExcludedTypes: model.NewTypeSet(model.CardTypeCreature, model.CardTypeLand)})),
				model.On(model.UpTo(1, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()})), func(ctx model.Ctx, targets []model.ObjectID) {
					for _, t := range targets {
						ctx.Fight(ctx.Source(), t)
					}
				})).Paragraph(3),
		},
	})
}

func fieryTemper() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Fiery Temper",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 2}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Fiery Temper deals 3 damage to any target.\nMadness {R} (If you discard this card, discard it into exile. When you do, cast it for its madness cost or put it into your graveyard.)",
		Abilities: append([]model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 3, targets...) })},
		}, model.Madness(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}}, 2)...),
	})
}

func arrogantWurm() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Arrogant Wurm",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Wurm"),
		Power:     4,
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Oracle:    "Trample\nMadness {2}{G} (If you discard this card, discard it into exile. When you do, cast it for its madness cost or put it into your graveyard.)",
		Abilities: model.Madness(model.Cost{Mana: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 1}}}, 2),
	})
}

func restInPeace() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Rest in Peace",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "When this enchantment enters, exile all graveyards.\nIf a card or token would be put into a graveyard from anywhere, exile it instead.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				var cards []model.ObjectID
				for _, p := range ctx.Players() {
					cards = append(cards, ctx.Graveyard(p, model.ObjectFilter{})...)
				}
				ctx.Exile(cards...)
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text:    "If a card or token would be put into a graveyard from anywhere, exile it instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool { return m.To == model.ZoneGraveyard },
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To = model.ZoneExile
					return m
				},
			}}}}},
		},
	})
}

func burningInquiry() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Burning Inquiry",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Each player draws three cards, then discards three cards at random.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(3, ctx.Players()...)
			ctx.Discard(model.Discarding{N: 3, AtRandom: true}, ctx.Players()...)
		})}},
	})
}

func deliriumSkeins() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Delirium Skeins",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Each player discards three cards.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Discard(model.Discarding{N: 3}, ctx.Players()...)
		})}},
	})
}

func thrillOfPossibility() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:           "Thrill of Possibility",
		ManaCost:       model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Types:          model.NewTypeSet(model.CardTypeInstant),
		Oracle:         "As an additional cost to cast this spell, discard a card.\nDraw two cards.",
		AdditionalCost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
			ctx.Draw(2, ctx.You())
		})}},
	})
}

func seismicAssault() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Seismic Assault",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 3}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:   "Discard a land card: This enchantment deals 2 damage to any target.",
		Abilities: []model.Ability{model.ActivatedAbility{
			Cost: model.Cost{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeLand)}}},
			Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), 2, targets...)
			}),
		}},
	})
}

func chameleonMasterOfDisguise() *model.OracleCard {
	const name = "Chameleon, Master of Disguise"
	return model.Permanent(model.CopiableValues{
		Name:       name,
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 3},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Human", "Shapeshifter", "Villain"),
		Power:      2,
		Toughness:  3,
		Oracle:     "You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.\nMayhem {2}{U} (You may cast this card from your graveyard for {2}{U} if you discarded it this turn. Timing rules still apply.)",
		Abilities: []model.Ability{model.MayEnterAsCopy(
			"You may have Chameleon enter as a copy of a creature you control, except his name is Chameleon, Master of Disguise.",
			model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}, func(v *model.CopiableValues) { v.Name = name }, // 707.9b
		)},
		Own: model.CastRules{Permissions: []model.CastPermission{model.Mayhem(model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 2}})}},
	})
}

func actOfTreason() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Act of Treason",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Gain control of target creature until end of turn. Untap that creature. It gains haste until end of turn. (It can attack and {T} this turn.)",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.GainControl{}}})
				ctx.Untap(targets...)
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}})
			})},
		},
	})
}

func combatCelebrant() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Combat Celebrant",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Warrior"),
		Power:     4,
		Toughness: 1,
		Oracle:    "If this creature hasn't been exerted this turn, you may exert it as it attacks. When you do, untap all other creatures you control and after this phase, there is an additional combat phase. (An exerted creature won't untap during your next untap step.)",
		Abilities: model.ExertAsItAttacks(true, 1, model.Do(func(ctx model.Ctx) {
			ctx.Untap(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(), Another: true})...)
			ctx.AddPhases(model.PhaseCombat)
		})),
	})
}

func brokersConfluence() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Brokers Confluence",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1, model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Choose three. You may choose the same mode more than once.\n• Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)\n• Target creature phases out. (Treat it and anything attached to it as though they don't exist until its controller's next turn.)\n• Counter target activated or triggered ability.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(3, 3,
				model.NewMode("Proliferate.", model.Do(model.Ctx.Proliferate)),
				model.NewMode("Target creature phases out.",
					model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.PhaseOut(targets...) })),
				model.NewMode("Counter target activated or triggered ability.",
					model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, targets []model.ObjectID) { ctx.Counter(targets...) })),
			).MoreThanOnce()},
		},
	})
}

func birdsOfParadise() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Birds of Paradise",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Bird"),
		Toughness: 1,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\n{T}: Add one mana of any color.",
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
		},
	})
}

func ancientTomb() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:   "Ancient Tomb",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Oracle: "{T}: Add {C}{C}. This land deals 2 damage to you.",
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 2}, Damage: 2},
		},
	})
}

func spireOfIndustry() *model.OracleCard {
	artifacts := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:   "Spire of Industry",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Oracle: "{T}: Add {C}.\n{T}, Pay 1 life: Add one mana of any color. Activate only if you control an artifact.",
		Abilities: []model.Ability{
			model.AddsMana(model.Mana{model.ColorColorless: 1}),
			model.ManaAbility{
				Cost:      model.Cost{Tap: true, Life: 1},
				Kind:      model.ManaAbilityKindAnyColor,
				Condition: func(v model.View) bool { return len(v.Permanents(artifacts)) > 0 },
			},
		},
	})
}

func porcelainLegionnaire() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Porcelain Legionnaire",
		ManaCost:  model.ManaCost{Phyrexian: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Phyrexian", "Soldier"),
		Keywords:  model.NewKeywordSet(model.KeywordFirstStrike),
		Power:     3,
		Toughness: 1,
		Oracle:    "({W/P} can be paid with either {W} or 2 life.)\nFirst strike",
	})
}

func teferisProtection() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Teferi's Protection",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Until your next turn, your life total can't change and you gain protection from everything. All permanents you control phase out. (While they're phased out, they're treated as though they don't exist. They phase in before you untap during your untap step.)\nExile Teferi's Protection.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				protected := model.ProtectionFromEverything(model.You())
				protected.Rules = append(protected.Rules, model.LifeTotalCantChange(model.You())...)
				ctx.Create(model.UntilYourNextTurn, protected)
				ctx.PhaseOut(ctx.Permanents(model.ObjectFilter{Controller: model.You()})...)
				ctx.Exile(ctx.Source())
			})},
		},
	})
}

func hopeCharm() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Instant(model.CopiableValues{
		Name:     "Hope Charm",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Choose one —\n• Target creature gains first strike until end of turn.\n• Target player gains 2 life.\n• Destroy target Aura.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.ChooseOne(
				model.NewMode("Target creature gains first strike until end of turn.",
					model.On(model.TargetPermanent(creatures), func(ctx model.Ctx, targets []model.ObjectID) {
						ctx.Create(model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFirstStrike)}}})
					})),
				model.NewMode("Target player gains 2 life.",
					model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) { ctx.GainLife(2, players...) })),
				model.NewMode("Destroy target Aura.",
					model.On(model.TargetPermanent(model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeAura)}), func(ctx model.Ctx, targets []model.ObjectID) {
						ctx.Destroy(targets...)
					})),
			)},
		},
	})
}

func shatterskullSmashing() *model.OracleCard {
	smashing := model.Sorcery(model.CopiableValues{
		Name:     "Shatterskull Smashing",
		ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorRed: 2}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Shatterskull Smashing deals X damage divided as you choose among up to two target creatures and/or planeswalkers. If X is 6 or more, Shatterskull Smashing deals twice X damage divided as you choose among them instead.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnDivided(
				func(v model.View) int {
					if x := v.X(); x >= 6 {
						return 2 * x
					}
					return v.X()
				},
				model.UpTo(2, model.AsRecipient(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}))),
				func(ctx model.Ctx, shares []model.Share[model.Recipient]) { ctx.DealDivided(ctx.Source(), shares...) })},
		},
	})
	pass := model.Permanent(model.CopiableValues{
		Name:   "Shatterskull, the Hammer Pass",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Oracle: "As this land enters, you may pay 3 life. If you don't, it enters tapped.\n{T}: Add {R}.",
		Abilities: []model.Ability{
			model.EntersTappedUnlessYouPayLife("As this land enters, you may pay 3 life. If you don't, it enters tapped.", 3),
			model.AddsMana(model.Mana{model.ColorRed: 1}),
		},
	})
	return model.ModalDoubleFaced(smashing, pass)
}

func lumenClassFrigate() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:         "Lumen-Class Frigate",
		ManaCost:     model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 1},
		Types:        model.NewTypeSet(model.CardTypeArtifact),
		Subtypes:     model.ListOf("Spacecraft"),
		Oracle:       "Station (Tap another creature you control: Put charge counters equal to its power on this Spacecraft. Station only as a sorcery. It's an artifact creature at 12+.)\n2+ | Other creatures you control get +1/+1.\n12+ | Flying, lifelink",
		StationPTBox: true,
		Abilities: append([]model.Ability{model.Station()}, model.Stations(
			model.StationSymbol{N: 2, Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You()}},
				Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}},
			}}}},
			model.StationSymbol{N: 12, Keywords: model.NewKeywordSet(model.KeywordFlying, model.KeywordLifelink), PT: &model.PT{Power: 3, Toughness: 5}},
		)...),
	})
}

func rout() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:          "Rout",
		ManaCost:      model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 3},
		Types:         model.NewTypeSet(model.CardTypeSorcery),
		Oracle:        "You may cast this spell as though it had flash if you pay {2} more to cast it. (You may cast it any time you could cast an instant.)\nDestroy all creatures. They can't be regenerated.",
		OptionalCosts: []model.OptionalCost{{Extra: model.ManaCost{Generic: 2}, AsThoughFlash: true}},
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Destroy(ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
			})},
		},
	})
}

func exsanguinate() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Exsanguinate",
		ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorBlack: 2}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Each opponent loses X life. You gain life equal to the life lost this way.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.GainLife(ctx.LoseLife(ctx.X(), ctx.Opponents()...), ctx.You())
			})},
		},
	})
}

func arcaneSignet() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Arcane Signet",
		ManaCost: model.ManaCost{Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "{T}: Add one mana of any color in your commander's color identity.",
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindCommanderIdentity},
		},
	})
}

func azoriusSignet() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Azorius Signet",
		ManaCost: model.ManaCost{Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "{1}, {T}: Add {W}{U}.",
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Mana: model.Generic(1), Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}},
		},
	})
}

func wallOfOmens() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Wall of Omens",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Wall"),
		Toughness: 4,
		Keywords:  model.NewKeywordSet(model.KeywordDefender),
		Oracle:    "Defender\nWhen this creature enters, draw a card.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
		},
	})
}

func bloodrockCyclops() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Bloodrock Cyclops",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Cyclops"),
		Power:     3,
		Toughness: 3,
		Oracle:    "This creature attacks each combat if able.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: model.ObjectFilter{This: true}}, Mod: model.AttacksIfAble{}}}}},
		},
	})
}

// unlessTheyPayTwo is the ability of Propaganda, Ghostly Prison and Windborn Muse, which has a creature attacking their controller paid for with {2}.
func unlessTheyPayTwo() model.Static {
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	return model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Scope: creatures, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 2}, OnlyPlayer: true}}}}}
}

func propaganda() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Propaganda",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:     model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:    "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you.",
		Abilities: []model.Ability{unlessTheyPayTwo()},
	})
}

func ghostlyPrison() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Ghostly Prison",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeEnchantment),
		Oracle:    "Creatures can't attack you unless their controller pays {2} for each creature they control that's attacking you.",
		Abilities: []model.Ability{unlessTheyPayTwo()},
	})
}

func windbornMuse() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Windborn Muse",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Spirit"),
		Power:     2,
		Toughness: 3,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nCreatures can't attack you unless their controller pays {2} for each creature they control that's attacking you.",
		Abilities: []model.Ability{unlessTheyPayTwo()},
	})
}

func archangelOfTithes() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	untapped := func(v model.View) bool { return !v.Object(v.Source()).Tapped }
	attacking := func(v model.View) bool { return v.Attacking(v.Source()) }
	return model.Permanent(model.CopiableValues{
		Name:      "Archangel of Tithes",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 3}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Angel"),
		Power:     3,
		Toughness: 5,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle: "Flying\nAs long as this creature is untapped, creatures can't attack you or planeswalkers you control unless their controller pays {1} for each of those creatures.\n" +
			"As long as this creature is attacking, creatures can't block unless their controller pays {1} for each of those creatures.",
		Abilities: []model.Ability{
			model.Static{Condition: untapped, Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatures},
				Mod:   model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
			model.Static{Condition: attacking, Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.Matching{Filter: creatures},
				Mod:   model.CantBlockUnlessPaid{Mana: model.ManaCost{Generic: 1}},
			}}}},
		},
	})
}

func disruptDecorum() *model.OracleCard {
	notYours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}
	return model.Sorcery(model.CopiableValues{
		Name:     "Disrupt Decorum",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 2}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Goad all creatures you don't control. (Until your next turn, those creatures attack each combat if able and attack a player other than you if able.)",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Goad(ctx.Permanents(notYours)...) })},
		},
	})
}

func tetheredGriffin() *model.OracleCard {
	noEnchantment := func(v model.View) bool {
		return len(v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeEnchantment), Controller: model.You()})) == 0
	}
	return model.Permanent(model.CopiableValues{
		Name:      "Tethered Griffin",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Griffin"),
		Power:     2,
		Toughness: 3,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nWhen you control no enchantments, sacrifice this creature.",
		Abilities: []model.Ability{
			model.Whenever(model.State(noEnchantment), model.Do(func(ctx model.Ctx) {
				ctx.SacrificeChosen(1, model.ObjectFilter{This: true}, ctx.You())
			})).Paragraph(2),
		},
	})
}

func historyOfBenalia() *model.OracleCard {
	knight := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(benaliaKnightToken(), 1) })
	return model.Permanent(model.CopiableValues{
		Name:     "History of Benalia",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}, Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf(model.SubtypeSaga),
		Oracle:   "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI, II — Create a 2/2 white Knight creature token with vigilance.\nIII — Knights you control get +2/+1 until end of turn.",
		Abilities: []model.Ability{
			model.Chapter(1, knight).Paragraph(2),
			model.Chapter(2, knight).Paragraph(2),
			model.Chapter(3, model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{Subtypes: model.ListOf("Knight"), Controller: model.You()}},
					Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 1})}},
				})
			})).Paragraph(3),
		},
	})
}

func benaliaKnightToken() model.Token {
	return model.CreatureToken(2, 2, model.NewColors(model.ColorWhite), "Knight").With(model.KeywordVigilance)
}

func vorinclexMonstrousRaider() *model.OracleCard {
	counterDoubling := func(text string, applies func(v model.View, e model.ProposedCounters) bool, scale func(n int) int) model.Static {
		return model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedCounters]{
			Text:    text,
			Applies: func(v model.View, e model.ProposedCounters) bool { return !e.Counters.IsZero() && applies(v, e) },
			Modify: func(_ model.Replacing, e model.ProposedCounters) model.ProposedCounters {
				var scaled model.Counters
				for kind, n := range e.Counters.All() {
					scaled = scaled.With(kind, scale(n))
				}
				e.Counters = scaled
				return e
			},
		}}}}}
	}
	return model.Permanent(model.CopiableValues{
		Name:       "Vorinclex, Monstrous Raider",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorGreen: 2}, Generic: 4},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Phyrexian", "Praetor"),
		Power:      6,
		Toughness:  6,
		Keywords:   model.NewKeywordSet(model.KeywordTrample, model.KeywordHaste),
		Oracle: "Trample, haste\nIf you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.\n" +
			"If an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.",
		Abilities: []model.Ability{
			counterDoubling("If you would put one or more counters on a permanent or player, put twice that many of each of those kinds of counters on that permanent or player instead.",
				func(v model.View, e model.ProposedCounters) bool { return e.Putter == v.You() }, func(n int) int { return n * 2 }),
			counterDoubling("If an opponent would put one or more counters on a permanent or player, they put half that many of each of those kinds of counters on that permanent or player instead, rounded down.",
				func(v model.View, e model.ProposedCounters) bool { return model.AnOpponent().Matches(v, e.Putter) }, func(n int) int { return n / 2 }),
		},
	})
}

func summonChocoMog() *model.OracleCard {
	stampede := model.Do(func(ctx model.Ctx) {
		ctx.Create(model.UntilEndOfTurn, model.Continuous{
			Objects: model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You(), Another: true}},
			Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
		})
	})
	return model.Permanent(model.CopiableValues{
		Name:      "Summon: Choco/Mog",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:     model.NewTypeSet(model.CardTypeEnchantment, model.CardTypeCreature),
		Subtypes:  model.ListOf(model.SubtypeSaga, "Bird", "Moogle"),
		Power:     3,
		Toughness: 3,
		Oracle:    "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after IV.)\nI, II, III, IV — Stampede! — Other creatures you control get +1/+0 until end of turn.",
		Abilities: []model.Ability{
			model.Chapter(1, stampede).Paragraph(2),
			model.Chapter(2, stampede).Paragraph(2),
			model.Chapter(3, stampede).Paragraph(2),
			model.Chapter(4, stampede).Paragraph(2),
		},
	})
}

func theEldestReborn() *model.OracleCard {
	creatureOrPlaneswalker := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}
	return model.Permanent(model.CopiableValues{
		Name:     "The Eldest Reborn",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 4},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf(model.SubtypeSaga),
		Oracle: "(As this Saga enters and after your draw step, add a lore counter. Sacrifice after III.)\nI — Each opponent sacrifices a creature or planeswalker of their choice.\n" +
			"II — Each opponent discards a card.\nIII — Put target creature or planeswalker card from a graveyard onto the battlefield under your control.",
		Abilities: []model.Ability{
			model.Chapter(1, model.Do(func(ctx model.Ctx) { ctx.SacrificeChosen(1, creatureOrPlaneswalker, ctx.Opponents()...) })).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) { ctx.Discard(model.Discarding{N: 1}, ctx.Opponents()...) })).Paragraph(3),
			model.Chapter(3, model.On(model.TargetCardIn(model.ZoneGraveyard, creatureOrPlaneswalker), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutOntoBattlefield(model.Entering{}, targets...)
			})).Paragraph(4),
		},
	})
}

func fireWhip() *model.OracleCard {
	oneDamage := model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) { ctx.Damage(ctx.Source(), 1, targets...) })
	enchant := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:     "Fire Whip",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}, Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf("Aura"),
		Oracle:   "Enchant creature you control\nEnchanted creature has \"{T}: This creature deals 1 damage to any target.\"\nSacrifice this Aura: It deals 1 damage to any target.",
		Enchant:  &enchant,
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ActivatedAbility{Cost: model.Cost{Tap: true}, Effect: oneDamage}}},
			}},
			model.ActivatedAbility{Cost: model.Cost{SacrificeSelf: true}, Effect: oneDamage},
		},
	})
}

func infinityFormula() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Infinity Formula",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Subtypes: model.ListOf("Equipment"),
		Oracle:   "When this Equipment enters, attach it to target creature you control.\nEquipped creature gets +1/+2 and has \"Whenever this creature attacks, you gain 2 life.\"\nEquip {2} ({2}: Attach to target creature you control. Equip only as a sorcery.)",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Attach(ctx.Source(), targets[0])
			})).Paragraph(1),
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 2})},
					model.GrantAbility{Ability: model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(2, ctx.You()) }))},
				},
			}},
			model.Equip(model.Cost{Mana: model.ManaCost{Generic: 2}}),
		},
	})
}

func loveSongOfNightAndDay() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Love Song of Night and Day",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf(model.SubtypeSaga),
		Oracle: "Read ahead (Choose a chapter and start with that many lore counters. Add one after your draw step. Skipped chapters don't trigger. Sacrifice after III.)\n" +
			"I — You and target opponent each draw two cards.\nII — Create a 1/1 white Bird creature token with flying.\nIII — Put a +1/+1 counter on each of up to two target creatures.",
		Keywords: model.NewKeywordSet(model.KeywordReadAhead),
		Abilities: []model.Ability{
			model.Chapter(1, model.On(model.TargetOpponent(), func(ctx model.Ctx, targets []model.PlayerID) {
				ctx.Draw(2, append(targets, ctx.You())...)
			})).Paragraph(2),
			model.Chapter(2, model.Do(func(ctx model.Ctx) { ctx.CreateTokens(loveSongBirdToken(), 1) })).Paragraph(3),
			model.Chapter(3, model.On(model.UpTo(2, model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, targets...)
			})).Paragraph(4),
		},
	})
}

func loveSongBirdToken() model.Token {
	return model.CreatureToken(1, 1, model.NewColors(model.ColorWhite), "Bird").With(model.KeywordFlying)
}

func steadyProgress() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Steady Progress",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)\nDraw a card.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Proliferate()
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

func portTown() *model.OracleCard {
	const entersTapped = "As this land enters, you may reveal a Plains or Island card from your hand. If you don't, this land enters tapped."
	return model.Permanent(model.CopiableValues{
		Name:   "Port Town",
		Types:  model.NewTypeSet(model.CardTypeLand),
		Oracle: entersTapped + "\n{T}: Add {W} or {U}.",
		Abilities: []model.Ability{
			model.EntersTappedUnlessYouReveal(entersTapped, model.ObjectFilter{Subtypes: model.ListOf("Plains", "Island")}),
			model.AddsMana(model.Mana{model.ColorWhite: 1}),
			model.AddsMana(model.Mana{model.ColorBlue: 1}),
		},
	})
}

func exoticOrchard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Exotic Orchard",
		Types:     model.NewTypeSet(model.CardTypeLand),
		Oracle:    "{T}: Add one mana of any color that a land an opponent controls could produce.",
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindOpponentLandColor}},
	})
}

func kurnSonOfMogh() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Kurn, Son of Mogh", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlack: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Klingon", "Warrior", "Officer"), Power: 2, Toughness: 3, Keywords: model.NewKeywordSet(model.KeywordDeathtouch),
		Oracle: "Deathtouch\nBattlefront — Whenever Kurn attacks, you draw X cards and lose X life, where X is the number of opponents you attacked this turn.",
		Abilities: []model.Ability{
			model.Whenever(model.Attacks(model.This()), model.Do(func(ctx model.Ctx) {
				x := ctx.PlayersAttackedThisTurn(ctx.You())
				ctx.Draw(x, ctx.You())
				ctx.LoseLife(x, ctx.You())
			})).Paragraph(2),
		},
	})
}

func duelistsHeritage() *model.OracleCard {
	attacking := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Attacking: true}
	return model.Permanent(model.CopiableValues{
		Name: "Duelist's Heritage", ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:  model.NewTypeSet(model.CardTypeEnchantment),
		Oracle: "Whenever one or more creatures attack, you may have target attacking creature gain double strike until end of turn.",
		Abilities: []model.Ability{
			model.Whenever(model.PlayerAttacks(model.APlayer()), model.On(model.TargetPermanent(attacking), func(ctx model.Ctx, targets []model.ObjectID) {
				if ctx.May(ctx.You(), model.Purpose{}) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects(targets),
						Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordDoubleStrike)}},
					})
				}
			})).Paragraph(1),
		},
	})
}

// ofChosenType is the creatures of the filter that are of the creature type the source chose (607.2d).
func ofChosenType(f model.ObjectFilter) model.ObjectFilter {
	f.Where = func(v model.View, o model.Object) bool {
		chosen := v.Object(v.Source()).Chosen.CreatureType
		return chosen != "" && o.Subtypes.Has(chosen)
	}
	return f
}

func vanquishersBanner() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	yours := model.ObjectFilter{Types: creatures.Types, Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:     "Vanquisher's Banner",
		ManaCost: model.ManaCost{Generic: 5},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "As this artifact enters, choose a creature type.\nCreatures you control of the chosen type get +1/+1.\nWhenever you cast a creature spell of the chosen type, draw a card.",
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters("As this artifact enters, choose a creature type."),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: ofChosenType(yours)}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}},
			model.Whenever(model.Cast(model.You(), model.A(ofChosenType(creatures))), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(3),
		},
	})
}

func metallicMimic() *model.OracleCard {
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	return model.Permanent(model.CopiableValues{
		Name:      "Metallic Mimic",
		ManaCost:  model.ManaCost{Generic: 2},
		Types:     model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature),
		Subtypes:  model.ListOf("Shapeshifter"),
		Power:     2,
		Toughness: 1,
		Oracle:    "As this creature enters, choose a creature type.\nThis creature is the chosen type in addition to its other types.\nEach other creature you control of the chosen type enters with an additional +1/+1 counter on it.",
		Abilities: []model.Ability{
			model.ChooseCreatureTypeAsEnters("As this creature enters, choose a creature type."),
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}}, Mods: []model.Mod{model.AddChosenType{}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "Each other creature you control of the chosen type enters with an additional +1/+1 counter on it.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneBattlefield && m.Object != v.Source() && m.Controller == v.You() && ofChosenType(creatures).Matches(v, v.Object(m.Object))
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Counters = m.Counters.With(model.CounterKindPlusOnePlusOne, m.Counters.Of(model.CounterKindPlusOnePlusOne)+1)
					return m
				},
			}}}}},
		},
	})
}

func alhammarretsArchive() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Alhammarret's Archive",
		ManaCost:   model.ManaCost{Generic: 5},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeArtifact),
		Oracle:     "If you would gain life, you gain twice that much life instead.\nIf you would draw a card except the first one you draw in each of your draw steps, draw two cards instead.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedLifeGain]{
				Text:    "If you would gain life, you gain twice that much life instead.",
				Applies: func(v model.View, e model.ProposedLifeGain) bool { return e.Player == v.You() },
				Modify: func(_ model.Replacing, e model.ProposedLifeGain) model.ProposedLifeGain {
					e.Amount *= 2
					return e
				},
			}}}}},
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedDraw]{
				Text:    "If you would draw a card except the first one you draw in each of your draw steps, draw two cards instead.",
				Applies: func(v model.View, e model.ProposedDraw) bool { return e.Player == v.You() && !e.FirstOfDrawStep },
				Modify: func(_ model.Replacing, e model.ProposedDraw) model.ProposedDraw {
					e.Cards *= 2
					return e
				},
			}}}}},
		},
	})
}

func bitterTriumph() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Bitter Triumph",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "As an additional cost to cast this spell, discard a card or pay 3 life.\nDestroy target creature or planeswalker.",
		AdditionalCostChoice: []model.Cost{
			{Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
			{Life: 3},
		},
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(
			model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature, model.CardTypePlaneswalker)}),
			func(ctx model.Ctx, targets []model.ObjectID) { ctx.Destroy(targets...) })}},
	})
}

func chronomanticEscape() *model.OracleCard {
	return model.Sorcery(model.CopiableValues{
		Name:     "Chronomantic Escape",
		ManaCost: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorWhite: 2}},
		Types:    model.NewTypeSet(model.CardTypeSorcery),
		Oracle:   "Until your next turn, creatures can't attack you. Exile Chronomantic Escape with three time counters on it.\nSuspend 3—{2}{W} (Rather than cast this card from your hand, you may pay {2}{W} and exile it with three time counters on it. At the beginning of your upkeep, remove a time counter. When the last is removed, you may cast it without paying its mana cost.)",
		Abilities: append([]model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
				ctx.Create(model.UntilYourNextTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.Matching{Filter: creatures}, Mod: model.CantAttackYou{OnlyPlayer: true}}}})
				if exiled := ctx.Exile(ctx.Source()); len(exiled) > 0 {
					ctx.PutCounters(model.CounterKindTime, 3, exiled[0].Became)
				}
			})},
		}, model.Suspend(3, model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}}, 2)...),
	})
}

func cryptbreaker() *model.OracleCard {
	zombie := model.ObjectFilter{Subtypes: model.ListOf("Zombie"), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:      "Cryptbreaker",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Zombie"),
		Power:     1,
		Toughness: 1,
		Oracle:    "{1}{B}, {T}, Discard a card: Create a 2/2 black Zombie creature token.\nTap three untapped Zombies you control: You draw a card and lose 1 life.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 1}}, Tap: true, Discard: model.NamedCost{N: 1, Filter: &model.ObjectFilter{}}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.CreateTokens(model.CreatureToken(2, 2, model.NewColors(model.ColorBlack), "Zombie"), 1)
				}),
			},
			model.ActivatedAbility{
				Cost: model.Cost{TapUntapped: model.NamedCost{N: 3, Filter: &zombie}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Draw(1, ctx.You())
					ctx.LoseLife(1, ctx.You())
				}),
			},
		},
	})
}

func nyxbornRollicker() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:             "Nyxborn Rollicker",
		ManaCost:         model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}},
		Types:            model.NewTypeSet(model.CardTypeEnchantment, model.CardTypeCreature),
		Subtypes:         model.ListOf("Satyr"),
		Power:            1,
		Toughness:        1,
		Oracle:           "Bestow {1}{R} (If you cast this card for its bestow cost, it's an Aura spell with enchant creature. It becomes a creature again if it's not attached.)\nEnchanted creature gets +1/+1.",
		AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}})},
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1, Toughness: 1})}}}},
		},
	})
}

func vraskaBetrayalsSting() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:       "Vraska, Betrayal's Sting",
		ManaCost:   model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Phyrexian: model.Mana{model.ColorBlack: 1}, Generic: 4},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypePlaneswalker),
		Subtypes:   model.ListOf("Vraska"),
		Loyalty:    6,
		Keywords:   model.NewKeywordSet(model.KeywordCompleated),
		Oracle:     "Compleated ({B/P} can be paid with {B} or 2 life. If life was paid, this planeswalker enters with two fewer loyalty counters.)\n0: You draw a card and lose 1 life. Proliferate.\n−2: Target creature becomes a Treasure artifact with \"{T}, Sacrifice this artifact: Add one mana of any color\" and loses all other card types and abilities.\n−9: If target player has fewer than nine poison counters, they get a number of poison counters equal to the difference.",
		Abilities: []model.Ability{
			model.LoyaltyAbility(0, model.Do(func(ctx model.Ctx) {
				ctx.Draw(1, ctx.You())
				ctx.LoseLife(1, ctx.You())
				ctx.Proliferate()
			})),
			model.LoyaltyAbility(-2, model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Create(model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects(targets), Mods: []model.Mod{
					model.SetTypes{Types: model.TypeLine{Types: model.NewTypeSet(model.CardTypeArtifact), Subtypes: model.ListOf("Treasure")}},
					model.LoseAll{},
					model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true, SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor}},
				}})
			})),
			model.LoyaltyAbility(-9, model.On(model.TargetAPlayer(), func(ctx model.Ctx, players []model.PlayerID) {
				for _, p := range players {
					if poison := ctx.PoisonCounters(p); poison < 9 {
						ctx.GetCounters(model.CounterKindPoison, 9-poison, p)
					}
				}
			})),
		},
	})
}

func cultivatorsCaravan() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Cultivator's Caravan",
		ManaCost:  model.ManaCost{Generic: 3},
		Types:     model.NewTypeSet(model.CardTypeArtifact),
		Subtypes:  model.ListOf("Vehicle"),
		Power:     5,
		Toughness: 5,
		Oracle:    "{T}: Add one mana of any color.\nCrew 3 (Tap any number of creatures you control with total power 3 or more: This Vehicle becomes an artifact creature until end of turn.)",
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindAnyColor},
			model.Crew(3),
		},
	})
}

func whirlerRogue() *model.OracleCard {
	artifacts := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact), Controller: model.You()}
	return model.Permanent(model.CopiableValues{
		Name:      "Whirler Rogue",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Rogue", "Artificer"),
		Power:     2,
		Toughness: 2,
		Oracle:    "When this creature enters, create two 1/1 colorless Thopter artifact creature tokens with flying.\nTap two untapped artifacts you control: Target creature can't be blocked this turn.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) {
				ctx.CreateTokens(model.CreatureToken(1, 1, 0, "Thopter").Also(model.CardTypeArtifact).With(model.KeywordFlying), 2)
			})).Paragraph(1),
			model.ActivatedAbility{
				Cost: model.Cost{TapUntapped: model.NamedCost{N: 2, Filter: &artifacts}},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), func(ctx model.Ctx, targets []model.ObjectID) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Scope: model.TheseObjects(targets), Mod: model.CantBeBlocked{}}}})
				}),
			},
		},
	})
}

func runeOfFlight() *model.OracleCard {
	flying := []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordFlying)}}
	enchanted := func(f model.ObjectFilter) model.Matching {
		f.AttachedToSource = true
		return model.Matching{Filter: f}
	}
	return model.Permanent(model.CopiableValues{
		Name:     "Rune of Flight",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeEnchantment),
		Subtypes: model.ListOf("Aura", "Rune"),
		Enchant:  &model.ObjectFilter{},
		Oracle:   "Enchant permanent\nWhen this Aura enters, draw a card.\nAs long as enchanted permanent is a creature, it has flying.\nAs long as enchanted permanent is an Equipment, it has \"Equipped creature has flying.\"",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })).Paragraph(2),
			model.Static{Effect: model.Continuous{Objects: enchanted(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}), Mods: flying}},
			model.Static{Effect: model.Continuous{
				Objects: enchanted(model.ObjectFilter{Subtypes: model.ListOf(model.SubtypeEquipment)}),
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}}, Mods: flying}}}},
			}},
		},
	})
}

func augurOfAutumn() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Augur of Autumn",
		ManaCost:  model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Druid"),
		Power:     2,
		Toughness: 3,
		Oracle:    "You may look at the top card of your library any time.\nYou may play lands from the top of your library.\nCoven — As long as you control three or more creatures with different powers, you may cast creature spells from the top of your library.",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.MayLookAtTopCard{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{From: model.ZoneLibrary, Lands: model.AnyCard}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From:   model.ZoneLibrary,
				Spells: func(v model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) && coven(v) },
			}}}}},
		},
	})
}

// coven reports whether "you control three or more creatures with different powers".
func coven(v model.View) bool {
	powers := map[int]bool{}
	for _, id := range v.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}) {
		powers[v.Object(id).Power] = true
	}
	return len(powers) >= 3
}

func garruksHorde() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Garruk's Horde",
		ManaCost:  model.ManaCost{Generic: 5, Symbols: model.Mana{model.ColorGreen: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Beast"),
		Power:     7,
		Toughness: 7,
		Keywords:  model.NewKeywordSet(model.KeywordTrample),
		Oracle:    "Trample\nPlay with the top card of your library revealed.\nYou may cast creature spells from the top of your library. (Do this only any time you could cast that creature spell. You still pay the spell's costs.)",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.TopCardRevealed{Players: model.You()}}}}},
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CastPermission{
				From:   model.ZoneLibrary,
				Spells: func(_ model.View, c model.Casting) bool { return c.Spell.Types.Has(model.CardTypeCreature) },
			}}}}},
		},
	})
}

func goldlustTriad() *model.OracleCard {
	treasure := model.Do(func(ctx model.Ctx) { ctx.CreateTokens(model.TreasureToken(), 1) })
	return model.Permanent(model.CopiableValues{
		Name:     "Goldlust Triad",
		ManaCost: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Dragon"),
		Power:    4, Toughness: 3,
		Keywords: model.NewKeywordSet(model.KeywordFlying),
		Oracle: "Flying\nMyriad (Whenever this creature attacks, for each opponent other than defending player, you may create a token copy that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)\n" +
			"Whenever this creature deals combat damage to a player, create a Treasure token.",
		Abilities: []model.Ability{
			model.Myriad().Paragraph(2),
			model.Whenever(model.DealCombatDamage(model.This(), model.APlayer()), treasure).Paragraph(3),
		},
	})
}

func goForTheThroat() *model.OracleCard {
	nonartifactCreature := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), ExcludedTypes: model.NewTypeSet(model.CardTypeArtifact)}
	return model.Instant(model.CopiableValues{
		Name:     "Go for the Throat",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 1}, Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Destroy target nonartifact creature.",
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.TargetPermanent(nonartifactCreature), func(ctx model.Ctx, targets []model.ObjectID) {
			ctx.Destroy(targets...)
		})}},
	})
}

func misleadingSignpost() *model.OracleCard {
	attacking := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Attacking: true}
	return model.Permanent(model.CopiableValues{
		Name:     "Misleading Signpost",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Keywords: model.NewKeywordSet(model.KeywordFlash),
		Oracle: "Flash\nWhen this artifact enters during the declare attackers step, you may reselect which player or permanent target attacking creature is attacking. (It can't attack its controller or their permanents.)\n" +
			"{T}: Add {U}.",
		Abilities: []model.Ability{
			model.Whenever(model.DuringStep(model.StepDeclareAttackers, model.Enters(model.This())), model.On(model.TargetPermanent(attacking),
				func(ctx model.Ctx, targets []model.ObjectID) {
					for _, id := range targets {
						ctx.ReselectAttack(id)
					}
				})).Paragraph(2),
			model.AddsMana(model.Mana{model.ColorBlue: 1}),
		},
	})
}

func bladeOfSelves() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Blade of Selves",
		ManaCost: model.ManaCost{Generic: 2},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Subtypes: model.ListOf("Equipment"),
		Oracle: "Equipped creature has myriad. (Whenever it attacks, for each opponent other than defending player, you may create a token copy that's tapped and attacking that player or a planeswalker they control. Exile the tokens at end of combat.)\n" +
			"Equip {4}",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.Myriad()}},
			}},
			model.Equip(model.Cost{Mana: model.ManaCost{Generic: 4}}),
		},
	})
}

func anger() *model.OracleCard {
	mountains := model.ObjectFilter{Subtypes: model.ListOf("Mountain"), Controller: model.You()}
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	aMountain := func(v model.View) bool { return len(v.Permanents(mountains)) > 0 }
	return model.Permanent(model.CopiableValues{
		Name:      "Anger",
		ManaCost:  model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Incarnation"),
		Power:     2,
		Toughness: 2,
		Keywords:  model.NewKeywordSet(model.KeywordHaste),
		Oracle:    "Haste\nAs long as this card is in your graveyard and you control a Mountain, creatures you control have haste.",
		Abilities: []model.Ability{
			model.Static{
				Zones:     model.NewZoneSet(model.ZoneGraveyard),
				Condition: aMountain,
				Effect:    model.Continuous{Objects: model.Matching{Filter: creatures}, Mods: []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHaste)}}},
			},
		},
	})
}

func opt() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Opt",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Scry 1. (Look at the top card of your library. You may put that card on the bottom.)\nDraw a card.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Scry(ctx.You(), 1)
				ctx.Draw(1, ctx.You())
			})},
		},
	})
}

func palaceJailer() *model.OracleCard {
	theirs := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.AnOpponent()}
	return model.Permanent(model.CopiableValues{
		Name:      "Palace Jailer",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Soldier"),
		Power:     2,
		Toughness: 2,
		Oracle:    "When this creature enters, you become the monarch.\nWhen this creature enters, exile target creature an opponent controls until an opponent becomes the monarch.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.BecomeMonarch(ctx.You()) })).Paragraph(1),
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(theirs), func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.ExileUntilOpponentBecomesMonarch(targets...)
			})).Paragraph(2),
		},
	})
}

// "For as long as it remains exiled" is the exiled object itself (400.7).
func hostageTaker() *model.OracleCard {
	theirsOrMine := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeCreature), Another: true}
	return model.Permanent(model.CopiableValues{
		Name:      "Hostage Taker",
		ManaCost:  model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorBlue: 1, model.ColorBlack: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Human", "Pirate"),
		Power:     2,
		Toughness: 3,
		Oracle:    "When this creature enters, exile another target creature or artifact until this creature leaves the battlefield. You may cast that card for as long as it remains exiled, and mana of any type can be spent to cast that spell.",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetPermanent(theirsOrMine), func(ctx model.Ctx, targets []model.ObjectID) {
				exiled := model.Became(ctx.ExileUntilSourceLeaves(targets...))
				ctx.Create(model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
					Scope: model.TheseObjects(exiled),
					Mod:   model.CastPermission{From: model.ZoneExile, Spells: model.AnySpell, Spend: model.SpendAsThoughAnyType},
				}}})
			})).Paragraph(1),
		},
	})
}

func eerieInterference() *model.OracleCard {
	text := "Prevent all damage that would be dealt to you and creatures you control this turn by creatures."
	creatures := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	yours := model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}
	return model.Instant(model.CopiableValues{
		Name:     "Eerie Interference",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   text,
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				ctx.Create(model.UntilEndOfTurn, model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.PreventDamage(
					text,
					func(v model.View, d model.ProposedDamage) bool {
						if !creatures.Matches(v, v.Object(d.Source)) {
							return false
						}
						if id, ok := d.To.Object(); ok {
							return yours.Matches(v, v.Object(id))
						}
						return d.To.Is(v.You())
					},
				)}}})
			})},
		},
	})
}

func shieldmatesBlessing() *model.OracleCard {
	return model.Instant(model.CopiableValues{
		Name:     "Shieldmate's Blessing",
		ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Oracle:   "Prevent the next 3 damage that would be dealt to any target this turn.",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				for _, t := range targets {
					ctx.Create(model.UntilEndOfTurn, model.PreventTheNext("Prevent the next 3 damage that would be dealt to it this turn.", 3, t))
				}
			})},
		},
	})
}

func serrasEmissary() *model.OracleCard {
	chosenType := model.ObjectFilter{Where: func(v model.View, o model.Object) bool { return o.Types.Has(v.Object(v.Source()).Chosen.CardType) }}
	protection := model.PlayerProtectionFrom(model.You(), chosenType)
	protection.Objects = model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}}
	protection.Mods = []model.Mod{model.ProtectionFromChosenCardType{}}
	return model.Permanent(model.CopiableValues{
		Name:      "Serra's Emissary",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorWhite: 3}, Generic: 4},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Angel"),
		Power:     7,
		Toughness: 7,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Oracle:    "Flying\nAs this creature enters, choose a card type.\nYou and creatures you control have protection from the chosen card type.",
		Abilities: []model.Ability{
			model.ChooseCardTypeAsEnters("As this creature enters, choose a card type."),
			model.Static{Effect: protection},
		},
	})
}

func shiko() *model.OracleCard {
	target := model.ObjectFilter{
		ExcludedTypes: model.NewTypeSet(model.CardTypeLand), ManaValue: model.AtMost(3),
		Where: func(v model.View, o model.Object) bool { return o.Owner == v.You() },
	}
	return model.Permanent(model.CopiableValues{
		Name:       "Shiko, Paragon of the Way",
		ManaCost:   model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1, model.ColorRed: 1}},
		Supertypes: model.NewSupertypeSet(model.SupertypeLegendary),
		Types:      model.NewTypeSet(model.CardTypeCreature),
		Subtypes:   model.ListOf("Spirit", "Dragon"),
		Power:      4,
		Toughness:  5,
		Keywords:   model.NewKeywordSet(model.KeywordFlying, model.KeywordVigilance),
		Oracle:     "Flying, vigilance\nWhen Shiko enters, exile target nonland card with mana value 3 or less from your graveyard. Copy it, then you may cast the copy without paying its mana cost. (A copy of a permanent spell becomes a token.)",
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.On(model.TargetCardIn(model.ZoneGraveyard, target), func(ctx model.Ctx, targets []model.ObjectID) {
				for _, exiled := range model.Became(ctx.Exile(targets...)) {
					ctx.MayCastWithoutPaying(ctx.CopyCard(exiled), model.AtLeast(0)) // "Copy it, then you may cast the copy" (707.12)
				}
			})).Paragraph(2),
		},
	})
}

func akromaAngelOfFury() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:         "Akroma, Angel of Fury",
		ManaCost:     model.ManaCost{Generic: 5, Symbols: model.Mana{model.ColorRed: 3}},
		Supertypes:   model.NewSupertypeSet(model.SupertypeLegendary),
		Types:        model.NewTypeSet(model.CardTypeCreature),
		Subtypes:     model.ListOf("Angel"),
		Power:        6,
		Toughness:    6,
		Keywords:     model.NewKeywordSet(model.KeywordFlying, model.KeywordTrample),
		Restrictions: model.NewRestrictionSet(model.RestrictionCantBeCountered),
		Oracle: "This spell can't be countered.\nFlying, trample, protection from white and from blue\n{R}: Akroma gets +1/+0 until end of turn." +
			"\nMorph {3}{R}{R}{R} (You may cast this card face down as a 2/2 creature for {3}. Turn her face up any time for her morph cost.)",
		Abilities: []model.Ability{
			model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(model.ColorWhite)}),
			model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(model.ColorBlue)}),
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}}},
				Effect: model.Do(func(ctx model.Ctx) {
					ctx.Create(model.UntilEndOfTurn, model.Continuous{
						Objects: model.TheseObjects([]model.ObjectID{ctx.Source()}),
						Mods:    []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 1})}},
					})
				}),
			},
			model.Morph(model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorRed: 3}}),
		},
	})
}

func unstableMoleculeSuit() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Unstable Molecule Suit",
		ManaCost: model.ManaCost{Generic: 3},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Subtypes: model.ListOf(model.SubtypeEquipment),
		Oracle:   "Equipped creature gets +2/+2 and has indestructible.\nEquip commander {2}\nEquip {4}",
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordIndestructible)},
				},
			}},
			model.EquipQuality(model.Cost{Mana: model.ManaCost{Generic: 2}}, model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.Commander }}),
			model.Equip(model.Cost{Mana: model.ManaCost{Generic: 4}}),
		},
	})
}

func fleecemaneLion() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:      "Fleecemane Lion",
		ManaCost:  model.ManaCost{Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1}},
		Types:     model.NewTypeSet(model.CardTypeCreature),
		Subtypes:  model.ListOf("Cat"),
		Power:     3,
		Toughness: 3,
		Oracle: "{3}{G}{W}: Monstrosity 1. (If this creature isn't monstrous, put a +1/+1 counter on it and it becomes monstrous.)" +
			"\nAs long as this creature is monstrous, it has hexproof and indestructible.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost:   model.Cost{Mana: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorGreen: 1, model.ColorWhite: 1}}},
				Effect: model.Do(func(ctx model.Ctx) { ctx.Monstrosity(1, ctx.Source()) }),
			},
			model.Static{
				Condition: func(v model.View) bool { return v.Object(v.Source()).Monstrous },
				Effect: model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof, model.KeywordIndestructible)}},
				},
			},
		},
	})
}

func aetherSpellbomb() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Aether Spellbomb",
		ManaCost: model.ManaCost{Generic: 1},
		Types:    model.NewTypeSet(model.CardTypeArtifact),
		Oracle:   "{U}, Sacrifice this artifact: Return target creature to its owner's hand.\n{1}, Sacrifice this artifact: Draw a card.",
		Abilities: []model.Ability{
			model.ActivatedAbility{
				Cost: model.Cost{Mana: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}}, SacrificeSelf: true},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}),
					func(ctx model.Ctx, targets []model.ObjectID) { ctx.ReturnToHand(targets...) }),
			},
			model.ActivatedAbility{Cost: model.Cost{Mana: model.ManaCost{Generic: 1}, SacrificeSelf: true}, Effect: model.Do(func(ctx model.Ctx) { ctx.Draw(1, ctx.You()) })},
		},
	})
}
