package engine_test

// Black Knight: "First strike, protection from white". Mother of Runes: "{T}: Target creature you control gains protection from the color of your choice until end of turn."
// Holy Mantle, a white Aura: "Enchant creature. Enchanted creature gets +2/+2 and has protection from creatures." Tel-Jilad Chosen: "Protection from artifacts".
// Swiftfoot Boots, an Equipment with equip {1}; Open the Vaults returns every artifact and enchantment card from graveyards to the battlefield.

import (
	"errors"
	"slices"
	"strconv"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

const (
	blackKnight   = "Black Knight"
	holyMantle    = "Holy Mantle"
	telJilad      = "Tel-Jilad Chosen"
	boots         = "Swiftfoot Boots"
	openTheVaults = "Open the Vaults"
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
					model.ModifyPT{PT: model.PT{Power: 2, Toughness: 2}},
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
