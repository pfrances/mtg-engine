package engine_test

import (
	"slices"
	"sync/atomic"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/engine/spellcast"
	"mtg-engine/model"
)

// The tests of the cards of package cards, whose rules no other card shows. Every other test plays with them only if the cards allowlist names it.

// mustAttackUnblocked has the active player attack from their precombat main phase, and nobody block, until the combat damage has been dealt
// and the abilities it triggered are on the stack.
func mustAttackUnblocked(t *testing.T, g *engine.Game, attacks ...model.Attack) {
	t.Helper()

	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	for len(g.Stack()) > 0 {
		passRound(t, g) // what attacking triggered
	}
	passRound(t, g)
	for {
		p, ok := engine.DeclaringPlayer(g)
		if !ok {
			return
		}
		mustDeclareBlockers(t, g, p)
	}
}

// mustDealCombatDamage passes priority until the combat damage step begins.
func mustDealCombatDamage(t *testing.T, g *engine.Game) {
	t.Helper()

	for g.Step() == model.StepDeclareBlockers {
		passRound(t, g)
	}
	if got := g.Step(); got != model.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, model.StepCombatDamage)
	}
}

// TestRule603_2c_AbilityTriggersOnceForEachOccurrence checks 603.2c, 603.3: Fynn, the Fangbearer triggers once for each creature with deathtouch that deals combat damage
// to a player, all at once, and each time gives poison counters to the player of that event.
func TestRule603_2c_AbilityTriggersOnceForEachOccurrence(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	fynn := engine.PutOntoBattlefield(g, 0, "Fynn, the Fangbearer")
	rats := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")

	mustAttackUnblocked(t, g, model.Attack{Attacker: fynn, Defender: 1}, model.Attack{Attacker: rats, Defender: 2}, model.Attack{Attacker: bears, Defender: 3})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: one for each creature with deathtouch", got)
	}
	passAll(t, g)
	passAll(t, g)
	for p, want := range []int{0, 2, 2, 0} {
		if got := g.PoisonCounters(model.PlayerID(p)); got != want {
			t.Errorf("PoisonCounters(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule603_2c_OneOrMoreTriggersOnce checks 603.2c: an ability that triggers "whenever one or more creatures an opponent controls deal combat damage to you"
// (Norn's Decree) triggers once for all the creatures of an opponent that deal it at once.
func TestRule603_2c_OneOrMoreTriggersOnce(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Norn's Decree")
	var attacks []model.Attack
	for range 3 {
		attacks = append(attacks, model.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: 1})
	}

	mustAttackUnblocked(t, g, attacks...)
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(t, g)
	if got := g.PoisonCounters(0); got != 1 {
		t.Errorf("PoisonCounters(0) = %d, want 1", got)
	}
}

// TestRule603_4_InterveningIfKeepsTheAbilityFromTriggering checks 603.4: Norn's Decree doesn't trigger on an attack if no player attacked is poisoned.
func TestRule603_4_InterveningIfKeepsTheAbilityFromTriggering(t *testing.T) {
	t.Parallel()

	for name, test := range map[string]struct{ poisoned, want int }{
		"player attacked poisoned": {poisoned: 2, want: 1},
		"other player poisoned":    {poisoned: 3, want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhase(t)
			engine.PutOntoBattlefield(g, 1, "Norn's Decree")
			bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
			engine.GivePoisonCounters(g, model.PlayerID(test.poisoned), 1)
			hand := len(g.Hand(0))

			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2})

			if got := len(g.Stack()); got != test.want {
				t.Fatalf("len(Stack()) = %d, want %d", got, test.want)
			}
			passAll(t, g)
			if got := len(g.Hand(0)) - hand; got != test.want {
				t.Errorf("cards drawn by player 0 = %d, want %d", got, test.want)
			}
		})
	}
}

// TestRule603_4_InterveningIfIsCheckedAgainOnResolution checks 603.4: Norn's Decree does nothing if the player attacked is no longer poisoned as its ability resolves.
func TestRule603_4_InterveningIfIsCheckedAgainOnResolution(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 1, "Norn's Decree")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.GivePoisonCounters(g, 2, 1)
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 2})
	hand := len(g.Hand(0))

	engine.GivePoisonCounters(g, 2, -1)
	passAll(t, g)

	if got := len(g.Stack()); got != 0 {
		t.Fatalf("len(Stack()) = %d, want 0", got)
	}
	if got := len(g.Hand(0)) - hand; got != 0 {
		t.Errorf("cards drawn by player 0 = %d, want 0", got)
	}
}

