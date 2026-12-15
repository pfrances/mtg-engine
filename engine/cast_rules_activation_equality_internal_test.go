package engine

import (
	"fmt"
	"iter"
	"slices"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestCastRulesAndActivationDoAsTheGameDid checks that the castRules and activation mechanics do what the old Game methods
// they replace do, on sampled corpus states (#277). It goes with the old code.
func TestCastRulesAndActivationDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSampleCast(t, "set up", "a batch open", "resolving", "life ruled", "a player gone before their turn") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			for _, name := range inactiveCastCalls(t, s, oldCastActivation.corpusCalls) {
				t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, name)
			}
			if diff := mustCompare(t, s, oldCastActivation.runCorpus, newCastActivation.runCorpus); diff != "" {
				t.Errorf("%s: old and new castRules/activation differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// TestCastRulesAndActivationTargetedFixtures checks every branch of the castRules and activation mechanics on focused
// real-card fixtures (#277).
func TestCastRulesAndActivationTargetedFixtures(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name  string
		build func(t *testing.T) *Game
		calls func(code castActivationCode, g *Game) []castCall
	}{
		{name: "forms_ways_and_cast_state", build: mustCastRulesGame, calls: formsAndCastStateCalls},
		{name: "cast_rules_collection_and_permits", build: mustCastRulesGame, calls: castRulesAndPermitsCalls},
		{name: "commander_and_additional_costs", build: mustCommanderCastGame, calls: commanderAndPaidCalls},
		{name: "land_playing", build: mustCastRulesGame, calls: landPlayingCalls},
		{name: "activation_rules_and_abilities", build: mustActivationGame, calls: activationDetailCalls},
		{name: "loyalty_on_a_later_turn", build: mustActivationGameOnTurn3, calls: laterTurnLoyaltyCalls},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			s := state{name: tc.name, game: tc.build(t), playedOn: map[string]bool{}}
			for _, name := range inactiveCastCalls(t, s, func(g *Game) []castCall { return tc.calls(oldCastActivation, g) }) {
				t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, name)
			}
			if diff := mustCompare(t, s,
				func(g *Game) any { g = g.Clone(); return cameCast(g, tc.calls(oldCastActivation, g)) },
				func(g *Game) any { g = g.Clone(); return cameCast(g, tc.calls(newCastActivation, g)) },
			); diff != "" {
				t.Errorf("%s: old and new castRules/activation differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

func mustCastRulesGame(t *testing.T) *Game {
	t.Helper()

	// The card of TestRule305_1_APermissionToPlayLandsReadsWhenTheLandIsPlayed (#179), whose permission reads whose turn it is, its number, its step and the timing (116.2a, 305.1).
	season := model.Permanent(model.CopiableValues{
		Name: "Test Season", Types: model.NewTypeSet(CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{
				From: zoneLibrary,
				Lands: func(v model.View, c model.Casting) bool {
					return c.Active == v.You() && c.Turn == 2 && c.Step == model.StepPrecombatMain && c.SorceryTiming
				},
			}}}}},
		},
	})
	cat, err := NewCatalog(append(cards.All(), season)...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	cfg := Config{Format: FormatNoCommander, Catalog: cat}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Library: []string{"Forest", "Island", "Plains"}},
		{Library: []string{"Swamp", "Mountain", "Forest"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	advanceToMain(g)
	return g
}

func mustCommanderCastGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Commanders: []string{"Breena, the Demagogue"}, Library: []string{"Plains", "Swamp"}},
		{Commanders: []string{"Khorvath Brightflame"}, Library: []string{"Mountain", "Plains"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	advanceToMain(g)
	return g
}

func mustActivationGame(t *testing.T) *Game {
	t.Helper()

	cfg := Config{Format: FormatNoCommander, Catalog: mustCatalogAll(t)}
	g, err := NewGameWithoutOpeningHands(cfg, []Deck{
		{Library: []string{"Swamp", "Mountain", "Forest", "Island"}},
		{Library: []string{"Plains", "Swamp", "Forest"}},
	})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	advanceToMain(g)
	return g
}

// mustActivationGameOnTurn3 is [mustActivationGame] in the precombat main phase of turn 3, player 0's second turn.
func mustActivationGameOnTurn3(t *testing.T) *Game {
	t.Helper()

	g := mustActivationGame(t)
	for g.turn.Number() < 3 || g.turn.Step() != StepPrecombatMain {
		g.PassPriority()
	}
	return g
}

func advanceToMain(g *Game) {
	for g.turn.Step() != StepPrecombatMain {
		g.PassPriority()
	}
}

func formsAndCastStateCalls(code castActivationCode, g *Game) []castCall {
	const p PlayerID = 0
	farAwayHand := PutInHand(g, p, "Far // Away")[0]
	farAwayGY := putInGraveyard(g, PutInHand(g, p, "Far // Away")[0])
	giant := PutInHand(g, p, "Bonecrusher Giant")[0]
	sink := PutInHand(g, p, "Sink into Stupor")[0]
	veteran := PutInHand(g, p, "Lunarch Veteran")[0]
	rollicker := PutInHand(g, p, "Nyxborn Rollicker")[0]
	forest := PutInHand(g, p, "Forest")[0]
	qBears := PutInHand(g, 1, "Grizzly Bears")[0]

	handPerm := model.CastPermission{From: zoneHand, Spells: model.AnySpell}

	return []castCall{
		{name: "formsFrom_all_layouts", do: func(c *Game) any {
			return [][]model.Form{
				code.formsFrom(c, farAwayHand), // split + fuse from hand
				code.formsFrom(c, farAwayGY),   // split without fuse from graveyard
				code.formsFrom(c, giant),       // normal + adventure
				code.formsFrom(c, sink),        // MDFC front + back
				code.formsFrom(c, veteran),     // TDFC front only (back is transformed-only)
				code.formsFrom(c, forest),      // normal only
			}
		}},
		{name: "spellForms_cached_and_excludes_lands", do: func(c *Game) any {
			ccSink := newCastCtx(p, sink)
			first := code.spellForms(c, ccSink)
			second := code.spellForms(c, ccSink) // formsRead == true cache path
			return [][]model.Form{
				first,
				second,
				code.spellForms(c, newCastCtx(p, forest)),
				code.spellForms(c, newCastCtx(p, giant)),
			}
		}},
		{name: "transformedForms_tdfc_normal_and_land_back", do: func(c *Game) any {
			normal := code.transformedForms(c, newCastCtx(p, giant))
			tdfc := code.transformedForms(c, newCastCtx(p, veteran))
			landBack := PutInHand(c, p, "Sidequest: Catch a Fish")[0] // its back face is a land, Cooking Campsite
			tdfcAsLand := code.transformedForms(c, newCastCtx(p, landBack))
			return [][]model.Form{normal, tdfc, tdfcAsLand}
		}},
		{name: "castState_normal_bestow_and_unknown_alt", do: func(c *Game) any {
			stNormal := code.castState(c, rollicker, p, CastWay{From: zoneHand, Form: model.FormNormal})
			stBestow := code.castState(c, rollicker, p, CastWay{From: zoneHand, AlternativeCost: model.AlternativeCostKindBestow, Form: model.FormNormal})
			stOtherAlt := code.castState(c, rollicker, p, CastWay{From: zoneHand, AlternativeCost: model.AlternativeCostKindWarp, Form: model.FormNormal})
			stOfQ := code.castState(c, qBears, 1, CastWay{From: zoneHand, Form: model.FormNormal}) // its caster, not player 0, controls it (601.2a)
			stAdventure := code.castState(c, giant, p, CastWay{From: zoneHand, Form: model.FormAdventure})
			return []any{
				stNormal.Zone, stNormal.Form, stNormal.Controller, stNormal.Becomes != nil,
				stBestow.Zone, stBestow.Form, stBestow.Controller, stBestow.Becomes != nil,
				stOtherAlt.Becomes != nil,
				stOfQ.Controller,
				stAdventure.Form,
			}
		}},
		{name: "waysThrough_normal_and_bestow", do: func(c *Game) any {
			return []string{
				waysKey(code.waysThrough(c, rollicker, model.FormNormal, handPerm)),
				waysKey(code.waysThrough(c, giant, model.FormAdventure, handPerm)),
			}
		}},
		{name: "chooseForm_single_and_multiple_with_dedup", do: func(c *Game) any {
			wNormal := CastWay{From: zoneHand, Form: model.FormNormal}
			wAdv := CastWay{From: zoneHand, Form: model.FormAdventure}
			prompts := 0
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionCast {
					prompts++
					if len(ch.Options) == 2 {
						return []int{1}, true
					}
				}
				return nil, false
			}}
			one := code.chooseForm(c, p, []candidate{{Way: wNormal, id: giant}, {Way: wNormal, id: giant}}, giant)
			promptsAfterOne := prompts
			two := code.chooseForm(c, p, []candidate{
				{Way: wAdv, id: giant},
				{Way: wNormal, id: giant},
				{Way: wAdv, id: giant},
			}, giant)
			return []any{one, promptsAfterOne, two, prompts}
		}},
	}
}

