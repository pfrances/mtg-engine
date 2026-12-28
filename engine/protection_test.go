package engine_test

// Black Knight: "First strike, protection from white". Mother of Runes: "{T}: Target creature you control gains protection from the color of your choice until end of turn."
// Holy Mantle, a white Aura: "Enchant creature. Enchanted creature gets +2/+2 and has protection from creatures." Tel-Jilad Chosen: "Protection from artifacts".
// Pillarfield Ox is a white 2/4 with no ability.
// Nyxborn Rollicker, a creature card with bestow {1}{R}, is an Aura spell when bestowed.
// Mistmeadow Skulk: "Lifelink, protection from mana value 3 or greater". Blaze, {X}{R}: "Blaze deals X damage to any target."
// Bloodbraid Elf, with cascade, and Bonecrusher Giant, whose Adventure Stomp {1}{R} deals 2 damage to any target and has damage not be prevented.
// Swiftfoot Boots, an Equipment with equip {1}; Open the Vaults returns every artifact and enchantment card from graveyards to the battlefield.

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

const (
	blackKnight   = "Black Knight"
	holyMantle    = "Holy Mantle"
	telJilad      = "Tel-Jilad Chosen"
	boots         = "Swiftfoot Boots"
	openTheVaults = "Open the Vaults"
	ox            = "Pillarfield Ox"
	motherOfRunes = "Mother of Runes"
)

