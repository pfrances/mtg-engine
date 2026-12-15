package engine

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// TestStateBasedActionsDoAsTheGameDid checks that the state-based actions and the players leaving do what the code of the game they replace does, on each state
// of the corpus sampled (#277). It goes with the old code.
func TestStateBasedActionsDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range mustSBASample(t, "set up", "a batch open", "control of control", "tapped and phased out", "a player gone before their turn",
		"a trigger and a state-based action pending", "a state-based action alone", "the game over") {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if strings.HasSuffix(s.name, " set up") {
				sbaMustAct(t, s, oldStateBasedActions.calls)
				sbaMustAct(t, s, oldStateBasedActions.isolatedCalls)
				if diff := mustCompare(t, s, oldStateBasedActions.runIsolated, newStateBasedActions.runIsolated); diff != "" {
					t.Errorf("%s (isolated): the old and the new code of the state-based actions differ (-old +new):\n%s", s.name, diff)
				}
			}
			if diff := mustCompare(t, s, oldStateBasedActions.run, newStateBasedActions.run); diff != "" {
				t.Errorf("%s: the old and the new code of the state-based actions differ (-old +new):\n%s", s.name, diff)
			}
		})
	}
}

// sbaCode is the code of one side: the old methods of the game, or those of its state-based actions.
type sbaCode struct {
	beforePriority      func(g *Game) (bool, bool)
	endIfDecided        func(g *Game) bool
	performUntilNone    func(g *Game) (bool, bool)
	perform             func(g *Game) (bool, bool)
	tokens              func(g *Game) []ObjectID
	legendRuleLosers    func(g *Game) []ObjectID
	sameNameLegends     func(g *Game) []legends
	hasZeroToughness    func(g *Game, id ObjectID) bool
	hasZeroLoyalty      func(g *Game, id ObjectID) bool
	isLethallyDamaged   func(g *Game, id ObjectID) bool
	commandersToReturn  func(g *Game) []ObjectID
	leave               func(g *Game, p PlayerID)
	phasedOutControlled func(g *Game, p PlayerID) []ObjectID
}

var oldStateBasedActions = sbaCode{ //nolint:gochecknoglobals // a read-only table of the test
	beforePriority:      (*Game).beforePriority,
	endIfDecided:        (*Game).endIfDecided,
	performUntilNone:    (*Game).performStateBasedActionsUntilNone,
	perform:             (*Game).performStateBasedActions,
	tokens:              (*Game).tokensOffBattlefield,
	legendRuleLosers:    (*Game).legendRuleLosers,
	sameNameLegends:     (*Game).sameNameLegends,
	hasZeroToughness:    (*Game).hasZeroToughness,
	hasZeroLoyalty:      (*Game).hasZeroLoyalty,
	isLethallyDamaged:   (*Game).isLethallyDamaged,
	commandersToReturn:  (*Game).commandersToReturn,
	leave:               (*Game).leave,
	phasedOutControlled: (*Game).phasedOutControlledBy,
}

var newStateBasedActions = sbaCode{ //nolint:gochecknoglobals // a read-only table of the test
	beforePriority: func(g *Game) (bool, bool) {
		return g.stateBasedActions.beforePriority((*stateBasedActionsPort)(g))
	},
	endIfDecided: func(g *Game) bool { return g.stateBasedActions.endIfDecided((*stateBasedActionsPort)(g)) },
	performUntilNone: func(g *Game) (bool, bool) {
		return g.stateBasedActions.performUntilNone((*stateBasedActionsPort)(g))
	},
	perform: func(g *Game) (bool, bool) { return g.stateBasedActions.perform((*stateBasedActionsPort)(g)) },
	tokens: func(g *Game) []ObjectID {
		return g.stateBasedActions.tokensOffBattlefield((*stateBasedActionsPort)(g))
	},
	legendRuleLosers: func(g *Game) []ObjectID {
		return g.stateBasedActions.legendRuleLosers((*stateBasedActionsPort)(g))
	},
	sameNameLegends: func(g *Game) []legends {
		return g.stateBasedActions.sameNameLegends((*stateBasedActionsPort)(g))
	},
	hasZeroToughness: func(g *Game, id ObjectID) bool {
		return g.stateBasedActions.hasZeroToughness((*stateBasedActionsPort)(g), id)
	},
	hasZeroLoyalty: func(g *Game, id ObjectID) bool {
		return g.stateBasedActions.hasZeroLoyalty((*stateBasedActionsPort)(g), id)
	},
	isLethallyDamaged: func(g *Game, id ObjectID) bool {
		return g.stateBasedActions.isLethallyDamaged((*stateBasedActionsPort)(g), id)
	},
	commandersToReturn: func(g *Game) []ObjectID {
		return g.stateBasedActions.commandersToReturn((*stateBasedActionsPort)(g))
	},
	leave: func(g *Game, p PlayerID) { g.stateBasedActions.leave((*stateBasedActionsPort)(g), p) },
	phasedOutControlled: func(g *Game, p PlayerID) []ObjectID {
		return g.stateBasedActions.phasedOutControlledBy((*stateBasedActionsPort)(g), p)
	},
}

