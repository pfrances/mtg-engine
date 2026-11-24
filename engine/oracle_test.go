package engine_test

import (
	"slices"
	"sync/atomic"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
	"mtg-engine/trigger"
)

// The tests of the cards of package cards, whose rules the engine's own catalog has no card for. Every other test plays with package cards too.

// mustAttackUnblocked has the active player attack from their precombat main phase, and nobody block, until the combat damage has been dealt
// and the abilities it triggered are on the stack.
func mustAttackUnblocked(t *testing.T, g *engine.Game, attacks ...engine.Attack) {
	t.Helper()

	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, attacks...)
	for len(g.Stack()) > 0 {
		passRound(g) // what attacking triggered
	}
	passRound(g)
	for {
		p, ok := g.DeclaringPlayer()
		if !ok {
			return
		}
		mustDeclareBlockers(t, g, p)
	}
}

// mustDealCombatDamage passes priority until the combat damage step begins.
func mustDealCombatDamage(t *testing.T, g *engine.Game) {
	t.Helper()

	for g.Step() == engine.StepDeclareBlockers {
		passRound(g)
	}
	if got := g.Step(); got != engine.StepCombatDamage {
		t.Fatalf("Step() = %v, want %v", got, engine.StepCombatDamage)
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

	mustAttackUnblocked(t, g, engine.Attack{Attacker: fynn, Defender: 1}, engine.Attack{Attacker: rats, Defender: 2}, engine.Attack{Attacker: bears, Defender: 3})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 2 {
		t.Fatalf("len(Stack()) = %d, want 2: one for each creature with deathtouch", got)
	}
	passAll(g)
	passAll(g)
	for p, want := range []int{0, 2, 2, 0} {
		if got := g.PoisonCounters(engine.PlayerID(p)); got != want {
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
	var attacks []engine.Attack
	for range 3 {
		attacks = append(attacks, engine.Attack{Attacker: engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), Defender: 1})
	}

	mustAttackUnblocked(t, g, attacks...)
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(g)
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
			engine.GivePoisonCounters(g, engine.PlayerID(test.poisoned), 1)
			hand := len(g.Hand(0))

			mustReachDeclareAttackers(t, g)
			mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 2})

			if got := len(g.Stack()); got != test.want {
				t.Fatalf("len(Stack()) = %d, want %d", got, test.want)
			}
			passAll(g)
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
	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 2})
	hand := len(g.Hand(0))

	engine.GivePoisonCounters(g, 2, -1)
	passAll(g)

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
	engine.PutCounters(g, hybrid, engine.CounterKindMinusOneMinusOne, 1)
	g.PassPriority() // it dies
	for range 3 {
		g.PassPriority()
	}
	mustPassUntil(t, g, 1, engine.StepPostcombatMain)

	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g) // proliferate
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only the Voidwing Hybrid in the graveyard triggers", got)
	}
	passAll(g)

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
	engine.PutCounters(g, theirs, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority()
	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only player 1's creature died", got)
	}
	passAll(g)

	for p, want := range []int{39, 41, 39, 39} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// testCreature returns a 1/1 creature with the triggered abilities, for a rule no card of package cards has the abilities of.
func testCreature(name string, triggered ...engine.TriggeredAbility) *engine.OracleCard {
	return engine.Permanent(engine.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Triggered: triggered,
	})
}

// testConfig returns the configuration of a two-player game with the cards, in which nobody loses by drawing.
func testConfig(t *testing.T, cards ...*engine.OracleCard) engine.Config {
	t.Helper()

	cfg := engine.Config{Players: make([]engine.PlayerConfig, 2), Catalog: mustCatalog(t, cards...)}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island", "Island"}
	}
	return cfg
}