// protectionCards returns the cards this file plays with that are no fixtures.
func protectionCards() []*model.OracleCard {
	target := model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})
	return []*model.OracleCard{
		model.Instant(model.CopiableValues{
			Name:     "Swords to Plowshares",
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeInstant),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(target, func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Exile(targets...)
			})}},
		}),
		model.Instant(model.CopiableValues{
			Name:     "Murder",
			ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorBlack: 2}},
			Types:    model.NewTypeSet(model.CardTypeInstant),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(target, func(ctx model.Ctx, targets []model.ObjectID) {
				ctx.Destroy(targets...)
			})}},
		}),
		model.Permanent(model.CopiableValues{
			Name:     holyMantle,
			ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 2}},
			Types:    model.NewTypeSet(model.CardTypeEnchantment),
			Subtypes: model.ListOf(model.SubtypeAura),
			Enchant:  &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)},
			Abilities: []model.Ability{model.Static{Effect: model.Continuous{
				Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
				Mods: []model.Mod{
					model.ModifyPT{PT: model.Fixed(model.PT{Power: 2, Toughness: 2})},
					model.GrantAbility{Ability: model.ProtectionFrom(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})},
				},
			}}},
		}),
		model.Permanent(model.CopiableValues{
			Name:     telJilad,
			ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorGreen: 1}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Elf", "Warrior"),
			Power:    2, Toughness: 1,
			Abilities: []model.Ability{model.ProtectionFrom(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact)})},
		}),
		model.Permanent(model.CopiableValues{
			Name:     boots,
			ManaCost: model.ManaCost{Generic: 2},
			Types:    model.NewTypeSet(model.CardTypeArtifact),
			Subtypes: model.ListOf(model.SubtypeEquipment),
			Abilities: []model.Ability{
				model.Static{Effect: model.Continuous{
					Objects: model.Matching{Filter: model.ObjectFilter{AttachedToSource: true}},
					Mods:    []model.Mod{model.AddKeywords{Keywords: model.NewKeywordSet(model.KeywordHexproof, model.KeywordHaste)}},
				}},
				model.Equip(model.Cost{Mana: model.ManaCost{Generic: 1}}),
			},
		}),
		model.Sorcery(model.CopiableValues{
			Name:     openTheVaults,
			ManaCost: model.ManaCost{Generic: 4, Symbols: model.Mana{model.ColorWhite: 2}},
			Types:    model.NewTypeSet(model.CardTypeSorcery),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				var cards []model.ObjectID
				for _, p := range ctx.Players() {
					cards = append(cards, ctx.Graveyard(p, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeArtifact, model.CardTypeEnchantment)})...)
				}
				ctx.PutOntoBattlefield(model.Entering{Under: model.OwnersControl{}}, cards...)
			})}},
		}),
		model.Permanent(model.CopiableValues{
			Name:     rollicker,
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorRed: 1}},
			Types:    model.NewTypeSet(model.CardTypeEnchantment, model.CardTypeCreature),
			Subtypes: model.ListOf("Satyr"),
			Power:    1, Toughness: 1,
			AlternativeCosts: []model.AlternativeCost{model.Bestow(model.Cost{Mana: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}}})},
		}),
		model.Permanent(model.CopiableValues{
			Name:     "Mistmeadow Skulk",
			ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Kithkin", "Rogue"),
			Power:    1, Toughness: 1,
			Keywords:  model.NewKeywordSet(model.KeywordLifelink),
			Abilities: []model.Ability{model.ProtectionFrom(model.ObjectFilter{Where: func(_ model.View, o model.Object) bool { return o.ManaValue() >= 3 }})},
		}),
		model.Sorcery(model.CopiableValues{
			Name:     "Blaze",
			ManaCost: model.ManaCost{X: 1, Symbols: model.Mana{model.ColorRed: 1}},
			Types:    model.NewTypeSet(model.CardTypeSorcery),
			Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
				ctx.Damage(ctx.Source(), ctx.X(), targets...)
			})}},
		}),
		bloodbraidElf(),
		bonecrusherGiant(),
		model.Permanent(model.CopiableValues{
			Name:     ox,
			ManaCost: model.ManaCost{Generic: 3, Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Ox"),
			Power:    2, Toughness: 4,
		}),
		model.Permanent(model.CopiableValues{
			Name:     blackKnight,
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlack: 2}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Human", "Knight"),
			Power:    2, Toughness: 2,
			Keywords:  model.NewKeywordSet(model.KeywordFirstStrike),
			Abilities: []model.Ability{model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(model.ColorWhite)})},
		}),
		model.Permanent(model.CopiableValues{
			Name:     motherOfRunes,
			ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}},
			Types:    model.NewTypeSet(model.CardTypeCreature),
			Subtypes: model.ListOf("Human", "Cleric"),
			Power:    1, Toughness: 1,
			Abilities: []model.Ability{model.ActivatedAbility{
				Cost: model.Cost{Tap: true},
				Effect: model.On(model.TargetPermanent(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Controller: model.You()}),
					func(ctx model.Ctx, targets []model.ObjectID) {
						color := ctx.ChooseColor(ctx.You(), model.Purpose{})
						ctx.Create(model.UntilEndOfTurn, model.Continuous{
							Objects: model.TheseObjects(targets),
							Mods:    []model.Mod{model.GrantAbility{Ability: model.ProtectionFrom(model.ObjectFilter{Colors: model.NewColors(color)})}},
						})
					}),
			}},
		}),
	}
}

// mustProtectionGame starts a game in player 0's main phase with the cards of this file, whose players choose with the chooser, nil being DefaultChooser.
func mustProtectionGame(t *testing.T, chooser engine.Chooser) *engine.Game {
	t.Helper()

	return mustStartAt(t, engine.Config{Catalog: mustCatalog(t, protectionCards()...), Chooser: chooser}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain,
		Players: []engine.PlayerStart{{Life: 20, Library: []string{"Island", "Island"}}, {Life: 20, Library: []string{"Island", "Island"}}},
	})
}

// mustGiveProtection has Mother of Runes, which player p controls, give the creature protection from the color the game's chooser picks.
func mustGiveProtection(t *testing.T, g *engine.Game, p model.PlayerID, mother, to model.ObjectID) {
	t.Helper()

	if err := g.ActivateAbility(p, mother, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(to))}); err != nil {
		t.Fatalf("ActivateAbility(%d, Mother of Runes) returned unexpected error: %v", p, err)
	}
	passAll(g)
}

