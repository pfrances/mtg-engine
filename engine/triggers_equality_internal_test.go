package engine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
	"strings"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

// TestTriggersDoAsTheGameDid checks that the triggered abilities do what the code of the game they replace does, on each state of the corpus (#277).
// It goes with the old code.
func TestTriggersDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range triggerStates(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, oldTriggers.run, newTriggers.run); diff != "" {
				t.Errorf("%s: the old and the new code of the triggers differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// triggerStates returns, for calls that make their own objects and events, the states of the corpus built with abilities that trigger or a batch open,
// and one in thirty-two of those played.
func triggerStates(t *testing.T) []state {
	t.Helper()

	states := mustCorpus(t)
	built := slices.IndexFunc(states, func(s state) bool { return strings.HasSuffix(s.name, " set up") })
	named := []string{"set up", "a batch open", "a trigger and a state-based action pending", "a turn with much to end", "abilities removed", "control of control", "exiles watched"}
	var sampled []state
	for i, s := range states {
		if i < built && i%32 == 0 || slices.ContainsFunc(named, func(n string) bool { return strings.HasSuffix(s.name, " "+n) }) {
			sampled = append(sampled, s)
		}
	}
	return sampled
}

// triggerCode is the code of one side: the old methods of the game, or those of its triggered abilities.
type triggerCode struct {
	waiting               func(g *Game) []TriggeredAbility
	waitingCount          func(g *Game) int
	forgetSince           func(g *Game, n int)
	noteTriggers          func(g *Game, c *card, name string)
	collectTriggered      func(g *Game, events []model.Event)
	triggered             func(g *Game, events []model.Event) []pendingTrigger
	possibleSources       func(g *Game, b *batch) []possibleSource
	mayTrigger            func(g *Game, id ObjectID, kinds, granted model.EventKinds) bool
	lastKnownTriggerKinds func(g *Game, id ObjectID) model.EventKinds
	xAsEntered            func(g *Game, t pendingTrigger) int
	putTriggersOnStack    func(g *Game) bool
	triggerReflexive      func(g *Game, source ObjectID, you PlayerID, r model.ReflexiveTriggering)
	createDelayed         func(g *Game, source ObjectID, you PlayerID, a model.TriggeredAbility)
	recomputeSources      func(g *Game, b *batch, sources []possibleSource)
}

var oldTriggers = triggerCode{ //nolint:gochecknoglobals // a read-only table of the test
	waiting:      (*Game).Triggered,
	waitingCount: func(g *Game) int { return len(g.pending) },
	forgetSince:  func(g *Game, n int) { g.pending = g.pending[:n] },
	noteTriggers: func(g *Game, c *card, name string) {
		def, _ := g.catalog.lookup(name)
		for _, f := range def.Faces() {
			g.noteTriggers(c, f)
		}
	},
	collectTriggered:      (*Game).collectTriggered,
	triggered:             (*Game).triggered,
	possibleSources:       (*Game).possibleSources,
	mayTrigger:            (*Game).mayTrigger,
	lastKnownTriggerKinds: (*Game).lastKnownTriggerKinds,
	xAsEntered:            (*Game).xAsEntered,
	putTriggersOnStack:    (*Game).putTriggersOnStack,
	triggerReflexive: func(g *Game, source ObjectID, you PlayerID, r model.ReflexiveTriggering) {
		(&resolution{view: g.viewValue(source, you)}).Trigger(r)
	},
	createDelayed:    (*Game).createDelayed,
	recomputeSources: (*Game).recomputeSources,
}

var newTriggers = triggerCode{ //nolint:gochecknoglobals // a read-only table of the test
	waiting:      func(g *Game) []TriggeredAbility { return g.triggeredAbilities.waiting() },
	waitingCount: func(g *Game) int { return g.triggeredAbilities.waitingCount() },
	forgetSince:  func(g *Game, n int) { g.triggeredAbilities.forgetSince(n) },
	noteTriggers: func(g *Game, c *card, name string) {
		def, _ := g.catalog.lookup(name)
		for _, f := range def.Faces() {
			g.triggeredAbilities.noteTriggers(c, f)
		}
	},
	collectTriggered: func(g *Game, events []model.Event) {
		g.triggeredAbilities.collectTriggered((*triggersPort)(g), events)
	},
	triggered: func(g *Game, events []model.Event) []pendingTrigger {
		return g.triggeredAbilities.triggered((*triggersPort)(g), events)
	},
	possibleSources: func(g *Game, b *batch) []possibleSource {
		return g.triggeredAbilities.possibleSources((*triggersPort)(g), b)
	},
	mayTrigger: func(g *Game, id ObjectID, kinds, granted model.EventKinds) bool {
		return g.triggeredAbilities.mayTrigger((*triggersPort)(g), id, kinds, granted)
	},
	lastKnownTriggerKinds: func(g *Game, id ObjectID) model.EventKinds {
		return g.triggeredAbilities.lastKnownTriggerKinds((*triggersPort)(g), id)
	},
	xAsEntered: func(g *Game, t pendingTrigger) int { return g.triggeredAbilities.xAsEntered((*triggersPort)(g), t) },
	putTriggersOnStack: func(g *Game) bool {
		return g.triggeredAbilities.putTriggersOnStack((*triggersPort)(g))
	},
	triggerReflexive: func(g *Game, source ObjectID, you PlayerID, r model.ReflexiveTriggering) {
		g.triggeredAbilities.triggerReflexive((*triggersPort)(g), source, you, r)
	},
	createDelayed: func(g *Game, source ObjectID, you PlayerID, a model.TriggeredAbility) {
		g.triggeredAbilities.createDelayed((*triggersPort)(g), source, you, a)
	},
	recomputeSources: func(g *Game, b *batch, sources []possibleSource) {
		g.triggeredAbilities.recomputeSources((*triggersPort)(g), b, sources)
	},
}

// triggerFixture is what the calls of the triggers are about.
type triggerFixture struct {
	cutthroat, theirCutthroat, grenzo, human, victim, asEntered, spell ObjectID
	events                                                             []model.Event
}

// mustTriggerFixture puts permanents with triggered abilities of each kind the calls take a way through, then has some die, one enter and stay, one enter and leave,
// and one enter from the stack with a value of X, and returns their events, which the game collects no abilities for.
func mustTriggerFixture(g *Game) triggerFixture {
	human := PutOntoBattlefield(g, 1, "Youthful Knight") // before the other creatures the calls give player 1, so that goad targets it first
	PutOntoBattlefield(g, 1, "Coppercoat Vanguard")      // grants it ward
	f := triggerFixture{
		human:          human,
		cutthroat:      PutOntoBattlefield(g, 0, "Zulaport Cutthroat"),
		theirCutthroat: PutOntoBattlefield(g, 1, "Zulaport Cutthroat"),
		grenzo:         PutOntoBattlefield(g, 0, "Grenzo, Havoc Raiser"),
	}
	PutOntoBattlefield(g, 0, "Contaminant Grafter") // its "if" holds: player 1 has three poison counters
	PutOntoBattlefield(g, 1, "Contaminant Grafter") // its "if" doesn't: no opponent of theirs has any
	g.players.AddCounters(1, CounterKindPoison, 3)
	PutInGraveyard(g, 0, "Voidwing Hybrid")
	PutCardOntoBattlefield(g, 0, nothingToTargetCard())
	f.victim = PutOntoBattlefield(g, 0, "Grizzly Bears")
	gain := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	Create(g, f.victim, 0, model.UntilEndOfTurn, model.Continuous{
		Objects: model.TheseObjects{f.victim}, Mods: []model.Mod{model.GrantAbility{Ability: model.Whenever(model.Dies(model.This()), gain)}},
	})
	// An ability granted to a permanent that stays, on an event no permanent's card triggers on (613.1f).
	stays := PutOntoBattlefield(g, 0, "Grizzly Bears")
	Create(g, stays, 0, model.UntilEndOfTurn, model.Continuous{
		Objects: model.TheseObjects{stays}, Mods: []model.Mod{model.GrantAbility{Ability: model.Whenever(model.Proliferate(model.You()), gain)}},
	})
	// A permanent another player than its owner controls, whose abilities that player controls (603.3a).
	Create(g, f.theirCutthroat, 0, model.UntilEndOfTurn, model.Continuous{Objects: model.TheseObjects{f.theirCutthroat}, Mods: []model.Mod{model.GainControl{}}})
	// The spells: one the wards and the objects targeted are targets of, and one that enters with a value of X (107.3m).
	f.spell = g.move(zoneMove{id: PutInHand(g, 0, "Grizzly Bears")[0], enters: layers.ObjectState{Zone: zoneStack}}).Became
	x := g.move(zoneMove{id: PutCardInHand(g, 0, entersWithXCard()), enters: layers.ObjectState{Zone: zoneStack}}).Became
	g.objects.byID[x].x = 3

	g.batch.begin()
	g.move(zoneMove{id: PutInHand(g, 0, "Zulaport Cutthroat")[0], enters: layers.ObjectState{Zone: zoneBattlefield}}) // the first to enter in the batch
	g.move(zoneMove{id: f.victim, enters: layers.ObjectState{Zone: zoneGraveyard}})
	g.move(zoneMove{id: f.cutthroat, enters: layers.ObjectState{Zone: zoneGraveyard}})
	flash := g.move(zoneMove{id: PutInHand(g, 0, "Zulaport Cutthroat")[0], enters: layers.ObjectState{Zone: zoneBattlefield}}).Became
	g.move(zoneMove{id: flash, enters: layers.ObjectState{Zone: zoneGraveyard}}) // in neither zone before nor after
	f.asEntered = g.move(zoneMove{id: x, enters: layers.ObjectState{Zone: zoneBattlefield}}).Became
	f.events = append(slices.Clone(g.batch.events),
		model.StepBegan{Step: StepUpkeep, Active: 0},
		model.StepBegan{Step: StepEnd, Active: 0},
		model.DamageDealt{Source: f.grenzo, Amount: 2, To: model.RecipientPlayer(1), Combat: true},
		model.Proliferated{Player: 0},
		model.BecameTarget{Object: f.human, Of: f.spell},
	)
	// It entered from another zone first, which gives it no value of X: only the spell that became it does.
	g.objects.byID[f.spell].x = 5
	f.events = slices.Insert(f.events, 0, model.Event(model.EnteredZone{Object: f.asEntered, Was: f.spell, From: zoneExile, To: zoneBattlefield}))
	g.batch.events, g.batch.leftHosts = nil, nil // so that the calls collect them, and what triggers as they put abilities on the stack is collected at once
	g.batch.end((*batchPort)(g))
	return f
}

// nothingToTargetCard is a creature whose upkeep ability has no legal target, so it is removed from the stack (603.3d). No card of the catalog is sure to have none.
func nothingToTargetCard() *model.OracleCard {
	nothing := model.TargetPermanent(model.ObjectFilter{Where: func(model.View, model.Object) bool { return false }})
	return model.Permanent(model.CopiableValues{
		Name: "Idle Hunter", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.BeginningOf(model.You(), model.StepUpkeep), model.On(nothing, func(model.Ctx, []model.ObjectID) {}))},
	})
}

