package engine_test

import (
	"errors"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

// testReliquary is a land with "{T}: Add {C}. Spend this mana only to cast a creature spell.".
func testReliquary() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Reliquary", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.ManaAbility{
			Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1},
			Terms: model.ManaTerms{Only: func(_ model.View, use model.ManaUse) bool {
				return use.Spell != nil && use.Spell.Types.Has(model.CardTypeCreature)
			}},
		}},
	})
}

// gameWithReliquary is player 0's main phase with Test Reliquary on the battlefield, its mana in their pool if floated.
func gameWithReliquary(t *testing.T, chooser engine.Chooser, floated bool) *engine.Game {
	t.Helper()

	g := mustNewGameInMainPhaseWith(t, chooser)
	land, err := g.PlayLand(0, engine.PutCardInHand(g, 0, testReliquary()))
	if err != nil {
		t.Fatalf("PlayLand(0, Test Reliquary) returned unexpected error: %v", err)
	}
	if floated {
		if err := g.TapForMana(0, land, engine.ManaChoice{}); err != nil {
			t.Fatalf("TapForMana(0, Test Reliquary) returned unexpected error: %v", err)
		}
	}
	return g
}

// TestRule106_6_RestrictedManaPaysNoCostAskedAsASpellResolves checks 106.6, 118.12a: "Spend this mana only to cast a creature spell" mana, floated or a source's,
// pays none of what a resolving spell asks for, alone or beside a land that pays half of it, so player 0 isn't asked whether to pay it, nor to tap for it.
func TestRule106_6_RestrictedManaPaysNoCostAskedAsASpellResolves(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		floated bool
		lands   []*model.OracleCard
		cost    int
	}{
		{name: "in_the_pool", floated: true, cost: 1},
		{name: "from_a_source", cost: 1},
		{name: "from_a_source_beside_a_land", lands: []*model.OracleCard{testStone()}, cost: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			var asked []model.Action
			g := gameWithReliquary(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
				asked = append(asked, c.Purpose.Action)
				return nil
			}}, tc.floated)
			for _, land := range tc.lands {
				engine.PutCardOntoBattlefield(g, 0, land)
			}
			paid := false
			toll := instant("Toll", model.Do(func(ctx model.Ctx) { paid = ctx.MayPayMana(ctx.You(), model.Generic(tc.cost)) }))
			if err := g.CastSpell(0, engine.PutCardInHand(g, 0, toll), engine.CastChoices{}); err != nil {
				t.Fatalf("CastSpell(0, Toll) returned unexpected error: %v", err)
			}
			asked = nil
			mustResolveStack(t, g)

			if paid || len(asked) > 0 {
				t.Errorf("MayPayMana(0, {%d}) = %t, asking %v, want false, asking nothing", tc.cost, paid, asked)
			}
		})
	}
}

// TestRule106_6_RestrictedManaActivatesNoAbilityItDoesNotName checks 106.6, 602.2b: "Spend this mana only to cast a creature spell" mana, floated or a source's,
// pays no activation cost.
func TestRule106_6_RestrictedManaActivatesNoAbilityItDoesNotName(t *testing.T) {
	t.Parallel()

	for name, floated := range map[string]bool{"in_the_pool": true, "from_a_source": false} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := gameWithReliquary(t, nil, floated)
			shrine := engine.PutCardOntoBattlefield(g, 0, model.Permanent(model.CopiableValues{
				Name: "Test Shrine", Types: model.NewTypeSet(model.CardTypeEnchantment),
				Abilities: []model.Ability{model.ActivatedAbility{Cost: model.Cost{Mana: model.Generic(1)}, Effect: model.Do(func(model.Ctx) {})}},
			}))

			if mustActionOn(t, g, engine.ActionKindActivate, shrine).Payable {
				t.Errorf("Actions(0) lists activating Test Shrine as payable")
			}
			if err := g.ActivateAbility(0, shrine, 0, engine.CastChoices{}); err == nil {
				t.Errorf("ActivateAbility(0, Test Shrine) returned no error, want one: the mana can't be spent on it")
			}
		})
	}
}

// testStone is a land with "{T}: Add {C}.".
func testStone() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Stone", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.AddsMana(model.Mana{model.ColorColorless: 1})},
	})
}

// testGolem is a creature card of the mana cost, and testOrder an instant of the mana cost that does the effect.
func testGolem(cost model.ManaCost) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: "Test Golem", Types: model.NewTypeSet(model.CardTypeCreature), ManaCost: cost, Power: 1, Toughness: 1})
}

func testOrder(cost model.ManaCost, effect model.Effect) *model.OracleCard {
	return model.Instant(model.CopiableValues{Name: "Test Order", ManaCost: cost, Abilities: []model.Ability{model.SpellAbility{Effect: effect}}})
}

// mustCastCard has player 0 put the card in their hand and cast it.
func mustCastCard(t *testing.T, g *engine.Game, card *model.OracleCard) {
	t.Helper()

	if err := g.CastSpell(0, engine.PutCardInHand(g, 0, card), engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the card) returned unexpected error: %v", err)
	}
}