func castRulesAndPermitsCalls(code castActivationCode, g *Game) []castCall {
	const p, q PlayerID = 0, 1
	pHand := PutInHand(g, p, "Grizzly Bears")[0]
	qHand := PutInHand(g, q, "Grizzly Bears")[0]
	pGY := putInGraveyard(g, PutInHand(g, p, "Nova Hellkite")[0]) // has Own warp permission
	pExile := exileCard(g, PutInHand(g, p, "Grizzly Bears")[0])
	qExile := exileCard(g, PutInHand(g, q, "Grizzly Bears")[0])
	PutOntoBattlefield(g, p, "Kess, Dissident Mage")
	PutOntoBattlefield(g, p, "Bolas's Citadel")
	PutOntoBattlefield(g, p, "Chromatic Orrery")
	// Hostage Taker's permission to cast the card it exiled, which covers that card alone.
	taker := PutOntoBattlefield(g, p, "Hostage Taker")
	Create(g, taker, p, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
		Scope: model.TheseObjects{qExile},
		Mod:   model.CastPermission{From: zoneExile, Spells: model.AnySpell, Spend: model.SpendAsThoughAnyType},
	}}})

	return []castCall{
		{name: "checkCasting_valid_and_invalid_with_and_without_checks", do: func(c *Game) any {
			valid := model.ScopedRulesMod{Mod: model.CastPermission{From: zoneHand, Spells: model.AnySpell}}
			// Invalid CastPermission: missing Spells filter fails CastRules.Check().
			invalid := model.ScopedRulesMod{Mod: model.CastPermission{From: zoneHand}}
			var reported []string
			c.checks.Cards = true
			c.checks.Report = func(err error) { reported = append(reported, err.Error()) }
			okValid := code.checkCasting(c, pHand, valid)
			okInvalidChecked := code.checkCasting(c, pHand, invalid)
			reportedChecked := len(reported)
			c.checks.Cards = false
			okInvalidUnchecked := code.checkCasting(c, pHand, invalid)
			return []any{okValid, okInvalidChecked, okInvalidUnchecked, reportedChecked, len(reported)}
		}},
		{name: "castable_nonempty_and_empty_library", do: func(c *Game) any {
			withLib := code.castable(c, p)
			// Empty p's library to test the len(library) == 0 branch.
			for len(c.objects.Library(p)) > 0 {
				top := c.objects.Library(p)[len(c.objects.Library(p))-1]
				PutIntoGraveyard(c, top)
			}
			emptyLib := code.castable(c, p)
			return [][]ObjectID{withLib, emptyLib}
		}},
		{name: "availableTo_all_zones", do: func(c *Game) any {
			lib := c.objects.Library(p)
			bottomLib, topLib := lib[0], lib[len(lib)-1]
			return []bool{
				code.availableTo(c, pHand, p),     // own hand: true
				code.availableTo(c, qHand, p),     // opponent hand: false
				code.availableTo(c, pExile, p),    // shared exile (own): true
				code.availableTo(c, qExile, p),    // shared exile (opponent): true
				code.availableTo(c, topLib, p),    // top of own library: true
				code.availableTo(c, bottomLib, p), // non-top of own library: false
			}
		}},
		{name: "rules_castingRulesIn_and_castingRulesFor", do: func(c *Game) any {
			var buf [32]rules.Effect
			shared := code.castingRulesIn(c, c.rulesEffectsInto(buf[:0]))
			// Uncached with nil shared (walks effects), with pre-set shared, cached cc.in, and granted permission.
			ccWalk := newCastCtx(p, pGY) // Nova Hellkite has Own rules
			rWalk := code.rules(c, ccWalk)
			rCached := code.rules(c, ccWalk)
			granted := &rules.Rule[model.CastPermission]{
				Ref:  rules.Ref{Origin: rules.OriginInstruction, Source: pHand},
				View: c.view(pHand, p),
				Mod:  model.CastPermission{From: zoneExile, Spells: model.AnySpell},
			}
			ccGranted := &castCtx{p: p, id: pExile, shared: shared, mode: castMode{duringResolution: true, granted: granted}}
			rGranted := code.rules(c, ccGranted)
			// Also test a multi-form card with Own rules (Lunarch Veteran has Disturb on front face).
			vet := PutInHand(c, p, "Lunarch Veteran")[0]
			rVet := code.castingRulesFor(c, &castCtx{p: p, id: vet, shared: shared})
			// And a card of player 1, whose "you" of the game's rules is theirs (109.5).
			rOfQ := code.castingRulesFor(c, &castCtx{p: q, id: qHand, shared: shared})
			// The card Hostage Taker exiled and another card in exile, which its permission doesn't cover.
			rTaken := code.castingRulesFor(c, &castCtx{p: p, id: qExile, shared: shared})
			rNotTaken := code.castingRulesFor(c, &castCtx{p: p, id: pExile, shared: shared})
			return []string{
				castingRulesKey(shared),
				castingRulesKey(rWalk),
				castingRulesKey(rCached),
				castingRulesKey(rGranted),
				castingRulesKey(rVet),
				castingRulesKey(rOfQ),
				castingRulesKey(rTaken),
				castingRulesKey(rNotTaken),
			}
		}},
		{name: "permits_all_conditions", do: func(c *Game) any {
			ref1 := rules.Ref{Origin: rules.OriginStatic, Source: pHand, Index: 1}
			ref2 := rules.Ref{Origin: rules.OriginStatic, Source: pHand, Index: 2}
			c.castThisTurn = append(c.castThisTurn, spellCast{player: p, spell: c.objectOf(pHand), via: ref2}, spellCast{player: p, spell: c.objectOf(pGY), via: ref1})
			vP := c.view(pHand, p)
			base := model.Casting{Player: p, Active: p, Turn: 2}
			otherTurn := model.Casting{Player: p, Active: q, Turn: 2}

			pOnYourTurn := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{OnYourTurn: true, Spells: model.AnySpell}}
			pAfterTurn := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{AfterTurn: 2, Spells: model.AnySpell}}
			pAfterTurnOk := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{AfterTurn: 1, Spells: model.AnySpell}}
			pFilterFalse := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{Spells: func(model.View, model.Casting) bool { return false }}}
			pPerTurn1 := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{PerTurn: 1, Spells: model.AnySpell}}
			pPerTurn2 := &rules.Rule[model.CastPermission]{Ref: ref1, View: vP, Mod: model.CastPermission{PerTurn: 2, Spells: model.AnySpell}}

			return []bool{
				code.permits(c, pOnYourTurn, otherTurn), // false: not your turn
				code.permits(c, pOnYourTurn, base),      // true: your turn, PerTurn == 0
				code.permits(c, pAfterTurn, base),       // false: Turn (2) <= AfterTurn (2)
				code.permits(c, pAfterTurnOk, base),     // true: Turn (2) > AfterTurn (1)
				code.permits(c, pFilterFalse, base),     // false: Spells filter false
				code.permits(c, pPerTurn1, base),        // false: used (1) >= PerTurn (1)
				code.permits(c, pPerTurn2, base),        // true: used (1) < PerTurn (2)
			}
		}},
	}
}