// TestRule702_16b_AProtectedCreatureCantBeTargetedByASpellWithTheQuality checks 702.16b: Swords to Plowshares is white, so it can't target Black Knight,
// which has protection from white, whoever casts it; it can target Grizzly Bears.
func TestRule702_16b_AProtectedCreatureCantBeTargetedByASpellWithTheQuality(t *testing.T) {
	t.Parallel()

	for _, caster := range []model.PlayerID{0, 1} {
		t.Run(strconv.Itoa(int(caster)), func(t *testing.T) {
			t.Parallel()

			g := mustProtectionGame(t, nil)
			knight := engine.PutOntoBattlefield(g, 0, blackKnight)
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			if caster == 1 {
				g.PassPriority()
			}
			if !engine.HasKeyword(g, knight, model.KeywordProtection) {
				t.Errorf("HasKeyword(Black Knight, KeywordProtection) = false, want true (702.1)")
			}
			if canTarget(g, caster, "Swords to Plowshares", knight) {
				t.Errorf("Swords to Plowshares can target Black Knight, want protection from white to forbid it")
			}
			if !canTarget(g, caster, "Swords to Plowshares", bears) {
				t.Errorf("Swords to Plowshares can't target Grizzly Bears, want it to be able to")
			}
		})
	}
}

// TestRule702_16b_AProtectedCreatureCanBeTargetedByASpellWithoutTheQuality checks 702.16b: protection from white says nothing of a black spell.
func TestRule702_16b_AProtectedCreatureCanBeTargetedByASpellWithoutTheQuality(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)

	if !canTarget(g, 0, "Murder", knight) {
		t.Errorf("Murder can't target Black Knight, want it to be able to: it isn't white")
	}
}

// TestRule702_16b_AbilitiesFromASourceWithTheQualityCantTarget checks 702.16b: Mother of Runes is white, so its ability can't target Black Knight,
// which its controller controls.
func TestRule702_16b_AbilitiesFromASourceWithTheQualityCantTarget(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	mother := engine.PutOntoBattlefield(g, 0, motherOfRunes)

	err := g.ActivateAbility(0, mother, 0, engine.CastChoices{Targets: oneEach(model.TargetObject(knight))})

	if !errors.Is(err, engine.ErrIllegalTarget) {
		t.Errorf("ActivateAbility(0, Mother of Runes, Black Knight) error = %v, want %v", err, engine.ErrIllegalTarget)
	}
}

// TestRule702_16b_ATargetThatGainsProtectionIsIllegalAsTheSpellResolves checks 702.16b, 608.2b: player 1's Murder targets Grizzly Bears, and Mother of Runes
// gives it protection from black in response, so the spell doesn't resolve.
func TestRule702_16b_ATargetThatGainsProtectionIsIllegalAsTheSpellResolves(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, choosing(B))
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mother := engine.PutOntoBattlefield(g, 0, motherOfRunes)
	g.PassPriority()
	mustCastWith(t, g, 1, "Murder", engine.CastChoices{Targets: oneEach(model.TargetObject(bears))}, B, B, B)
	g.PassPriority()
	mustGiveProtection(t, g, 0, mother, bears)
	resolveStack(t, g)

	if !controls(g, 0, bears) {
		t.Errorf("Grizzly Bears is gone, want Murder not to resolve: its target has protection from black")
	}
}