// TestRule601_2h_FloatingRestrictedManaPaysForTheSpellItAllows checks 106.6, 601.2g, 601.2h: the floating mana of a creature spell pays its generic mana, or its {C},
// leaving the pool, and a land beside it isn't tapped.
func TestRule601_2h_FloatingRestrictedManaPaysForTheSpellItAllows(t *testing.T) {
	t.Parallel()

	for name, cost := range map[string]model.ManaCost{
		"generic": model.Generic(1),
		"symbol":  {Symbols: model.Mana{model.ColorColorless: 1}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := gameWithReliquary(t, nil, true)
			stone := engine.PutCardOntoBattlefield(g, 0, testStone())

			mustCastCard(t, g, testGolem(cost))

			if tapped, _ := g.IsTapped(stone); tapped {
				t.Errorf("IsTapped(Test Stone) = true, want false")
			}
			if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
				t.Errorf("ManaInPool(0, Colorless) = %d, want 0", got)
			}
		})
	}
}

// TestRule601_2h_FloatingRestrictedManaAsksForNoMore checks 106.6, 601.2g: the floating restricted {C} pays a creature spell's {1}, so its player isn't asked to tap a land,
// though Test Filter's "{2}, {T}: Add {C}" could take the mana.
func TestRule601_2h_FloatingRestrictedManaAsksForNoMore(t *testing.T) {
	t.Parallel()

	g := gameWithReliquary(t, picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionActivateMana {
			t.Errorf("player 0 is asked to activate a mana ability of %v, want their pool to pay", c.Options)
		}
		return nil
	}}, true)
	engine.PutCardOntoBattlefield(g, 0, testStone())
	engine.PutCardOntoBattlefield(g, 0, testSource("Test Filter", model.ManaAbility{
		Cost: model.Cost{Tap: true, Mana: model.Generic(2)}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 1},
	}))

	mustCastCard(t, g, testGolem(model.Generic(1)))
}

// TestRule106_6_RestrictedManaIsSpentBeforeUnrestricted checks which {C} of two pays a creature spell's {1}: the restricted one, so that the other still casts an instant (106.6).
func TestRule106_6_RestrictedManaIsSpentBeforeUnrestricted(t *testing.T) {
	t.Parallel()

	g := gameWithReliquary(t, nil, true)
	mustTapForMana(t, g, 0, engine.PutCardOntoBattlefield(g, 0, testStone()))

	mustCastCard(t, g, testGolem(model.Generic(1)))
	mustCastCard(t, g, testOrder(model.Generic(1), model.Do(func(model.Ctx) {})))
}

// TestRule106_6_ASpellRestrictedManaCantPayTakesTheManaItCan checks 106.6, 514.2: with restricted mana and mana kept until end of turn in the pool, an instant's {1}
// is paid with the latter, so nothing but the restricted mana is left, which empties as the step ends (500.5).
func TestRule106_6_ASpellRestrictedManaCantPayTakesTheManaItCan(t *testing.T) {
	t.Parallel()

	g := gameWithReliquary(t, nil, true)
	mustCastCard(t, g, testOrder(model.ManaCost{}, model.Do(func(ctx model.Ctx) {
		ctx.AddMana(ctx.You(), model.Mana{model.ColorColorless: 1}, model.ManaTerms{UntilEndOfTurn: true})
	})))
	mustResolveStack(t, g)

	mustCastCard(t, g, testOrder(model.Generic(1), model.Do(func(model.Ctx) {})))
	mustResolveStack(t, g)
	passAll(t, g)

	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, Colorless) in the next step = %d, want 0", got)
	}
}

// TestRule500_5_RestrictedManaEmptiesAsTheStepEnds checks 500.5: a spending restriction doesn't keep mana in the pool.
func TestRule500_5_RestrictedManaEmptiesAsTheStepEnds(t *testing.T) {
	t.Parallel()

	g := gameWithReliquary(t, nil, true)

	passAll(t, g)

	if got := g.ManaInPool(0, model.ColorColorless); got != 0 {
		t.Errorf("ManaInPool(0, Colorless) in the next step = %d, want 0", got)
	}
}

// TestRule106_6_ACopyOfAGameSpendsItsOwnRestrictedMana checks that restricted mana spent in a copy of a game stays in the game's pool.
func TestRule106_6_ACopyOfAGameSpendsItsOwnRestrictedMana(t *testing.T) {
	t.Parallel()

	g := gameWithReliquary(t, nil, true)
	golem := engine.PutCardInHand(g, 0, testGolem(model.Generic(1)))
	c := g.Clone()

	if err := c.CastSpell(0, golem, engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, Test Golem) in the copy returned unexpected error: %v", err)
	}

	if got := g.ManaInPool(0, model.ColorColorless); got != 1 {
		t.Errorf("ManaInPool(0, Colorless) in the game = %d, want 1", got)
	}
}