// TestRule113_6m_AbilityFunctionsInTheGraveyard checks 113.6m, 603.10: Voidwing Hybrid, whose ability returns it from its owner's graveyard, triggers there, and only there.
func TestRule113_6m_AbilityFunctionsInTheGraveyard(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	hybrid := engine.PutOntoBattlefield(g, 0, "Voidwing Hybrid")
	onBattlefield := engine.PutOntoBattlefield(g, 0, "Voidwing Hybrid")
	engine.PutCounters(g, hybrid, model.CounterKindMinusOneMinusOne, 1)
	mustPass(t, g, 0) // it dies
	for range 3 {
		mustPass(t, g, g.WaitsOn().Player)
	}
	mustPassUntil(t, g, 1, model.StepPostcombatMain)

	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g) // proliferate
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only the Voidwing Hybrid in the graveyard triggers", got)
	}
	passAll(t, g)

	if got := names(g, g.Hand(0)); !slices.Contains(got, "Voidwing Hybrid") {
		t.Errorf("Hand(0) = %q, want it to hold Voidwing Hybrid", got)
	}
	if !controls(g, 0, onBattlefield) {
		t.Errorf("Permanents(0) = %q, want the other Voidwing Hybrid still there", permanentNames(g, 0))
	}
}

// TestRule109_5_YouIsTheControllerOfEachSource checks 109.5, 113.7: two players' Zulaport Cutthroats share one definition, and each triggers for the player who controls it.
func TestRule109_5_YouIsTheControllerOfEachSource(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	theirs := engine.PutOntoBattlefield(g, 1, "Zulaport Cutthroat")
	engine.PutCounters(g, theirs, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0)
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only player 1's creature died", got)
	}
	passAll(t, g)

	for p, want := range []int{39, 41, 39, 39} {
		if got := g.Life(model.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// testCreature returns a 1/1 creature with the triggered abilities, for a rule no card of package cards has the abilities of.
func testCreature(name string, triggered ...model.TriggeredAbility) *model.OracleCard {
	abilities := make([]model.Ability, len(triggered))
	for i, t := range triggered {
		abilities[i] = t
	}
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Abilities: abilities,
	})
}

// testConfig returns the configuration of a two-player game with the cards, and the decks of its players, with which nobody loses by drawing.
func testConfig(t *testing.T, cards ...*model.OracleCard) (engine.Config, []engine.Deck) {
	t.Helper()

	decks := make([]engine.Deck, 2)
	for p := range decks {
		decks[p].Library = []string{"Island", "Island", "Island"}
	}
	return engine.Config{Catalog: mustCatalog(t, cards...)}, decks
}

