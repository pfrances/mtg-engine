package engine

import (
	"fmt"
	"iter"
	"slices"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestCostsAndManaDoAsTheGameDid checks that the costs and mana mechanics do what the old Game methods they replace do,
// on sampled corpus states (#277). It goes with the old code.
func TestCostsAndManaDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSampleCosts(t, "set up", "a batch open", "resolving", "life ruled", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, name := range inactiveCostCalls(t, s, oldCostsMana.corpusCalls) {
				t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, name)
			}
			if diff := mustCompare(t, s, oldCostsMana.runCorpus, newCostsMana.runCorpus); diff != "" {
				t.Errorf("%s: old and new costs/mana differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// TestCostsAndManaTargetedFixtures checks every branch of the costs and mana mechanics on focused real-card fixtures,
// including commander color identity, opponent land colors, activation prohibitions, irreversible mana abilities,
// Phyrexian announcements, X > 0 payments, undo on illegal payments, counter costs, tap/sacrifice/choose costs,
// optional life payments, and adversarial board states (#277).
func TestCostsAndManaTargetedFixtures(t *testing.T) {
	t.Parallel()

	fixtures := []struct {
		name  string
		build func(t *testing.T) *Game
		calls func(code costsManaCode, g *Game) []costCall
	}{
		{name: "commander_and_opponent_lands", build: mustCommanderManaGame, calls: commanderAndOpponentLandCalls},
		{name: "no_commander_mana", build: mustNoCommanderManaGame, calls: noCommanderManaCalls},
		{name: "tap_and_activate_mana", build: mustTapAndActivateManaGame, calls: tapAndActivateManaCalls},
		{name: "mana_sources_and_payment_paths", build: mustManaPaymentGame, calls: manaPaymentCalls},
		{name: "costs_named_counters_and_life", build: mustCostsGame, calls: costsDetailCalls},
		{name: "adversarial_board_states", build: mustAdversarialBoardGame, calls: adversarialBoardCalls},
	}
	for _, f := range fixtures {
		t.Run(f.name, func(t *testing.T) {
			t.Parallel()

			s := state{name: f.name, game: f.build(t), playedOn: map[string]bool{}}
			for _, name := range inactiveCostCalls(t, s, func(g *Game) []costCall { return f.calls(oldCostsMana, g) }) {
				t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, name)
			}
			if diff := mustCompare(t, s,
				func(g *Game) any { g = g.Clone(); return cameCosts(g, f.calls(oldCostsMana, g)) },
				func(g *Game) any { g = g.Clone(); return cameCosts(g, f.calls(newCostsMana, g)) },
			); diff != "" {
				t.Errorf("%s: old and new costs/mana differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

func mustCommanderManaGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Commanders: []string{"Khorvath Brightflame", "Sylvia Brightspear"}, Library: []string{"Plains", "Mountain"}},
		{Commanders: []string{"Breena, the Demagogue"}, Library: []string{"Plains", "Swamp"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func commanderAndOpponentLandCalls(code costsManaCode, g *Game) []costCall {
	const p, q PlayerID = 0, 1
	pSignet := PutOntoBattlefield(g, p, "Arcane Signet")
	qSignet := PutOntoBattlefield(g, q, "Arcane Signet")
	fellwar := PutOntoBattlefield(g, p, "Fellwar Stone")
	pForest := PutOntoBattlefield(g, p, "Forest")              // own land: ignored by Fellwar Stone
	pBreedingPool := PutOntoBattlefield(g, p, "Breeding Pool") // two Fixed mana abilities ({G} then {U})
	qSolRing := PutOntoBattlefield(g, q, "Sol Ring")           // opponent non-land: ignored by Fellwar Stone
	qDesert := PutOntoBattlefield(g, q, "Desert")              // opponent colorless land: contributes no color
	qIsland := PutOntoBattlefield(g, q, "Island")              // opponent fixed-color land ({U})
	qBirds := PutOntoBattlefield(g, q, "Birds of Paradise")
	signetDef := manaAt(g.characteristics(pSignet), 0)
	fellwarDef := manaAt(g.characteristics(fellwar), 0)
	birdsDef := manaAt(g.characteristics(qBirds), 0)
	forestDef := manaAt(g.characteristics(pForest), 0)

	return []costCall{
		{name: "commanderIdentityColors_partners_and_single", do: func(c *Game) any {
			return []colorSet{code.commanderIdentityColors(c, p), code.commanderIdentityColors(c, q)}
		}},
		{name: "colorsCouldProduce_all_kinds_and_multi_ability", do: func(c *Game) any {
			PutOntoBattlefield(c, q, "Chromatic Lantern")
			// Grant CommanderIdentity (p: RW) onto Breeding Pool (already {G}, {U}) so |= accumulates rather than overwrites.
			Create(c, pBreedingPool, p, model.UntilEndOfGame, model.Continuous{
				Objects: model.TheseObjects{pBreedingPool},
				Mods:    []model.Mod{model.GrantAbility{Ability: model.ManaAbility{Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindCommanderIdentity}}},
			})
			return []colorSet{
				code.colorsCouldProduce(c, pForest),       // Fixed colored
				code.colorsCouldProduce(c, pBreedingPool), // Fixed {G} | Fixed {U} | CommanderIdentity {R,W}
				code.colorsCouldProduce(c, qDesert),       // Fixed colorless (0)
				code.colorsCouldProduce(c, qSolRing),      // Fixed colorless (0)
				code.colorsCouldProduce(c, qBirds),        // AnyColor (all 5)
				code.colorsCouldProduce(c, pSignet),       // CommanderIdentity (p: RW)
				code.colorsCouldProduce(c, qSignet),       // CommanderIdentity (q: WB)
				code.colorsCouldProduce(c, fellwar),       // OpponentLandColor (0)
				code.colorsCouldProduce(c, qIsland),       // Fixed Blue + granted AnyColor from Lantern
			}
		}},
		{name: "colorsCouldProduce_breeding_pool_fixed_pair", do: func(c *Game) any {
			return code.colorsCouldProduce(c, pBreedingPool)
		}},
		{name: "manaAdded_commander_identity_valid_and_errors", do: func(c *Game) any {
			var out []any
			for _, col := range []Color{0, ColorWhite, ColorRed, ColorBlue, ColorColorless} {
				m, err := code.manaAdded(c, p, signetDef, ManaChoice{Color: col})
				out = append(out, m, errKey(err))
			}
			return out
		}},
		{name: "manaAdded_any_color_and_fixed", do: func(c *Game) any {
			var out []any
			m, err := code.manaAdded(c, p, forestDef, ManaChoice{})
			out = append(out, m, errKey(err))
			for _, col := range []Color{0, ColorWhite, ColorGreen, ColorColorless} {
				m, err := code.manaAdded(c, p, birdsDef, ManaChoice{Color: col})
				out = append(out, m, errKey(err))
			}
			return out
		}},
		{name: "manaAdded_opponent_land_color_with_blue_only", do: func(c *Game) any {
			var out []any
			for _, col := range []Color{0, ColorBlue, ColorGreen, ColorColorless} {
				m, err := code.manaAdded(c, p, fellwarDef, ManaChoice{Color: col})
				out = append(out, m, errKey(err))
			}
			return out
		}},
		{name: "manaAdded_opponent_land_color_none", do: func(c *Game) any {
			// Remove opponent's Island so only opponent's colorless Desert and non-land Sol Ring remain, plus p's own lands.
			PutIntoGraveyard(c, qIsland)
			m, err := code.manaAdded(c, p, fellwarDef, ManaChoice{Color: ColorGreen})
			return []any{m, errKey(err)}
		}},
		{name: "manaAdded_opponent_land_color_under_lantern", do: func(c *Game) any {
			PutOntoBattlefield(c, q, "Chromatic Lantern")
			m, err := code.manaAdded(c, p, fellwarDef, ManaChoice{Color: ColorBlack})
			return []any{m, errKey(err)}
		}},
	}
}

func mustNoCommanderManaGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatNoCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Library: []string{"Forest", "Island"}},
		{Library: []string{"Swamp", "Mountain"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func noCommanderManaCalls(code costsManaCode, g *Game) []costCall {
	const p PlayerID = 0
	signet := PutOntoBattlefield(g, p, "Arcane Signet")
	signetDef := manaAt(g.characteristics(signet), 0)
	return []costCall{
		{name: "commanderIdentityColors_without_commander", do: func(c *Game) any {
			return code.commanderIdentityColors(c, p)
		}},
		{name: "manaAdded_commander_identity_without_commander", do: func(c *Game) any {
			m, err := code.manaAdded(c, p, signetDef, ManaChoice{Color: ColorGreen})
			return []any{m, errKey(err)}
		}},
		{name: "colorsCouldProduce_signet_without_commander", do: func(c *Game) any {
			return code.colorsCouldProduce(c, signet)
		}},
	}
}

func mustTapAndActivateManaGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Commanders: []string{"Breena, the Demagogue"}, Library: []string{"Plains", "Swamp"}},
		{Commanders: []string{"Khorvath Brightflame"}, Library: []string{"Mountain", "Plains"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func tapAndActivateManaCalls(code costsManaCode, g *Game) []costCall {
	const p, q PlayerID = 0, 1
	forest := PutOntoBattlefield(g, p, "Forest")
	tappedForest := PutOntoBattlefield(g, p, "Forest")
	Tap(g, tappedForest)
	sickBirds := PutOntoBattlefield(g, p, "Birds of Paradise")
	g.objects.SetEnteredTurn(sickBirds, g.turn.Number()) // entered this turn, so summoning sick (302.6)
	solRing := PutOntoBattlefield(g, p, "Sol Ring")
	tomb := PutOntoBattlefield(g, p, "Ancient Tomb")
	signet := PutOntoBattlefield(g, p, "Arcane Signet")
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	oppPlains := PutOntoBattlefield(g, q, "Plains")
	PutOntoBattlefield(g, q, "Treasure Nabber")
	treasure := g.zoneChanges.createToken((*zoneChangesPort)(g), cardtext.Compile(model.TreasureToken()), p)

	return []costCall{
		{name: "checkTap_and_canTapForMana_all_cases", do: func(c *Game) any {
			return []any{
				errKey(code.checkTap(c, forest)), code.canTapForMana(c, forest),
				errKey(code.checkTap(c, tappedForest)), code.canTapForMana(c, tappedForest),
				errKey(code.checkTap(c, sickBirds)), code.canTapForMana(c, sickBirds),
			}
		}},
		{name: "checkManaSource_all_branches", do: func(c *Game) any {
			PutOntoBattlefield(c, q, "Linvala, Keeper of Silence")
			return []string{
				errKey(code.checkManaSource(c, 99, forest)),   // ErrUnknownPlayer
				errKey(code.checkManaSource(c, q, oppPlains)), // ErrNoPriority
				errKey(code.checkManaSource(c, p, oppPlains)), // ErrNoSuchPermanent (opponent's)
				errKey(code.checkManaSource(c, p, 99999)),     // ErrNoSuchPermanent (unknown ID)
				errKey(code.checkManaSource(c, p, sickBirds)), // ErrCantActivate (Linvala)
				errKey(code.checkManaSource(c, p, forest)),    // nil
			}
		}},
		{name: "tapForMana_errors", do: func(c *Game) any {
			return []string{
				errKey(code.tapForMana(c, q, oppPlains, ManaChoice{})),                  // checkManaSource error
				errKey(code.tapForMana(c, p, 99999, ManaChoice{})),                      // checkManaSource error with unknown label
				errKey(code.tapForMana(c, p, bears, ManaChoice{Ability: 0})),            // ErrNoManaAbility
				errKey(code.tapForMana(c, p, forest, ManaChoice{Ability: 5})),           // ErrNoManaAbility (out of bounds)
				errKey(code.tapForMana(c, p, tappedForest, ManaChoice{})),               // ErrTapped
				errKey(code.tapForMana(c, p, sickBirds, ManaChoice{Color: ColorGreen})), // ErrSummoningSick
				errKey(code.tapForMana(c, p, signet, ManaChoice{})),                     // ErrNoColorChosen
				errKey(code.tapForMana(c, p, signet, ManaChoice{Color: ColorGreen})),    // ErrColorNotInIdentity
			}
		}},
		{name: "tapForMana_success_retains_priority", acts: true, do: func(c *Game) any {
			// Advance passes to 1 before tapping so RetainPriority's reset of passes (117.3c) shows in the fingerprint.
			c.turn.PassPriority((*turnPort)(c))
			c.turn.GivePriority((*turnPort)(c), p)
			err := code.tapForMana(c, p, solRing, ManaChoice{})
			return []any{errKey(err), c.ManaInPool(p, ColorColorless), c.triggers.waitingCount()}
		}},
		{name: "tapForMana_ancient_tomb_damage", acts: true, do: func(c *Game) any {
			err := code.tapForMana(c, p, tomb, ManaChoice{})
			return []any{errKey(err), c.Life(p), c.ManaInPool(p, ColorColorless)}
		}},
		{name: "tapForMana_treasure_sacrifice", acts: true, do: func(c *Game) any {
			err := code.tapForMana(c, p, treasure, ManaChoice{Color: ColorWhite})
			return []any{errKey(err), c.ManaInPool(p, ColorWhite), c.objects.Permanent(treasure) != nil}
		}},
		{name: "activateManaAbility_without_tap_cost", acts: true, do: func(c *Game) any {
			noTapDef := &cardtext.ManaDef{Kind: model.ManaAbilityKindFixed, Mana: Mana{ColorBlue: 1}}
			code.activateManaAbility(c, p, forest, Mana{ColorBlue: 1}, noTapDef)
			return []any{c.objects.Object(forest).Tapped(), c.ManaInPool(p, ColorBlue)}
		}},
	}
}

func mustManaPaymentGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Commanders: []string{"Breena, the Demagogue"}, Library: []string{"Plains", "Swamp"}},
		{Commanders: []string{"Khorvath Brightflame"}, Library: []string{"Mountain", "Plains"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func manaPaymentCalls(code costsManaCode, g *Game) []costCall {
	const p, q PlayerID = 0, 1
	plains := PutOntoBattlefield(g, p, "Plains")
	swamp := PutOntoBattlefield(g, p, "Swamp")
	solRing := PutOntoBattlefield(g, p, "Sol Ring")
	solRing2 := PutOntoBattlefield(g, p, "Sol Ring")
	signet := PutOntoBattlefield(g, p, "Arcane Signet")
	tomb := PutOntoBattlefield(g, p, "Ancient Tomb")
	sickBirds := PutOntoBattlefield(g, p, "Birds of Paradise")
	g.objects.SetEnteredTurn(sickBirds, g.turn.Number())
	tappedPlains := PutOntoBattlefield(g, p, "Plains")
	Tap(g, tappedPlains)
	PutOntoBattlefield(g, q, "Forest")
	PutOntoBattlefield(g, q, "Treasure Nabber")
	treasure := g.zoneChanges.createToken((*zoneChangesPort)(g), cardtext.Compile(model.TreasureToken()), p)

	return []costCall{
		{name: "manaSources_reversible_vs_irreversible_and_linvala", do: func(c *Game) any {
			// Put a non-sick Birds of Paradise alongside sickBirds so Linvala's ActivationProhibition (allows) is what excludes it.
			PutOntoBattlefield(c, p, "Birds of Paradise")
			PutOntoBattlefield(c, q, "Linvala, Keeper of Silence")
			act := c.activationRulesNow(p)
			return []string{
				sourcesKey(code.manaAvailable(c, p)),
				sourcesKey(code.manaSources(c, p, false)),
				sourcesKey(code.manaSources(c, p, true)),
				sourcesKey(code.manaSourcesWith(c, p, true, &act)),
			}
		}},
		{name: "helpfulMana_filtering", do: func(c *Game) any {
			sources := code.manaAvailable(c, p)
			want := ManaCost{Generic: 1, Symbols: Mana{ColorWhite: 1, ColorBlack: 1}}
			return []any{
				code.helpfulMana(c, want, Mana{}, sources),
				code.helpfulMana(c, ManaCost{Symbols: Mana{ColorGreen: 1}}, Mana{}, sources),
				code.helpfulMana(c, ManaCost{Symbols: Mana{ColorWhite: 1}}, Mana{ColorBlack: 1}, sources),
			}
		}},
		{name: "announcePhyrexian_all_paths", do: func(c *Game) any {
			sources := code.manaAvailable(c, p)
			noPhy := paying(Cost{Mana: ManaCost{Generic: 2}}, 0)
			manaFirst := paying(Cost{Mana: ManaCost{Phyrexian: Mana{ColorWhite: 1}}}, 0)
			lifeFirst := paying(Cost{Mana: ManaCost{Phyrexian: Mana{ColorBlue: 1, ColorRed: 1}}}, 0)
			// Tekuthal's {1}{U/P}{U/P}: repeated same-color Phyrexian symbols, plus {G/P} at the upper ColorGreen bound.
			repeatedBlue := paying(Cost{Mana: ManaCost{Generic: 1, Phyrexian: Mana{ColorBlue: 2}}}, 0)
			greenPhy := paying(Cost{Mana: ManaCost{Phyrexian: Mana{ColorGreen: 1}}}, 0)
			anySpend := paying(Cost{Mana: ManaCost{Phyrexian: Mana{ColorBlue: 1}}}, model.SpendAsThoughAnyColor)
			// With only 2 mana (plains + swamp), {X}{W/P} at x=2 needs 3 mana if paid with mana, so life comes first (vs mana first at x=0).
			twoMana := code.manaAvailable(c, p)[:2]
			xPhy := paying(Cost{Mana: ManaCost{X: 1, Phyrexian: Mana{ColorWhite: 1}}}, 0)
			out := []string{
				paymentKey(code.announcePhyrexian(c, p, plains, noPhy, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, manaFirst, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, lifeFirst, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, repeatedBlue, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, greenPhy, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, anySpend, 0, sources)),
				paymentKey(code.announcePhyrexian(c, p, plains, xPhy, 2, twoMana)),
			}
			// Scripted chooser picks index 1 (life when mana comes first).
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionPayPhyrexian {
					return []int{1}, true
				}
				return nil, false
			}}
			out = append(out, paymentKey(code.announcePhyrexian(c, p, plains, manaFirst, 0, sources)))
			return out
		}},
		{name: "checkAffordable_stages_and_withoutTapped", do: func(c *Game) any {
			// With solRing excluded by Tap, p has 5 mana (plains, swamp, solRing2, signet); {6} is affordable only with solRing.
			selfTap := paying(Cost{Mana: ManaCost{Generic: 6}, Tap: true}, 0)
			affordable := paying(Cost{Mana: ManaCost{Generic: 2, Symbols: Mana{ColorWhite: 1}}}, 0)
			badX := paying(Cost{Mana: ManaCost{Generic: 1}}, 0)
			return []string{
				errKey(code.checkAffordable(c, p, solRing, selfTap, 0)),
				errKey(code.checkAffordable(c, p, solRing, affordable, 0)),
				errKey(code.checkAffordable(c, p, solRing, badX, 1)),
			}
		}},
		{name: "activateManaAbilities_already_payable", do: func(c *Game) any {
			AddMana(c, p, ColorWhite)
			undo := code.activateManaAbilities(c, p, plains, paying(Cost{Mana: ManaCost{Symbols: Mana{ColorWhite: 1}}}, 0), 0, false)
			undo()
			return c.ManaInPool(p, ColorWhite)
		}},
		{name: "payWithManaAbilities_x_gt_0_phyrexian_and_unaffordable", acts: true, do: func(c *Game) any {
			// Leave only plains and swamp untapped (2 mana total): {X}{W/P} with x=2 must announce 2 life for {W/P} and tap both for {2}.
			Tap(c, solRing)
			Tap(c, solRing2)
			Tap(c, signet)
			got, err := code.payWithManaAbilities(c, p, swamp, paying(Cost{Mana: ManaCost{X: 1, Phyrexian: Mana{ColorWhite: 1}}}, 0), 2, false)
			// Unaffordable x=10 with no untapped sources left must fail checkCostAtStage (testing x propagation there).
			gotFail, errFail := code.payWithManaAbilities(c, p, swamp, paying(Cost{Mana: ManaCost{X: 1}}, 0), 10, false)
			return []any{paymentKey(got), errKey(err), paymentKey(gotFail), errKey(errFail)}
		}},
		{name: "payWithManaAbilities_withoutTapped_for_phyrexian", acts: true, do: func(c *Game) any {
			// Only plains is untapped; {W/P}, {T} on plains excludes plains from announcePhyrexian's sources so life comes first and succeeds.
			Tap(c, swamp)
			Tap(c, solRing)
			Tap(c, solRing2)
			Tap(c, signet)
			got, err := code.payWithManaAbilities(c, p, plains, paying(Cost{Mana: ManaCost{Phyrexian: Mana{ColorWhite: 1}}, Tap: true}, 0), 0, false)
			return []any{paymentKey(got), errKey(err), c.objects.Object(plains).Tapped()}
		}},
		{name: "payWithManaAbilities_reversible_undo_on_stop", do: func(c *Game) any {
			// Activate solRing2 without retaining priority so 1 Treasure Nabber trigger stays pending before payWithManaAbilities runs;
			// stopping after tapping solRing must untap solRing, restore pool to {C}{C}, and forget only the 2nd trigger (keeping 1).
			c.activateManaAbility(p, solRing2, Mana{ColorColorless: 2}, manaAt(c.characteristics(solRing2), 0))
			taps := 0
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionActivateMana {
					if taps > 0 {
						return nil, true
					}
					for i, o := range ch.Options {
						if o.Object == solRing {
							taps++
							return []int{i}, true
						}
					}
					return nil, true
				}
				return nil, false
			}}
			got, err := code.payWithManaAbilities(c, p, swamp, paying(Cost{Mana: ManaCost{Generic: 6, Symbols: Mana{ColorWhite: 1}}}, 0), 0, false)
			return []any{paymentKey(got), errKey(err), c.objects.Object(solRing).Tapped(), c.ManaInPool(p, ColorColorless), c.triggers.waitingCount()}
		}},
		{name: "payWithManaAbilities_self_tap_excludes_source", do: func(c *Game) any {
			// Only solRing is untapped; {2}, {T} on solRing must not activate solRing for its own mana.
			Tap(c, plains)
			Tap(c, swamp)
			Tap(c, solRing2)
			Tap(c, signet)
			got, err := code.payWithManaAbilities(c, p, solRing, paying(Cost{Mana: ManaCost{Generic: 2}, Tap: true}, 0), 0, false)
			return []any{paymentKey(got), errKey(err), c.objects.Object(solRing).Tapped()}
		}},
		{name: "payWithManaAbilities_irreversible_no_undo_on_stop", acts: true, do: func(c *Game) any {
			// Same stop after tapping solRing, with irreversibleToo=true: nothing is undone.
			taps := 0
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionActivateMana {
					if taps > 0 {
						return nil, true
					}
					for i, o := range ch.Options {
						if o.Object == solRing {
							taps++
							return []int{i}, true
						}
					}
					return nil, true
				}
				return nil, false
			}}
			got, err := code.payWithManaAbilities(c, p, swamp, paying(Cost{Mana: ManaCost{Generic: 4, Symbols: Mana{ColorWhite: 1}}}, 0), 0, true)
			return []any{paymentKey(got), errKey(err), c.objects.Object(solRing).Tapped(), c.ManaInPool(p, ColorColorless), c.triggers.waitingCount()}
		}},
		{name: "payDuringResolution_uses_irreversible_tomb_and_treasure", acts: true, do: func(c *Game) any {
			// Tap all reversible sources so only Ancient Tomb ({C}{C}, 2 damage) and Treasure (any color, sacrifice) remain.
			Tap(c, plains)
			Tap(c, swamp)
			Tap(c, solRing)
			Tap(c, solRing2)
			Tap(c, signet)
			paid := code.payDuringResolution(c, p, tomb, paying(Cost{Mana: ManaCost{Generic: 2, Symbols: Mana{ColorGreen: 1}}}, 0))
			return []any{paid, c.Life(p), c.objects.Permanent(treasure) != nil}
		}},
		{name: "payDuringResolution_fails_without_undo", acts: true, do: func(c *Game) any {
			taps := 0
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionActivateMana {
					if taps > 0 {
						return nil, true
					}
					taps++
					return []int{0}, true
				}
				return nil, false
			}}
			paid := code.payDuringResolution(c, p, swamp, paying(Cost{Mana: ManaCost{Generic: 5, Symbols: Mana{ColorWhite: 1}}}, 0))
			return paid
		}},
	}
}

func mustCostsGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatNoCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Library: []string{"Forest", "Island"}},
		{Library: []string{"Swamp", "Mountain"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func costsDetailCalls(code costsManaCode, g *Game) []costCall {
	const p, q PlayerID = 0, 1
	frigate := PutOntoBattlefield(g, p, "Lumen-Class Frigate")
	bears1 := PutOntoBattlefield(g, p, "Grizzly Bears")
	bears2 := PutOntoBattlefield(g, p, "Grizzly Bears")
	tappedBears := PutOntoBattlefield(g, p, "Grizzly Bears")
	Tap(g, tappedBears)
	oppBears := PutOntoBattlefield(g, q, "Grizzly Bears")
	cutthroat := PutOntoBattlefield(g, p, "Zulaport Cutthroat")
	tekuthal := PutOntoBattlefield(g, p, "Tekuthal, Inquiry Dominus")
	druid := PutOntoBattlefield(g, p, "Devoted Druid")
	forest := PutOntoBattlefield(g, p, "Forest")
	closeEnc := PutInHand(g, p, "Close Encounter")[0]

	PutCounters(g, bears1, CounterKindPlusOnePlusOne, 2)
	PutCounters(g, bears1, CounterKindCharge, 1)
	PutCounters(g, bears2, CounterKindPlusOnePlusOne, 1)
	PutCounters(g, oppBears, CounterKindPlusOnePlusOne, 3)

	tapFilter := &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature), Another: true, Controller: model.You()}
	tapCost := Cost{TapUntapped: tapFilter}
	sac2Cost := Cost{SacrificeN: model.SacrificeCost{N: 2, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}}}
	amongCost := model.CountersAmongCost{N: 3, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeArtifact, CardTypeCreature, CardTypePlaneswalker), Controller: model.You()}}
	chooseFilter := g.layers.Copiable((*layerInput)(g), closeEnc, 0).Additional.Choose

	return []costCall{
		{name: "tapCandidates_nil_and_filtered", do: func(c *Game) any {
			anyCreatureTap := Cost{TapUntapped: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}}
			return []any{
				code.tapCandidates(c, p, frigate, Cost{}),
				code.tapCandidates(c, p, frigate, tapCost),
				code.tapCandidates(c, p, frigate, anyCreatureTap), // no Controller filter: excludes oppBears via Controller(id) == p
				code.tapCandidates(c, p, bears1, tapCost),         // Another: true excludes bears1 itself
			}
		}},
		{name: "sacrificable_and_sacrificeCandidates", do: func(c *Game) any {
			var first []ObjectID
			for id := range code.sacrificable(c, p, frigate, sac2Cost) {
				first = append(first, id)
				if len(first) == 1 {
					break
				}
			}
			return []any{
				code.sacrificeCandidates(c, p, frigate, Cost{}),
				code.sacrificeCandidates(c, p, frigate, sac2Cost),
				first,
			}
		}},
		{name: "checkNamed_all_branches", do: func(c *Game) any {
			return []string{
				errKey(code.checkNamed(c, p, frigate, tapCost, nil)),                           // wrong len (0)
				errKey(code.checkNamed(c, p, frigate, tapCost, []ObjectID{bears1, bears2})),    // wrong len (2)
				errKey(code.checkNamed(c, p, frigate, tapCost, []ObjectID{tappedBears})),       // tapped
				errKey(code.checkNamed(c, p, frigate, tapCost, []ObjectID{oppBears})),          // opponent's
				errKey(code.checkNamed(c, p, frigate, tapCost, []ObjectID{bears1})),            // ok
				errKey(code.checkNamed(c, p, frigate, sac2Cost, []ObjectID{bears1})),           // too few
				errKey(code.checkNamed(c, p, frigate, sac2Cost, []ObjectID{bears1, bears1})),   // duplicate (!distinct)
				errKey(code.checkNamed(c, p, frigate, sac2Cost, []ObjectID{bears1, oppBears})), // non-candidate
				errKey(code.checkNamed(c, p, frigate, sac2Cost, []ObjectID{bears1, bears2})),   // ok
				errKey(code.checkNamed(c, p, frigate, Cost{}, []ObjectID{bears1})),             // unexpected paid
				errKey(code.checkNamed(c, p, frigate, Cost{}, nil)),                            // ok
			}
		}},
		{name: "checkCost_all_errors_and_success", do: func(c *Game) any {
			c.objects.SetEnteredTurn(bears1, c.turn.Number()) // summoning sick
			Create(c, druid, q, model.UntilEndOfGame, model.Continuous{
				Objects: model.TheseObjects{druid},
				Rules:   []model.ScopedRulesMod{{Scope: model.TheseObjects{druid}, Mod: model.CantHaveCountersPut{Kind: CounterKindMinusOneMinusOne}}},
			})
			missingCounter := paying(Cost{RemoveCountersAmong: amongCost}, 0)
			missingCounter.removed = []Option{{Kind: OptionKindCounter, Object: bears1, Counter: CounterKindPoison}}
			tooManyAmong := model.CountersAmongCost{N: 10, Filter: amongCost.Filter}
			// Exact boundary: p has exactly 4 counters across bears1 (3) and bears2 (1).
			exactAmong := code.announceCounters(c, p, tekuthal, paying(Cost{RemoveCountersAmong: model.CountersAmongCost{N: 4, Filter: amongCost.Filter}}, 0))

			return []string{
				errKey(code.checkCost(c, p, forest, paying(Cost{}, 0), -1, nil)),                                                                                                                                               // negative X
				errKey(code.checkCost(c, p, forest, paying(Cost{}, 0), 1, nil)),                                                                                                                                                // X without X
				errKey(code.checkCost(c, p, tappedBears, paying(Cost{Tap: true}, 0), 0, nil)),                                                                                                                                  // ErrTapped
				errKey(code.checkCost(c, p, bears1, paying(Cost{Tap: true}, 0), 0, nil)),                                                                                                                                       // ErrSummoningSick
				errKey(code.checkCost(c, p, forest, paying(Cost{Mana: ManaCost{Symbols: Mana{ColorBlue: 1}}}, 0), 0, nil)),                                                                                                     // ErrNotEnoughMana
				errKey(code.checkCost(c, p, forest, paying(Cost{Life: cardtext.Fixed(25)}, 0), 0, nil)),                                                                                                                        // ErrNotEnoughLife
				errKey(code.checkCost(c, p, bears1, paying(Cost{RemoveCounters: model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 3}}, 0), 0, nil)),                                                                        // ErrNotEnoughCounters (self)
				errKey(code.checkCost(c, p, druid, paying(Cost{PutCounters: model.CounterCost{Kind: CounterKindMinusOneMinusOne, N: 1}}, 0), 0, nil)),                                                                          // ErrCantPutCounters
				errKey(code.checkCost(c, p, tekuthal, paying(Cost{RemoveCountersAmong: tooManyAmong}, 0), 0, nil)),                                                                                                             // ErrNotEnoughCounters (among count)
				errKey(code.checkCost(c, p, tekuthal, missingCounter, 0, nil)),                                                                                                                                                 // ErrNotEnoughCounters (!hasEach)
				errKey(code.checkCost(c, p, tekuthal, exactAmong, 0, nil)),                                                                                                                                                     // exact RemoveCountersAmong boundary (ok)
				errKey(code.checkCost(c, p, bears1, paying(Cost{RemoveCounters: model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 2}, PutCounters: model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 1}}, 0), 0, nil)), // ok
				errKey(code.checkCostAtStage(c, p, forest, paying(Cost{}, 0), 1, nil)),                                                                                                                                         // CastStageCost
				errKey(code.checkCostAtStage(c, p, forest, paying(Cost{Mana: ManaCost{Generic: 5}}, 0), 0, nil)),                                                                                                               // CastStagePayment
			}
		}},
		{name: "canAfford_all_branches", do: func(c *Game) any {
			Tap(c, druid) // leave forest as p's only green mana source
			sources := code.manaAvailable(c, p)
			sacTooMany := paying(Cost{SacrificeN: model.SacrificeCost{N: 9, Filter: sac2Cost.SacrificeN.Filter}}, 0)
			sacOk := paying(sac2Cost, 0)
			// Kavaron, Memorial World's {1}{R}, {T}, Sacrifice a land: SacrificeN is satisfied by forest, but checkCost fails on missing red mana.
			sacOkCheckFails := paying(Cost{Mana: ManaCost{Generic: 1, Symbols: Mana{ColorRed: 1}}, Tap: true, SacrificeN: model.SacrificeCost{N: 1, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeLand)}}}, 0)
			tapNone := paying(Cost{TapUntapped: &ObjectFilter{Types: model.NewTypeSet(CardTypePlaneswalker), Controller: model.You()}}, 0)
			tapOk := paying(tapCost, 0)
			selfTapForest := paying(Cost{Mana: ManaCost{Symbols: Mana{ColorGreen: 1}}, Tap: true}, 0)
			chooseCost := paying(Cost{Choose: chooseFilter}, 0)
			chooseNone := paying(Cost{Choose: &ObjectFilter{Types: model.NewTypeSet(CardTypePlaneswalker), Controller: model.You()}}, 0)
			return []bool{
				code.canAfford(c, p, frigate, tapNone, 0, sources),
				code.canAfford(c, p, frigate, tapOk, 0, sources),
				code.canAfford(c, p, frigate, sacTooMany, 0, sources),
				code.canAfford(c, p, frigate, sacOk, 0, sources),
				code.canAfford(c, p, frigate, sacOkCheckFails, 0, sources),
				code.canAfford(c, p, forest, selfTapForest, 0, sources),
				code.canAfford(c, p, closeEnc, chooseCost, 0, sources),
				code.canAfford(c, p, closeEnc, chooseNone, 0, sources),
			}
		}},
		{name: "countersAmong_announceCounters_and_removeChosenCounters", acts: true, do: func(c *Game) any {
			noAmong := paying(Cost{}, 0)
			tooMany := paying(Cost{RemoveCountersAmong: model.CountersAmongCost{N: 9, Filter: amongCost.Filter}}, 0)
			enough := paying(Cost{RemoveCountersAmong: amongCost}, 0)
			announced := code.announceCounters(c, p, tekuthal, enough)
			code.removeChosenCounters(c, announced.removed)
			return []any{
				paymentKey(code.announceCounters(c, p, tekuthal, noAmong)),
				paymentKey(code.announceCounters(c, p, tekuthal, tooMany)),
				paymentKey(announced),
			}
		}},
		{name: "pay_generic_zero_and_nonzero_with_scripted_choice", acts: true, do: func(c *Game) any {
			for _, col := range []Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
				AddMana(c, p, col)
			}
			code.pay(c, p, forest, ManaCost{Symbols: Mana{ColorGreen: 1}})
			// Scripted chooser picks the last option (Red) instead of Colorless.
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionPayMana {
					return []int{len(ch.Options) - 1}, true
				}
				return nil, false
			}}
			code.pay(c, p, forest, ManaCost{Generic: 1, Symbols: Mana{ColorBlue: 1}})
			return c.players.Pool(p)
		}},
		{name: "payCost_full_and_sacrificeAsCost_batch", acts: true, do: func(c *Game) any {
			AddMana(c, p, ColorGreen)
			AddMana(c, p, ColorGreen)
			announced := code.announceCounters(c, p, tekuthal, paying(Cost{
				Mana:                ManaCost{X: 1, Symbols: Mana{ColorGreen: 1}},
				Tap:                 true,
				Life:                cardtext.ValueOfX(),
				RemoveCounters:      model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 1},
				PutCounters:         model.CounterCost{Kind: CounterKindCharge, N: 1},
				RemoveCountersAmong: model.CountersAmongCost{N: 1, Filter: amongCost.Filter},
				SacrificeSelf:       true,
			}, 0))
			code.payCost(c, p, bears1, announced, 1)
			code.sacrificeAsCost(c, bears2, cutthroat)
			return []any{c.Life(p), c.triggers.waitingCount()}
		}},
		{name: "mayPayLife_all_branches", acts: true, do: func(c *Game) any {
			neg := code.mayPayLife(c, p, -1, bears1)
			zero := code.mayPayLife(c, p, 0, bears1)
			tooMuch := code.mayPayLife(c, p, 50, bears1)
			orig := c.chooser
			c.chooser = &scriptChooser{base: orig, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionPayLife {
					return nil, true
				}
				return nil, false
			}}
			declined := code.mayPayLife(c, p, 3, bears1)
			c.chooser = orig
			accepted := code.mayPayLife(c, p, 3, bears1)
			SetLife(c, p, 5)
			exact := code.mayPayLife(c, p, 5, bears1)
			SetLife(c, p, 10)
			Create(c, bears1, p, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CantLoseLife{Players: model.You()}}}})
			blocked := code.mayPayLife(c, p, 1, bears1)
			// Player q loses via 10 poison counters while keeping positive life, so InGame(q) rejects the payment (800.4f).
			c.players.AddCounters(q, CounterKindPoison, 10)
			c.sba.beforePriority((*stateBasedActionsPort)(c))
			leftPlayer := code.mayPayLife(c, q, 2, bears1)
			return []any{neg, zero, tooMuch, declined, accepted, exact, blocked, leftPlayer, c.Life(p), c.Life(q)}
		}},
	}
}

func mustAdversarialBoardGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatNoCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Library: []string{"Forest", "Island"}},
		{Library: []string{"Swamp", "Mountain"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	return g
}

func adversarialBoardCalls(code costsManaCode, g *Game) []costCall {
	const p, q PlayerID = 0, 1
	// Vorinclex (controlled by p=0) doubles p's counters put and halves opponent q's (606.4, 614.1a).
	PutOntoBattlefield(g, p, "Vorinclex, Monstrous Raider")
	qBears := PutOntoBattlefield(g, q, "Grizzly Bears")
	// Control Magic (613.1b): p gains control of q's Birds of Paradise.
	stolenBirds := PutOntoBattlefield(g, q, "Birds of Paradise")
	controlMagic := PutOntoBattlefield(g, p, "Control Magic")
	g.attachment.attach((*attachmentPort)(g), controlMagic, stolenBirds)
	// Phased-out permanent (702.26b): invisible to mana sources, tap/sacrifice candidates, countersAmong, and checkManaSource.
	phasedForest := PutOntoBattlefield(g, p, "Forest")
	phasedBears := PutOntoBattlefield(g, p, "Grizzly Bears")
	PutCounters(g, phasedBears, CounterKindPlusOnePlusOne, 2)
	Simultaneously(g, func() { g.phasing.phaseOut((*phasingPort)(g), []ObjectID{phasedForest, phasedBears}) })
	// Turn to Frog (613.1f): p's own Birds of Paradise loses all abilities, including its mana ability.
	froggedBirds := PutOntoBattlefield(g, p, "Birds of Paradise")
	Create(g, froggedBirds, q, model.UntilEndOfTurn, model.Continuous{
		Objects: model.TheseObjects{froggedBirds},
		Mods:    []model.Mod{model.LoseAll{}},
	})
	tapCost := Cost{TapUntapped: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}}
	sacCost := Cost{SacrificeN: model.SacrificeCost{N: 1, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}}}
	amongCost := model.CountersAmongCost{N: 1, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature), Controller: model.You()}}

	return []costCall{
		{name: "payCost_putCounters_under_vorinclex_for_player_q", acts: true, do: func(c *Game) any {
			// Passing q=1 as Putter under p=0's Vorinclex halves 2 counters to 1; wrong Putter=0 would double 2 to 4.
			code.payCost(c, q, qBears, paying(Cost{PutCounters: model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 2}}, 0), 0)
			return c.objects.Object(qBears).Counters.Of(CounterKindPlusOnePlusOne)
		}},
		{name: "control_magic_phasing_and_turn_to_frog", do: func(c *Game) any {
			return []any{
				sourcesKey(code.manaAvailable(c, p)),
				sourcesKey(code.manaAvailable(c, q)),
				errKey(code.checkManaSource(c, p, stolenBirds)),
				errKey(code.checkManaSource(c, p, phasedForest)),
				errKey(code.tapForMana(c, p, froggedBirds, ManaChoice{Color: ColorGreen})),
				code.colorsCouldProduce(c, froggedBirds),
				code.tapCandidates(c, p, controlMagic, tapCost),
				code.sacrificeCandidates(c, p, controlMagic, sacCost),
				code.countersAmong(c, p, controlMagic, amongCost),
			}
		}},
	}
}