// TestRule603_6c_FromAnywhereDoesNotLookBack checks 603.6c, 603.10: an ability that triggers when a card is put into a graveyard from anywhere doesn't look back in time,
// so one whose source leaves the battlefield at the same time doesn't trigger, and one whose source stays does.
func TestRule603_6c_FromAnywhereDoesNotLookBack(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Gravewatcher", engine.WheneverThat(engine.Each(func(_ engine.View, e model.EnteredZone) bool {
		return e.To == model.ZoneGraveyard // "whenever a card is put into a graveyard from anywhere"
	}), func(ctx engine.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) }))
	g := mustNewGameFrom(t, testConfig(t, watcher))
	dying := engine.PutOntoBattlefield(g, 0, "Gravewatcher")
	engine.PutOntoBattlefield(g, 1, "Gravewatcher")
	engine.PutCounters(g, dying, engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // it dies

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1: only the Gravewatcher still on the battlefield triggers", got)
	}
	passAll(g)
	for p, want := range []int{40, 41} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule508_3a_WheneverThisAttacks checks 508.3a, 508.1m: an ability that triggers whenever its source attacks triggers as it is declared as an attacker, and not as another creature is,
// and knows the player it attacks.
func TestRule508_3a_WheneverThisAttacks(t *testing.T) {
	t.Parallel()

	bully := testCreature("Bully", engine.WheneverThat(engine.Each(func(v engine.View, e model.AttackerDeclared) bool {
		return e.Attacker == v.Source()
	}), func(ctx engine.Ctx, e model.AttackerDeclared) { ctx.LoseLife(1, e.Defending) }))
	cfg := testConfig(t, bully)
	cfg.Players = append(cfg.Players, cfg.Players[0])
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	attacker := engine.PutOntoBattlefield(g, 0, "Bully")
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g, 0, "Bully")
	passAll(g)
	passAll(g)

	mustDeclareAttackers(t, g, engine.Attack{Attacker: bears, Defender: 1}, engine.Attack{Attacker: attacker, Defender: 2})

	if got := len(g.Stack()); got != 1 {
		t.Fatalf("len(Stack()) = %d, want 1", got)
	}
	passAll(g)
	for p, want := range []int{40, 40, 39} {
		if got := g.Life(engine.PlayerID(p)); got != want {
			t.Errorf("Life(%d) = %d, want %d", p, got, want)
		}
	}
}

// TestRule603_2c_EachTriggeringKeepsWhatItDetermined checks 603.2c, 603.3: each time an ability triggers at once, it keeps on the stack what its trigger event determined then,
// in a clone of the game too. Those that trigger at once are listed in the order of the events that caused them.
func TestRule603_2c_EachTriggeringKeepsWhatItDetermined(t *testing.T) {
	t.Parallel()

	general := testCreature("General", engine.WheneverThat(
		engine.EachThat(func(_ engine.View, e model.AttackerDeclared) (model.PlayerID, bool) { return e.Defending, true }),
		func(ctx engine.Ctx, p model.PlayerID) { ctx.LoseLife(1, p) },
	))
	cfg := testConfig(t, general)
	cfg.Players = append(cfg.Players, cfg.Players[0])
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "General")
	first, second := engine.PutOntoBattlefield(g, 0, "Grizzly Bears"), engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: second, Defender: 2}, engine.Attack{Attacker: first, Defender: 1})

	clone := g.Clone()
	passAll(clone)
	if got1, got2 := clone.Life(1), clone.Life(2); got1 != 39 || got2 != 40 {
		t.Errorf("Life(1), Life(2) = %d, %d once one ability resolved, want 39, 40: the one about the last attacker resolves first", got1, got2)
	}
	passAll(clone)
	if got := clone.Life(2); got != 39 {
		t.Errorf("Life(2) = %d, want 39", got)
	}
	if got := g.Life(1); got != 40 {
		t.Errorf("Life(1) = %d in the game cloned, want 40", got)
	}
}

// TestRule603_4_InterveningIfIsCheckedTwice checks 603.4: an intervening "if" clause is checked as the ability triggers and as it resolves.
func TestRule603_4_InterveningIfIsCheckedTwice(t *testing.T) {
	t.Parallel()

	var asked atomic.Int32
	prober := testCreature("Prober", engine.Whenever(engine.Each(func(_ engine.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}).If(func(engine.View, model.StepBegan) bool {
		asked.Add(1)
		return true
	}), func(engine.Ctx) {}))
	g := mustNewGameFrom(t, testConfig(t, prober))
	engine.PutOntoBattlefield(g, 0, "Prober")
	mustPassUntil(t, g, 2, engine.StepDraw)

	if got := asked.Load(); got != 2 {
		t.Errorf("the clause was checked %d times, want 2", got)
	}
}

