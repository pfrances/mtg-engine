package engine

// The corpus of game states a mechanic's old and new code are compared on (docs/engine.md, "A mechanic moves out of Game", #277): the games played, which the golden test pins too,
// and states built by hand. It stays as the mechanics move.

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/model"
)

// scenario is a game of the corpus: play plays it, its players choosing with the chooser, and calls at with the game in each state it passes through.
type scenario struct {
	name string
	play func(t *testing.T, chooser Chooser, at func(g *Game, when string))
}

// scenarios are the games of the corpus that are played.
func scenarios() []scenario {
	return []scenario{
		{name: "cloning", play: func(t *testing.T, chooser Chooser, at func(*Game, string)) {
			t.Helper()
			g := mustCloningGame(t, chooser)
			mustPlayCloningScenario(t, g, func(when string) { at(g, when) })
		}},
		{name: "four_players", play: mustPlayFourPlayers},
		{name: "adjacent_leavers", play: mustPlayAdjacentLeavers},
		{name: "start_after_leavers", play: mustPlayStartAfterLeavers},
	}
}

// mustPlayFourPlayers plays the turns of four players whose permanents trigger on what happens in them, in which they gain and lose life, get poison counters and proliferate,
// and in the second of which player 3 loses the game and leaves it (800.4).
func mustPlayFourPlayers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	g := mustCorpusGame(t, chooser, 4)
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.turn, g.step)) }
	for _, name := range []string{"Zulaport Cutthroat", "Grenzo, Havoc Raiser", "Hardened Berserker"} {
		PutOntoBattlefield(g, 0, name)
	}
	rotpriest := PutOntoBattlefield(g, 1, "Venerated Rotpriest")
	PutOntoBattlefield(g, 1, "Vampire Nighthawk")
	PutOntoBattlefield(g, 1, "Treasure Nabber")
	PutOntoBattlefield(g, 2, "Thrummingbird")
	PutOntoBattlefield(g, 2, "Voidwing Hybrid")
	PutOntoBattlefield(g, 3, "Atraxa, Praetors' Voice")
	PutOntoBattlefield(g, 3, "Phyrexian Arena")
	charm := PutInHand(g, 0, "Hope Charm")[0]
	AddMana(g, 0, ColorWhite)
	if err := g.CastSpell(0, charm, CastChoices{Modes: []int{1}, Targets: [][]Target{{{Player: 2}}}}); err != nil {
		t.Fatalf("CastSpell(Hope Charm) returned unexpected error: %v", err)
	}
	told()
	blessing := PutInHand(g, 0, "Shieldmate's Blessing")[0]
	AddMana(g, 0, ColorWhite)
	if err := g.CastSpell(0, blessing, CastChoices{Targets: [][]Target{{{Object: rotpriest}}}}); err != nil {
		t.Fatalf("CastSpell(Shieldmate's Blessing) returned unexpected error: %v", err)
	}
	told()
	for turn := 1; g.turn <= 3 && !g.over; {
		if g.turn != turn {
			turn = g.turn
			if turn == 2 {
				SetLife(g, 3, 1)
			}
		}
		if p, ok := g.DeclaringPlayer(); ok {
			mustDeclare(t, g, p)
		} else {
			g.PassPriority()
		}
		told()
	}
	if !g.HasLost(3) {
		t.Fatal("player 3 is still in the game, want them to have left it")
	}
}

// mustDeclare has the player attack with every creature that can, the last player still in the game while they are, or else the next one, and block with none.
func mustDeclare(t *testing.T, g *Game, p PlayerID) {
	t.Helper()

	if g.step != StepDeclareAttackers {
		if err := g.DeclareBlockers(p, nil); err != nil {
			t.Fatalf("DeclareBlockers(%d) returned unexpected error: %v", p, err)
		}
		return
	}
	defender := g.players.nextInGame(p)
	if last := g.players.count() - 1; p != last && g.players.inGame(last) {
		defender = last
	}
	var attacks []Attack
	for _, id := range g.Permanents(p) {
		if g.canAttack(id) {
			attacks = append(attacks, Attack{Attacker: id, Defender: defender})
		}
	}
	if err := g.DeclareAttackers(p, attacks); err != nil {
		t.Fatalf("DeclareAttackers(%d, %+v) returned unexpected error: %v", p, attacks, err)
	}
}

// mustPlayAdjacentLeavers plays a game of five players in which players 1 and 2, the active player and the next one, lose at once (800.4j),
// after which a spell asks of them and does to them what a resolution can, among the players left.
func mustPlayAdjacentLeavers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	g := mustCorpusGame(t, chooser, 5)
	told := func() { at(g, fmt.Sprintf("turn %d %v", g.turn, g.step)) }
	passTo := func(turn int) {
		for g.turn != turn || g.step != StepPrecombatMain {
			g.PassPriority()
			told()
		}
	}
	resolve := func(p PlayerID, name string, effect func(model.Ctx)) {
		card := model.Instant(model.CopiableValues{Name: name, Abilities: []model.Ability{model.SpellAbility{Effect: model.Do(effect)}}})
		if err := g.CastSpell(p, PutCardInHand(g, p, card), CastChoices{}); err != nil {
			t.Fatalf("CastSpell(%d, %s) returned unexpected error: %v", p, name, err)
		}
		told()
		for len(g.objects.stack) > 0 {
			g.PassPriority()
			told()
		}
	}
	passTo(2) // player 1's
	var bears []ObjectID
	for _, p := range []PlayerID{0, 3, 4} {
		bears = append(bears, PutOntoBattlefield(g, p, "Grizzly Bears"), PutOntoBattlefield(g, p, "Grizzly Bears"))
	}
	PutInGraveyard(g, 0, "Grizzly Bears")
	dead := g.Graveyard(0)[0]

	resolve(1, "Exodus", func(ctx model.Ctx) { ctx.LoseLife(100, 1, 2) })
	resolve(3, "Aftermath", func(ctx model.Ctx) {
		ctx.ChooseSome(1, model.Purpose{}, 1, 1, bears) // another player chooses (800.4g)
		ctx.May(2, model.Purpose{Action: model.ActionDraw})
		ctx.MayPay(1, model.Purpose{Action: model.ActionSacrifice})
		ctx.MayPayLife(2, 1)
		ctx.SacrificeChosen(1, model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, 0, 3, 4)
		ctx.Draw(1, 0, 2, 3)
		ctx.GainLife(2, 1, 3)
		ctx.LoseLife(1, 2, 4)
		ctx.GetCounters(model.CounterKindPoison, 1, 2, 4)
		ctx.Damage(ctx.Source(), 1, model.RecipientPlayers(2, 4)...)
		ctx.PutOntoBattlefieldUnder(2, false, dead)
		ctx.Scry(1, 1)
		ctx.Surveil(2, 1)
		ctx.LookAtTop(1, 1)
		ctx.RearrangeTop(2, 1)
	})
	passTo(3) // player 3's: player 2 has left (800.4k)
}