// costsManaCode holds the 15 costs methods and 17 mana methods of one side: old Game methods or the new mechanics.
type costsManaCode struct {
	// costs (15)
	canAfford            func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) bool
	tapCandidates        func(g *Game, p PlayerID, source ObjectID, c Cost) []ObjectID
	sacrificeCandidates  func(g *Game, p PlayerID, source ObjectID, c Cost) []ObjectID
	sacrificable         func(g *Game, p PlayerID, source ObjectID, c Cost) iter.Seq[ObjectID]
	checkNamed           func(g *Game, p PlayerID, source ObjectID, c Cost, paid []ObjectID) error
	checkCost            func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) error
	countersAmong        func(g *Game, p PlayerID, source ObjectID, c model.CountersAmongCost) []Option
	counterOptions       func(g *Game, ids ...ObjectID) []Option
	removeChosenCounters func(g *Game, options []Option)
	announceCounters     func(g *Game, p PlayerID, id ObjectID, c payment) payment
	payCost              func(g *Game, p PlayerID, id ObjectID, c payment, x int)
	sacrificeAsCost      func(g *Game, ids ...ObjectID)
	mayPayLife           func(g *Game, p PlayerID, n int, about ObjectID) bool
	checkCostAtStage     func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) error
	pay                  func(g *Game, p PlayerID, id ObjectID, cost ManaCost)

	// mana (17)
	tapForMana              func(g *Game, p PlayerID, id ObjectID, choice ManaChoice) error
	manaAdded               func(g *Game, p PlayerID, ability *cardtext.ManaDef, choice ManaChoice) (Mana, error)
	colorsCouldProduce      func(g *Game, id ObjectID) colorSet
	commanderIdentityColors func(g *Game, p PlayerID) colorSet
	checkManaSource         func(g *Game, p PlayerID, id ObjectID) error
	activateManaAbility     func(g *Game, p PlayerID, id ObjectID, added Mana, ability *cardtext.ManaDef)
	manaAvailable           func(g *Game, p PlayerID) []manaSource
	manaSources             func(g *Game, p PlayerID, irreversibleToo bool) []manaSource
	manaSourcesWith         func(g *Game, p PlayerID, irreversibleToo bool, activations *activationRules) []manaSource
	canTapForMana           func(g *Game, id ObjectID) bool
	checkTap                func(g *Game, id ObjectID) error
	announcePhyrexian       func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) payment
	helpfulMana             func(g *Game, cost ManaCost, pool Mana, sources []manaSource) []Option
	checkAffordable         func(g *Game, p PlayerID, id ObjectID, cost payment, x int) error
	payWithManaAbilities    func(g *Game, p PlayerID, id ObjectID, cost payment, x int, irreversibleToo bool) (payment, error)
	activateManaAbilities   func(g *Game, p PlayerID, spell ObjectID, cost payment, x int, irreversibleToo bool) func()
	payDuringResolution     func(g *Game, p PlayerID, id ObjectID, cost payment) bool
}