// TestRule702_16c_AnAuraWithTheQualityIsPutIntoItsOwnersGraveyard checks 702.16c, 704.5m: Holy Mantle, white, is attached to Black Knight while Turn to Frog
// has taken its protection from white away; once the effect ends, Holy Mantle is put into its owner's graveyard.
func TestRule702_16c_AnAuraWithTheQualityIsPutIntoItsOwnersGraveyard(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(knight))}, U, U)
	resolveStack(t, g)
	mantle := engine.PutOntoBattlefield(g, 0, holyMantle)
	if !engine.Attach(g, mantle, knight) {
		t.Fatalf("Attach(Holy Mantle, Black Knight) = false, want true: it lost its abilities")
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if got, want := names(g, g.Graveyard(0)), []string{"Turn to Frog", holyMantle}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule702_16c_AnAuraWithTheQualityCantBeAttached checks 702.16c, 701.3b: Holy Mantle, white, doesn't move onto Black Knight, which has protection from white.
func TestRule702_16c_AnAuraWithTheQualityCantBeAttached(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	mantle := engine.PutOntoBattlefield(g, 0, holyMantle)
	if !engine.Attach(g, mantle, bears) {
		t.Fatalf("Attach(Holy Mantle, Grizzly Bears) = false, want true")
	}

	if engine.Attach(g, mantle, knight) {
		t.Errorf("Attach(Holy Mantle, Black Knight) = true, want false")
	}
}

// TestRule702_16c_AnAuraWithTheQualityDoesntEnterAttached checks 702.16c, 303.4g: Open the Vaults leaves Holy Mantle in the graveyard, as the only creature has protection from white.
func TestRule702_16c_AnAuraWithTheQualityDoesntEnterAttached(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	engine.PutOntoBattlefield(g, 0, blackKnight)
	engine.PutInGraveyard(g, 0, holyMantle)

	mustCastWith(t, g, 0, openTheVaults, engine.CastChoices{}, W, W, W, W, W, W)
	resolveStack(t, g)

	if got, want := names(g, g.Graveyard(0)), []string{holyMantle, openTheVaults}; !slices.Equal(got, want) {
		t.Errorf("Graveyard(0) = %q, want %q", got, want)
	}
}

// TestRule702_16d_AnEquipmentWithTheQualityBecomesUnattached checks 702.16d, 704.5n: Swiftfoot Boots, an artifact, is equipped to Tel-Jilad Chosen while Turn to Frog
// has taken its protection from artifacts away; once the effect ends, the Boots become unattached and stay on the battlefield.
func TestRule702_16d_AnEquipmentWithTheQualityBecomesUnattached(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	chosen := engine.PutOntoBattlefield(g, 0, telJilad)
	equipment := engine.PutOntoBattlefield(g, 0, boots)
	mustCastWith(t, g, 0, "Turn to Frog", engine.CastChoices{Targets: oneEach(model.TargetObject(chosen))}, U, U)
	resolveStack(t, g)
	engine.AddMana(g, 0, U)
	if err := g.ActivateAbility(0, equipment, 1, engine.CastChoices{Targets: oneEach(model.TargetObject(chosen))}); err != nil {
		t.Fatalf("ActivateAbility(0, Swiftfoot Boots) returned unexpected error: %v", err)
	}
	resolveStack(t, g)
	if got := g.AttachedTo(equipment); got != chosen {
		t.Fatalf("AttachedTo(Swiftfoot Boots) = %d, want Tel-Jilad Chosen %d", got, chosen)
	}

	mustPassUntil(t, g, 4, model.StepUpkeep)

	if got := g.AttachedTo(equipment); got != 0 {
		t.Errorf("AttachedTo(Swiftfoot Boots) = %d, want 0: Tel-Jilad Chosen has protection from artifacts again", got)
	}
	if !controls(g, 0, equipment) {
		t.Errorf("Swiftfoot Boots is gone, want it on the battlefield")
	}
}

// TestRule702_16d_AnEquipmentWithTheQualityCantBeAttached checks 702.16d, 701.3b: Swiftfoot Boots doesn't move onto Tel-Jilad Chosen.
func TestRule702_16d_AnEquipmentWithTheQualityCantBeAttached(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	chosen := engine.PutOntoBattlefield(g, 0, telJilad)
	equipment := engine.PutOntoBattlefield(g, 0, boots)

	if engine.Attach(g, equipment, chosen) {
		t.Errorf("Attach(Swiftfoot Boots, Tel-Jilad Chosen) = true, want false")
	}
}

// TestRule702_16b_ASpellIsTargetedAsWhatItIsCastAs checks 601.2a, 601.2c, 702.103b, 702.16b: bestowed, Nyxborn Rollicker is an Aura spell and no creature spell,
// so it can target the creature Holy Mantle gives protection from creatures, though its card is a creature card.
func TestRule702_16b_ASpellIsTargetedAsWhatItIsCastAs(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mantle := engine.PutOntoBattlefield(g, 0, holyMantle)
	if !engine.Attach(g, mantle, bears) {
		t.Fatalf("Attach(Holy Mantle, Grizzly Bears) = false, want true")
	}

	card := engine.PutInHand(g, 0, rollicker)[0]
	offered := g.CastOptions(0, card, engine.CastChoices{Way: spellcast.Way{AlternativeCost: model.AlternativeCostKindBestow}}).Modes
	if len(offered) != 1 || !slices.Contains(offered[0].Targets[0].Candidates, model.TargetObject(bears)) {
		t.Errorf("CastOptions(0, Nyxborn Rollicker bestowed) = %+v, want Grizzly Bears among the targets", offered)
	}
	mustCastID(t, g, 0, card, bestowed(bears), R, R)
	resolveStack(t, g)

	if got := g.AttachedTo(lastIn(g.Permanents(0))); got != bears {
		t.Errorf("AttachedTo(Nyxborn Rollicker) = %d, want Grizzly Bears %d", got, bears)
	}
}

// bloodbraidElf returns Bloodbraid Elf, played without what its cascade does with the cards it doesn't cast (702.85a).
func bloodbraidElf() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name:     "Bloodbraid Elf",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1, model.ColorGreen: 1}},
		Types:    model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Elf", "Berserker"),
		Power:    3, Toughness: 2,
		Keywords: model.NewKeywordSet(model.KeywordHaste),
		Abilities: []model.Ability{model.Whenever(model.Cast(model.You(), model.This()), model.Do(func(ctx model.Ctx) {
			less := model.AtMost(ctx.Object(ctx.Source()).ManaValue() - 1)
			for {
				top := model.Became(ctx.ExileTop(1, ctx.You()))
				if len(top) == 0 {
					return
				}
				if o := ctx.Object(top[0]); !o.Types.Has(model.CardTypeLand) && less.Has(o.ManaValue()) {
					ctx.MayCastWithoutPaying(top[0], less)
					return
				}
			}
		}))},
	})
}