func (code sbaCode) run(g *Game) any {
	g = g.Clone()
	return sbaCame(g, code.calls(g))
}

func (code sbaCode) runIsolated(g *Game) any {
	g = g.Clone()
	return sbaCame(g, code.isolatedCalls(g))
}

// calls makes the full fixture on g, and returns the core calls run on every sampled corpus state.
func (code sbaCode) calls(g *Game) []sbaCall {
	f := code.fixture(g)
	calls := []sbaCall{
		{name: "before priority", acts: true, do: sbaBoth(code.beforePriority)},
		sbaEagerly("before priority, choosing", true, sbaBoth(code.beforePriority)),
		{name: "perform until none", acts: true, do: sbaBoth(code.performUntilNone)},
		{name: "perform", acts: true, do: sbaBoth(code.perform)},
		sbaEagerly("perform, choosing", true, sbaBoth(code.perform)),
		{name: "perform with nothing to do", do: func(c *Game) any {
			code.performUntilNone(c)
			return sbaBoth(code.perform)(c)
		}},
		{name: "end if decided", do: func(c *Game) any { return []any{code.endIfDecided(c), sbaEnded(c)} }},
		{name: "end if decided, one left", acts: true, do: func(c *Game) any {
			for p := range c.players.Count() {
				if p != f.q {
					sbaGone(c, p)
				}
			}
			return []any{code.endIfDecided(c), sbaEnded(c)}
		}},
		{name: "end if decided, none left", acts: true, do: func(c *Game) any {
			for p := range c.players.Count() {
				sbaGone(c, p)
			}
			return []any{code.endIfDecided(c), sbaEnded(c)}
		}},
		{name: "what an object is", do: func(c *Game) any {
			var told []string
			for _, id := range c.objects.Battlefield() {
				told = append(told, fmt.Sprint(id, code.hasZeroToughness(c, id), code.hasZeroLoyalty(c, id), code.isLethallyDamaged(c, id)))
			}
			return told
		}},
		{name: "tokens", do: func(c *Game) any { return code.tokens(c) }},
		sbaEagerly("legend rule", false, func(c *Game) any { return code.legendRuleLosers(c) }),
		{name: "legends", do: func(c *Game) any { return fmt.Sprint(code.sameNameLegends(c)) }},
		sbaEagerly("commanders return", false, func(c *Game) any { return code.commandersToReturn(c) }),
		{name: "commanders stay", acts: true, do: func(c *Game) any {
			decline, side := &sbaDecliningChooser{}, c.chooser
			c.chooser = decline
			first, second := code.commandersToReturn(c), code.commandersToReturn(c)
			c.chooser = side
			return []any{first, second, decline.asked}
		}},
		{name: "phased out under a player", do: func(c *Game) any {
			return []any{code.phasedOutControlled(c, f.p), code.phasedOutControlled(c, f.q)}
		}},
	}
	for p := range g.players.Count() {
		if g.players.InGame(p) {
			calls = append(calls, sbaCall{name: fmt.Sprintf("player %d leaves", p), acts: true, do: func(c *Game) any { code.leave(c, p); return sbaEnded(c) }})
		}
	}
	return calls
}

