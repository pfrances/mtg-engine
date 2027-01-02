package engine_test

import (
	"errors"
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// TestRule119_4_ManaAbilitiesPayNoMoreLifeThanTheirControllerHas checks 119.4, 601.2h, 508.1i: the game counts the life each mana ability asks as it pays a cost with two
// of them. Attacking is taxed {W}{U}, paid with two lands that add one mana of any color for 1 life: with 1 life, one is offered only for the mana the Plains can't add,
// and without the Plains the attack is refused before any mana ability is activated.
func TestRule119_4_ManaAbilitiesPayNoMoreLifeThanTheirControllerHas(t *testing.T) {
	t.Parallel()

	conduit := model.Permanent(model.CopiableValues{
		Name:      "Test Conduit",
		Types:     model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1}, Kind: model.ManaAbilityKindAnyColor}},
	})
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	toll := model.Permanent(model.CopiableValues{
		Name:  "Test Toll",
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: creatures, Mod: model.CantAttackYouUnlessPaid{Mana: model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}}},
		}}}}},
	})

	for _, tc := range []struct {
		name        string
		life        int
		lands       []engine.Permanent // beside the Test Conduits
		wantErr     error
		wantOffered []model.Color
		wantAsked   bool // whether a mana ability is asked for
	}{
		{name: "1_life_and_a_plains", life: 1, lands: []engine.Permanent{{Card: "Plains"}}, wantOffered: []model.Color{model.ColorBlue}, wantAsked: true},
		{name: "2_life_and_a_plains", life: 2, lands: []engine.Permanent{{Card: "Plains"}}, wantOffered: []model.Color{model.ColorWhite, model.ColorBlue}, wantAsked: true},
		{name: "1_life_and_no_plains", life: 1, wantErr: engine.ErrNotEnoughLife},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var offered []model.Color // the colors the lands are first offered for
			asked := false
			cfg := engine.Config{Catalog: mustCatalog(t, conduit, toll), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionActivateMana {
					return nil
				}
				if !asked {
					for _, o := range c.Options {
						if v.Name(o.Object) == "Test Conduit" && !slices.Contains(offered, o.Color) {
							offered = append(offered, o.Color)
						}
					}
				}
				asked = true
				return []int{0}
			}}}
			battlefield := []engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll"), {Card: "Test Conduit"}, {Card: "Test Conduit"}}
			s := startAt(model.StepPrecombatMain, append(battlefield, tc.lands...)...)
			s.Players[0].Life = tc.life
			g := mustStartAt(t, cfg, s)
			mustReachDeclareAttackers(t, g)

			err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

			if !errors.Is(err, tc.wantErr) {
				t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) error = %v, want %v", err, tc.wantErr)
			}
			if !slices.Equal(offered, tc.wantOffered) {
				t.Errorf("Test Conduit was first offered for %v, want %v", offered, tc.wantOffered)
			}
			if asked != tc.wantAsked {
				t.Errorf("DeclareAttackers asked for a mana ability: %t, want %t", asked, tc.wantAsked)
			}
		})
	}
}

// testSource is a land with the mana abilities.
func testSource(name string, abilities ...model.Ability) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeLand), Abilities: abilities})
}