// entersWithXCard is a creature whose enters ability is about the value of X it was cast with (107.3m).
func entersWithXCard() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Counted Arrival", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(ctx.X(), ctx.You()) }))},
	})
}

// run has the code do what the triggers do, and returns what it comes to, each call on a clone of its own but the last, whose game is played on ([mustCompare]).
func (code triggerCode) run(g *Game) any {
	var came []any
	for _, on := range []func(code triggerCode, g *Game) any{collectAndPut, putAfterALeave, delayTriggers, noteCards, checkTriggers} {
		clone := g.Clone()
		came = append(came, on(code, clone), string(clone.fingerprint(nil)))
	}
	f := mustTriggerFixture(g)
	code.collectTriggered(g, f.events)
	// Player 0 puts theirs first, so what triggers on their targets waits while player 1 puts theirs (603.3b).
	g.turn.StartAt(g.turn.Number(), 0, g.turn.Step())
	g.settling.layersChanged((*settlingPort)(g))
	put := code.putTriggersOnStack(g)
	return append(came, put, waitingRead(code.waiting(g)))
}

// triggersRead returns each triggered ability as a string, what it was as it triggered included.
func triggersRead(ts []pendingTrigger) []string {
	read := make([]string, len(ts))
	for i, t := range ts {
		read[i] = fmt.Sprintf("%v %d %d %q %v controlled by %d, %T", t.Source, t.Ability, t.ID, t.Condition, t.Causes(), t.controller, t.ability)
	}
	return read
}

