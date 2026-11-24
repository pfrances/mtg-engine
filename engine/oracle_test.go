package engine_test

import (
	"slices"
	"sync/atomic"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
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

// onEach is the trigger condition each event of the type that matches is an occurrence of.
func onEach[E model.Event](matches func(v model.View, e E) bool) model.TriggerCondition[E] {
	return func(v model.View, batch model.List[model.Event]) []model.Occurrence[E] {
		var occurrences []model.Occurrence[E]
		for e := range batch.All {
			if e, ok := e.(E); ok && matches(v, e) {
				occurrences = append(occurrences, model.Occurrence[E]{Events: []model.Event{e}, Determined: e})
			}
		}
		return occurrences
	}
}

// testCreature returns a 1/1 creature with the triggered abilities, for a rule no card of package cards has the abilities of.
func testCreature(name string, triggered ...model.TriggeredAbility) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: name, Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Triggered: triggered,
	})
}

// testConfig returns the configuration of a two-player game with the cards, in which nobody loses by drawing.
func testConfig(t *testing.T, cards ...*model.OracleCard) engine.Config {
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

	watcher := testCreature("Gravewatcher", model.Whenever(onEach(func(_ model.View, e model.EnteredZone) bool {
		return e.To == model.ZoneGraveyard // "whenever a card is put into a graveyard from anywhere"
	}), func(ctx model.Ctx, _ model.EnteredZone) { ctx.GainLife(1, ctx.You()) }))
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

	bully := testCreature("Bully", model.Whenever(onEach(func(v model.View, e model.AttackerDeclared) bool {
		return e.Attacker == v.Source()
	}), func(ctx model.Ctx, e model.AttackerDeclared) { ctx.LoseLife(1, e.Defending) }))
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
// in a clone of the game too. Those that trigger at once are listed in the order their events happened, and an event that didn't happen orders its ability last.
func TestRule603_2c_EachTriggeringKeepsWhatItDetermined(t *testing.T) {
	t.Parallel()

	// It triggers three times at the beginning of an upkeep, only the last of which is about an event of the batch.
	counter := testCreature("Counter", model.Whenever(
		func(_ model.View, batch model.List[model.Event]) []model.Occurrence[model.PlayerID] {
			var upkeep []model.Event
			for e := range batch.All {
				if e, ok := e.(model.StepBegan); ok && e.Step == model.StepUpkeep {
					upkeep = append(upkeep, e)
				}
			}
			if len(upkeep) == 0 {
				return nil
			}
			return []model.Occurrence[model.PlayerID]{
				{Determined: 0},
				{Events: []model.Event{model.Proliferated{}}, Determined: 0},
				{Events: upkeep, Determined: 1},
			}
		},
		func(ctx model.Ctx, p model.PlayerID) { ctx.LoseLife(1, p) },
	))
	g := mustNewGameFrom(t, testConfig(t, counter))
	engine.PutOntoBattlefield(g, 0, "Counter")
	mustPassUntil(t, g, 2, engine.StepUpkeep)
	if got := len(g.Stack()); got != 3 {
		t.Fatalf("len(Stack()) = %d, want 3", got)
	}

	clone := g.Clone()
	passAll(clone)
	passAll(clone)
	if got0, got1 := clone.Life(0), clone.Life(1); got0 != 38 || got1 != 40 {
		t.Errorf("Life(0), Life(1) = %d, %d once two abilities resolved, want 38, 40: the one about the event of the batch is the first one on the stack", got0, got1)
	}
	passAll(clone)
	if got := clone.Life(1); got != 39 {
		t.Errorf("Life(1) = %d, want 39", got)
	}
	if got := g.Life(0); got != 40 {
		t.Errorf("Life(0) = %d in the game cloned, want 40", got)
	}
}

// TestRule603_4_InterveningIfChangesNothing checks 603.4: an intervening "if" clause sees the game, as the ability triggers and as it resolves, and can't act on it.
func TestRule603_4_InterveningIfChangesNothing(t *testing.T) {
	t.Parallel()

	var asked, acts atomic.Int32
	prober := testCreature("Prober", model.Whenever(onEach(func(_ model.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}), func(model.Ctx, model.StepBegan) {}).If(func(v model.View, _ model.StepBegan) bool {
		asked.Add(1)
		if _, ok := v.(model.Ctx); ok {
			acts.Add(1)
		}
		return true
	}))
	g := mustNewGameFrom(t, testConfig(t, prober))
	engine.PutOntoBattlefield(g, 0, "Prober")
	mustPassUntil(t, g, 2, engine.StepDraw)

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

	watcher := testCreature("Watcher", model.Whenever(onEach(func(v model.View, _ model.Proliferated) bool {
		return v.PoisonCounters(1) == 2
	}), func(ctx model.Ctx, _ model.Proliferated) { ctx.GainLife(1, ctx.You()) }))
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

	permanent := model.TargetSpec{Kind: model.TargetKindPermanent}
	twice := model.Instant(model.CopiableValues{Name: "Twice"}, model.NewSpellAbility(func(model.Ctx) {}).Targeting(permanent, permanent))
	skittish := testCreature("Skittish", model.Whenever(onEach(func(v model.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), func(ctx model.Ctx, _ model.BecameTarget) { ctx.GainLife(1, ctx.You()) }))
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

	gain := func(ctx model.Ctx, _ model.SpellCast) { ctx.GainLife(1, ctx.You()) }
	thisIsCast := onEach(func(v model.View, e model.SpellCast) bool { return e.Spell == v.Source() })
	youCast := onEach(func(v model.View, e model.SpellCast) bool { return v.Object(e.Spell).Controller == v.You() })
	upkeep := onEach(func(_ model.View, e model.StepBegan) bool { return e.Step == model.StepUpkeep })
	wish := model.Instant(model.CopiableValues{Name: "Wish", Triggered: []model.TriggeredAbility{model.Whenever(thisIsCast, gain)}},
		model.NewSpellAbility(func(model.Ctx) {}))
	titan := testCreature("Titan", model.Whenever(thisIsCast, gain).FunctioningIn(model.ZoneStack))
	emissary := testCreature("Emissary", model.Whenever(youCast, gain).FunctioningIn(model.ZoneExile, model.ZoneBattlefield))
	monarch := model.Permanent(model.CopiableValues{
		Name: "Monarch", Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Triggered: []model.TriggeredAbility{model.Whenever(upkeep, func(ctx model.Ctx, _ model.StepBegan) {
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

	inHand := model.Whenever(onEach(func(model.View, model.StepBegan) bool { return true }), func(model.Ctx, model.StepBegan) {}).FunctioningIn(model.ZoneHand)
	for name, cards := range map[string][]*model.OracleCard{
		"no effect":                {testCreature("Test Creature", model.Whenever(onEach(func(model.View, model.StepBegan) bool { return true }), nil))},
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

	gain := model.Whenever(onEach(func(_ model.View, e model.StepBegan) bool {
		return e.Step == model.StepUpkeep
	}), func(ctx model.Ctx, _ model.StepBegan) { ctx.GainLife(1, ctx.You()) })
	triggered := []model.TriggeredAbility{gain}
	cfg := testConfig(t, testCreature("Gainer", triggered...))
	triggered[0] = nil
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
	probe := model.Instant(
		model.CopiableValues{Name: "Probe", ManaCost: model.ManaCost{Symbols: model.Mana{model.ColorBlue: 1}, Generic: 1, X: 2}},
		model.NewSpellAbility(func(ctx model.Ctx) { seen = ctx.Object(ctx.Source()) }),
	)
	var ability model.Object
	target := model.TargetSpec{Kind: model.TargetKindPermanent}
	targeted := testCreature("Targeted", model.Whenever(onEach(func(v model.View, e model.BecameTarget) bool {
		ability = v.Object(e.Of)
		return false
	}), func(model.Ctx, model.BecameTarget) {}))
	pointer := testCreature("Pointer", model.Whenever(onEach(func(_ model.View, e model.Proliferated) bool { return true }),
		func(model.Ctx, model.Proliferated) {}).Targeting(target))
	var objects []model.Object
	var ids []model.ObjectID
	look := model.Instant(model.CopiableValues{Name: "Look"}, model.NewSpellAbility(func(ctx model.Ctx) {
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
		token, creature   bool
		zone              model.Zone
		owner, controller model.PlayerID
		counters, value   int
	}{
		{name: "permanent another player owns", kind: model.ObjectKindPermanent, creature: true, zone: model.ZoneBattlefield, owner: 1, counters: 2, value: 2},
		{name: "token", kind: model.ObjectKindPermanent, token: true, creature: true, zone: model.ZoneBattlefield, owner: 1, controller: 1, value: 2},
		{name: "permanent that left", kind: model.ObjectKindPermanent, creature: true, zone: model.ZoneBattlefield, owner: 1, controller: 1, value: 2},
		{name: "card in a graveyard", kind: model.ObjectKindCard, zone: model.ZoneGraveyard, value: 2},
		{name: "object 0"}, {name: "object never made"}, {name: "negative object"},
	}
	for i, tc := range tests {
		o := objects[i]
		if o.Kind != tc.kind || o.Token != tc.token || o.Is(model.CardTypeCreature) != tc.creature || o.Zone != tc.zone || o.Owner != tc.owner || o.Controller != tc.controller ||
			o.Counters[model.CounterKindPlusOnePlusOne] != tc.counters || o.ManaValue() != tc.value {
			t.Errorf("%s = %+v, want %+v", tc.name, o, tc)
		}
	}
}

// TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent checks 608.2f, 603.10a: permanents exiled by one instruction leave at once,
// so that each of them with an ability that triggers when a creature leaves the battlefield sees them all leave.
func TestRule608_2f_AnActionOnSeveralObjectsIsOneEvent(t *testing.T) {
	t.Parallel()

	watcher := testCreature("Watcher", model.Whenever(onEach(func(_ model.View, e model.LeftZone) bool {
		return e.From == model.ZoneBattlefield
	}), func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) }))
	var ids []model.ObjectID
	exile := model.Sorcery(model.CopiableValues{Name: "Banish"}, model.NewSpellAbility(func(ctx model.Ctx) { ctx.Exile(ids...) }))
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

	reckless := testCreature("Reckless", model.Whenever(onEach(func(v model.View, e model.BecameTarget) bool {
		return e.Object == v.Source()
	}), func(ctx model.Ctx, e model.BecameTarget) {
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
	pointer := testCreature("Pointer", model.Whenever(onEach(func(_ model.View, e model.Proliferated) bool { return true }),
		func(model.Ctx, model.Proliferated) {}).Targeting(model.TargetSpec{Kind: model.TargetKindPermanent}))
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

	ghoul := testCreature("Ghoul", model.Whenever(onEach(func(_ model.View, e model.LeftZone) bool {
		return e.Dies()
	}), func(ctx model.Ctx, _ model.LeftZone) { ctx.GainLife(1, ctx.You()) }).FunctioningIn(model.ZoneGraveyard))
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

// TestRule603_3_EventsStayAsTheyWere checks 603.2, 603.3: the events an ability triggered on, which it holds on the stack, stay as they were, whatever happens before it resolves.
func TestRule603_3_EventsStayAsTheyWere(t *testing.T) {
	t.Parallel()

	recorder := testCreature("Recorder", model.Whenever(
		func(_ model.View, batch model.List[model.Event]) []model.Occurrence[model.List[model.Event]] {
			if !batch.Has(model.StepBegan{Step: model.StepUpkeep, Active: 1}) {
				return nil
			}
			return []model.Occurrence[model.List[model.Event]]{{Determined: batch}}
		},
		func(ctx model.Ctx, batch model.List[model.Event]) {
			if batch.Has(model.StepBegan{Step: model.StepUpkeep, Active: 1}) {
				ctx.GainLife(1, ctx.You())
			}
		},
	))
	g := mustNewGameFrom(t, testConfig(t, recorder))
	engine.PutOntoBattlefield(g, 0, "Recorder")
	mustPassUntil(t, g, 2, engine.StepUpkeep)
	engine.ExilePermanent(g, engine.PutOntoBattlefield(g, 1, "Grizzly Bears"))
	passAll(g)

	if got := g.Life(0); got != 41 {
		t.Errorf("Life(0) = %d, want 41", got)
	}
}

// TestRule120_1_DamageToAPermanentIsDealtToNoPlayer checks 120.1: what triggers on damage dealt to a player doesn't on damage dealt to a permanent, for the first player neither.
func TestRule120_1_DamageToAPermanentIsDealtToNoPlayer(t *testing.T) {
	t.Parallel()

	sufferer := testCreature("Sufferer", model.Whenever(onEach(func(v model.View, e model.DamageDealt) bool {
		return e.To.Is(v.You())
	}), func(ctx model.Ctx, _ model.DamageDealt) { ctx.GainLife(1, ctx.You()) }))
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