// TestRule701_34a_ProliferatingIsSeenOnceDone checks 701.34a, 603.10: an ability that triggers when a player proliferates sees the game once they have.
func TestRule701_34a_ProliferatingIsSeenOnceDone(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", engine.WheneverThat(engine.Each(func(v engine.View, _ model.Proliferated) bool {
		return v.PoisonCounters(1) == 2
	}), func(ctx engine.Ctx, _ model.Proliferated) { ctx.GainLife(1, ctx.You()) }))
	g := mustNewGameFrom(t, testConfig(t, watcher))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Watcher")
	engine.GivePoisonCounters(g, 1, 1)

	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)

	if got := len(g.Stack()); got != 1 {
		t.Errorf("len(Stack()) = %d, want 1: player 1 has two poison counters once player 0 has proliferated", got)
	}
}

// TestRule601_2c_AnObjectBecomesATargetOnce checks 601.2c: an object chosen for two instances of the word "target" becomes a target of the spell once.
func TestRule601_2c_AnObjectBecomesATargetOnce(t *testing.T) {
	t.Parallel()

	permanent := engine.TargetSpec{Kind: model.TargetKindPermanent}
	twice := engine.Instant(engine.CopiableValues{Name: "Twice"}, engine.NewSpellAbility(func(engine.Ctx) {}).Targeting(permanent, permanent))
	skittish := testCreature("Skittish", engine.WheneverThat(engine.Each(func(v engine.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), func(ctx engine.Ctx, _ model.BecameTarget) { ctx.GainLife(1, ctx.You()) }))
	g := mustNewGameFrom(t, testConfig(t, twice, skittish))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	target := engine.TargetObject(engine.PutOntoBattlefield(g, 0, "Skittish"))

	mustCastWith(t, g, 0, "Twice", engine.CastChoices{Targets: []engine.Target{target, target}})

	if got := len(g.Stack()); got != 2 {
		t.Errorf("len(Stack()) = %d, want 2: the spell and one ability", got)
	}
}

// TestRule113_6_AbilityFunctionsInTheZonesItsTextSays checks 113.6, 113.6b, 113.6k: a triggered ability of an instant or sorcery functions on the stack,
// and another one in the zones its text says, or that it can trigger from.
func TestRule113_6_AbilityFunctionsInTheZonesItsTextSays(t *testing.T) {
	t.Parallel()

	gain := func(ctx engine.Ctx, _ model.SpellCast) { ctx.GainLife(1, ctx.You()) }
	thisIsCast := trigger.ThisIsCast()
	thisCast := engine.Each(func(v engine.View, e model.SpellCast) bool { return e.Spell == v.Source() })
	youCast := trigger.YouCast(engine.ObjectFilter{})
	upkeep := engine.Each(func(_ engine.View, e model.StepBegan) bool { return e.Step == model.StepUpkeep })
	wish := engine.Instant(engine.CopiableValues{Name: "Wish", Triggered: []engine.TriggeredAbility{engine.WheneverThat(thisCast, gain)}},
		engine.NewSpellAbility(func(engine.Ctx) {}))
	titan := testCreature("Titan", engine.WheneverThat(thisIsCast, gain))
	emissary := testCreature("Emissary", engine.WheneverThat(youCast, gain).FunctioningIn(model.ZoneExile, model.ZoneBattlefield))
	monarch := engine.Permanent(engine.CopiableValues{
		Name: "Monarch", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Triggered: []engine.TriggeredAbility{engine.WheneverThat(upkeep, func(ctx engine.Ctx, _ model.StepBegan) {
			ctx.GainLife(1, ctx.You())
		}).FunctioningIn(model.ZoneCommand)},
	})
	newGame := func(t *testing.T) *engine.Game {
		t.Helper()
		cfg := testConfig(t, wish, titan, emissary, monarch)
		cfg.Players[1].Commanders = []string{"Monarch"}
		g := mustNewGameFrom(t, cfg)
		if got := len(g.Stack()); got != 1 {
			t.Fatalf("len(Stack()) = %d in the upkeep, want 1: the ability of the Monarch in the command zone", got)
		}
		mustPassUntil(t, g, 1, engine.StepPrecombatMain)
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
			mustCastWithFloatingMana(t, g, 0, test.cast, engine.ColorGreen, engine.ColorGreen)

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
		mustCastWithFloatingMana(t, g, 0, "Grizzly Bears", engine.ColorGreen, engine.ColorGreen)

		if got := len(g.Stack()) - 1; got != 2 {
			t.Errorf("abilities on the stack above the spell = %d, want 2", got)
		}
	})
}