// TestRule601_2h_ACostIsPaidTheWayThatAsksNoMoreThanItCan checks 601.2h, 119.4: of the ways of activating mana abilities that add the same mana, the game pays with one
// that asks what can be paid, listed after one that asks more: {1} with nothing to pay it, 2 life of the 1 there is, or the life another land needs.
func TestRule601_2h_ACostIsPaidTheWayThatAsksNoMoreThanItCan(t *testing.T) {
	t.Parallel()

	colorless := model.Mana{model.ColorColorless: 1}
	free := model.AddsMana(colorless)
	asking := func(cost model.Cost, mana model.Mana) model.ManaAbility {
		return model.ManaAbility{Cost: cost, Kind: model.ManaAbilityKindFixed, Mana: mana}
	}
	conduit := testSource("Test Conduit", model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1}, Kind: model.ManaAbilityKindAnyColor})
	spring := testSource("Test Spring", asking(model.Cost{Tap: true, Life: 1}, model.Mana{model.ColorBlue: 2}))

	for _, tc := range []struct {
		name  string
		toll  model.ManaCost
		lands []*model.OracleCard
	}{
		{name: "no_generic_mana", toll: model.Generic(1), lands: []*model.OracleCard{testSource("Test Filter", asking(model.Cost{Tap: true, Mana: model.Generic(1)}, colorless), free)}},
		{name: "less_life", toll: model.Generic(1), lands: []*model.OracleCard{testSource("Test Shrine", asking(model.Cost{Tap: true, Life: 2}, colorless), free)}},
		{name: "a_land_left_untapped", toll: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 2}}, lands: []*model.OracleCard{conduit, spring}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			own := []*model.OracleCard{testToll(tc.toll)}
			battlefield := []engine.Permanent{{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll")}
			for _, land := range tc.lands {
				own = append(own, land)
				battlefield = append(battlefield, engine.Permanent{Card: land.Front().Name})
			}
			s := startAt(model.StepPrecombatMain, battlefield...)
			s.Players[0].Life = 1
			g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, own...)}, s)
			mustReachDeclareAttackers(t, g)

			if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}}); err != nil {
				t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) returned unexpected error: %v", err)
			}
		})
	}
}

// TestRule119_4b_APlayerBelowZeroLifeStillActivatesManaAbilitiesThatAskNoLife checks 119.4b, 601.2g: at -4 life, kept in the game by a Platinum Angel,
// a player casts a {W} spell with a Plains; a Test Conduit, whose mana asks 1 life, isn't offered toward it.
func TestRule119_4b_APlayerBelowZeroLifeStillActivatesManaAbilitiesThatAskNoLife(t *testing.T) {
	t.Parallel()

	conduit := testSource("Test Conduit", model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1}, Kind: model.ManaAbilityKindAnyColor})
	var offered []string
	cfg := engine.Config{Catalog: mustCatalog(t, conduit), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		for _, o := range c.Options {
			offered = append(offered, v.Name(o.Object))
		}
		return []int{0}
	}}}
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Platinum Angel"}, engine.Permanent{Card: "Test Conduit"}, engine.Permanent{Card: "Plains"})
	s.Players[0].Life = -4
	g := mustStartAt(t, cfg, s)

	mustCastCard(t, g, testGolem(model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1}}))

	if want := []string{"Plains"}; !slices.Equal(offered, want) {
		t.Errorf("mana abilities offered = %v, want %v", offered, want)
	}
}

// TestRule601_2h_ASourceIsNotOfferedForAOneThePoolAlreadyPays checks 601.2g, 601.2h: with {R} floating, which pays the {1} a land asks to add {W}{U},
// a Mountain isn't offered toward a {W}{U} spell.
func TestRule601_2h_ASourceIsNotOfferedForAOneThePoolAlreadyPays(t *testing.T) {
	t.Parallel()

	filter := testSource("Test Filter", model.ManaAbility{
		Cost: model.Cost{Tap: true, Mana: model.Generic(1)}, Kind: model.ManaAbilityKindFixed,
		Mana: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1},
	})
	well := testSource("Test Well", model.AddsMana(model.Mana{model.ColorRed: 1}))
	var offered []string
	cfg := engine.Config{Catalog: mustCatalog(t, filter, well), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action != model.ActionActivateMana {
			return nil
		}
		for _, o := range c.Options {
			offered = append(offered, v.Name(o.Object))
		}
		return []int{0}
	}}}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Test Well"}, engine.Permanent{Card: "Test Filter"}, engine.Permanent{Card: "Mountain"}))
	mustTapForMana(t, g, 0, g.Permanents(0)[0])

	mustCastCard(t, g, testGolem(model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}}))

	if want := []string{"Test Filter"}; !slices.Equal(offered, want) {
		t.Errorf("mana abilities offered = %v, want %v", offered, want)
	}
}