// fixture makes what state-based actions apply to, and what a player who leaves owns and controls.
func (sbaCode) fixture(g *Game) sbaFixture {
	p, q := sbaInGamePlayers(g)
	// Legends: p has two of one name, three of another, and two with no name (201.2a, as face-down permanents will be), and q has two of p's first name, which are p's to group apart.
	for _, name := range []string{"Twin", "Triplet", "Twin", "Triplet", "Triplet", "Only"} {
		PutCardOntoBattlefield(g, p, creatureLegend(name))
	}
	nameless := cardtext.Compile(creatureLegend(""))
	g.zoneChanges.createToken((*zoneChangesPort)(g), nameless, p)
	g.zoneChanges.createToken((*zoneChangesPort)(g), nameless, p)
	PutCardOntoBattlefield(g, q, creatureLegend("Twin"))
	PutCardOntoBattlefield(g, q, creatureLegend("Twin"))

	// Creatures with no toughness, one with +1/+1 and -1/-1 counters, one with lethal damage, one dealt deathtouch damage, an indestructible one, a damaged land and a walker without loyalty.
	PutCounters(g, PutOntoBattlefield(g, p, "Grizzly Bears"), CounterKindMinusOneMinusOne, 2)
	mixed := PutOntoBattlefield(g, p, "Grizzly Bears")
	PutCounters(g, mixed, CounterKindPlusOnePlusOne, 3)
	PutCounters(g, mixed, CounterKindMinusOneMinusOne, 1)
	g.objects.MarkDamage(PutOntoBattlefield(g, q, "Grizzly Bears"), 2)
	g.objects.MarkDamage(PutOntoBattlefield(g, q, "Grizzly Bears"), 1)
	scratched := PutOntoBattlefield(g, q, "Grizzly Bears")
	g.objects.MarkDamage(scratched, 1)
	g.objects.MarkDeathtouched(scratched)
	tough := PutCardOntoBattlefield(g, q, model.Permanent(model.CopiableValues{Name: "Adamant", Types: model.NewTypeSet(model.CardTypeCreature), Keywords: model.NewKeywordSet(model.KeywordIndestructible), Power: 1, Toughness: 1}))
	g.objects.MarkDamage(tough, 5)
	g.objects.MarkDamage(PutOntoBattlefield(g, q, "Forest"), 5)
	walker := PutOntoBattlefield(g, p, "Vraska, Betrayal's Sting")
	g.counters.removeCounters((*countersPort)(g), walker, CounterKindLoyalty, 100)

	// Attachments that are illegal: an Aura attached to nothing, an Equipment attached to a land.
	PutOntoBattlefield(g, p, "Control Magic")
	hammer, forest := PutOntoBattlefield(g, p, "Colossus Hammer"), PutOntoBattlefield(g, p, "Forest")
	g.objects.SetAttachedTo(hammer, forest)
	g.settling.layersChanged((*settlingPort)(g))

	// Tokens and copies off the battlefield, and a copy on the stack, which stays.
	PutIntoGraveyard(g, PutTokenOntoBattlefield(g, p, "Grizzly Bears"))
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: PutTokenOntoBattlefield(g, p, "Grizzly Bears"), Enters: layers.ObjectState{Zone: zoneExile}})
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: PutTokenOntoBattlefield(g, q, "Grizzly Bears"), Enters: layers.ObjectState{Zone: zoneHand}})
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: PutTokenOntoBattlefield(g, q, "Grizzly Bears"), Enters: layers.ObjectState{Zone: zoneLibrary}})
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: PutTokenOntoBattlefield(g, q, "Grizzly Bears"), Enters: layers.ObjectState{Zone: zoneCommand}})
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: PutTokenOntoBattlefield(g, q, "Grizzly Bears"), Enters: layers.ObjectState{Zone: zoneStack, Controller: q}})
	bears := PutInHand(g, p, "Grizzly Bears")[0]
	bears = g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: bears, Enters: layers.ObjectState{Zone: zoneGraveyard}}).Became
	g.zoneChanges.copyCard((*zoneChangesPort)(g), bears)
	g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: g.zoneChanges.copyCard((*zoneChangesPort)(g), bears), Enters: layers.ObjectState{Zone: zoneStack, Controller: p}})

	// Commanders in a graveyard and in exile, of both players.
	for _, player := range []PlayerID{p, q} {
		for _, to := range []zone{zoneGraveyard, zoneExile} {
			commander := PutCommanderInCommandZone(g, player, creatureLegend(fmt.Sprintf("Captain %d of %d", to, player)))
			g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: commander, Enters: layers.ObjectState{Zone: to}})
		}
	}

	// What q holds of p's and p of q's: by an effect of a resolution, by a static one, and entered so, phased out or not.
	lent := PutOntoBattlefield(g, p, "Grizzly Bears")
	Create(g, lent, q, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{lent}, Mods: []model.Mod{model.GainControl{}}})
	borrowed := PutOntoBattlefield(g, q, "Grizzly Bears")
	Create(g, borrowed, p, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{borrowed}, Mods: []model.Mod{model.GainControl{}}})
	Attach(g, PutOntoBattlefield(g, p, "Control Magic"), PutOntoBattlefield(g, q, "Grizzly Bears"))
	PutOntoBattlefieldOwnedBy(g, q, p, "Grizzly Bears")
	away, held := PutOntoBattlefield(g, p, "Grizzly Bears"), PutOntoBattlefieldOwnedBy(g, q, p, "Grizzly Bears")
	stolenPhased := PutOntoBattlefield(g, q, "Grizzly Bears")
	Create(g, stolenPhased, p, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{stolenPhased}, Mods: []model.Mod{model.GainControl{}}})
	Simultaneously(g, func() { g.phasing.phaseOut((*phasingPort)(g), []ObjectID{away, held, stolenPhased}) })

	// Cards of p's in each zone, a spell and an ability of p's on the stack, and a spell of q's that p controls.
	PutInHand(g, p, "Island")
	PutInGraveyard(g, p, "Island")
	PutCommanderInCommandZone(g, p, creatureLegend("Standby"))
	def, _ := g.catalog.lookup("Grizzly Bears")
	g.zoneChanges.putCard((*zoneChangesPort)(g), g.zoneChanges.newCard((*zoneChangesPort)(g), def, p, false), zoneStack, p)
	g.zoneChanges.putCard((*zoneChangesPort)(g), g.zoneChanges.newCard((*zoneChangesPort)(g), def, q, false), zoneStack, p)
	g.zoneChanges.putAbility((*zoneChangesPort)(g), borrowed, cardtext.NoAbility{}, p)
	g.zoneChanges.putAbility((*zoneChangesPort)(g), borrowed, cardtext.NoAbility{}, p) // two in a row, which leave the stack one after the other
	g.zoneChanges.putAbility((*zoneChangesPort)(g), borrowed, cardtext.NoAbility{}, q)
	g.zoneChanges.putAbility((*zoneChangesPort)(g), PutTokenOntoBattlefield(g, p, "Grizzly Bears"), cardtext.NoAbility{}, p) // an ability of a token doesn't cease to exist as a token off the battlefield (704.5d)
	return sbaFixture{p: p, q: q}
}