// waitingRead returns each triggered ability that waits as a string.
func waitingRead(ts []TriggeredAbility) []string {
	read := make([]string, len(ts))
	for i, t := range ts {
		read[i] = fmt.Sprintf("%v %d %d %q %v", t.Source, t.Ability, t.ID, t.Condition, t.Causes())
	}
	return read
}

// sourcesRead reads what may trigger on the events, and, for each object, on their kinds.
func sourcesRead(code triggerCode, g *Game, events []model.Event) []string {
	b := batch{events: events, kinds: model.KindsOf(events...)}
	read := []string{fmt.Sprint(code.possibleSources(g, &b))}
	for id := range ObjectID(len(g.objects.byID)) {
		granted := code.lastKnownTriggerKinds(g, id)
		read = append(read, fmt.Sprint(id, granted, code.mayTrigger(g, id, b.kinds, granted), code.mayTrigger(g, id, b.kinds, 0)))
	}
	return append(read, strconv.Itoa(g.sampled.sources))
}

// collectAndPut reads what triggers on the events, has them wait, then puts them on the stack.
func collectAndPut(code triggerCode, g *Game) any {
	f := mustTriggerFixture(g)
	came := []any{sourcesRead(code, g, f.events), sourcesRead(code, g, []model.Event{model.Proliferated{Player: 0}})}
	clone := g.Clone()
	found := code.triggered(clone, f.events)
	for _, t := range found {
		came = append(came, code.xAsEntered(clone, t))
	}
	came = append(came, triggersRead(found), code.waitingCount(g), code.triggered(clone, nil) == nil)
	code.collectTriggered(g, f.events)
	came = append(came, waitingRead(code.waiting(g)), code.waitingCount(g))
	g.turn.StartAt(g.turn.Number(), 1, g.turn.Step()) // player 1 puts theirs first (101.4)
	g.settling.layersChanged((*settlingPort)(g))      // what the layers read changed
	put := code.putTriggersOnStack(g)
	return append(came, put, code.putTriggersOnStack(g), (&side{game: g}).objects())
}