// mustPlayStartAfterLeavers starts a game of four players at an upkeep whose active player and the next one have no life: they lose before the turn begins,
// which the next player's replaces (800.4k), a permanent of theirs that came under their control that turn no longer new to it (302.6).
func mustPlayStartAfterLeavers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	alive := PlayerStart{Life: 20, Library: slices.Repeat([]string{"Island"}, 10)}
	dead := PlayerStart{Library: alive.Library}
	g, err := NewGameAt(mustCorpusConfig(t, chooser), Start{Turn: 2, Active: 1, Step: StepUpkeep, Players: []PlayerStart{alive, dead, dead, alive},
		Battlefield: []Permanent{{Card: "Grizzly Bears", Owner: 3, EnteredUnder: 3, SummoningSick: true}}})
	if err != nil {
		t.Fatalf("NewGameAt() returned unexpected error: %v", err)
	}
	at(g, "started")
	g.PassPriority()
	at(g, "passed")
}

// mustCorpusGame returns a game of n players in player 0's first precombat main phase.
func mustCorpusGame(t *testing.T, chooser Chooser, n int) *Game {
	t.Helper()

	decks := slices.Repeat([]Deck{{Library: slices.Repeat([]string{"Island"}, 10)}}, n)
	g, err := NewGameWithoutOpeningHands(mustCorpusConfig(t, chooser), decks)
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	for g.step != StepPrecombatMain {
		g.PassPriority()
	}
	return g
}

// mustCorpusConfig returns the configuration of a corpus game of no format, its caches and fast paths checked at each read and its acts done again.
func mustCorpusConfig(t *testing.T, chooser Chooser) Config {
	t.Helper()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	checks := Checks{Replay: true, RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }}
	return Config{Format: FormatNoCommander, Catalog: catalog, Chooser: chooser, Checks: checks}
}

// state is a game of the corpus as it was at some time.
type state struct {
	name string
	game *Game
}

// mustCorpus returns the states the old and the new code are compared on: each scenario's, at each change of what it tells and at each choice made in it,
// which is made in the middle of an act, and the states built by hand.
func mustCorpus(t *testing.T) []state {
	t.Helper()

	var states []state
	add := func(name string, g *Game) {
		clone := g.Clone()
		clone.waiting = nil // so that the code compared runs as it does in the middle of an act
		states = append(states, state{name: fmt.Sprintf("%03d %s", len(states), name), game: clone})
	}
	for _, s := range scenarios() {
		last := ""
		s.play(t, cloningStates(add), func(g *Game, when string) {
			if when != last {
				last = when
				add(s.name+" "+when, g)
			}
		})
	}

	add("set up", mustFingerprintedGame(t))

	batch := mustFingerprintedGame(t)
	batch.beginSimultaneous()
	batch.move(zoneMove{id: batch.Permanents(0)[0], enters: objectState{zone: zoneGraveyard}})
	add("a batch open", batch)

	resolving := mustFingerprintedGame(t)
	resolving.resolving = true
	add("resolving", resolving)

	pending := mustFingerprintedGame(t)
	PutOntoBattlefield(pending, 0, "Zulaport Cutthroat")
	PutIntoGraveyard(pending, PutOntoBattlefield(pending, 0, "Grizzly Bears"))
	PutCounters(pending, PutOntoBattlefield(pending, 1, "Grizzly Bears"), CounterKindMinusOneMinusOne, 2)
	if len(pending.pending) == 0 {
		t.Fatal("no trigger is pending in the state built for one")
	}
	add("a trigger and a state-based action pending", pending)

	// No card of the catalog has these rules about some players only: player 0 can't gain life, and their opponent can't lose it (119.7, 119.8).
	ruled := mustFingerprintedGame(t)
	Create(ruled, ruled.Permanents(0)[0], 0, model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{
		{Mod: model.CantGainLife{Players: model.You()}},
		{Mod: model.CantLoseLife{Players: model.AnOpponent()}},
	}})
	add("life ruled", ruled)

	return states
}

// cloningStates chooses as [DefaultChooser] does, once it has added the game, as it is then, to the states.
type cloningStates func(name string, g *Game)

func (add cloningStates) Choose(g *Game, c Choice) (chosen []int, now bool) {
	add(fmt.Sprintf("choosing %v", c.Purpose.Action), g)
	return DefaultChooser{}.Choose(g, c)
}