// TestRule603_6c_FromAnywhereDoesNotLookBack checks 603.6c, 603.10: an ability that triggers when a card is put into a graveyard from anywhere doesn't look back in time,
// so one whose source leaves the battlefield at the same time doesn't trigger, and one whose source stays does.
func TestRule603_6c_FromAnywhereDoesNotLookBack(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Gravewatcher", model.WheneverThat(model.Each(func(_ model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneGraveyard
	}), model.DoThat(

		func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, watcher)
	g := mustNewGameFrom(t, cfg, decks)
	dying := engine.PutOntoBattlefield(g, 0, "Gravewatcher")
	engine.PutOntoBattlefield(g, 1, "Gravewatcher")
	engine.PutCounters(g, dying, model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // it dies

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only the Gravewatcher still on the battlefield triggers", got)
	}
	passAll(t, g)
	for p, want := range []int{40, 41} {
		if got := g.Life(model.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule508_3a_WheneverThisAttacks checks 508.3a, 508.1m: an ability that triggers whenever its source attacks triggers as it is declared as an attacker, and not as another creature is,
// and knows the player it attacks.
func TestRule508_3a_WheneverThisAttacks(t *testing.T) {
	t.Parallel()

	bully := testCreature("Bully", model.WheneverThat(model.Each(func(v model.View, e model.AttackerDeclared) bool {
		return e.Attacker == v.Source()
	}), model.DoThat(

		func(ctx model.Ctx, e model.AttackerDeclared) { ctx.LoseLife(1, e.Defending) })))
	cfg, decks := testConfig(t, bully)
	decks = append(decks, decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	attacker := engine.PutOntoBattlefield(g, 0, "Bully")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Bully")
	passAll(t, g)
	passAll(t, g)

	mustDeclareAttackers(t, g, model.Attack{Attacker: bears, Defender: 1}, model.Attack{Attacker: attacker, Defender: 2})

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(t, g)
	for p, want := range []int{40, 40, 39} {
		if got := g.Life(model.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule603_2c_EachTriggeringKeepsWhatItDetermined checks 603.2c, 603.3: each time an ability triggers at once, it keeps on the stack what its trigger event determined then,
// in a clone of the game too. Those that trigger at once are listed in the order of the events that caused them.
func TestRule603_2c_EachTriggeringKeepsWhatItDetermined(t *testing.T) {
	t.Parallel()

	general := testCreature("General", model.WheneverThat(
		model.EachThat(func(_ model.View, e model.AttackerDeclared) (model.PlayerID, bool) { return e.Defending, true }), model.DoThat(

			func(ctx model.Ctx, p model.PlayerID) { ctx.LoseLife(1, p) })))
	cfg, decks := testConfig(t, general)
	decks = append(decks, decks[0])
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "General")
	first, second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: second, Defender: 2}, model.Attack{Attacker: first, Defender: 1})

	clone := g.Clone()
	passAll(t, clone)
	if got1, got2 := clone.Life(1), clone.Life(2); got1 != 39 || got2 != 40 {
		t.Errorf("Life(1), Life(2) = %d, %d once one ability resolved, want 39, 40: the one about the last attacker resolves first", got1, got2)
	}
	passAll(t, clone)
	if got := clone.Life(2); got != 39 {
		t.Errorf("Life(2) = %d, want 39", got)
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d in the game cloned, want 40", got)
	}
}

// TestRule603_4_InterveningIfChangesNothing checks 603.4: an intervening "if" clause sees the game, as the ability triggers and as it resolves, and can't act on it.
func TestRule603_4_InterveningIfChangesNothing(t *testing.T) {
	t.Parallel()

	var asked, acts atomic.Int32
	prober := testCreature("Prober", model.Whenever(model.Each(func(_ model.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}).If(func(v model.View, _ model.StepBegan) bool {
		asked.Add(1)
		if _, ok := v.(model.Ctx); ok {
			acts.Add(1)
		}
		return true
	}), model.Do(

		func(model.Ctx) {})))
	cfg, decks := testConfig(t, prober)
	cfg.Unreplayable = true // so that nothing is done again
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutOntoBattlefield(g, 0, "Prober")
	mustPassUntil(t, g, 2, model.StepDraw)

	if got := asked.Load(); got != 2 {
		t.Errorf("the clause was checked %d times, want 2", got)
	}
	if got := acts.Load(); got != 0 {
		t.Errorf("the clause was given a Ctx %d times, want 0", got)
	}
}

// TestRule701_34a_ProliferatingIsSeenOnceDone checks 701.34a, 603.10: an ability that triggers when a player proliferates sees the game once they have.
func TestRule701_34a_ProliferatingIsSeenOnceDone(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.WheneverThat(model.Each(func(v model.View, _ model.Proliferated) bool {
		return v.PoisonCounters(1) == 2
	}), model.DoThat(

		func(ctx model.Ctx, _ model.Proliferated) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, watcher)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Watcher")
	engine.GivePoisonCounters(g, 1, 1)

	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1: player 1 has two poison counters once player 0 has proliferated", got)
	}
}

// TestRule601_2c_AnObjectBecomesATargetOnce checks 601.2c: an object chosen for two instances of the word "target" becomes a target of the spell once.
func TestRule601_2c_AnObjectBecomesATargetOnce(t *testing.T) {
	t.Parallel()

	permanent := model.TargetPermanent(model.ObjectFilter{})
	twice := model.Instant(model.CopiableValues{Name: "Twice",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.OnTwo(permanent, permanent, func(model.Ctx, []model.ObjectID, []model.ObjectID) {})},
		},
	})
	skittish := testCreature("Skittish", model.WheneverThat(model.Each(func(v model.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), model.DoThat(

		func(ctx model.Ctx, _ model.BecameTarget) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, twice, skittish)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	target := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Skittish"))

	mustCastWith(t, g, 0, "Twice", engine.CastChoices{Targets: oneEach(target, target)})

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want 2: the spell and one ability", got)
	}
}

// TestRule113_6_AbilityFunctionsInTheZonesItsTextSays checks 113.6, 113.6b, 113.6k: a triggered ability of an instant or sorcery functions on the stack,
// and another one in the zones its text says, or that it can trigger from.
func TestRule113_6_AbilityFunctionsInTheZonesItsTextSays(t *testing.T) {
	t.Parallel()

	gain := func(ctx model.Ctx, _ model.SpellCast) { ctx.GainLife(1, ctx.You()) }
	thisIsCast := model.Cast(model.You(), model.This())
	thisCast := model.Each(func(v model.View, e model.SpellCast) bool { return e.Spell == v.Source() })
	youCast := model.Cast(model.You(), model.A(model.ObjectFilter{}))
	upkeep := model.Each(func(_ model.View, e model.StepBegan) bool { return e.Step == model.StepUpkeep })
	wish := model.Instant(model.CopiableValues{
		Name: "Wish",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(model.Ctx) {})},
			model.WheneverThat(thisCast, model.DoThat(gain)),
		},
	})
	gainOnce := func(ctx model.Ctx, _ model.List[model.SpellCast]) { ctx.GainLife(1, ctx.You()) }
	titan := testCreature("Titan", model.WheneverThat(thisIsCast, model.DoThat(gainOnce)))
	emissary := testCreature("Emissary", model.WheneverThat(youCast, model.DoThat(gainOnce)).FunctioningIn(model.ZoneExile, model.ZoneBattlefield))
	monarch := model.Permanent(model.CopiableValues{
		Name: "Monarch", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{
			model.WheneverThat(upkeep, model.DoThat(func(ctx model.Ctx, _ model.StepBegan) {
				ctx.GainLife(1, ctx.You())
			})).
				FunctioningIn(model.ZoneCommand),
		},
	})
	quiet := model.Permanent(model.CopiableValues{
		Name: "Quiet", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
	})
	newGame := func(t *testing.T) *engine.Game {
		t.Helper()
		cfg, decks := testConfig(t, wish, titan, emissary, monarch, quiet)
		decks[0].Commanders, decks[1].Commanders = []string{"Quiet"}, []string{"Monarch"}
		g := mustNewGameFrom(t, cfg, decks)
		if got := len(g.Stack()); got != 1 {
			t.Fatalf("len(Stack()) = %d in the upkeep, want 1: the ability of the Monarch in the command zone", got)
		}
		mustPassUntil(t, g, 1, model.StepPrecombatMain)
		return g
	}

	for name, test := range map[string]struct {
		cast string
		want int
	}{
		"spell ability's card": {cast: "Wish", want: 1},
		"permanent card":       {cast: "Titan", want: 1},
		"others":               {cast: "Grizzly Bears", want: 0},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			g := newGame(t)
			engine.PutOntoBattlefield(g, 0, "Titan")
			mustCastWithManaInPool(t, g, 0, test.cast, model.ColorGreen, model.ColorGreen)

			if got := len(g.Stack()) - 1; got != test.want {
				t.Errorf("abilities on the stack above %s = %d, want %d", test.cast, got, test.want)
			}
		})
	}
	t.Run("several zones", func(t *testing.T) {
		t.Parallel()

		g := newGame(t)
		engine.PutOntoBattlefield(g, 0, "Emissary")
		engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 0, "Emissary"))
		engine.PutInHand(g, 0, "Emissary")
		mustCastWithManaInPool(t, g, 0, "Grizzly Bears", model.ColorGreen, model.ColorGreen)

		if got := len(g.Stack()) - 1; got != 2 {
			t.Errorf("abilities on the stack above the spell = %d, want 2", got)
		}
	})
}