var oldCostsMana = costsManaCode{ //nolint:gochecknoglobals // a read-only table of the test
	canAfford:            (*Game).canAfford,
	tapCandidates:        (*Game).tapCandidates,
	sacrificeCandidates:  (*Game).sacrificeCandidates,
	sacrificable:         (*Game).sacrificable,
	checkNamed:           (*Game).checkNamed,
	checkCost:            (*Game).checkCost,
	countersAmong:        (*Game).countersAmong,
	counterOptions:       (*Game).counterOptions,
	removeChosenCounters: (*Game).removeChosenCounters,
	announceCounters:     (*Game).announceCounters,
	payCost:              (*Game).payCost,
	sacrificeAsCost:      (*Game).sacrificeAsCost,
	mayPayLife:           (*Game).mayPayLife,
	checkCostAtStage:     (*Game).checkCostAtStage,
	pay:                  (*Game).pay,

	tapForMana:              (*Game).tapForMana,
	manaAdded:               (*Game).manaAdded,
	colorsCouldProduce:      (*Game).colorsCouldProduce,
	commanderIdentityColors: (*Game).commanderIdentityColors,
	checkManaSource:         (*Game).checkManaSource,
	activateManaAbility:     (*Game).activateManaAbility,
	manaAvailable:           (*Game).manaAvailable,
	manaSources:             (*Game).manaSources,
	manaSourcesWith:         (*Game).manaSourcesWith,
	canTapForMana:           (*Game).canTapForMana,
	checkTap:                (*Game).checkTap,
	announcePhyrexian:       (*Game).announcePhyrexian,
	helpfulMana:             (*Game).helpfulMana,
	checkAffordable:         (*Game).checkAffordable,
	payWithManaAbilities:    (*Game).payWithManaAbilities,
	activateManaAbilities:   (*Game).activateManaAbilities,
	payDuringResolution:     (*Game).payDuringResolution,
}