// putAfterALeave has a player leave before the abilities they would control are put on the stack (800.4a), and has the others forgotten as the undo of a cast does.
func putAfterALeave(code triggerCode, g *Game) any {
	f := mustTriggerFixture(g)
	n := code.waitingCount(g)
	code.collectTriggered(g, f.events)
	code.forgetSince(g, n+1)
	came := []any{waitingRead(code.waiting(g))}
	code.collectTriggered(g, f.events)
	g.players.Leave(1)
	g.settling.layersChanged((*settlingPort)(g))
	return append(came, code.putTriggersOnStack(g), waitingRead(code.waiting(g)))
}

// delayTriggers creates delayed and reflexive triggered abilities, then has events happen that trigger some of them.
func delayTriggers(code triggerCode, g *Game) any {
	f := mustTriggerFixture(g)
	gain := model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })
	never := model.BeginningOf(model.APlayer(), model.StepUpkeep).If(func(model.View, model.StepBegan) bool { return false })
	code.createDelayed(g, f.grenzo, 1, model.Whenever(model.BeginningOf(model.APlayer(), model.StepDraw), gain)) // nothing triggers it
	code.createDelayed(g, f.grenzo, 1, warpExile(f.grenzo))
	code.createDelayed(g, f.grenzo, 0, model.Whenever(never, gain))
	code.createDelayed(g, f.grenzo, 0, model.Whenever(model.BeginningOf(model.APlayer(), model.StepUpkeep), gain))
	code.createDelayed(g, f.grenzo, 0, model.TriggeredAbility{}) // not one
	reflexive := model.Reflexive(func(whenYouDo func(model.Ctx)) model.Effect {
		return model.Do(func(ctx model.Ctx) { whenYouDo(ctx) })
	}, "when you do", gain)
	caught := &triggersCaught{}
	reflexive.Resolve(caught, []int{0}, nil)
	for _, r := range append(caught.got, model.ReflexiveTriggering{}) {
		code.triggerReflexive(g, f.grenzo, 1, r)
	}
	code.collectTriggered(g, []model.Event{model.StepBegan{Step: StepUpkeep, Active: 1}, model.StepBegan{Step: StepUpkeep, Active: 0}}) // a delayed ability triggers once (603.7b)
	code.collectTriggered(g, f.events)
	return []any{waitingRead(code.waiting(g)), len(g.delayed), code.putTriggersOnStack(g)}
}