// TestRule601_2h_AnotherSourcesFreeWayPaysTheOneASourceAsks checks 601.2g, 601.2h: of two lands that each add {C} or their color for nothing, or two mana of a color for {1},
// a {W}{W} attack tax is paid with the second's free way and then the first's {1}, though the first is listed before it.
func TestRule601_2h_AnotherSourcesFreeWayPaysTheOneASourceAsks(t *testing.T) {
	t.Parallel()

	filter := func(name string, free, filtered model.Mana) *model.OracleCard {
		return testSource(name, model.AddsMana(free),
			model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.Generic(1)}, Kind: model.ManaAbilityKindFixed, Mana: filtered})
	}
	toll := testToll(model.ManaCost{Symbols: model.Mana{model.ColorWhite: 2}})
	cfg := engine.Config{Catalog: mustCatalog(t, toll,
		filter("Test Sunfilter", model.Mana{model.ColorColorless: 1}, model.Mana{model.ColorWhite: 2}),
		filter("Test Firefilter", model.Mana{model.ColorRed: 1}, model.Mana{model.ColorBlue: 2}))}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll"), engine.Permanent{Card: "Test Sunfilter"}, engine.Permanent{Card: "Test Firefilter"}))
	mustReachDeclareAttackers(t, g)

	if err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}}); err != nil {
		t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) returned unexpected error: %v", err)
	}
}

// TestRule119_4_AnAttackTaxTheLifeCantPayIsRefusedForTheLife checks 106.6, 119.4, 508.1i: with 1 life, two Test Conduits don't pay a {2} attack tax, and the creature
// spell's mana of a Test Reliquary pays none of it, so the declaration is refused for the life.
func TestRule119_4_AnAttackTaxTheLifeCantPayIsRefusedForTheLife(t *testing.T) {
	t.Parallel()

	conduit := testSource("Test Conduit", model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1}, Kind: model.ManaAbilityKindAnyColor})
	s := startAt(model.StepPrecombatMain, engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll"),
		engine.Permanent{Card: "Test Reliquary"}, engine.Permanent{Card: "Test Conduit"}, engine.Permanent{Card: "Test Conduit"})
	s.Players[0].Life = 1
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, conduit, testReliquary(), testToll(model.Generic(2)))}, s)
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

	if !errors.Is(err, engine.ErrNotEnoughLife) {
		t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) error = %v, want %v", err, engine.ErrNotEnoughLife)
	}
}