var newCostsMana = costsManaCode{ //nolint:gochecknoglobals // a read-only table of the test
	canAfford: func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) bool {
		return g.costs.canAfford((*costsPort)(g), p, id, c, x, sources)
	},
	tapCandidates: func(g *Game, p PlayerID, source ObjectID, c Cost) []ObjectID {
		return g.costs.tapCandidates((*costsPort)(g), p, source, c)
	},
	sacrificeCandidates: func(g *Game, p PlayerID, source ObjectID, c Cost) []ObjectID {
		return g.costs.sacrificeCandidates((*costsPort)(g), p, source, c)
	},
	sacrificable: func(g *Game, p PlayerID, source ObjectID, c Cost) iter.Seq[ObjectID] {
		return g.costs.sacrificable((*costsPort)(g), p, source, c)
	},
	checkNamed: func(g *Game, p PlayerID, source ObjectID, c Cost, paid []ObjectID) error {
		return g.costs.checkNamed((*costsPort)(g), p, source, c, paid)
	},
	checkCost: func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) error {
		return g.costs.checkCost((*costsPort)(g), p, id, c, x, sources)
	},
	countersAmong: func(g *Game, p PlayerID, source ObjectID, c model.CountersAmongCost) []Option {
		return g.costs.countersAmong((*costsPort)(g), p, source, c)
	},
	counterOptions: func(g *Game, ids ...ObjectID) []Option {
		return g.costs.counterOptions((*costsPort)(g), ids...)
	},
	removeChosenCounters: func(g *Game, options []Option) {
		g.costs.removeChosenCounters((*costsPort)(g), options)
	},
	announceCounters: func(g *Game, p PlayerID, id ObjectID, c payment) payment {
		return g.costs.announceCounters((*costsPort)(g), p, id, c)
	},
	payCost: func(g *Game, p PlayerID, id ObjectID, c payment, x int) {
		g.costs.payCost((*costsPort)(g), p, id, c, x)
	},
	sacrificeAsCost: func(g *Game, ids ...ObjectID) {
		g.costs.sacrificeAsCost((*costsPort)(g), ids...)
	},
	mayPayLife: func(g *Game, p PlayerID, n int, about ObjectID) bool {
		return g.costs.mayPayLife((*costsPort)(g), p, n, about)
	},
	checkCostAtStage: func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) error {
		return g.costs.checkCostAtStage((*costsPort)(g), p, id, c, x, sources)
	},
	pay: func(g *Game, p PlayerID, id ObjectID, cost ManaCost) {
		g.costs.pay((*costsPort)(g), p, id, cost)
	},

	tapForMana: func(g *Game, p PlayerID, id ObjectID, choice ManaChoice) error {
		return g.mana.tapForMana((*costsPort)(g), p, id, choice)
	},
	manaAdded: func(g *Game, p PlayerID, ability *cardtext.ManaDef, choice ManaChoice) (Mana, error) {
		return g.mana.manaAdded((*costsPort)(g), p, ability, choice)
	},
	colorsCouldProduce: func(g *Game, id ObjectID) colorSet {
		return g.mana.colorsCouldProduce((*costsPort)(g), id)
	},
	commanderIdentityColors: func(g *Game, p PlayerID) colorSet {
		return g.mana.commanderIdentityColors((*costsPort)(g), p)
	},
	checkManaSource: func(g *Game, p PlayerID, id ObjectID) error {
		return g.mana.checkManaSource((*costsPort)(g), p, id)
	},
	activateManaAbility: func(g *Game, p PlayerID, id ObjectID, added Mana, ability *cardtext.ManaDef) {
		g.mana.activateManaAbility((*costsPort)(g), p, id, added, ability)
	},
	manaAvailable: func(g *Game, p PlayerID) []manaSource {
		return g.mana.manaAvailable((*costsPort)(g), p)
	},
	manaSources: func(g *Game, p PlayerID, irreversibleToo bool) []manaSource {
		return g.mana.manaSources((*costsPort)(g), p, irreversibleToo)
	},
	manaSourcesWith: func(g *Game, p PlayerID, irreversibleToo bool, activations *activationRules) []manaSource {
		return g.mana.manaSourcesWith((*costsPort)(g), p, irreversibleToo, activations.allows)
	},
	canTapForMana: func(g *Game, id ObjectID) bool {
		return g.mana.canTapForMana((*costsPort)(g), id)
	},
	checkTap: func(g *Game, id ObjectID) error {
		return g.mana.checkTap((*costsPort)(g), id)
	},
	announcePhyrexian: func(g *Game, p PlayerID, id ObjectID, c payment, x int, sources []manaSource) payment {
		return g.mana.announcePhyrexian((*costsPort)(g), p, id, c, x, sources)
	},
	helpfulMana: func(g *Game, cost ManaCost, pool Mana, sources []manaSource) []Option {
		return g.mana.helpfulMana(cost, pool, sources)
	},
	checkAffordable: func(g *Game, p PlayerID, id ObjectID, cost payment, x int) error {
		return g.mana.checkAffordable((*costsPort)(g), p, id, cost, x)
	},
	payWithManaAbilities: func(g *Game, p PlayerID, id ObjectID, cost payment, x int, irreversibleToo bool) (payment, error) {
		return g.mana.payWithManaAbilities((*costsPort)(g), p, id, cost, x, irreversibleToo)
	},
	activateManaAbilities: func(g *Game, p PlayerID, spell ObjectID, cost payment, x int, irreversibleToo bool) func() {
		return g.mana.activateManaAbilities((*costsPort)(g), p, spell, cost, x, irreversibleToo)
	},
	payDuringResolution: func(g *Game, p PlayerID, id ObjectID, cost payment) bool {
		return g.mana.payDuringResolution((*costsPort)(g), p, id, cost)
	},
}