// isolatedCalls returns the single-action, loss-condition and targeted scenario calls run on a clean state.
func (code sbaCode) isolatedCalls(g *Game) []sbaCall {
	p, q := sbaInGamePlayers(g)
	losing := func(name string, format Format, lose func(c *Game)) sbaCall {
		return sbaCall{name: name, acts: true, do: func(c *Game) any {
			SetFormat(c, format)
			lose(c)
			return sbaBoth(code.perform)(c)
		}}
	}
	commanderDamage := func(n int) func(c *Game) {
		return func(c *Game) {
			id := PutCommanderInCommandZone(c, p, creatureCard("Raider", 1))
			DealCommanderDamage(c, q, c.objects.Object(id).Card(), n)
		}
	}
	// alone has one state-based action apply on a clean state, so that it alone says that one was.
	alone := func(name string, apply func(c *Game)) sbaCall {
		return sbaEagerly(name, true, func(c *Game) any {
			apply(c)
			return sbaBoth(code.perform)(c)
		})
	}
	bears := func(c *Game) ObjectID { return PutOntoBattlefield(c, p, "Grizzly Bears") }
	// A player losing before priority, which the check is repeated after, and which may end the game (104.2a).
	lost := func(name string, do func(c *Game) (bool, bool)) sbaCall {
		return sbaCall{name: name, acts: true, do: func(c *Game) any {
			SetLife(c, q, 0)
			return sbaBoth(do)(c)
		}}
	}
	return []sbaCall{
		lost("a player lost, performed until none", code.performUntilNone),
		lost("a player lost before priority", code.beforePriority),
		alone("counters alone", func(c *Game) {
			id := bears(c)
			PutCounters(c, id, CounterKindPlusOnePlusOne, 2)
			PutCounters(c, id, CounterKindMinusOneMinusOne, 1)
		}),
		alone("a token in a graveyard alone", func(c *Game) { PutIntoGraveyard(c, PutTokenOntoBattlefield(c, p, "Grizzly Bears")) }),
		alone("an illegal attachment alone", func(c *Game) {
			hammer, forest := PutOntoBattlefield(c, p, "Colossus Hammer"), PutOntoBattlefield(c, p, "Forest")
			c.objects.SetAttachedTo(hammer, forest)
			c.settling.layersChanged((*settlingPort)(c))
		}),
		alone("an Aura attached to nothing alone", func(c *Game) { PutOntoBattlefield(c, p, "Control Magic") }),
		alone("legends alone", func(c *Game) {
			PutCardOntoBattlefield(c, p, creatureLegend("Pair"))
			PutCardOntoBattlefield(c, p, creatureLegend("Pair"))
		}),
		alone("a creature with no toughness alone", func(c *Game) { PutCounters(c, bears(c), CounterKindMinusOneMinusOne, 2) }),
		alone("lethal damage alone", func(c *Game) { c.objects.MarkDamage(bears(c), 2) }),
		alone("a commander in a graveyard alone", func(c *Game) {
			commander := PutCommanderInCommandZone(c, p, creatureLegend("Returning"))
			c.zoneChanges.move((*zoneChangesPort)(c), objects.ZoneMove{ID: commander, Enters: layers.ObjectState{Zone: zoneGraveyard}})
		}),
		losing("a player at no life", FormatNoCommander, func(c *Game) { SetLife(c, q, 0) }),
		losing("both at no life", FormatNoCommander, func(c *Game) { SetLife(c, q, 0); SetLife(c, p, -1) }),
		losing("ten poison counters", FormatNoCommander, func(c *Game) { GivePoisonCounters(c, q, 10) }),
		losing("nine poison counters", FormatNoCommander, func(c *Game) { GivePoisonCounters(c, q, 9) }),
		losing("a draw from an empty library", FormatNoCommander, func(c *Game) { EmptyLibrary(c, q); Draw(c, q) }),
		losing("commander damage", FormatCommander, commanderDamage(21)),
		losing("commander damage short", FormatCommander, commanderDamage(20)),
		losing("commander damage in a Brawl game", FormatBrawl, commanderDamage(21)),
		sbaCall{name: "before priority, triggers in APNAP order", acts: true, do: func(c *Game) any {
			for player := range c.players.Count() {
				if c.players.InGame(player) {
					PutOntoBattlefield(c, player, "Zulaport Cutthroat")
					PutCounters(c, PutOntoBattlefield(c, player, "Grizzly Bears"), CounterKindMinusOneMinusOne, 2)
				}
			}
			return sbaBoth(code.beforePriority)(c)
		}},
		// Triggers alone (no SBA) set acted, and targeting a creature with ward triggers a second pass of beforePriority (117.5, 603.3b, 702.21a).
		sbaEagerly("before priority, ward trigger repeats", true, func(c *Game) any {
			PutOntoBattlefield(c, q, "Phyrexian Fleshgorger")
			c.zoneChanges.move((*zoneChangesPort)(c), objects.ZoneMove{ID: PutInHand(c, p, "Nova Hellkite")[0], Enters: layers.ObjectState{Zone: zoneBattlefield, Controller: p}})
			return sbaBoth(code.beforePriority)(c)
		}),
		// Kudo dying to 0 toughness and Fleshgorger dying to 2 lethal damage in one perform share pre-event LKI through MoveAll (704.3, 704.8).
		sbaCall{name: "perform, simultaneous MoveAll LKI", acts: true, do: func(c *Game) any {
			kudo := PutOntoBattlefield(c, p, "Kudo, King Among Bears")
			PutCounters(c, kudo, CounterKindMinusOneMinusOne, 2)
			fleshgorger := PutOntoBattlefield(c, q, "Phyrexian Fleshgorger")
			c.objects.MarkDamage(fleshgorger, 2)
			return sbaBoth(code.perform)(c)
		}},
		sbaCall{name: "player leaves exiling together", acts: true, do: func(c *Game) any {
			PutOntoBattlefieldOwnedBy(c, q, p, "Glorious Anthem")
			PutOntoBattlefieldOwnedBy(c, q, p, "Grizzly Bears")
			code.leave(c, p)
			return sbaEnded(c)
		}},
		sbaCall{name: "player leaves with only a static control effect", acts: true, do: func(c *Game) any {
			for _, id := range slices.Clone(c.objects.Battlefield()) {
				if c.objects.Owner(id) == q {
					c.zoneChanges.removeObject((*zoneChangesPort)(c), id)
				}
			}
			c.effects.endAt((*effectsPort)(c), leftGame(q))
			target := PutOntoBattlefield(c, p, "Grizzly Bears")
			Attach(c, PutOntoBattlefieldOwnedBy(c, p, q, "Control Magic"), target)
			_ = c.controller(target) // warm the layers so leaving must invalidate them before reading ControlledBy
			code.leave(c, q)
			return sbaEnded(c)
		}},
		losing("a player loses as a host of theirs dies", FormatNoCommander, func(c *Game) {
			host := PutOntoBattlefield(c, q, "Grizzly Bears")
			Attach(c, PutOntoBattlefield(c, q, "Colossus Hammer"), host)
			PutCounters(c, host, CounterKindMinusOneMinusOne, 12)
			SetLife(c, q, 0)
		}),
		losing("a player who has left has no life", FormatNoCommander, func(c *Game) { SetLife(c, q, 0); sbaGone(c, q) }),
	}
}