// TestNewCatalogRejectsWhatItCannotHold checks that a catalog isn't built with a card that isn't one the rules know, two cards with the same name,
// or a triggered ability functioning in a hand or library (603.2f).
func TestNewCatalogRejectsWhatItCannotHold(t *testing.T) {
	t.Parallel()

	inHand := model.WheneverThat(model.Each(func(model.View, model.StepBegan) bool { return true }), model.DoThat(func(model.Ctx, model.StepBegan) {})).FunctioningIn(model.ZoneHand)
	for name, cards := range map[string][]*model.OracleCard{
		"no effect":                {testCreature("Test Creature", model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(nil)))},
		"same name":                {testCreature("Test Creature"), testCreature("Test Creature")},
		"ability functions hidden": {testCreature("Test Creature", inHand)},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			if _, err := engine.NewCatalog(cards...); err == nil {
				t.Error("NewCatalog() returned no error, want one")
			}
		})
	}
}

// TestCatalogIsShared checks that games share a catalog, each playing in its own goroutine, and that nothing changes it once it is built: not even its author's slices.
func TestCatalogIsShared(t *testing.T) {
	t.Parallel()

	gain := model.WheneverThat(model.Each(func(_ model.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}), model.DoThat(

		func(ctx model.Ctx, _ model.StepBegan) { ctx.GainLife(1, ctx.You()) }))

	triggered := []model.TriggeredAbility{gain}
	gainer := testCreature("Gainer", triggered...)
	triggered[0] = model.TriggeredAbility{}
	cfg, decks := testConfig(t, gainer)
	for range 4 {
		t.Run("game", func(t *testing.T) {
			t.Parallel()

			g := mustNewGameFrom(t, cfg, decks)
			engine.PutOntoBattlefield(g, 0, "Gainer")
			mustPassUntil(t, g, 2, model.StepDraw)

			if got := g.Life(0); got != 41 {
				t.Errorf("Life(0) = %d, want 41", got)
			}
		})
	}
}