func (code costsManaCode) runCorpus(g *Game) any {
	g = g.Clone()
	return cameCosts(g, code.corpusCalls(g))
}

func (code costsManaCode) corpusCalls(g *Game) []costCall {
	p, q := inGamePair(g)
	forest := PutOntoBattlefield(g, p, "Forest")
	island := PutOntoBattlefield(g, p, "Island")
	tomb := PutOntoBattlefield(g, p, "Ancient Tomb")
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	oppLand := PutOntoBattlefield(g, q, "Plains")
	signet := PutOntoBattlefield(g, p, "Arcane Signet")
	fellwar := PutOntoBattlefield(g, p, "Fellwar Stone")
	PutCounters(g, bears, CounterKindPlusOnePlusOne, 2)
	frigate := PutOntoBattlefield(g, p, "Lumen-Class Frigate")

	tapCost := Cost{TapUntapped: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature), Another: true, Controller: model.You()}}
	sacCost := Cost{SacrificeN: model.SacrificeCost{N: 1, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature)}}}
	amongCost := model.CountersAmongCost{N: 2, Filter: &ObjectFilter{Types: model.NewTypeSet(CardTypeCreature), Controller: model.You()}}
	phyCost := paying(Cost{Mana: ManaCost{Generic: 1, Phyrexian: Mana{ColorGreen: 1}}}, 0)
	manaCost := paying(Cost{Mana: ManaCost{Generic: 1, Symbols: Mana{ColorGreen: 1}}}, 0)

	return []costCall{
		{name: "commanderIdentityColors", do: func(c *Game) any {
			return []colorSet{code.commanderIdentityColors(c, p), code.commanderIdentityColors(c, q)}
		}},
		{name: "colorsCouldProduce", do: func(c *Game) any {
			return []colorSet{
				code.colorsCouldProduce(c, forest),
				code.colorsCouldProduce(c, signet),
				code.colorsCouldProduce(c, fellwar),
				code.colorsCouldProduce(c, oppLand),
			}
		}},
		{name: "manaAvailable_and_sources", do: func(c *Game) any {
			act := c.activationRulesNow(p)
			return []string{
				sourcesKey(code.manaAvailable(c, p)),
				sourcesKey(code.manaSources(c, p, true)),
				sourcesKey(code.manaSourcesWith(c, p, false, &act)),
			}
		}},
		{name: "checkTap_and_canTapForMana", do: func(c *Game) any {
			return []any{
				errKey(code.checkTap(c, forest)), code.canTapForMana(c, forest),
				errKey(code.checkTap(c, bears)), code.canTapForMana(c, bears),
			}
		}},
		{name: "checkManaSource", do: func(c *Game) any {
			return []string{
				errKey(code.checkManaSource(c, p, forest)),
				errKey(code.checkManaSource(c, q, forest)),
				errKey(code.checkManaSource(c, p, oppLand)),
			}
		}},
		{name: "tapForMana_forest", do: func(c *Game) any {
			return errKey(code.tapForMana(c, p, forest, ManaChoice{}))
		}},
		{name: "tapCandidates_sacrificable_checkNamed", do: func(c *Game) any {
			return []any{
				code.tapCandidates(c, p, frigate, tapCost),
				code.sacrificeCandidates(c, p, frigate, sacCost),
				slices.Collect(code.sacrificable(c, p, frigate, sacCost)),
				errKey(code.checkNamed(c, p, frigate, tapCost, []ObjectID{bears})),
				errKey(code.checkNamed(c, p, frigate, sacCost, []ObjectID{bears})),
				errKey(code.checkNamed(c, p, frigate, Cost{}, nil)),
			}
		}},
		{name: "countersAmong_counterOptions_announceCounters", do: func(c *Game) any {
			pay := paying(Cost{RemoveCountersAmong: amongCost}, 0)
			return []any{
				code.countersAmong(c, p, bears, amongCost),
				code.counterOptions(c, bears, forest),
				paymentKey(code.announceCounters(c, p, bears, pay)),
			}
		}},
		{name: "canAfford_checkCost_checkAffordable", do: func(c *Game) any {
			sources := code.manaAvailable(c, p)
			return []any{
				code.canAfford(c, p, bears, manaCost, 0, sources),
				errKey(code.checkCost(c, p, bears, manaCost, 0, sources)),
				errKey(code.checkCostAtStage(c, p, bears, manaCost, 1, sources)),
				errKey(code.checkAffordable(c, p, bears, phyCost, 0)),
			}
		}},
		{name: "payWithManaAbilities", acts: true, do: func(c *Game) any {
			got, err := code.payWithManaAbilities(c, p, bears, manaCost, 0, false)
			return []string{paymentKey(got), errKey(err)}
		}},
		{name: "payDuringResolution", acts: true, do: func(c *Game) any {
			return code.payDuringResolution(c, p, tomb, paying(Cost{Mana: ManaCost{Generic: 2}}, 0))
		}},
		{name: "pay_and_payCost", acts: true, do: func(c *Game) any {
			AddMana(c, p, ColorGreen)
			AddMana(c, p, ColorBlue)
			code.pay(c, p, island, ManaCost{Generic: 1, Symbols: Mana{ColorGreen: 1}})
			AddMana(c, p, ColorGreen)
			code.payCost(c, p, bears, paying(Cost{Mana: ManaCost{Symbols: Mana{ColorGreen: 1}}, Tap: true, RemoveCounters: model.CounterCost{Kind: CounterKindPlusOnePlusOne, N: 1}}, 0), 0)
			return nil
		}},
		{name: "sacrificeAsCost", acts: true, do: func(c *Game) any {
			code.sacrificeAsCost(c, bears)
			return nil
		}},
		{name: "mayPayLife_inGame_and_others", do: func(c *Game) any {
			var res []bool
			for pid := range c.players.Count() {
				res = append(res, code.mayPayLife(c, pid, 2, bears))
			}
			return res
		}},
	}
}