// sbaFixture are the objects the calls are about.
type sbaFixture struct {
	p, q PlayerID
}

// sbaCall is a call of the state-based actions mechanic on a clone of the game.
type sbaCall struct {
	name string
	acts bool // it must change the game or ask a choice, or its equality would say nothing
	do   func(c *Game) any
}

func sbaEagerly(name string, acts bool, do func(c *Game) any) sbaCall {
	return sbaCall{name: name, acts: acts, do: func(c *Game) any {
		eager, side := &sbaEagerChooser{}, c.chooser
		c.chooser = eager
		result := do(c)
		c.chooser = side
		return []any{result, eager.asked}
	}}
}

// sbaEnded returns whether the game is over, and who won it.
func sbaEnded(c *Game) string {
	winner, won := c.Winner()
	return fmt.Sprint(c.over, winner, won)
}

func sbaBoth(do func(c *Game) (bool, bool)) func(c *Game) any {
	return func(c *Game) any {
		a, b := do(c)
		return []any{a, b, sbaEnded(c)}
	}
}

// sbaGone has the player leave their seat alone, which changes whom the layers read as an opponent.
func sbaGone(c *Game, p PlayerID) {
	c.players.Leave(p)
	c.settling.layersChanged((*settlingPort)(c))
}

// sbaCame returns what each call comes to, on a clone of the game of its own: its result, the game and its objects then.
func sbaCame(g *Game, calls []sbaCall) []any {
	var came []any
	for _, c := range calls {
		clone := g.Clone()
		came = append(came, c.name, c.do(clone), string(clone.fingerprint(nil)), (&side{game: clone}).objects())
	}
	return came
}