// TestRule109_1_WhatAnObjectIs checks 109.1, 108.3, 108.4a, 110.1, 111.1, 112.1, 113.1c, 122.1, 202.3, 202.3e: what a card sees of an object:
// its kind, zone, owner, controller, counters and mana value, as they are or as they last were.
func TestRule109_1_WhatAnObjectIs(t *testing.T) {
	t.Parallel()

	var seen model.Object
	probe := model.Instant(
		model.CopiableValues{Name: "Probe", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1, X: 2},
			Abilities: []model.Ability{
				model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { seen = ctx.Object(ctx.Source()) })},
			},
		},
	)
	var ability model.Object
	targeted := testCreature("Targeted", model.WheneverThat(model.Each(func(v model.View, e model.BecameTarget) bool {
		ability = v.Object(e.Of)
		return false
	}), model.DoThat(

		func(model.Ctx, model.BecameTarget) {})))
	pointer := testCreature("Pointer", model.Whenever(model.Each(func(model.View, model.Proliferated) bool { return true }),
		model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})))
	var objects []model.Object
	var ids []model.ObjectID
	look := model.Instant(model.CopiableValues{Name: "Look",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				for _, id := range ids {
					objects = append(objects, ctx.Object(id))
				}
			})},
		},
	})
	cfg, decks := testConfig(t, probe, targeted, pointer, look)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{X: 3}, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue, model.ColorBlue,
		model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	if seen.Kind != model.ObjectKindSpell || seen.Zone != model.ZoneStack || seen.X != 3 || seen.ManaValue() != 8 {
		t.Errorf("spell = kind %v, zone %v, X %d, mana value %d, want a spell on the stack with X 3 and mana value 8", seen.Kind, seen.Zone, seen.X, seen.ManaValue())
	}

	engine.PutOntoBattlefield(g, 0, "Targeted")
	engine.PutOntoBattlefield(g, 0, "Pointer")
	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	if ability.Kind != model.ObjectKindAbility || ability.Controller != 0 || ability.ManaValue() != 0 {
		t.Errorf("ability = kind %v, controller %d, mana value %d, want an ability player 0 controls, of mana value 0", ability.Kind, ability.Controller, ability.ManaValue())
	}
	passAll(t, g)

	taken := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	engine.PutCounters(g, taken, model.CounterKindPlusOnePlusOne, 2)
	token := engine.PutTokenCopyOntoBattlefield(g, 1, "Grizzly Bears")
	gone := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.ExilePermanent(g, gone)
	inGraveyard := g.Graveyard(0)[0] // the Probe
	ids = []model.ObjectID{taken, token, gone, inGraveyard, 0, 9999, -1}
	mustCastWith(t, g, 0, "Look", engine.CastChoices{})
	passAll(t, g)

	tests := []struct {
		name              string
		kind              model.ObjectKind
		token             bool
		zone              model.Zone
		owner, controller model.PlayerID
		counters, value   int
	}{
		{name: "permanent another player owns", kind: model.ObjectKindPermanent, zone: model.ZoneBattlefield, owner: 1, counters: 2, value: 2},
		{name: "token", kind: model.ObjectKindPermanent, token: true, zone: model.ZoneBattlefield, owner: 1, controller: 1, value: 2},
		{name: "permanent that left", kind: model.ObjectKindPermanent, zone: model.ZoneBattlefield, owner: 1, controller: 1, value: 2},
		{name: "card in a graveyard", kind: model.ObjectKindCard, zone: model.ZoneGraveyard, value: 2},
		{name: "object 0"}, {name: "object never made"}, {name: "negative object"},
	}
	for i, tc := range tests {
		o := objects[i]
		if o.Kind != tc.kind || o.Token != tc.token || o.Zone != tc.zone || o.Owner != tc.owner || o.Controller != tc.controller ||
			o.Counters.Of(model.CounterKindPlusOnePlusOne) != tc.counters || o.ManaValue() != tc.value {
			t.Errorf("%s = %+v, want %+v", tc.name, o, tc)
		}
	}
}

// TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent checks 608.2f, 603.10a: permanents exiled by one instruction leave at once,
// so that each of them with an ability that triggers when a creature leaves the battlefield sees them all leave.
func TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.WheneverThat(model.Each(func(_ model.View, e model.LeftZone) bool {
		return e.From == model.ZoneBattlefield
	}), model.DoThat(

		func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) })))
	var ids []model.ObjectID
	exile := model.Sorcery(model.CopiableValues{Name: "Banish",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) { ctx.Exile(ids...) })},
		},
	})
	cfg, decks := testConfig(t, watcher, exile)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	ids = []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Watcher"), engine.PutOntoBattlefield(g, 1, "Watcher")}

	mustCastWith(t, g, 0, "Banish", engine.CastChoices{})
	passAll(t, g)

	if got := len(g.Stack()); got != 4 {
		t.Errorf("len(Stack()) = %d, want 4: each Watcher sees both leave", got)
	}
}

// TestRule107_1b_ActionsLeaveTheGameSound checks 107.1b, 400.7, 800.4a: an action of a card with a negative number does nothing, nor does one on a player or an object that isn't there,
// an ability moved to another zone, or counters of no kind.
func TestRule107_1b_ActionsLeaveTheGameSound(t *testing.T) {
	t.Parallel()

	reckless := testCreature("Reckless", model.WheneverThat(model.Each(func(v model.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), model.DoThat(

		func(ctx model.Ctx, e model.BecameTarget) {
			ctx.Exile(e.Of, 0, -1, 9999)
			ctx.ReturnToHand(e.Of)
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, e.Of, 9999)
			ctx.PutCounters(model.CounterKindPlusOnePlusOne, -1, ctx.Source())
			ctx.PutCounters(0, 1, ctx.Source())
			ctx.GetCounters(99, 1, ctx.You())
			ctx.GetCounters(model.CounterKindPoison, -1, ctx.You())
			ctx.GainLife(-1, ctx.You(), 9)
			ctx.LoseLife(-1, ctx.You(), -1)
			ctx.Draw(-1, ctx.You(), 9)
		})))
	pointer := testCreature("Pointer", model.Whenever(model.Each(func(model.View, model.Proliferated) bool { return true }),
		model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})))
	cfg, decks := testConfig(t, reckless, pointer)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	id := engine.PutOntoBattlefield(g, 0, "Reckless")
	engine.PutOntoBattlefield(g, 0, "Pointer")
	mustCastWithManaInPool(t, g, 0, "Steady Progress", model.ColorBlue, model.ColorBlue, model.ColorBlue)
	passAll(t, g)
	hand := len(g.Hand(0))

	passAll(t, g) // the ability of Reckless

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1: the ability of Pointer is still there", got)
	}
	if got := g.Exile(); len(got) != 0 {
		t.Errorf("Exile() = %v, want none", got)
	}
	if power, life, poison := g.Power(id), g.Life(0), g.PoisonCounters(0); power != 1 || life != 40 || poison != 0 {
		t.Errorf("power %d, life %d, poison counters %d, want 1, 40, 0", power, life, poison)
	}
	if got := len(g.Hand(0)); got != hand {
		t.Errorf("len(Hand(0)) = %d, want %d", got, hand)
	}
}