// costCall is one call of the costs or mana mechanic on a clone of the game.
type costCall struct {
	name string
	acts bool
	do   func(c *Game) any
}

// scriptChooser overrides specific choice actions while recording scripted choices into the underlying side
// and delegating unhandled choices to base.
type scriptChooser struct {
	base   Chooser
	decide func(c Choice) (chosen []int, handled bool)
}

func (s *scriptChooser) Choose(g *Game, c Choice) ([]int, bool) {
	if chosen, ok := s.decide(c); ok {
		if rec, ok := s.base.(*side); ok {
			rec.choices = append(rec.choices, fmt.Sprintf("%+v: %v", c, chosen))
		}
		return chosen, true
	}
	return s.base.Choose(g, c)
}

// cameCosts runs each call on its own clone and collects comparable results, fingerprints, and object states.
func cameCosts(g *Game, calls []costCall) []any {
	var came []any
	for _, c := range calls {
		clone := g.Clone()
		came = append(came, c.name, c.do(clone), string(clone.fingerprint(nil)), (&side{game: clone}).objects())
	}
	return came
}

// mustSampleCosts returns one in thirty-two played corpus states plus the named hand-built states.
func mustSampleCosts(t *testing.T, named ...string) []state {
	t.Helper()

	states := mustCorpus(t)
	built := slices.IndexFunc(states, func(s state) bool { return strings.HasSuffix(s.name, " set up") })
	var sampled []state
	for i, s := range states {
		if i < built && i%32 == 0 || slices.ContainsFunc(named, func(n string) bool { return strings.HasSuffix(s.name, " "+n) }) {
			sampled = append(sampled, s)
		}
	}
	for _, n := range named {
		if !slices.ContainsFunc(sampled, func(s state) bool { return strings.HasSuffix(s.name, " "+n) }) {
			t.Fatalf("no state of the corpus is %q", n)
		}
	}
	return sampled
}