// TestNewCatalogRejectsWhatItCannotHold checks that a catalog isn't built with a card that isn't one the rules know, two cards with the same name,
// or a triggered ability functioning in a hand or library (603.2f).
func TestNewCatalogRejectsWhatItCannotHold(t *testing.T) {
	t.Parallel()

	inHand := engine.WheneverThat(engine.Each(func(engine.View, model.StepBegan) bool { return true }), func(engine.Ctx, model.StepBegan) {}).FunctioningIn(model.ZoneHand)
	for name, cards := range map[string][]*engine.OracleCard{
		"no effect":                {testCreature("Test Creature", engine.Whenever(trigger.BeginningOfYour(model.StepUpkeep), nil))},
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

	gain := engine.WheneverThat(engine.Each(func(_ engine.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}), func(ctx engine.Ctx, _ model.StepBegan) { ctx.GainLife(1, ctx.You()) })
	triggered := []engine.TriggeredAbility{gain}
	gainer := testCreature("Gainer", triggered...)
	triggered[0] = engine.TriggeredAbility{}
	cfg := testConfig(t, gainer)
	for range 4 {
		t.Run("game", func(t *testing.T) {
			t.Parallel()

			g := mustNewGameFrom(t, cfg)
			engine.PutOntoBattlefield(g, 0, "Gainer")
			mustPassUntil(t, g, 2, engine.StepDraw)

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
	probe := engine.Instant(
		engine.CopiableValues{Name: "Probe", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1, X: 2}},
		engine.NewSpellAbility(func(ctx engine.Ctx) { seen = ctx.Object(ctx.Source()) }),
	)
	var ability model.Object
	target := engine.TargetSpec{Kind: model.TargetKindPermanent}
	targeted := testCreature("Targeted", engine.WheneverThat(engine.Each(func(v engine.View, e model.BecameTarget) bool {
		ability = v.Object(e.Of)
		return false
	}), func(engine.Ctx, model.BecameTarget) {}))
	pointer := testCreature("Pointer", engine.WheneverThat(engine.Each(func(_ engine.View, e model.Proliferated) bool { return true }),
		func(engine.Ctx, model.Proliferated) {}).Targeting(target))
	var objects []model.Object
	var ids []model.ObjectID
	look := engine.Instant(engine.CopiableValues{Name: "Look"}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		for _, id := range ids {
			objects = append(objects, ctx.Object(id))
		}
	}))
	g := mustNewGameFrom(t, testConfig(t, probe, targeted, pointer, look))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)

	mustCastWith(t, g, 0, "Probe", engine.CastChoices{X: 3}, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue, engine.ColorBlue,
		engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)
	if seen.Kind != model.ObjectKindSpell || seen.Zone != model.ZoneStack || seen.X != 3 || seen.ManaValue() != 8 {
		t.Errorf("spell = kind %v, zone %v, X %d, mana value %d, want a spell on the stack with X 3 and mana value 8", seen.Kind, seen.Zone, seen.X, seen.ManaValue())
	}

	engine.PutOntoBattlefield(g, 0, "Targeted")
	engine.PutOntoBattlefield(g, 0, "Pointer")
	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)
	if ability.Kind != model.ObjectKindAbility || ability.Controller != 0 || ability.ManaValue() != 0 {
		t.Errorf("ability = kind %v, controller %d, mana value %d, want an ability player 0 controls, of mana value 0", ability.Kind, ability.Controller, ability.ManaValue())
	}
	passAll(g)

	stolen := engine.PutOntoBattlefieldOwnedBy(g, 1, 0, "Grizzly Bears")
	engine.PutCounters(g, stolen, engine.CounterKindPlusOnePlusOne, 2)
	token := engine.PutTokenOntoBattlefield(g, 1, "Grizzly Bears")
	gone := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	engine.ExilePermanent(g, gone)
	inGraveyard := g.Graveyard(0)[0] // the Probe
	ids = []model.ObjectID{stolen, token, gone, inGraveyard, 0, 9999, -1}
	mustCastWith(t, g, 0, "Look", engine.CastChoices{})
	passAll(g)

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
			o.Counters[model.CounterKindPlusOnePlusOne] != tc.counters || o.ManaValue() != tc.value {
			t.Errorf("%s = %+v, want %+v", tc.name, o, tc)
		}
	}
}

// TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent checks 608.2f, 603.10a: permanents exiled by one instruction leave at once,
// so that each of them with an ability that triggers when a creature leaves the battlefield sees them all leave.
func TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", engine.WheneverThat(engine.Each(func(_ engine.View, e model.LeftZone) bool {
		return e.From == model.ZoneBattlefield
	}), func(ctx engine.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) }))
	var ids []model.ObjectID
	exile := engine.Sorcery(engine.CopiableValues{Name: "Banish"}, engine.NewSpellAbility(func(ctx engine.Ctx) { ctx.Exile(ids...) }))
	g := mustNewGameFrom(t, testConfig(t, watcher, exile))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	ids = []model.ObjectID{engine.PutOntoBattlefield(g, 0, "Watcher"), engine.PutOntoBattlefield(g, 1, "Watcher")}

	mustCastWith(t, g, 0, "Banish", engine.CastChoices{})
	passAll(g)

	if got := len(g.Stack()); got != 4 {
		t.Errorf("len(Stack()) = %d, want 4: each Watcher sees both leave", got)
	}
}

// TestRule107_1b_ActionsLeaveTheGameSound checks 107.1b, 400.7, 800.4a: an action of a card with a negative number does nothing, nor does one on a player or an object that isn't there,
// an ability moved to another zone, or counters of no kind.
func TestRule107_1b_ActionsLeaveTheGameSound(t *testing.T) {
	t.Parallel()

	reckless := testCreature("Reckless", engine.WheneverThat(engine.Each(func(v engine.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), func(ctx engine.Ctx, e model.BecameTarget) {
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
	}))
	pointer := testCreature("Pointer", engine.WheneverThat(engine.Each(func(_ engine.View, e model.Proliferated) bool { return true }),
		func(engine.Ctx, model.Proliferated) {}).Targeting(engine.TargetSpec{Kind: model.TargetKindPermanent}))
	g := mustNewGameFrom(t, testConfig(t, reckless, pointer))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	id := engine.PutOntoBattlefield(g, 0, "Reckless")
	engine.PutOntoBattlefield(g, 0, "Pointer")
	mustCastWithFloatingMana(t, g, 0, "Steady Progress", engine.ColorBlue, engine.ColorBlue, engine.ColorBlue)
	passAll(g)
	hand := len(g.Hand(0))

	passAll(g) // the ability of Reckless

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

	ghoul := testCreature("Ghoul", engine.WheneverThat(engine.Each(func(_ engine.View, e model.LeftZone) bool {
		return e.Dies()
	}), func(ctx engine.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) }).FunctioningIn(model.ZoneGraveyard))
	g := mustNewGameFrom(t, testConfig(t, ghoul))
	engine.PutInGraveyard(g, 1, "Ghoul")
	engine.PutCounters(g, engine.PutOntoBattlefield(g, 0, "Ghoul"), engine.CounterKindMinusOneMinusOne, 1)

	g.PassPriority() // it dies
	for len(g.Stack()) > 0 {
		passAll(g)
	}

	if got0, got1 := g.Life(0), g.Life(1); got0 != 40 || got1 != 41 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 40, 41: only the Ghoul already in a graveyard triggers", got0, got1)
	}
}

// TestRule120_1_DamageToAPermanentIsDealtToNoPlayer checks 120.1: what triggers on damage dealt to a player doesn't on damage dealt to a permanent, for the first player neither.
func TestRule120_1_DamageToAPermanentIsDealtToNoPlayer(t *testing.T) {
	t.Parallel()

	sufferer := testCreature("Sufferer", engine.WheneverThat(engine.Each(func(v engine.View, e model.DamageDealt) bool {
		return e.To.Is(v.You())
	}), func(ctx engine.Ctx, _ model.DamageDealt) { ctx.GainLife(1, ctx.You()) }))
	g := mustNewGameFrom(t, testConfig(t, sufferer))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Sufferer")
	engine.PutOntoBattlefield(g, 1, "Sufferer")
	attacker := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	blocker := engine.PutOntoBattlefield(g, 1, "Grizzly Bears")
	mustReachDeclareAttackers(t, g)
	mustDeclareAttackers(t, g, engine.Attack{Attacker: attacker, Defender: 1})
	passAll(g)
	mustDeclareBlockers(t, g, 1, engine.Block{Blocker: blocker, Attacker: attacker})
	mustDealCombatDamage(t, g)

	if got := len(g.Stack()); got != 0 {
		t.Errorf("len(Stack()) = %d, want 0: no player was dealt damage", got)
	}
}