func commanderAndPaidCalls(code castActivationCode, g *Game) []castCall {
	const p, q PlayerID = 0, 1
	pCmd := g.objects.CommandZone(p)[0]
	qCmd := g.objects.CommandZone(q)[0]
	bearsHand := PutInHand(g, p, "Grizzly Bears")[0]
	bears1 := PutOntoBattlefield(g, p, "Grizzly Bears")
	bears2 := PutOntoBattlefield(g, p, "Grizzly Bears")
	oppBears := PutOntoBattlefield(g, q, "Grizzly Bears")
	embrace := PutInHand(g, p, "Embrace Oblivion")[0]
	closeEnc := PutInHand(g, p, "Close Encounter")[0]
	warped := exileCard(g, PutInHand(g, p, "Nova Hellkite")[0])
	g.objects.MarkWarped(warped)
	chooseFilter := g.layers.Copiable((*layerInput)(g), closeEnc, model.FormNormal).Additional.Choose

	return []castCall{
		{name: "castCommander_errors", do: func(c *Game) any {
			// Move p's commander to the battlefield (avoids 903.9b hand-replacement) to test !InCommandZone when IsCommander && Owner == p.
			c2 := c.Clone()
			pCmdBF := c2.zoneChanges.move((*zoneChangesPort)(c2), objects.ZoneMove{ID: pCmd, Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: p}}).Became
			c3 := c.Clone()
			c3.zoneChanges.putAbility((*zoneChangesPort)(c3), bears1, &cardtext.ActivatedDef{}, p)
			return []string{
				errKey(code.castCommander(c, 99, pCmd, CastChoices{})),     // ErrUnknownPlayer
				errKey(code.castCommander(c, q, qCmd, CastChoices{})),      // ErrNoPriority
				errKey(code.castCommander(c, p, bearsHand, CastChoices{})), // not in command zone, not a commander
				errKey(code.castCommander(c2, p, pCmdBF, CastChoices{})),   // own commander on battlefield, not in command zone
				errKey(code.castCommander(c, p, qCmd, CastChoices{})),      // opponent's commander
				errKey(code.castCommander(c, p, pCmd, CastChoices{X: -1})), // reaches castSpell (ErrIllegalX)
				errKey(code.castCommander(c3, p, pCmd, CastChoices{})),     // a creature with an ability on the stack: not a time to cast it (117.1a)
			}
		}},
		{name: "castable_with_the_command_zone", do: func(c *Game) any {
			return code.castable(c, p) // the commander is among them (903.8)
		}},
		{name: "castCommander_success", acts: true, do: func(c *Game) any {
			for range 2 {
				AddMana(c, p, ColorWhite)
				AddMana(c, p, ColorBlack)
			}
			return errKey(code.castCommander(c, p, pCmd, CastChoices{}))
		}},
		{name: "choosable_nil_full_and_early_break", do: func(c *Game) any {
			var first []ObjectID
			for id := range code.choosable(c, p, closeEnc, Cost{Choose: chooseFilter}) {
				first = append(first, id)
				if len(first) == 1 {
					break
				}
			}
			return [][]ObjectID{
				slices.Collect(code.choosable(c, p, closeEnc, Cost{})),
				slices.Collect(code.choosable(c, p, closeEnc, Cost{Choose: chooseFilter})),
				first,
			}
		}},
		{name: "paidCandidates_and_checkPaid_all_branches", do: func(c *Game) any {
			return []any{
				code.paidCandidates(c, p, bearsHand, model.FormNormal),
				code.paidCandidates(c, p, embrace, model.FormNormal),
				code.paidCandidates(c, p, closeEnc, model.FormNormal),
				errKey(code.checkPaid(c, p, bearsHand, model.FormNormal, nil)),
				errKey(code.checkPaid(c, p, bearsHand, model.FormNormal, []ObjectID{bears1})),
				errKey(code.checkPaid(c, p, embrace, model.FormNormal, nil)),
				errKey(code.checkPaid(c, p, embrace, model.FormNormal, []ObjectID{bears1, bears2})),
				errKey(code.checkPaid(c, p, embrace, model.FormNormal, []ObjectID{oppBears})),
				errKey(code.checkPaid(c, p, embrace, model.FormNormal, []ObjectID{bears1})),
				errKey(code.checkPaid(c, p, closeEnc, model.FormNormal, []ObjectID{warped})),
				errKey(code.checkPaid(c, p, closeEnc, model.FormNormal, []ObjectID{oppBears})),
			}
		}},
	}
}