// bonecrusherGiant returns Bonecrusher Giant // Stomp, played without the Giant's triggered ability.
func bonecrusherGiant() *model.OracleCard {
	giant := model.Permanent(model.CopiableValues{
		Name:     "Bonecrusher Giant",
		ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeCreature),
		Subtypes: model.ListOf("Giant"),
		Power:    4, Toughness: 3,
	})
	stomp := model.Instant(model.CopiableValues{
		Name:     "Stomp",
		ManaCost: model.ManaCost{Generic: 1, Symbols: model.Mana{model.ColorRed: 1}},
		Types:    model.NewTypeSet(model.CardTypeInstant),
		Subtypes: model.ListOf("Adventure"),
		Abilities: []model.Ability{model.SpellAbility{Effect: model.On(model.AnyTarget(), func(ctx model.Ctx, targets []model.Recipient) {
			ctx.Create(model.UntilEndOfTurn, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.DamageCantBePrevented{}}}})
			ctx.Damage(ctx.Source(), 2, targets...)
		})}},
	})
	return model.Adventurer(giant, stomp)
}

// TestRule601_2a_ASpellCastByCascadeIsTargetedAsWhatItIsCastAs checks 601.2a, 601.2c, 608.2g, 702.16b: cascade has Stomp cast, an instant and no creature spell,
// which can target the creature Holy Mantle gives protection from creatures, though its card is a creature card.
func TestRule601_2a_ASpellCastByCascadeIsTargetedAsWhatItIsCastAs(t *testing.T) {
	t.Parallel()

	var bears model.ObjectID
	g := mustProtectionGame(t, picker{pick: func(_ *engine.Game, c engine.Choice) []int {
		i := slices.IndexFunc(c.Options, func(o engine.Option) bool {
			return o.Kind == engine.OptionKindForm && o.Form == model.FormAdventure || c.Purpose.Action == model.ActionTarget && o.Object == bears
		})
		if i < 0 {
			return nil
		}
		return []int{i}
	}})
	bears = engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mantle := engine.PutOntoBattlefield(g, 0, holyMantle)
	if !engine.Attach(g, mantle, bears) {
		t.Fatalf("Attach(Holy Mantle, Grizzly Bears) = false, want true")
	}
	engine.PutOnTopOfLibrary(g, 0, "Bonecrusher Giant")

	mustCastWith(t, g, 0, "Bloodbraid Elf", engine.CastChoices{}, R, G, model.ColorColorless, model.ColorColorless)
	passAll(g) // the cascade trigger resolves, casting Stomp
	passAll(g) // Stomp resolves

	if got := g.Damage(bears); got != 2 {
		t.Errorf("Damage(Grizzly Bears) = %d, want 2", got)
	}
}