// triggersCaught keeps the reflexive triggered abilities an effect creates.
type triggersCaught struct {
	model.Ctx

	got []model.ReflexiveTriggering
}

func (c *triggersCaught) Trigger(r model.ReflexiveTriggering) { c.got = append(c.got, r) }

// noteCards notes where the triggered abilities of some cards trigger.
func noteCards(code triggerCode, g *Game) any {
	g.triggerKinds = [len(g.triggerKinds)]model.EventKinds{}
	var came []any
	for _, name := range []string{"Voidwing Hybrid", "Zulaport Cutthroat", "Grizzly Bears", "Contaminant Grafter"} {
		c := card{}
		code.noteTriggers(g, &c, name)
		came = append(came, c.triggerZones, c.triggerKinds)
	}
	return append(came, g.triggerKinds)
}

// checkTriggers has the game check cards and the sources of a batch, and returns what it tells.
func checkTriggers(code triggerCode, g *Game) any {
	f := mustTriggerFixture(g)
	var told []string
	g.checks = Checks{Cards: true, Report: func(err error) {
		told = append(told, fmt.Sprintf("%v %t", err, errors.Is(err, errRecomputed)))
	}}
	b := batch{events: f.events, kinds: model.KindsOf(f.events...)}
	code.recomputeSources(g, &b, nil)
	code.recomputeSources(g, &b, []possibleSource{{id: f.theirCutthroat}})
	// A permanent whose ability functions in the graveyard alone is no source on the battlefield (113.6): the others are given as found, as the check tells one.
	hybrid := PutOntoBattlefield(g, 0, "Voidwing Hybrid")
	var others []possibleSource
	for _, id := range g.objects.battlefield {
		if id != hybrid {
			others = append(others, possibleSource{id: id})
		}
	}
	code.recomputeSources(g, &b, others)
	// An effect whose modes or targets depend on what the trigger event determined isn't one that fits the ability.
	uneven := model.WheneverThat(model.BeginningOf(model.APlayer(), model.StepUpkeep), func(began model.StepBegan) model.Effect {
		if began.Step == 0 {
			return model.Do(func(model.Ctx) {})
		}
		return model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})
	})
	code.createDelayed(g, f.grenzo, 0, uneven)
	code.createDelayed(g, f.grenzo, 0, model.TriggeredAbility{})
	code.collectTriggered(g, []model.Event{model.StepBegan{Step: StepUpkeep, Active: 0}})
	reflexive := model.ReflexiveThat(func(whenYouDo func(model.Ctx, int)) model.Effect {
		return model.Do(func(ctx model.Ctx) { whenYouDo(ctx, 1) })
	}, "when you do", func(n int) model.Effect {
		if n == 0 {
			return model.Do(func(model.Ctx) {})
		}
		return model.On(model.TargetPermanent(model.ObjectFilter{}), func(model.Ctx, []model.ObjectID) {})
	})
	caught := &triggersCaught{}
	reflexive.Resolve(caught, []int{0}, nil)
	code.triggerReflexive(g, f.grenzo, 0, caught.got[0])
	return []any{told, len(g.delayed)}
}
