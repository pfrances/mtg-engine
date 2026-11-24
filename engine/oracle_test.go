package engine_test

import (
	"slices"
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

// gravewatcher has "Whenever a card is put into a graveyard from anywhere, you gain 1 life", which no card of package cards has.
type gravewatcher struct{ model.TriggeredDefaults }

func (gravewatcher) Triggers(_ model.View, batch []model.Event) []int {
	var entering []int
	for i, e := range batch {
		if e, ok := e.(model.EnteredZone); ok && e.To == model.ZoneGraveyard {
			entering = append(entering, i)
		}
	}
	return entering
}

func (gravewatcher) Resolve(ctx model.Ctx) { ctx.GainLife(ctx.You(), 1) }

// TestRule603_6c_FromAnywhereDoesNotLookBack checks 603.6c, 603.10: an ability that triggers when a card is put into a graveyard from anywhere doesn't look back in time,
// so one whose source leaves the battlefield at the same time doesn't trigger, and one whose source stays does.
func TestRule603_6c_FromAnywhereDoesNotLookBack(t *testing.T) {
	t.Parallel()

	watcher := model.Permanent(model.CopiableValues{
		Name: "Gravewatcher", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1, Triggered: []model.TriggeredAbility{gravewatcher{}},
	})
	cfg := engine.Config{Players: make([]engine.PlayerConfig, 2), Cards: []*model.OracleCard{watcher}}
	for p := range cfg.Players {
		cfg.Players[p].Library = []string{"Island", "Island"}
	}
	g := mustNewGameFrom(t, cfg)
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