func landPlayingCalls(code castActivationCode, g *Game) []castCall {
	const p, q PlayerID = 0, 1
	forestHand := PutInHand(g, p, "Forest")[0]
	forestGY := putInGraveyard(g, PutInHand(g, p, "Forest")[0])
	sinkHand := PutInHand(g, p, "Sink into Stupor")[0]
	bearsHand := PutInHand(g, p, "Grizzly Bears")[0]
	qForestHand := PutInHand(g, q, "Forest")[0]
	gone := PutInHand(g, p, "Forest")[0]
	g.zoneChanges.removeObject((*zoneChangesPort)(g), gone)

	return []castCall{
		{name: "isLandFace_and_landFaces_all_branches", do: func(c *Game) any {
			// Put an ability of a land (Kavaron, Memorial World) on the stack with a stack LandPermission so only IsAbility excludes it.
			kavaron := PutOntoBattlefield(c, p, "Kavaron, Memorial World")
			_, a := firstActivated(c, kavaron)
			ab := c.zoneChanges.putAbility((*zoneChangesPort)(c), kavaron, a, p)
			Create(c, kavaron, p, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.LandPermission{From: zoneStack, Lands: model.AnyCard}}}})
			return []any{
				code.isLandFace(c, forestHand, model.FormNormal),
				code.isLandFace(c, forestHand, model.FormBackFace),
				code.isLandFace(c, sinkHand, model.FormNormal),
				code.isLandFace(c, sinkHand, model.FormBackFace),
				code.isLandFace(c, bearsHand, model.FormNormal),
				code.landFaces(c, newCastCtx(p, gone)),        // Gone
				code.landFaces(c, newCastCtx(p, ab)),          // IsAbility
				code.landFaces(c, newCastCtx(p, bearsHand)),   // no land faces
				code.landFaces(c, newCastCtx(p, qForestHand)), // unavailable opponent hand
				code.landFaces(c, newCastCtx(p, forestGY)),    // no permission from GY
				code.landFaces(c, newCastCtx(p, forestHand)),  // normal land from hand
				code.landFaces(c, newCastCtx(p, sinkHand)),    // MDFC back face land from hand
			}
		}},
		{name: "playLand_errors", do: func(c *Game) any {
			errUnknown := code.playLand(c, 99, forestHand, model.FormNormal)
			errNoPrio := code.playLand(c, q, qForestHand, model.FormNormal)
			// p has priority with a non-empty stack: !CanActAtSorcerySpeed(p) rejects the land play.
			cStack := c.Clone()
			frigate := PutOntoBattlefield(cStack, p, "Lumen-Class Frigate")
			cStack.zoneChanges.putAbility((*zoneChangesPort)(cStack), frigate, activatedAt(cStack.characteristics(frigate), 0), p)
			errNotSorcery := code.playLand(cStack, p, forestHand, model.FormNormal)
			errNotLand := code.playLand(c, p, bearsHand, model.FormNormal)
			errWrongFace := code.playLand(c, p, sinkHand, model.FormNormal)
			errNoPerm := code.playLand(c, p, forestGY, model.FormNormal)
			c.players.PlayedLand(p)
			errAlready := code.playLand(c, p, forestHand, model.FormNormal)
			return []string{errKey(errUnknown), errKey(errNoPrio), errKey(errNotSorcery), errKey(errNotLand), errKey(errWrongFace), errKey(errNoPerm), errKey(errAlready)}
		}},
		{name: "playLand_hand_and_mdfc_back_face", acts: true, do: func(c *Game) any {
			// Advance passes so RetainPriority's reset shows in the fingerprint.
			c.turn.PassPriority((*turnPort)(c))
			c.turn.GivePriority((*turnPort)(c), p)
			err := code.playLand(c, p, sinkHand, model.FormBackFace)
			return errKey(err)
		}},
		{name: "landFaces_opponents_citadel", do: func(c *Game) any {
			PutOntoBattlefield(c, q, "Bolas's Citadel") // lets q play the top of q's library, not p theirs (116.2a, 109.5)
			lib := c.objects.Library(p)
			return code.landFaces(c, newCastCtx(p, lib[len(lib)-1]))
		}},
		{name: "landFaces_reads_turn_step_and_timing", do: func(c *Game) any {
			for c.turn.Number() < 2 || c.turn.Step() != StepPrecombatMain {
				c.PassPriority()
			}
			PutOntoBattlefield(c, q, "Test Season")
			lib := c.objects.Library(q)
			top := lib[len(lib)-1]
			onTurn2 := code.landFaces(c, newCastCtx(q, top)) // q's main phase of turn 2 with the stack empty
			frigate := PutOntoBattlefield(c, q, "Lumen-Class Frigate")
			c.zoneChanges.putAbility((*zoneChangesPort)(c), frigate, activatedAt(c.characteristics(frigate), 0), q)
			withStack := code.landFaces(c, newCastCtx(q, top)) // not a time to cast a sorcery
			return [][]model.Form{onTurn2, withStack}
		}},
		{name: "playLand_from_library_with_citadel", acts: true, do: func(c *Game) any {
			PutOntoBattlefield(c, p, "Bolas's Citadel")
			lib := c.objects.Library(p)
			top := lib[len(lib)-1] // Plains
			err := code.playLand(c, p, top, model.FormNormal)
			return errKey(err)
		}},
	}
}