// TestRule603_10_WhatEnteredInTheEventDoesNotLookBack checks 603.10a, 400.7: an ability functioning in a graveyard doesn't see the event that put its source there as the object it became,
// since that object didn't exist immediately before, and one already there does.
func TestRule603_10_WhatEnteredInTheEventDoesNotLookBack(t *testing.T) {
	t.Parallel()

	ghoul := testCreature("Ghoul", model.WheneverThat(model.Each(func(_ model.View, e model.LeftZone) bool {
		return e.Dies()
	}), model.DoThat(

		func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) })).
		FunctioningIn(model.ZoneGraveyard))
	cfg, decks := testConfig(t, ghoul)
	g := mustNewGameFrom(t, cfg, decks)
	engine.PutInGraveyard(g, 1, "Ghoul")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 0, "Ghoul"), model.CounterKindMinusOneMinusOne, 1)

	mustPass(t, g, 0) // it dies
	for len(g.Stack()) > 0 {
		passAll(t, g)
	}

	if got0, got1 := g.Life(0), g.Life(1); got0 != 40 || got1 != 41 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 40, 41: only the Ghoul already in a graveyard triggers", got0, got1)
	}
}

// TestRule120_1_DamageToAPermanentIsDealtToNoPlayer checks 120.1: what triggers on damage dealt to a player doesn't on damage dealt to a permanent, for the first player neither.
func TestRule120_1_DamageToAPermanentIsDealtToNoPlayer(t *testing.T) {
	t.Parallel()

	sufferer := testCreature("Sufferer", model.WheneverThat(model.Each(func(v model.View, e model.DamageDealt) bool {
		return e.To.Is(v.You())
	}), model.DoThat(

		func(ctx model.Ctx, _ model.DamageDealt) { ctx.GainLife(1, ctx.You()) })))
	cfg, decks := testConfig(t, sufferer)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Sufferer")
	engine.PutOntoBattlefield(g, 1, "Sufferer")
	attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, model.Attack{Attacker: attacker, Defender: 1})
	passAll(t, g)
	mustDeclareBlockers(t, g, 1, model.Block{Blocker: blocker, Attacker: attacker})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0: no player was dealt damage", got)
	}
}

// conditionsRecorder records the trigger conditions of the abilities ordered, and chooses as DefaultChooser does.
func conditionsRecorder(conditions *[]string) engine.Chooser {
	return picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		if c.Purpose.Action == model.ActionOrderTriggers {
			for _, o := range c.Options {
				*conditions = append(*conditions, o.Text)
			}
		}
		return nil
	}}
}

// TestRule603_3b_WhoOrdersTriggersKnowsTheirConditions checks 603.3b, 113.2c: the player who orders the abilities that triggered is given the text of each, its paragraph of its card's Oracle text.
func TestRule603_3b_WhoOrdersTriggersKnowsTheirConditions(t *testing.T) {
	t.Parallel()

	var got []string
	g := mustNewGameInMainPhaseWith(t, conditionsRecorder(&got))
	engine.PutOntoBattlefield(g, 0, "Contaminant Grafter")
	thrummingbird := engine.PutOntoBattlefield(g, 0, "Thrummingbird")

	mustAttackUnblocked(t, g, model.Attack{Attacker: thrummingbird, Defender: 1})
	mustDealCombatDamage(t, g)

	want := []string{
		"Whenever one or more creatures you control deal combat damage to one or more players, proliferate.",
		"Whenever this creature deals combat damage to a player, proliferate. (Choose any number of permanents and/or players, then give each another counter of each kind already there.)",
	}
	if !slices.Equal(got, want) {
		t.Errorf("conditions = %q, want %q", got, want)
	}
}