// TestRule119_4_TheLifeACostAsksIsLeftToPayItsMana checks 119.4, 601.2h, 702.35a: a card is discarded and cast for its madness cost, {W}{U} and 2 life, and each Test
// Conduit adds mana for 1 life. With 3 life, only one of them can be activated, for the color the Plains can't add, and without the Plains the card isn't cast,
// nor is its player asked which half of a hybrid mana symbol of its cost they pay (601.2b).
func TestRule119_4_TheLifeACostAsksIsLeftToPayItsMana(t *testing.T) {
	t.Parallel()

	conduit := testSource("Test Conduit", model.ManaAbility{Cost: model.Cost{Tap: true, Life: 1}, Kind: model.ManaAbilityKindAnyColor})
	whiteBlue := model.ManaCost{Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}}
	hybrid := model.ManaCost{Hybrid: model.HybridMana{model.HybridSymbolWU: 2}}
	order := testOrder(model.Generic(1), model.Do(func(ctx model.Ctx) { ctx.Discard(model.Discarding{N: 1}, ctx.You()) }))

	for _, tc := range []struct {
		name        string
		mana        model.ManaCost
		lands       []engine.Permanent // beside the Test Stone and the Test Conduits
		wantLife    int
		wantOffered []model.Color
		wantAsked   bool // whether a mana ability is asked for as the card is cast
	}{
		{name: "with_a_plains", mana: whiteBlue, lands: []engine.Permanent{{Card: "Plains"}}, wantLife: 0, wantOffered: []model.Color{model.ColorBlue}, wantAsked: true},
		{name: "with_no_plains", mana: whiteBlue, wantLife: 3},
		{name: "with_no_plains_and_hybrid_mana", mana: hybrid, wantLife: 3},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var offered []model.Color // the colors the lands are first offered for
			asked, announced := false, false
			fever := model.Instant(model.CopiableValues{
				Name: "Test Fever", ManaCost: model.Generic(9), Oracle: "Draw nothing.\nMadness—{W}{U}, Pay 2 life.",
				Abilities: append([]model.Ability{model.SpellAbility{Effect: model.Do(func(model.Ctx) {})}}, model.Madness(model.Cost{Mana: tc.mana, Life: 2}, 2)...),
			})
			cfg := engine.Config{Catalog: mustCatalog(t, conduit, fever, order, testStone()), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action == model.ActionPayHybrid {
					announced = true
					return []int{0}
				}
				if c.Purpose.Action != model.ActionActivateMana || v.Stack() == nil {
					return nil
				}
				if len(offered) == 0 {
					for _, o := range c.Options {
						if v.Name(o.Object) == "Test Conduit" && !slices.Contains(offered, o.Color) {
							offered = append(offered, o.Color)
						}
					}
				}
				asked = true
				return []int{0}
			}}}
			battlefield := []engine.Permanent{{Card: "Test Stone"}, {Card: "Test Conduit"}, {Card: "Test Conduit"}}
			s := startAt(model.StepPrecombatMain, append(battlefield, tc.lands...)...)
			s.Players[0].Life = 3
			s.Players[0].Hand = []string{"Test Order", "Test Fever"}
			g := mustStartAt(t, cfg, s)

			if err := g.CastSpell(0, g.Hand(0)[0], engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, Test Order) returned unexpected error: %v", err)
			}
			asked = false
			resolveStack(t, g)

			if got := g.Life(0); got != tc.wantLife {
				t.Errorf("Life(0) = %d, want %d", got, tc.wantLife)
			}
			if !slices.Equal(offered, tc.wantOffered) {
				t.Errorf("Test Conduit was first offered for %v, want %v", offered, tc.wantOffered)
			}
			if asked != tc.wantAsked {
				t.Errorf("a mana ability was asked for: %t, want %t", asked, tc.wantAsked)
			}
			if announced {
				t.Error("a half of a hybrid mana symbol was asked for, want the cast refused before")
			}
		})
	}
}

// TestRule601_2h_AManaAbilityIsOfferedOnlyWithItsOwnCostPayable checks 106.6, 602.2b, 601.2h: a land that adds {W}{U} for {1} isn't offered when the white floating
// is what the spell needs, nor when the floating mana pays only for creature spells and it has no other mana to pay its {1}.
func TestRule601_2h_AManaAbilityIsOfferedOnlyWithItsOwnCostPayable(t *testing.T) {
	t.Parallel()

	filter := testSource("Test Filter", model.ManaAbility{
		Cost: model.Cost{Tap: true, Mana: model.Generic(1)}, Kind: model.ManaAbilityKindFixed,
		Mana: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1},
	})
	white := func(n int) model.ManaCost { return model.ManaCost{Symbols: model.Mana{model.ColorWhite: n}} }

	for _, tc := range []struct {
		name     string
		floated  *model.OracleCard
		lands    []string
		cost     model.ManaCost
		wantCast bool
	}{
		{name: "the_white_is_needed", floated: testSource("Test Well", model.AddsMana(model.Mana{model.ColorWhite: 1})), lands: []string{"Plains"}, cost: white(2), wantCast: true},
		{name: "the_mana_is_restricted", floated: testReliquary(), cost: white(1)},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			offered := false
			cfg := engine.Config{Catalog: mustCatalog(t, filter, tc.floated), Chooser: picker{pick: func(v engine.PlayerView, c choices.Choice) []int {
				if c.Purpose.Action != model.ActionActivateMana {
					return nil
				}
				offered = offered || slices.ContainsFunc(c.Options, func(o choices.Option) bool { return v.Name(o.Object) == "Test Filter" })
				return []int{0}
			}}}
			battlefield := []engine.Permanent{{Card: tc.floated.Front().Name}, {Card: "Test Filter"}}
			for _, land := range tc.lands {
				battlefield = append(battlefield, engine.Permanent{Card: land})
			}
			g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain, battlefield...))
			mustTapForMana(t, g, 0, g.Permanents(0)[0])

			err := g.CastSpell(0, engine.PutCardInHand(g, 0, testGolem(tc.cost)), engine.CastChoices{})

			if (err == nil) != tc.wantCast {
				t.Errorf("CastSpell(0, Test Golem) returned error %v, want cast %t", err, tc.wantCast)
			}
			if offered {
				t.Error("Test Filter was offered, want not offered")
			}
		})
	}
}