func activationDetailCalls(code castActivationCode, g *Game) []castCall {
	const p, q PlayerID = 0, 1
	drana := PutOntoBattlefield(g, p, "Drana, Kalastria Bloodchief")
	kellogg := PutOntoBattlefield(g, p, "Kellogg, Dangerous Mind")
	liliana := PutOntoBattlefield(g, p, "Liliana, Death's Majesty")
	frigate := PutOntoBattlefield(g, p, "Lumen-Class Frigate")
	kavaron := PutOntoBattlefield(g, p, "Kavaron, Memorial World")
	PutCounters(g, kavaron, CounterKindCharge, 12) // unlocks Kavaron's "{1}{R}, {T}, Sacrifice a land" ability
	Untap(g, kavaron)
	tekuthal := PutOntoBattlefield(g, p, "Tekuthal, Inquiry Dominus")
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	forest := PutOntoBattlefield(g, p, "Forest")
	oppBears := PutOntoBattlefield(g, q, "Grizzly Bears")
	dranaInHand := PutInHand(g, p, "Drana, Kalastria Bloodchief")[0]

	PutCounters(g, bears, CounterKindPlusOnePlusOne, 3)

	dranaIdx, dranaDef := firstActivated(g, drana)
	_, kelloggDef := firstActivated(g, kellogg)
	lilianaIdx, lilianaDef := firstActivated(g, liliana)
	frigateIdx, _ := firstActivated(g, frigate)
	kavaronIdx := -1
	var kavaronDef *cardtext.ActivatedDef
	for i, h := range g.characteristics(kavaron).Abilities {
		if a, ok := h.Def.(*cardtext.ActivatedDef); ok && a.Cost.SacrificeN.N > 0 {
			kavaronIdx, kavaronDef = i, a
			break
		}
	}
	tekuthalIdx, _ := firstActivated(g, tekuthal)

	return []castCall{
		{name: "activationRules_allows_cost_and_payable", do: func(c *Game) any {
			PutOntoBattlefield(c, q, "Linvala, Keeper of Silence")
			PutOntoBattlefield(c, p, "Grand Abolisher") // blocks q during p's turn (Activations == true)
			PutOntoBattlefield(c, q, "Grand Abolisher") // does not block p during p's turn (Activations == false)
			PutOntoBattlefield(c, p, "Suppression Field")
			PutOntoBattlefield(c, p, "Training Grounds") // creatures' abilities only: not Kavaron's
			PutOntoBattlefield(c, p, "Chromatic Orrery")
			solRing := PutOntoBattlefield(c, p, "Sol Ring") // artifact: not blocked by Linvala, covered by Grand Abolisher only on q's turn

			var buf [32]rules.Effect
			effs := c.rulesEffectsInto(buf[:0])
			// Check on p's turn (Grand Abolisher of q does not block p) and on q's turn (Grand Abolisher blocks p).
			pAct := code.activationRules(c, effs, p)
			qAct := code.activationRulesNow(c, q)
			res := []any{
				pAct.allows(c, drana),   // false (Linvala)
				pAct.allows(c, solRing), // true (not a creature, and q's Grand Abolisher is off-turn)
				pAct.allows(c, solRing), // cache hit in about()
				qAct.allows(c, oppBears),
				fmt.Sprintf("%+v", pAct.cost(c, drana, dranaDef, 2)), // +2 Suppression Field
				fmt.Sprintf("%+v", qAct.cost(c, drana, dranaDef, 2)),
				fmt.Sprintf("%+v", pAct.cost(c, kavaron, kavaronDef, 0)),
				paymentKey(pAct.payable(dranaDef.Cost)),
				paymentKey(qAct.payable(dranaDef.Cost)),
			}
			// Now check a permanent with no cost effects in force (effects.none() == true).
			c2 := g.Clone()
			noEffAct := code.activationRulesNow(c2, p)
			res = append(res, fmt.Sprintf("%+v", noEffAct.cost(c2, drana, dranaDef, 1)))
			return res
		}},
		{name: "canActivateNow_all_branches", do: func(c *Game) any {
			instant := code.canActivateNow(c, p, drana, dranaDef)
			sorceryMain := code.canActivateNow(c, p, kellogg, kelloggDef)
			loyaltyFresh := code.canActivateNow(c, p, liliana, lilianaDef)
			c.objects.SetLoyaltyActivatedTurn(liliana, c.turn.Number())
			loyaltyUsed := code.canActivateNow(c, p, liliana, lilianaDef)
			c.objects.SetLoyaltyActivatedTurn(liliana, c.turn.Number()-1)
			loyaltyPrevTurn := code.canActivateNow(c, p, liliana, lilianaDef)
			// Non-sorcery timing: p does not have sorcery timing on q's turn (or with non-empty stack).
			c.zoneChanges.putAbility((*zoneChangesPort)(c), drana, dranaDef, p)
			sorceryStack := code.canActivateNow(c, p, kellogg, kelloggDef)
			loyaltyStack := code.canActivateNow(c, p, liliana, lilianaDef)
			return []bool{instant, sorceryMain, loyaltyFresh, loyaltyUsed, loyaltyPrevTurn, sorceryStack, loyaltyStack}
		}},
		{name: "activateAbility_all_error_branches", do: func(c *Game) any {
			eUnknown := code.activateAbility(c, 99, drana, dranaIdx, CastChoices{})
			eNoPrio := code.activateAbility(c, q, oppBears, 0, CastChoices{})
			eNoPerm := code.activateAbility(c, p, oppBears, 0, CastChoices{})
			eInHand := code.activateAbility(c, p, dranaInHand, dranaIdx, CastChoices{}) // not a permanent (602.2)
			cPhased := c.Clone()
			cPhased.phasing.phaseOut((*phasingPort)(cPhased), []ObjectID{drana})
			ePhased := code.activateAbility(cPhased, p, drana, dranaIdx, CastChoices{}) // treated as though it doesn't exist (702.26b)
			eNoAb := code.activateAbility(c, p, forest, 0, CastChoices{})               // mana ability, not activated
			eOOB := code.activateAbility(c, p, drana, 99, CastChoices{})
			// Loyalty already activated -> ErrCantActivateNow.
			c.objects.SetLoyaltyActivatedTurn(liliana, c.turn.Number())
			eTiming := code.activateAbility(c, p, liliana, lilianaIdx, CastChoices{})
			c.objects.SetLoyaltyActivatedTurn(liliana, 0)
			// Illegal X -> ErrIllegalX.
			eBadX := code.activateAbility(c, p, liliana, lilianaIdx, CastChoices{X: 1})
			// Missing target -> Announce error.
			eTarget := code.activateAbility(c, p, drana, dranaIdx, CastChoices{X: 0})
			// Illegal paid -> CheckNamed error.
			eNamed := code.activateAbility(c, p, frigate, frigateIdx, CastChoices{Paid: []ObjectID{oppBears}})
			// Unaffordable Tekuthal ({1}{U/P}{U/P}, remove 3 counters) with no mana and CantLoseLife must fail CheckAffordable
			// before AnnounceCounters asks a choice.
			cAff := c.Clone()
			Create(cAff, bears, p, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{Mod: model.CantLoseLife{Players: model.You()}}}})
			affPrompts := 0
			cAff.chooser = &scriptChooser{base: cAff.chooser, decide: func(ch Choice) ([]int, bool) {
				affPrompts++
				return nil, false
			}}
			eMana := code.activateAbility(cAff, p, tekuthal, tekuthalIdx, CastChoices{})
			// Suppression Field makes Drana's {X}{B}{B} cost {2} more, which {B}{B} and a Forest don't pay (602.2b, 601.2f).
			cSup := c.Clone()
			PutOntoBattlefield(cSup, p, "Suppression Field")
			AddMana(cSup, p, ColorBlack)
			AddMana(cSup, p, ColorBlack)
			eSuppressed := code.activateAbility(cSup, p, drana, dranaIdx, CastChoices{X: 0, Targets: [][]Target{{{Object: oppBears}}}})
			// Linvala -> ErrCantActivate.
			PutOntoBattlefield(c, q, "Linvala, Keeper of Silence")
			eProhib := code.activateAbility(c, p, drana, dranaIdx, CastChoices{X: 0, Targets: [][]Target{{{Object: oppBears}}}})
			return []any{
				errKey(eUnknown), errKey(eNoPrio), errKey(eNoPerm), errKey(eInHand), errKey(ePhased), errKey(eNoAb), errKey(eOOB),
				errKey(eTiming), errKey(eBadX), errKey(eTarget), errKey(eNamed), errKey(eMana), affPrompts, errKey(eSuppressed), errKey(eProhib),
			}
		}},
		{name: "activateAbility_payWithManaAbilities_failure", do: func(c *Game) any {
			// Put a Swamp so {B}{B} is affordable with 1 Swamp + 1 Swamp in pool, then stop activating mana abilities in chooser.
			PutOntoBattlefield(c, p, "Swamp")
			AddMana(c, p, ColorBlack)
			c.chooser = &scriptChooser{base: c.chooser, decide: func(ch Choice) ([]int, bool) {
				if ch.Purpose.Action == model.ActionActivateMana {
					return nil, true
				}
				return nil, false
			}}
			err := code.activateAbility(c, p, drana, dranaIdx, CastChoices{X: 0, Targets: [][]Target{{{Object: oppBears}}}})
			return errKey(err)
		}},
		{name: "activateAbility_loyalty_and_x_and_named_costs", acts: true, do: func(c *Game) any {
			// Run sorcery-speed activations (frigate Station, Liliana loyalty) on fresh clones with empty stacks.
			cFrigate := c.Clone()
			eFrigate := code.activateAbility(cFrigate, p, frigate, frigateIdx, CastChoices{Paid: []ObjectID{bears}})
			bearsTapped := cFrigate.objects.Object(bears).Tapped()

			cKavaron := c.Clone()
			AddMana(cKavaron, p, ColorRed)
			AddMana(cKavaron, p, ColorColorless)
			eKavaron := code.activateAbility(cKavaron, p, kavaron, kavaronIdx, CastChoices{Paid: []ObjectID{forest}})
			forestAlive := cKavaron.objects.Permanent(forest) != nil

			// 1. Loyalty ability (+1 on Liliana).
			e1 := code.activateAbility(c, p, liliana, lilianaIdx, CastChoices{})
			// 2. X-cost ability (Drana with X=1 targeting oppBears).
			AddMana(c, p, ColorBlack)
			AddMana(c, p, ColorBlack)
			AddMana(c, p, ColorColorless)
			e2 := code.activateAbility(c, p, drana, dranaIdx, CastChoices{X: 1, Targets: [][]Target{{{Object: oppBears}}}})
			// 3. RemoveCountersAmong cost (Tekuthal removing 3 counters from bears).
			AddMana(c, p, ColorBlue)
			AddMana(c, p, ColorBlue)
			AddMana(c, p, ColorColorless)
			e3 := code.activateAbility(c, p, tekuthal, tekuthalIdx, CastChoices{})
			return []any{
				errKey(eFrigate), bearsTapped, string(cFrigate.fingerprint(nil)), errKey(eKavaron), forestAlive, string(cKavaron.fingerprint(nil)),
				errKey(e1), errKey(e2), errKey(e3),
			}
		}},
	}
}