// TestRule608_2n_ACtxIsDeadOnceItsResolutionIsOver checks 608.2n: a Ctx a card keeps after the resolution acts on nothing and sees nothing, even given to a trigger condition.
func TestRule608_2n_ACtxIsDeadOnceItsResolutionIsOver(t *testing.T) {
	t.Parallel()

	var kept model.Ctx
	keeper := testCreature("Keeper",
		model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.Do(func(ctx model.Ctx) {
			kept = ctx
			ctx.GainLife(1, ctx.You())
		})),

		model.Whenever(model.Each(func(v model.View, e model.StepBegan) bool {
			if kept != nil && e.Step == model.StepDraw {
				act(kept, v.Source())
			}
			return false
		}), model.Do(

			func(model.Ctx) {})),
	)
	cfg, decks := testConfig(t, keeper)
	g := mustNewGameFrom(t, cfg, decks)
	keeperID := engine.PutOntoBattlefield(g, 1, "Keeper")
	mustPassUntil(t, g, 2, model.StepPrecombatMain)

	act(kept, keeperID)
	if got := kept.Object(keeperID); got.Kind != 0 {
		t.Errorf("Object() = %+v, want no object", got)
	}
	if life, poison := g.Life(1), g.PoisonCounters(1); life != 41 || poison != 0 {
		t.Errorf("Life(1), PoisonCounters(1) = %d, %d, want 41, 0", life, poison)
	}
	if !controls(g, 1, keeperID) {
		t.Error("the Keeper is gone, want it still there")
	}
}

// act does every action it can through the Ctx.
func act(ctx model.Ctx, id model.ObjectID) {
	ctx.Choose(ctx.You(), model.Purpose{}, []model.ObjectID{id})
	ctx.MayChoose(ctx.You(), model.Purpose{}, []model.ObjectID{id})
	ctx.Draw(1, ctx.You())
	ctx.GainLife(1, ctx.You())
	ctx.LoseLife(1, ctx.You())
	ctx.GetCounters(model.CounterKindPoison, 1, ctx.You())
	ctx.Proliferate()
	ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, id)
	ctx.PutOntoBattlefield(model.Entering{}, ctx.Hand(ctx.You(), model.ObjectFilter{})...)
	ctx.ReturnToHand(ctx.Permanents(model.ObjectFilter{})...)
	ctx.SacrificeChosen(1, model.ObjectFilter{}, ctx.You())
	ctx.Exile(id)
}

// TestRule603_2_ATriggerConditionThatActsDoesNotTriggerForever checks 603.2, 603.10: what a trigger condition sees happened before it is checked,
// so a Ctx it is wrongly given while the resolution goes on doesn't have it checked on the same events again.
func TestRule603_2_ATriggerConditionThatActsDoesNotTriggerForever(t *testing.T) {
	t.Parallel()

	var resolving model.Ctx
	rebel := testCreature("Rebel", model.Whenever(model.Each(func(v model.View, _ model.LeftZone) bool {
		if resolving != nil {
			resolving.GainLife(1, v.You())
		}
		return false
	}), model.Do(

		func(model.Ctx) {})))
	banish := model.Sorcery(model.CopiableValues{Name: "Banish",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				resolving = ctx
				ctx.Exile(ctx.Permanents(model.ObjectFilter{Another: true, Controller: model.AnOpponent()})...)
			})},
		},
	})
	cfg, decks := testConfig(t, rebel, banish)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Rebel")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Banish", engine.CastChoices{})
	passAll(t, g)

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
}

// TestRule115_3_AnObjectTargetedTwiceIsAffectedTwice checks 115.3: an object chosen for two instances of the word "target" is affected for each.
func TestRule115_3_AnObjectTargetedTwiceIsAffectedTwice(t *testing.T) {
	t.Parallel()

	permanent, player := model.TargetPermanent(model.ObjectFilter{}), model.TargetAPlayer()
	twice := model.Instant(model.CopiableValues{Name: "Twice",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Choose(2, 2,
				model.NewMode("Put a +1/+1 counter on target permanent and target permanent.", model.OnTwo(permanent, permanent, func(ctx model.Ctx, first, second []model.ObjectID) {
					ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, slices.Concat(first, second)...)
				})),
				model.NewMode("Target player and target player each lose 1 life, draw a card and get a poison counter.", model.OnTwo(player, player, func(ctx model.Ctx, first, second []model.PlayerID) {
					players := slices.Concat(first, second)
					ctx.LoseLife(1, players...)
					ctx.Draw(1, players...)
					ctx.GetCounters(model.CounterKindPoison, 1, players...)
				})),
			)},
		},
	})
	cfg, decks := testConfig(t, twice)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	hand := len(g.Hand(1))

	mustCastWith(t, g, 0, "Twice", engine.CastChoices{Modes: []int{0, 1}, Targets: oneEach(
		model.TargetObject(bears), model.TargetObject(bears), model.TargetPlayer(1), model.TargetPlayer(1),
	)})
	passAll(t, g)

	if got := g.Power(bears); got != 4 {
		t.Errorf("Power() = %d, want 4", got)
	}
	if life, drawn, poison := g.Life(1), len(g.Hand(1))-hand, g.PoisonCounters(1); life != 38 || drawn != 2 || poison != 2 {
		t.Errorf("life %d, cards drawn %d, poison counters %d, want 38, 2, 2", life, drawn, poison)
	}
}