// orderRecorder records the trigger conditions of the abilities it orders, and orders them as DefaultChooser does.
type orderRecorder struct {
	engine.DefaultChooser

	conditions *[]string
}

func (c orderRecorder) OrderTriggers(_ *engine.Game, _ engine.PlayerID, triggered []engine.WaitingTrigger) []engine.WaitingTrigger {
	for _, t := range triggered {
		*c.conditions = append(*c.conditions, t.Condition)
	}
	return triggered
}

// TestRule603_3b_WhoOrdersTriggersKnowsTheirConditions checks 603.3b: the player who orders the abilities that triggered is given what each triggers on.
func TestRule603_3b_WhoOrdersTriggersKnowsTheirConditions(t *testing.T) {
	t.Parallel()

	var got []string
	g := mustNewGameInMainPhaseWith(t, orderRecorder{conditions: &got})
	engine.PutOntoBattlefield(g, 0, "Contaminant Grafter")
	thrummingbird := engine.PutOntoBattlefield(g, 0, "Thrummingbird")

	mustAttackUnblocked(t, g, engine.Attack{Attacker: thrummingbird, Defender: 1})
	mustDealCombatDamage(t, g)

	want := []string{"whenever one or more creatures you control deal combat damage to one or more players", "whenever a creature deals combat damage to a player"}
	if !slices.Equal(got, want) {
		t.Errorf("conditions = %q, want %q", got, want)
	}
}

// TestRule608_2n_ACtxIsDeadOnceItsResolutionIsOver checks 608.2n: a Ctx a card keeps after the resolution acts on nothing and sees nothing, even given to a trigger condition.
func TestRule608_2n_ACtxIsDeadOnceItsResolutionIsOver(t *testing.T) {
	t.Parallel()

	var kept engine.Ctx
	keeper := testCreature("Keeper",
		engine.Whenever(trigger.BeginningOfYour(model.StepUpkeep), func(ctx engine.Ctx) {
			kept = ctx
			ctx.GainLife(1, ctx.You())
		}),
		engine.Whenever(engine.Each(func(v engine.View, e model.StepBegan) bool {
			if kept != (engine.Ctx{}) && e.Step == model.StepDraw {
				act(kept, v.Source())
			}
			return false
		}), func(engine.Ctx) {}),
	)
	g := mustNewGameFrom(t, testConfig(t, keeper))
	keeperID := engine.PutOntoBattlefield(g, 1, "Keeper")
	mustPassUntil(t, g, 2, engine.StepPrecombatMain)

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

// TestTheZeroCtxActsOnNothing checks that a Ctx of no resolution, which a card can write, sees nothing and acts on nothing.
func TestTheZeroCtxActsOnNothing(t *testing.T) {
	t.Parallel()

	var ctx engine.Ctx
	act(ctx, 1)

	if got := ctx.Object(1); got.Kind != 0 {
		t.Errorf("Object() = %+v, want no object", got)
	}
	if x, life, opponents := ctx.X(), ctx.Life(0), ctx.Opponents(); x != 0 || life != 0 || len(opponents) != 0 {
		t.Errorf("X(), Life(), Opponents() = %d, %d, %v, want 0, 0, none", x, life, opponents)
	}
}

// act does every action it can through the Ctx.
func act(ctx engine.Ctx, id model.ObjectID) {
	ctx.Choose(ctx.You(), []model.ObjectID{id})
	ctx.MayChoose(ctx.You(), []model.ObjectID{id})
	ctx.Draw(1, ctx.You())
	ctx.GainLife(1, ctx.You())
	ctx.LoseLife(1, ctx.You())
	ctx.GetCounters(model.CounterKindPoison, 1, ctx.You())
	ctx.Proliferate()
	ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, id)
	ctx.PutOntoBattlefield(ctx.Hand(ctx.You(), engine.ObjectFilter{})...)
	ctx.ReturnToHand(ctx.Permanents(engine.ObjectFilter{})...)
	ctx.SacrificeChosen(1, engine.ObjectFilter{}, ctx.You())
	ctx.Exile(id)
}