// TestRule106_6_RestrictedManaPaysNoAttackTax checks 106.6, 508.1i: a Mountain and a "spend this mana only to cast a creature spell" source don't pay a {2} attack tax,
// and no mana ability is asked for.
func TestRule106_6_RestrictedManaPaysNoAttackTax(t *testing.T) {
	t.Parallel()

	toll := testToll(model.Generic(2))
	asked := false
	cfg := engine.Config{Catalog: mustCatalog(t, testReliquary(), toll), Chooser: picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = asked || c.Purpose.Action == model.ActionActivateMana
		return nil
	}}}
	g := mustStartAt(t, cfg, startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Grizzly Bears"}, permanentOfPlayer(1, "Test Toll"), engine.Permanent{Card: "Test Reliquary"}, engine.Permanent{Card: "Mountain"}))
	mustReachDeclareAttackers(t, g)

	err := g.DeclareAttackers(0, []model.Attack{{Attacker: 1, Defender: 1}})

	if !errors.Is(err, engine.ErrNotEnoughMana) || asked {
		t.Errorf("DeclareAttackers(0, Grizzly Bears on player 1) error = %v, asking for mana %t, want %v, asking nothing", err, asked, engine.ErrNotEnoughMana)
	}
}

// testToll is an enchantment with "Creatures can't attack you unless their controller pays [cost] for each of them.".
func testToll(cost model.ManaCost) *model.OracleCard {
	creatures := model.Matching{Filter: model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}}
	return model.Permanent(model.CopiableValues{
		Name:  "Test Toll",
		Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Rules: []model.ScopedRulesMod{{
			Scope: creatures, Mod: model.CantAttackYouUnlessPaid{Mana: cost},
		}}}}},
	})
}

// TestRule603_7b_AManaRiderTriggersOnceAndItsManaIsSpentFirst checks 106.6, 603.7b: of a plain {C} and the two {C} whose rider the spending triggers, an instant's {1}
// takes one of the latter, though added last, and the rider doesn't trigger again as the other is spent.
func TestRule603_7b_AManaRiderTriggersOnceAndItsManaIsSpentFirst(t *testing.T) {
	t.Parallel()

	lantern := model.Permanent(model.CopiableValues{
		Name: "Test Lantern", Types: model.NewTypeSet(model.CardTypeLand),
		Abilities: []model.Ability{model.ManaAbility{
			Cost: model.Cost{Tap: true}, Kind: model.ManaAbilityKindFixed, Mana: model.Mana{model.ColorColorless: 2},
			Terms: model.ManaTerms{Spent: &model.ManaRider{
				On:     func(model.View, model.ManaUse) bool { return true },
				When:   "When that mana is spent",
				Effect: model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) }),
			}},
		}},
	})
	g := mustNewGameInMainPhase(t)
	mustTapForMana(t, g, 0, engine.PutCardOntoBattlefield(g, 0, testStone()))
	mustTapForMana(t, g, 0, engine.PutCardOntoBattlefield(g, 0, lantern))
	life := g.Life(0)
	order := testOrder(model.Generic(1), model.Do(func(model.Ctx) {}))

	for i, onStack := range []int{2, 1} {
		mustCastCard(t, g, order)
		if got := len(g.Stack()); got != onStack {
			t.Errorf("after casting instant %d, len(Stack()) = %d, want %d", i+1, got, onStack)
		}
		resolveStack(t, g)
	}

	if got := g.Life(0); got != life+1 {
		t.Errorf("Life(0) = %d, want %d", got, life+1)
	}
}

// TestRule903_3_CommandersAreEachCommandersCardAsItIsNow checks 903.3: a player's commander, once cast, is the one object its card is now, and their opponent's isn't theirs.
func TestRule903_3_CommandersAreEachCommandersCardAsItIsNow(t *testing.T) {
	t.Parallel()

	s := startAt(model.StepPrecombatMain,
		engine.Permanent{Card: "Plains"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"}, engine.Permanent{Card: "Island"})
	for i := range s.Players {
		s.Players[i].Commanders = []engine.Commander{{Card: "Tobias Andrion"}}
	}
	g := mustStartAt(t, engine.Config{Format: model.FormatCommander}, s)
	for _, land := range g.Permanents(0) {
		mustTapForMana(t, g, 0, land)
	}
	if err := g.CastSpell(0, g.CommandZone(0)[0], engine.CastChoices{}); err != nil {
		t.Fatalf("CastSpell(0, the commander) returned unexpected error: %v", err)
	}
	resolveStack(t, g)

	var commanders []model.ObjectID
	mustCastCard(t, g, testOrder(model.ManaCost{}, model.Do(func(ctx model.Ctx) { commanders = ctx.Commanders(ctx.You()) })))
	resolveStack(t, g)

	if len(commanders) != 1 {
		t.Errorf("Commanders(0) = %v, want one object", commanders)
	}
}