// TestRule107_3m_WhenThisEntersKnowsX checks 107.3m: X in an ability that triggers as its source enters is the value announced for the spell it was,
// whatever happens before the ability is put on the stack, but 0 for another permanent's ability, and for a permanent that wasn't a spell.
func TestRule107_3m_WhenThisEntersKnowsX(t *testing.T) {
	t.Parallel()

	gainX := func(ctx model.Ctx) { ctx.GainLife(ctx.X(), ctx.You()) }
	hydra := model.Permanent(model.CopiableValues{
		Name: "Hydra", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeCreature), // a 0/0, which dies at once
		Abilities: []model.Ability{
			model.Whenever(model.Enters(model.This()), model.Do(gainX)),
		},
	})
	greeter := testCreature("Greeter", model.Whenever(model.Enters(model.A(model.ObjectFilter{Another: true})), model.Do(gainX)))
	cfg, decks := testConfig(t, hydra, greeter)
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Greeter")

	mustCastWith(t, g, 0, "Hydra", engine.CastChoices{X: 3}, model.ColorGreen, model.ColorGreen, model.ColorGreen)
	for len(g.Stack()) > 0 {
		passAll(t, g)
	}
	engine.ReturnFromExile(g, exiled(g, 0, "Hydra"))
	mustPass(t, g, 0)
	for len(g.Stack()) > 0 {
		passAll(t, g)
	}

	if got0, got1 := g.Life(0), g.Life(1); got0 != 43 || got1 != 40 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 43, 40", got0, got1)
	}
}

// TestRule719_3b_PrototypedPermanentEntersPrototyped checks 719.3b, 603.6a, 603.10: a prototyped permanent spell enters the battlefield prototyped,
// so that an ability that triggers as it enters sees its prototype's power, toughness and mana value.
func TestRule719_3b_PrototypedPermanentEntersPrototyped(t *testing.T) {
	t.Parallel()

	// "Whenever a creature with mana value 3 and power 3 enters, you gain 1 life."
	greeter := testCreature("Greeter", model.Whenever(model.Each(func(v model.View, e model.EnteredZone) bool {
		o := v.Object(e.Object)
		return e.To == model.ZoneBattlefield && o.Types.Has(model.CardTypeCreature) && o.ManaValue() == 3 && o.Power == 3
	}), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })))
	g := mustNewMainPhaseWith(t, nil, greeter)
	engine.PutOntoBattlefield(g, 0, "Greeter")
	life := g.Life(0)

	card := engine.PutInHand(g, 0, "Phyrexian Fleshgorger")[0]
	mustCastID(t, g, 0, card, engine.CastChoices{Way: spellcast.Way{Form: model.FormPrototyped}}, model.ColorBlack, model.ColorBlack, model.ColorBlack)
	for len(g.Stack()) > 0 {
		passAll(t, g)
	}

	if got := g.Life(0); got != life+1 {
		t.Errorf("Life(0) = %d, want %d: Greeter's ability triggered on Phyrexian Fleshgorger entering as a 3/3 with mana value 3", got, life+1)
	}
}

// TestRule800_4g_AnotherPlayerChoosesForOneWhoLeft checks 800.4g, 800.4a: another opponent of the controller, whom the controller chooses, makes a choice required of
// one who has left the game, who isn't an opponent anymore and no action is done to.
func TestRule800_4g_AnotherPlayerChoosesForOneWhoLeft(t *testing.T) {
	t.Parallel()

	var asked, opponents []model.PlayerID
	chooser := picker{pick: func(_ engine.PlayerView, c choices.Choice) []int {
		asked = append(asked, c.Player)
		return nil
	}}
	ask := model.Sorcery(model.CopiableValues{Name: "Ask",
		Abilities: []model.Ability{
			model.SpellAbility{Effect: model.Do(func(ctx model.Ctx) {
				for p := range model.PlayerID(5) {
					ctx.Choose(p, model.Purpose{}, []model.ObjectID{1, 2})
				}
				opponents = ctx.Opponents()
				ctx.GainLife(5, 3)
				ctx.GetCounters(model.CounterKindPoison, 1, 3)
				ctx.Draw(1, 3)
			})},
		},
	})
	cfg, decks := testConfig(t, ask)
	decks = append(decks, decks[0], decks[0])
	cfg.Chooser = chooser
	g := mustNewGameFrom(t, cfg, decks)
	mustPassUntil(t, g, 1, model.StepPrecombatMain)
	engine.SetLife(g, 3, 0)
	mustCastWith(t, g, 0, "Ask", engine.CastChoices{})
	for len(g.Stack()) > 0 {
		passRound(t, g)
	}

	if want := []model.PlayerID{0, 1, 2, 0, 1}; !slices.Equal(asked, want) {
		t.Errorf("players who chose = %v, want %v", asked, want)
	}
	if want := []model.PlayerID{1, 2}; !slices.Equal(opponents, want) {
		t.Errorf("Opponents() = %v, want %v", opponents, want)
	}
	if life, poison := g.Life(3), g.PoisonCounters(3); life != 0 || poison != 0 {
		t.Errorf("Life(3), PoisonCounters(3) = %d, %d, want 0, 0: they left", life, poison)
	}
}