// TestRule603_2_ATriggerConditionThatActsDoesNotTriggerForever checks 603.2, 603.10: what a trigger condition sees happened before it is checked,
// so a Ctx it is wrongly given while the resolution goes on doesn't have it checked on the same events again.
func TestRule603_2_ATriggerConditionThatActsDoesNotTriggerForever(t *testing.T) {
	t.Parallel()

	var resolving engine.Ctx
	rebel := testCreature("Rebel", engine.Whenever(engine.Each(func(v engine.View, _ model.LeftZone) bool {
		if resolving != (engine.Ctx{}) {
			resolving.GainLife(1, v.You())
		}
		return false
	}), func(engine.Ctx) {}))
	banish := engine.Sorcery(engine.CopiableValues{Name: "Banish"}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		resolving = ctx
		ctx.Exile(ctx.Permanents(engine.ObjectFilter{Another: true, Controller: engine.ControllerOpponent})...)
	}))
	g := mustNewGameFrom(t, testConfig(t, rebel, banish))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 0, "Rebel")
	engine.PutOntoBattlefield(g, 1, "Grizzly Bears")

	mustCastWith(t, g, 0, "Banish", engine.CastChoices{})
	passAll(g)

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
}

// TestRule115_3_AnObjectTargetedTwiceIsAffectedTwice checks 115.3: an object chosen for two instances of the word "target" is affected for each.
func TestRule115_3_AnObjectTargetedTwiceIsAffectedTwice(t *testing.T) {
	t.Parallel()

	permanent, player := engine.TargetSpec{Kind: model.TargetKindPermanent}, engine.TargetSpec{Kind: model.TargetKindPlayer}
	twice := engine.Instant(engine.CopiableValues{Name: "Twice"}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		ctx.PutCounters(model.CounterKindPlusOnePlusOne, 1, ctx.Target(0).Object, ctx.Target(1).Object)
		ctx.LoseLife(1, ctx.Target(2).Player, ctx.Target(3).Player)
		ctx.Draw(1, ctx.Target(2).Player, ctx.Target(3).Player)
		ctx.GetCounters(model.CounterKindPoison, 1, ctx.Target(2).Player, ctx.Target(3).Player)
	}).Targeting(permanent, permanent, player, player))
	g := mustNewGameFrom(t, testConfig(t, twice))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	bears := engine.PutOntoBattlefield(g, 0, "Grizzly Bears")
	hand := len(g.Hand(1))

	mustCastWith(t, g, 0, "Twice", engine.CastChoices{Targets: []engine.Target{
		engine.TargetObject(bears), engine.TargetObject(bears), engine.TargetPlayer(1), engine.TargetPlayer(1),
	}})
	passAll(g)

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

	gainX := func(ctx engine.Ctx) { ctx.GainLife(ctx.X(), ctx.You()) }
	hydra := engine.Permanent(engine.CopiableValues{
		Name: "Hydra", ManaCost: model.ManaCost{X: 1}, Types: model.NewTypeSet(model.CardTypeCreature), // a 0/0, which dies at once
		Triggered: []engine.TriggeredAbility{engine.Whenever(trigger.Enters(engine.ObjectFilter{This: true}), gainX)},
	})
	greeter := testCreature("Greeter", engine.Whenever(trigger.Enters(engine.ObjectFilter{Another: true}), gainX))
	g := mustNewGameFrom(t, testConfig(t, hydra, greeter))
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.PutOntoBattlefield(g, 1, "Greeter")

	mustCastWith(t, g, 0, "Hydra", engine.CastChoices{X: 3}, engine.ColorGreen, engine.ColorGreen, engine.ColorGreen)
	for len(g.Stack()) > 0 {
		passAll(g)
	}
	engine.ReturnFromExile(g, exiled(g, 0, "Hydra"))
	g.PassPriority()
	for len(g.Stack()) > 0 {
		passAll(g)
	}

	if got0, got1 := g.Life(0), g.Life(1); got0 != 43 || got1 != 40 {
		t.Errorf("Life(0), Life(1) = %d, %d, want 43, 40", got0, got1)
	}
}