func laterTurnLoyaltyCalls(code castActivationCode, g *Game) []castCall {
	p := g.turn.Active()
	liliana := PutOntoBattlefield(g, p, "Liliana, Death's Majesty")
	_, lilianaDef := firstActivated(g, liliana)

	return []castCall{
		{name: "canActivateNow_loyalty_activated_on_turn_1", do: func(c *Game) any {
			c.objects.SetLoyaltyActivatedTurn(liliana, 1) // a turn before this one, not "never" (606.3)
			return code.canActivateNow(c, p, liliana, lilianaDef)
		}},
	}
}

func firstActivated(g *Game, id ObjectID) (int, *cardtext.ActivatedDef) {
	for i, h := range g.characteristics(id).Abilities {
		if a, ok := h.Def.(*cardtext.ActivatedDef); ok {
			return i, a
		}
	}
	return -1, nil
}

func exileCard(g *Game, id ObjectID) ObjectID {
	return g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneExile}}).Became
}

func putInGraveyard(g *Game, id ObjectID) ObjectID {
	return g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: layers.ObjectState{Zone: zoneGraveyard}}).Became
}

// activationRulesHandle wraps either old activationRules or new activationSet for equality testing.
type activationRulesHandle struct {
	allows  func(g *Game, source ObjectID) bool
	cost    func(g *Game, source ObjectID, a *cardtext.ActivatedDef, x int) Cost
	payable func(c Cost) payment
}

func oldActivationHandle(r activationRules) activationRulesHandle {
	return activationRulesHandle{
		allows:  func(_ *Game, source ObjectID) bool { return r.allows(source) },
		cost:    func(_ *Game, source ObjectID, a *cardtext.ActivatedDef, x int) Cost { return r.cost(source, a, x) },
		payable: r.payable,
	}
}

func newActivationHandle(r activationSet) activationRulesHandle {
	return activationRulesHandle{
		allows: func(g *Game, source ObjectID) bool { return r.allows((*castingPort)(g), source) },
		cost: func(g *Game, source ObjectID, a *cardtext.ActivatedDef, x int) Cost {
			return r.cost((*castingPort)(g), source, a, x)
		},
		payable: r.payable,
	}
}