// TestRule702_16b_TheSpellBeingCastHasItsXAsItsTargetsAreChosen checks 601.2b-c, 202.3e, 702.16b: with X = 3, Blaze has mana value 4 as its target is chosen,
// so Mistmeadow Skulk, which has protection from mana value 3 or greater, can't be it; with X = 1, mana value 2, it can.
func TestRule702_16b_TheSpellBeingCastHasItsXAsItsTargetsAreChosen(t *testing.T) {
	t.Parallel()

	tests := []struct {
		x    int
		want error
	}{
		{x: 1},
		{x: 3, want: engine.ErrIllegalTarget},
	}
	for _, tc := range tests {
		t.Run(strconv.Itoa(tc.x), func(t *testing.T) {
			t.Parallel()

			g := mustProtectionGame(t, nil)
			skulk := engine.PutOntoBattlefield(g, 0, "Mistmeadow Skulk")
			card := engine.PutInHand(g, 0, "Blaze")[0]
			for range 4 {
				engine.AddMana(g, 0, R)
			}

			options := g.CastOptions(0, card, engine.CastChoices{X: tc.x})
			offered := len(options.Modes) == 1 && slices.Contains(options.Modes[0].Targets[0].Candidates, model.TargetObject(skulk))
			err := g.CastSpell(0, card, engine.CastChoices{X: tc.x, Targets: oneEach(model.TargetObject(skulk))})

			if offered != (tc.want == nil) {
				t.Errorf("CastOptions(0, Blaze, X=%d) offers Mistmeadow Skulk: %t, want %t", tc.x, offered, tc.want == nil)
			}
			if !errors.Is(err, tc.want) {
				t.Errorf("CastSpell(0, Blaze, X=%d) error = %v, want %v", tc.x, err, tc.want)
			}
		})
	}
}

// TestRule702_16f_ProtectionRestrictsOnlyTheBlockingOfItsPermanent checks 702.16f: Mother of Runes, white, can block Grizzly Bears, which attacks beside Black Knight.
func TestRule702_16f_ProtectionRestrictsOnlyTheBlockingOfItsPermanent(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mother := engine.PutOntoBattlefield(g, 1, motherOfRunes)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: knight, Defender: 1}, engine.Attack{Attacker: bears, Defender: 1})
	passAll(g)

	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: mother, Attacker: bears})
}