// inactiveCostCalls returns the names of calls marked acts that leave the game unchanged and ask no choice.
func inactiveCostCalls(t *testing.T, s state, calls func(g *Game) []costCall) []string {
	t.Helper()

	on := mustClone(t, s)
	g := on.game.Clone()
	var inactive []string
	for _, c := range calls(g) {
		if !c.acts {
			continue
		}
		clone := g.Clone()
		before, asked := string(clone.fingerprint(nil)), len(on.choices)
		c.do(clone)
		if string(clone.fingerprint(nil)) == before && len(on.choices) == asked {
			inactive = append(inactive, c.name)
		}
	}
	return inactive
}

func errKey(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%T:%v", err, err)
}

func sourcesKey(sources []manaSource) string {
	return fmt.Sprintf("%+v", sources)
}

func paymentKey(p payment) string {
	return fmt.Sprintf("mana=%+v tap=%v sac=%v life=%+v rc=%+v pc=%+v amongN=%d removed=%+v phyLife=%d spend=%v",
		p.Mana, p.Tap, p.SacrificeSelf, p.Life, p.RemoveCounters, p.PutCounters, p.RemoveCountersAmong.N, p.removed, p.phyrexianLife, p.spend)
}

func inGamePair(g *Game) (p, q PlayerID) {
	p = g.players.NextInGame(g.turn.Active())
	if g.players.InGame(g.turn.Active()) {
		p = g.turn.Active()
	}
	return p, g.players.NextInGame(p)
}

func mustCatalogAll(t *testing.T) *Catalog {
	t.Helper()

	cat, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	return cat
}