// TestRule601_2h_ACostTheFloatingManaPaysAsksForNoMore checks 601.2h: with more mana floating than an instant's {1} takes, the game asks for no mana ability.
func TestRule601_2h_ACostTheFloatingManaPaysAsksForNoMore(t *testing.T) {
	t.Parallel()

	stone := testStone()
	filter := testSource("Test Filter", model.ManaAbility{Cost: model.Cost{Tap: true, Mana: model.Generic(3)}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1}})
	cfg := engine.Config{Catalog: mustCatalog(t, stone, filter), Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionActivateMana {
			t.Errorf("player 0 is asked to activate a mana ability of %v, want their pool to pay", c.Options)
		}
		return nil
	}}}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Test Stone"}, engine.Permanent{Card: "Test Stone"}, engine.Permanent{Card: "Test Stone"}, engine.Permanent{Card: "Test Filter"}))
	lands := g.Permanents(0)
	mustTapForMana(t, g, 0, lands[0])
	mustTapForMana(t, g, 0, lands[1])

	mustCastCard(t, g, testOrder(model.Generic(1), model.Do(func(model.Ctx) {})))

	if tapped, _ := g.IsTapped(lands[2]); tapped {
		t.Error("IsTapped(the third Test Stone) = true, want false")
	}
}

// TestRule106_12a_ATriggeredManaAbilityNeedsItsPermanentTapped checks 106.12, 106.12a: "Whenever you tap a permanent for {G}" doesn't trigger as a mana ability whose
// cost only sacrifices its permanent adds {G}.
func TestRule106_12a_ATriggeredManaAbilityNeedsItsPermanentTapped(t *testing.T) {
	t.Parallel()

	green := model.Mana{model.ColorGreen: 1}
	bloom := model.Permanent(model.CopiableValues{
		Name: "Test Bloom", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.TriggeredManaAbility{TapsFor: model.ColorGreen, Adds: green}},
	})
	seed := model.Permanent(model.CopiableValues{
		Name: "Test Seed", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{model.ManaAbility{Cost: model.Cost{SacrificeSelf: true}, Kind: model.ManaAbilityKindFixed, Mana: green}},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, bloom, seed)},
		startAt(model.StepPrecombatMain, engine.Permanent{Card: "Test Bloom"}, engine.Permanent{Card: "Test Seed"}))

	mustTapForMana(t, g, 0, g.Permanents(0)[1])

	if got := g.ManaInPool(0, model.ColorGreen); got != 1 {
		t.Errorf("ManaInPool(0, G) = %d, want 1", got)
	}
}

// TestRule118_3_APermanentItsCostExilesIsNotSacrificedForThatCostsMana checks 118.3, 601.2h: the permanent a cost exiles can't be sacrificed for mana to pay that
// same cost, as it couldn't be exiled then.
func TestRule118_3_APermanentItsCostExilesIsNotSacrificedForThatCostsMana(t *testing.T) {
	t.Parallel()

	lantern := model.Permanent(model.CopiableValues{
		Name: "Test Lantern", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.ManaAbility{Cost: model.Cost{SacrificeSelf: true}, Kind: model.ManaAbilityKindAnyColor},
			model.ActivatedAbility{Cost: model.Cost{Mana: model.Generic(1), ExileSelf: true}, Effect: model.Do(func(model.Ctx) {})},
		},
	})
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, lantern)}, startAt(model.StepPrecombatMain, engine.Permanent{Card: "Test Lantern"}))
	id := g.Permanents(0)[0]

	if err := g.ActivateAbility(0, id, 1, engine.CastChoices{}); !errors.Is(err, engine.ErrNotEnoughMana) {
		t.Errorf("ActivateAbility() error = %v, want %v", err, engine.ErrNotEnoughMana)
	}
}