// TestRule702_16f_AProtectedAttackerCantBeBlockedByACreatureWithTheQuality checks 702.16f, 509.1b: Mother of Runes, white, can't block Black Knight, which has protection
// from white; Grizzly Bears can.
func TestRule702_16f_AProtectedAttackerCantBeBlockedByACreatureWithTheQuality(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	knight := engine.PutOntoBattlefield(g, 0, blackKnight)
	mother := engine.PutOntoBattlefield(g, 1, motherOfRunes)
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: knight, Defender: 1})
	passAll(g)

	err := g.DeclareBlockers(1, []engine.Block{{Blocker: mother, Attacker: knight}})
	if !errors.Is(err, engine.ErrCantBlock) {
		t.Errorf("DeclareBlockers(1, Mother of Runes blocks Black Knight) error = %v, want %v", err, engine.ErrCantBlock)
	}
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: bears, Attacker: knight})
}

// TestRule702_16e_DamageFromASourceWithTheQualityIsPrevented checks 702.16e, 615.6, 510.2: Black Knight blocks Pillarfield Ox, white, which deals no damage to it,
// while the Knight deals its own.
func TestRule702_16e_DamageFromASourceWithTheQualityIsPrevented(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	attacker := engine.PutOntoBattlefield(g, 0, ox)
	knight := engine.PutOntoBattlefield(g, 1, blackKnight)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: knight, Attacker: attacker})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)

	if o, _ := g.Object(knight); o.Zone != model.ZoneBattlefield || g.Damage(knight) != 0 {
		t.Errorf("Black Knight is in %v with %d damage, want on the battlefield with none", o.Zone, g.Damage(knight))
	}
	if got := g.Damage(attacker); got != 2 {
		t.Errorf("Damage(Pillarfield Ox) = %d, want 2: Black Knight deals its damage", got)
	}
}

// TestRule702_16e_DamageFromASourceWithoutTheQualityIsDealt checks 702.16e: protection from white says nothing of the damage a red Hill Giant deals Black Knight,
// which it destroys.
func TestRule702_16e_DamageFromASourceWithoutTheQualityIsDealt(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	knight := engine.PutOntoBattlefield(g, 1, blackKnight)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: knight, Attacker: giant})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)

	if controls(g, 1, knight) {
		t.Errorf("Black Knight is on the battlefield, want it destroyed by Hill Giant's damage")
	}
}

// TestRule702_16e_AGrantedProtectionPreventsDamage checks 702.16e, 613.1f: Holy Mantle gives Grizzly Bears protection from creatures, so the Hill Giant it blocks
// deals it no damage.
func TestRule702_16e_AGrantedProtectionPreventsDamage(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	bears := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mantle := engine.PutOntoBattlefield(g, 1, holyMantle)
	if !engine.Attach(g, mantle, bears) {
		t.Fatalf("Attach(Holy Mantle, Grizzly Bears) = false, want true")
	}
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: giant, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: bears, Attacker: giant})
	mustPassUntil(t, g, 3, model.StepEndOfCombat)

	if got := g.Damage(bears); got != 0 || !controls(g, 1, bears) {
		t.Errorf("Grizzly Bears has %d damage, on the battlefield: %t, want none and true", got, controls(g, 1, bears))
	}
}

// TestRule702_16e_ProtectionPreventsOnlyTheDamageDealtToItsPermanent checks 702.16e: Black Knight's protection from white says nothing of the damage
// Pillarfield Ox, white, deals its controller.
func TestRule702_16e_ProtectionPreventsOnlyTheDamageDealtToItsPermanent(t *testing.T) {
	t.Parallel()

	g := mustProtectionGame(t, nil)
	attacker := engine.PutOntoBattlefield(g, 0, ox)
	engine.PutOntoBattlefield(g, 1, blackKnight)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1)
	mustPassUntil(t, g, 3, model.StepEndOfCombat)

	if got := g.Life(1); got != 18 {
		t.Errorf("Life(1) = %d, want 18", got)
	}
}