// castActivationCode holds the 18 castRules methods and 7 activation methods of one side: old Game methods or the new mechanics.
type castActivationCode struct {
	// castRules (18)
	checkCasting     func(g *Game, source ObjectID, r model.ScopedRulesMod) bool
	castingRulesIn   func(g *Game, effects []rules.Effect) *castingRules
	castable         func(g *Game, p PlayerID) []ObjectID
	chooseForm       func(g *Game, p PlayerID, begin []candidate, resolving ObjectID) CastWay
	castState        func(g *Game, id ObjectID, p PlayerID, way CastWay) layers.ObjectState
	formsFrom        func(g *Game, id ObjectID) []model.Form
	availableTo      func(g *Game, id ObjectID, p PlayerID) bool
	waysThrough      func(g *Game, id ObjectID, form model.Form, perm model.CastPermission) []costedWay
	permits          func(g *Game, perm *rules.Rule[model.CastPermission], c model.Casting) bool
	castCommander    func(g *Game, p PlayerID, id ObjectID, choices CastChoices) error
	castingRulesFor  func(g *Game, cc *castCtx) *castingRules
	spellForms       func(g *Game, cc *castCtx) []model.Form
	transformedForms func(g *Game, cc *castCtx) []model.Form
	rules            func(g *Game, cc *castCtx) *castingRules
	checkPaid        func(g *Game, p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error
	choosable        func(g *Game, p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID]
	paidCandidates   func(g *Game, p PlayerID, id ObjectID, form model.Form) []ObjectID
	landFaces        func(g *Game, cc *castCtx) []model.Form

	// activation (7)
	activateAbility    func(g *Game, p PlayerID, id ObjectID, ability int, choices CastChoices) error
	activationRules    func(g *Game, effects []rules.Effect, p PlayerID) activationRulesHandle
	activationRulesNow func(g *Game, p PlayerID) activationRulesHandle
	activate           func(g *Game, p PlayerID, source ObjectID, a *cardtext.ActivatedDef, cost payment, choices CastChoices)
	canActivateNow     func(g *Game, p PlayerID, id ObjectID, a *cardtext.ActivatedDef) bool
	playLand           func(g *Game, p PlayerID, id ObjectID, face model.Form) error
	isLandFace         func(g *Game, id ObjectID, face model.Form) bool
}

var oldCastActivation = castActivationCode{ //nolint:gochecknoglobals // a read-only table of the test
	checkCasting:     (*Game).checkCasting,
	castingRulesIn:   (*Game).castingRulesIn,
	castable:         (*Game).castable,
	chooseForm:       (*Game).chooseForm,
	castState:        (*Game).castState,
	formsFrom:        (*Game).formsFrom,
	availableTo:      (*Game).availableTo,
	waysThrough:      (*Game).waysThrough,
	permits:          (*Game).permits,
	castCommander:    (*Game).castCommander,
	castingRulesFor:  (*Game).castingRulesFor,
	spellForms:       (*Game).spellForms,
	transformedForms: (*Game).transformedForms,
	rules:            (*Game).rules,
	checkPaid:        (*Game).checkPaid,
	choosable:        (*Game).choosable,
	paidCandidates:   (*Game).paidCandidates,
	landFaces:        (*Game).landFaces,

	activateAbility: (*Game).activateAbility,
	activationRules: func(g *Game, effects []rules.Effect, p PlayerID) activationRulesHandle {
		return oldActivationHandle(g.activationRules(effects, p))
	},
	activationRulesNow: func(g *Game, p PlayerID) activationRulesHandle {
		return oldActivationHandle(g.activationRulesNow(p))
	},
	activate:       (*Game).activate,
	canActivateNow: (*Game).canActivateNow,
	playLand:       (*Game).playLand,
	isLandFace:     (*Game).isLandFace,
}

var newCastActivation = castActivationCode{ //nolint:gochecknoglobals // a read-only table of the test
	checkCasting: func(g *Game, source ObjectID, r model.ScopedRulesMod) bool {
		return g.castRules.checkCasting((*castingPort)(g), source, r)
	},
	castingRulesIn: func(g *Game, effects []rules.Effect) *castingRules {
		return g.castRules.castingRulesIn((*castingPort)(g), effects)
	},
	castable: func(g *Game, p PlayerID) []ObjectID {
		return g.castRules.castable((*castingPort)(g), p)
	},
	chooseForm: func(g *Game, p PlayerID, begin []candidate, resolving ObjectID) CastWay {
		return g.castRules.chooseForm((*castingPort)(g), p, begin, resolving)
	},
	castState: func(g *Game, id ObjectID, p PlayerID, way CastWay) layers.ObjectState {
		return g.castRules.castState((*castingPort)(g), id, p, way)
	},
	formsFrom: func(g *Game, id ObjectID) []model.Form {
		return g.castRules.formsFrom((*castingPort)(g), id)
	},
	availableTo: func(g *Game, id ObjectID, p PlayerID) bool {
		return g.castRules.availableTo((*castingPort)(g), id, p)
	},
	waysThrough: func(g *Game, id ObjectID, form model.Form, perm model.CastPermission) []costedWay {
		return g.castRules.waysThrough((*castingPort)(g), id, form, perm)
	},
	permits: func(g *Game, perm *rules.Rule[model.CastPermission], c model.Casting) bool {
		return g.castRules.permits((*castingPort)(g), perm, c)
	},
	castCommander: func(g *Game, p PlayerID, id ObjectID, choices CastChoices) error {
		return g.castRules.castCommander((*castingPort)(g), p, id, choices)
	},
	castingRulesFor: func(g *Game, cc *castCtx) *castingRules {
		return g.castRules.castingRulesFor((*castingPort)(g), cc)
	},
	spellForms: func(g *Game, cc *castCtx) []model.Form {
		return g.castRules.spellForms((*castingPort)(g), cc)
	},
	transformedForms: func(g *Game, cc *castCtx) []model.Form {
		return g.castRules.transformedForms((*castingPort)(g), cc)
	},
	rules: func(g *Game, cc *castCtx) *castingRules {
		return g.castRules.rules((*castingPort)(g), cc)
	},
	checkPaid: func(g *Game, p PlayerID, id ObjectID, form model.Form, paid []ObjectID) error {
		return g.castRules.checkPaid((*castingPort)(g), p, id, form, paid)
	},
	choosable: func(g *Game, p PlayerID, id ObjectID, c Cost) iter.Seq[ObjectID] {
		return g.castRules.choosable((*castingPort)(g), p, id, c)
	},
	paidCandidates: func(g *Game, p PlayerID, id ObjectID, form model.Form) []ObjectID {
		return g.castRules.paidCandidates((*castingPort)(g), p, id, form)
	},
	landFaces: func(g *Game, cc *castCtx) []model.Form {
		return g.castRules.landFaces((*castingPort)(g), cc)
	},

	activateAbility: func(g *Game, p PlayerID, id ObjectID, ability int, choices CastChoices) error {
		return g.activation.activateAbility((*castingPort)(g), p, id, ability, choices)
	},
	activationRules: func(g *Game, effects []rules.Effect, p PlayerID) activationRulesHandle {
		return newActivationHandle(g.activation.activationRules((*castingPort)(g), effects, p))
	},
	activationRulesNow: func(g *Game, p PlayerID) activationRulesHandle {
		return newActivationHandle(g.activation.activationRulesNow((*castingPort)(g), p))
	},
	activate: func(g *Game, p PlayerID, source ObjectID, a *cardtext.ActivatedDef, cost payment, choices CastChoices) {
		g.activation.activate((*castingPort)(g), p, source, a, cost, choices)
	},
	canActivateNow: func(g *Game, p PlayerID, id ObjectID, a *cardtext.ActivatedDef) bool {
		return g.activation.canActivateNow((*castingPort)(g), p, id, a)
	},
	playLand: func(g *Game, p PlayerID, id ObjectID, face model.Form) error {
		return g.activation.playLand((*castingPort)(g), p, id, face)
	},
	isLandFace: func(g *Game, id ObjectID, face model.Form) bool {
		return g.activation.isLandFace((*castingPort)(g), id, face)
	},
}

func (code castActivationCode) runCorpus(g *Game) any {
	g = g.Clone()
	return cameCast(g, code.corpusCalls(g))
}

func (code castActivationCode) corpusCalls(g *Game) []castCall {
	p, q := inGamePair(g)
	forest := PutInHand(g, p, "Forest")[0]
	sink := PutInHand(g, p, "Sink into Stupor")[0]
	giant := PutInHand(g, p, "Bonecrusher Giant")[0]
	embrace := PutInHand(g, p, "Embrace Oblivion")[0]
	bears := PutOntoBattlefield(g, p, "Grizzly Bears")
	liliana := PutOntoBattlefield(g, p, "Liliana, Death's Majesty")
	lilianaIdx, lilianaDef := firstActivated(g, liliana)
	handPerm := model.CastPermission{From: zoneHand, Spells: model.AnySpell}

	return []castCall{
		{name: "castable_and_availableTo", do: func(c *Game) any {
			return []any{
				code.castable(c, p),
				code.availableTo(c, forest, p),
				code.availableTo(c, forest, q),
			}
		}},
		{name: "forms_and_ways", do: func(c *Game) any {
			return []any{
				code.formsFrom(c, sink),
				code.spellForms(c, newCastCtx(p, sink)),
				code.transformedForms(c, newCastCtx(p, giant)),
				code.isLandFace(c, sink, model.FormBackFace),
				code.landFaces(c, newCastCtx(p, sink)),
				waysKey(code.waysThrough(c, giant, model.FormAdventure, handPerm)),
			}
		}},
		{name: "rules_and_paid", do: func(c *Game) any {
			return []any{
				castingRulesKey(code.rules(c, newCastCtx(p, giant))),
				code.paidCandidates(c, p, embrace, model.FormNormal),
				errKey(code.checkPaid(c, p, embrace, model.FormNormal, []ObjectID{bears})),
			}
		}},
		{name: "activation_reads", do: func(c *Game) any {
			act := code.activationRulesNow(c, p)
			return []any{
				act.allows(c, liliana),
				fmt.Sprintf("%+v", act.cost(c, liliana, lilianaDef, 0)),
				code.canActivateNow(c, p, liliana, lilianaDef),
			}
		}},
		{name: "activate_direct", acts: true, do: func(c *Game) any {
			code.activate(c, p, liliana, lilianaDef, paying(lilianaDef.Cost, 0), CastChoices{})
			return nil
		}},
		{name: "playLand_attempt", do: func(c *Game) any {
			return errKey(code.playLand(c, p, forest, model.FormNormal))
		}},
		{name: "activateAbility_attempt", do: func(c *Game) any {
			return errKey(code.activateAbility(c, p, liliana, lilianaIdx, CastChoices{}))
		}},
		{name: "every_player_attempts", do: func(c *Game) any { // a player who left too, where one has (800.4a)
			var errs []string
			for pl := range c.players.Count() {
				errs = append(errs, errKey(code.playLand(c, pl, forest, model.FormNormal)), errKey(code.activateAbility(c, pl, liliana, lilianaIdx, CastChoices{})))
			}
			return errs
		}},
	}
}

// castCall is one call of the castRules or activation mechanic on a clone of the game.
type castCall struct {
	name string
	acts bool
	do   func(c *Game) any
}

// cameCast runs each call on its own clone and collects comparable results, fingerprints, and object states.
func cameCast(g *Game, calls []castCall) []any {
	var came []any
	for _, c := range calls {
		clone := g.Clone()
		came = append(came, c.name, c.do(clone), string(clone.fingerprint(nil)), (&side{game: clone}).objects())
	}
	return came
}

// inactiveCastCalls returns the names of calls marked acts that leave the game unchanged and ask no choice.
func inactiveCastCalls(t *testing.T, s state, calls func(g *Game) []castCall) []string {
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

func waysKey(ways []costedWay) string {
	parts := make([]string, len(ways))
	for i, w := range ways {
		parts[i] = fmt.Sprintf("%+v", w.CastWay)
	}
	return strings.Join(parts, ";")
}

// castingRulesKey names each rule about casting of each kind by what it is of (613.11) and by the view its filters read: its source and its "you" (109.5).
func castingRulesKey(r *castingRules) string {
	return strings.Join([]string{
		rulesKey("perms", r.perms), rulesKey("prohibs", r.prohibs), rulesKey("flash", r.flash), rulesKey("lands", r.lands),
		rulesKey("costs", r.costs), rulesKey("totals", r.totals), rulesKey("spends", r.spends),
	}, " ")
}

func rulesKey[T any](kind string, rs []rules.Rule[T]) string {
	parts := make([]string, len(rs))
	for i, r := range rs {
		parts[i] = fmt.Sprintf("%+v view(%d,%d)", r.Ref, r.View.Source(), r.View.You())
	}
	return kind + "=[" + strings.Join(parts, ";") + "]"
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

// mustSampleCast returns one in thirty-two played corpus states plus the named hand-built states.
func mustSampleCast(t *testing.T, named ...string) []state {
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

func errKey(err error) string {
	if err == nil {
		return ""
	}
	return fmt.Sprintf("%T:%v", err, err)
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