// TestRule608_2d_APlayerChoosesAPlayer checks 608.2d: a player chooses a player as they choose an object, only one they may, or the first one, or none if they may choose none.
func TestRule608_2d_APlayerChoosesAPlayer(t *testing.T) {
	t.Parallel()

	tests := map[string]struct {
		index  int
		may    bool
		poison [3]int
	}{
		"second":                    {index: 1, poison: [3]int{0, 0, 1}},
		"none when one is required": {index: -1, poison: [3]int{0, 1, 0}},
		"not one of them":           {index: 2, poison: [3]int{0, 1, 0}},
		"none":                      {index: -1, may: true},
	}
	for name, tc := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			curse := engine.Sorcery(engine.CopiableValues{Name: "Curse"}, engine.NewSpellAbility(func(ctx engine.Ctx) {
				choose := ctx.Choose[model.PlayerID]
				if tc.may {
					choose = ctx.MayChoose[model.PlayerID]
				}
				if opponent, ok := choose(ctx.You(), ctx.Opponents()); ok {
					ctx.GetCounters(model.CounterKindPoison, 1, opponent)
				}
			}))
			cfg := testConfig(t, curse)
			cfg.Players = append(cfg.Players, cfg.Players[0])
			cfg.Chooser = indexChooser{index: tc.index}
			g := mustNewGameFrom(t, cfg)
			mustPassUntil(t, g, 1, engine.StepPrecombatMain)
			mustCastWith(t, g, 0, "Curse", engine.CastChoices{})
			passAll(g)

			if got := [3]int{g.PoisonCounters(0), g.PoisonCounters(1), g.PoisonCounters(2)}; got != tc.poison {
				t.Errorf("poison counters = %v, want %v", got, tc.poison)
			}
		})
	}
}

// indexChooser chooses the option of the index as a spell or ability resolves, and everything else as DefaultChooser does.
type indexChooser struct {
	engine.DefaultChooser

	index int
}

func (c indexChooser) Choose(*engine.Game, engine.PlayerID, engine.ObjectID, []engine.Option, bool) int {
	return c.index
}

// TestRule800_4g_AnotherPlayerChoosesForOneWhoLeft checks 800.4g, 800.4a: another opponent of the controller makes a choice required of one who has left the game,
// who isn't an opponent anymore and no action is done to.
func TestRule800_4g_AnotherPlayerChoosesForOneWhoLeft(t *testing.T) {
	t.Parallel()

	var asked, opponents []engine.PlayerID
	chooser := choosingChooser{choose: func(p engine.PlayerID, among []engine.ObjectID, _ bool) engine.ObjectID {
		asked = append(asked, p)
		return among[0]
	}}
	ask := engine.Sorcery(engine.CopiableValues{Name: "Ask"}, engine.NewSpellAbility(func(ctx engine.Ctx) {
		for p := range model.PlayerID(5) {
			ctx.Choose(p, []model.ObjectID{1})
		}
		opponents = ctx.Opponents()
		ctx.GainLife(5, 3)
		ctx.GetCounters(model.CounterKindPoison, 1, 3)
		ctx.Draw(1, 3)
	}))
	cfg := testConfig(t, ask)
	cfg.Players = append(cfg.Players, cfg.Players[0], cfg.Players[0])
	cfg.Chooser = chooser
	g := mustNewGameFrom(t, cfg)
	mustPassUntil(t, g, 1, engine.StepPrecombatMain)
	engine.SetLife(g, 3, 0)
	mustCastWith(t, g, 0, "Ask", engine.CastChoices{})
	for len(g.Stack()) > 0 {
		passRound(g)
	}

	if want := []engine.PlayerID{0, 1, 2, 1}; !slices.Equal(asked, want) {
		t.Errorf("players who chose = %v, want %v", asked, want)
	}
	if want := []engine.PlayerID{1, 2}; !slices.Equal(opponents, want) {
		t.Errorf("Opponents() = %v, want %v", opponents, want)
	}
	if life, poison := g.Life(3), g.PoisonCounters(3); life != 0 || poison != 0 {
		t.Errorf("Life(3), PoisonCounters(3) = %d, %d, want 0, 0: they left", life, poison)
	}
}