// mustSBASample returns one in thirty-two of the states of the corpus played and the states built that have the names, each of which must be there.
func mustSBASample(t *testing.T, named ...string) []state {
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

// sbaMustAct fails the test for a call meant to act that leaves the game as it was and asks no choice, on the state as the calls find it.
func sbaMustAct(t *testing.T, s state, calls func(g *Game) []sbaCall) {
	t.Helper()

	on := mustClone(t, s)
	g := on.game.Clone()
	for _, c := range calls(g) {
		if !c.acts {
			continue
		}
		clone := g.Clone()
		before, asked := string(clone.fingerprint(nil)), len(on.choices)
		c.do(clone)
		if string(clone.fingerprint(nil)) == before && len(on.choices) == asked {
			t.Errorf("%s: %s leaves the game as it was, so its comparison says nothing", s.name, c.name)
		}
	}
}

// sbaInGamePlayers returns two players still in the game, the second the first again if only one is.
func sbaInGamePlayers(g *Game) (p, q PlayerID) {
	p = g.players.NextInGame(g.turn.Active())
	if g.players.InGame(g.turn.Active()) {
		p = g.turn.Active()
	}
	return p, g.players.NextInGame(p)
}

// sbaEagerChooser takes the last option of each choice that may be left, as many as it must and at least one.
type sbaEagerChooser struct{ asked []string }

func (e *sbaEagerChooser) Choose(_ *Game, c Choice) (chosen []int, now bool) {
	for i := range max(c.Least, min(c.Most, 1)) {
		chosen = append(chosen, max(len(c.Options)-1-i, 0))
	}
	e.asked = append(e.asked, fmt.Sprintf("%+v: %v", c, chosen))
	return chosen, true
}

// sbaDecliningChooser declines every optional choice and records each choice it is asked.
type sbaDecliningChooser struct{ asked []string }

func (d *sbaDecliningChooser) Choose(g *Game, c Choice) (chosen []int, now bool) {
	if c.Least > 0 {
		chosen, now = DefaultChooser{}.Choose(g, c)
	} else {
		now = true
	}
	d.asked = append(d.asked, fmt.Sprintf("%+v: %v", c, chosen))
	return chosen, now
}

// creatureLegend returns a 1/1 legendary creature with the name.
func creatureLegend(name string) *model.OracleCard {
	return model.Permanent(model.CopiableValues{Name: name, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1})
}
