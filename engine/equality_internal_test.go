package engine

// The equality tests of a mechanic against the old code it replaces (docs/engine.md, "A mechanic moves out of Game"): the corpus of game states both are called on,
// and requireSame, which tells where they differ. Each move adds its own calls, and deletes them with the old code; this file stays.

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"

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
			playCloningScenario(t, g, func(when string) { at(g, when) })
		}},
		{name: "four_players", play: playFourPlayers},
	}
}

// playFourPlayers plays the turns of four players whose permanents trigger on what happens in them, in which they gain and lose life, get poison counters and proliferate,
// and in the second of which player 3 loses the game and leaves it (800.4).
func playFourPlayers(t *testing.T, chooser Chooser, at func(g *Game, when string)) {
	t.Helper()

	g := mustFourPlayerGame(t, chooser)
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
	defender := g.nextInGame(p)
	if last := g.playerCount() - 1; p != last && g.inGame(last) {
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

// mustFourPlayerGame returns a game of four players in player 0's first precombat main phase, its caches and fast paths checked at each read.
func mustFourPlayerGame(t *testing.T, chooser Chooser) *Game {
	t.Helper()

	catalog, err := NewCatalog(cards.All()...)
	if err != nil {
		t.Fatalf("NewCatalog() returned unexpected error: %v", err)
	}
	checks := Checks{Replay: true, RecomputeEvery: 1, Report: func(err error) { t.Errorf("a check of the game: %v", err) }}
	deck := Deck{Library: slices.Repeat([]string{"Island"}, 10)}
	g, err := NewGameWithoutOpeningHands(Config{Format: FormatNoCommander, Catalog: catalog, Chooser: chooser, Checks: checks}, []Deck{deck, deck, deck, deck})
	if err != nil {
		t.Fatalf("NewGameWithoutOpeningHands() returned unexpected error: %v", err)
	}
	for g.step != StepPrecombatMain {
		g.PassPriority()
	}
	return g
}

// state is a game of the corpus as it was at some time.
type state struct {
	name string
	game *Game
}

// corpus returns the states the old and the new code are compared on: each scenario's, at each change of what it tells and at each choice made in it,
// which is made in the middle of an act, and the states built by hand.
func corpus(t *testing.T) []state {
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

// requireSame calls the old code on a clone of the state and the new on another, and reports where the two differ: in what they return, the choices they ask,
// the game they come to and what its objects are then; then once each game has played on to the next turn, which shows what they recorded in the batch.
func requireSame(t *testing.T, s state, oldCode, newCode func(g *Game) any) {
	t.Helper()

	old, tip := mustClone(t, s), mustClone(t, s)
	differ := func(what string, was, is any) {
		t.Helper()
		if diff := cmp.Diff(was, is); diff != "" {
			t.Errorf("%s: %s mismatch (-old +new):\n%s", s.name, what, diff)
		}
	}
	differ("results", oldCode(old.game), newCode(tip.game))
	differ("choices", old.choices, tip.choices)
	differ("game", old.fingerprint(), tip.fingerprint())
	differ("objects", old.objects(), tip.objects())
	old.playOn(t)
	tip.playOn(t)
	differ("choices played on", old.choices, tip.choices)
	differ("game played on", old.fingerprint(), tip.fingerprint())
}

// side is a clone of a state that one of the two codes compared is called on, and the choices asked of it.
type side struct {
	game    *Game
	choices []string
}

// mustClone returns a clone of the state that keeps nothing to do its acts again from, with every cache and fast path checked at each read.
func mustClone(t *testing.T, s state) *side {
	t.Helper()

	c := &side{game: s.game.Clone()}
	c.game.SetUnreplayable(true)
	c.game.checks = Checks{RecomputeEvery: 1, Report: func(err error) { t.Errorf("%s: a check of the game: %v", s.name, err) }}
	c.game.chooser = c
	return c
}

func (s *side) Choose(g *Game, c Choice) (chosen []int, now bool) {
	chosen, now = DefaultChooser{}.Choose(g, c)
	s.choices = append(s.choices, fmt.Sprintf("%+v: %v", c, chosen))
	return chosen, now
}

func (s *side) fingerprint() []string { return strings.Split(string(s.game.fingerprint(nil)), "\n") }

// objects returns what each object of the game is, and who controls it.
func (s *side) objects() []string {
	var objects []string
	for id := range ObjectID(len(s.game.objects.byID)) {
		if o, ok := s.game.Object(id); ok {
			controller, _ := s.game.Controller(id)
			objects = append(objects, fmt.Sprintf("%+v controlled by %d", o, controller))
		}
	}
	return objects
}

// playOn ends what the state is in the middle of, then plays to the first priority of the next turn, declaring no attacker or blocker.
func (s *side) playOn(t *testing.T) {
	t.Helper()

	g := s.game
	for g.simultaneousDepth > 0 {
		g.endSimultaneous()
	}
	g.resolving = false
	turn := g.turn
	for range 200 {
		if g.over {
			return
		}
		p, declaring := g.DeclaringPlayer()
		var err error
		switch {
		case declaring && g.step == StepDeclareAttackers:
			err = g.DeclareAttackers(p, nil)
		case declaring:
			err = g.DeclareBlockers(p, nil)
		case g.turn != turn:
			return
		default:
			g.PassPriority()
		}
		if err != nil {
			t.Fatalf("declaring nothing returned unexpected error: %v", err)
		}
	}
	t.Fatalf("turn %d doesn't end", turn)
}
