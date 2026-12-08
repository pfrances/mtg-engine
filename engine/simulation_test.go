package engine_test

import (
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// This file plays whole Commander games, as a simulator that judges decks would: by a small deterministic agent, with clones of the game played ahead.
// BenchmarkGame (bench_test.go) measures them (#106); TestSimulatedGameComesToItsEnd checks that they are played.
// The harness is test-only for now: a simulator in a package of its own would take it over.
//
// Two engine bugs found by playing shaped it. #133: a cast refused after a choice the game waited for leaves the game waiting, so the cards with Phyrexian mana, whose payment is refused then, are left out of the decks.
// #134: a cast that [engine.Action.Payable] allows can be refused by paying with priority, so the agent taps all its permanents and tries again, and counts the casts still refused (refusedCasts).

const (
	commanderPlayers     = 4
	commanderLibrarySize = 99 // a Commander deck is 100 cards, the commander apart (903.5a)
)

// simulationTurnCap is the turn at which a simulated game that nobody has won is given up: far beyond the turns the decks need to kill each other,
// so that a game that reaches it points at a game that doesn't come to an end (an engine limit, or a loop), which the benchmark reports.
const simulationTurnCap = 80

// simulatedDecks are the commanders of the players, and the colors of the singleton deck each is given (903.4): their color identity, which the cards of the deck stay within.
var simulatedDecks = [commanderPlayers]struct { //nolint:gochecknoglobals // a read-only fixture of the simulation
	commander string
	colors    []model.Color
}{
	{"Lavinia, Azorius Renegade", []model.Color{model.ColorWhite, model.ColorBlue}},
	{"Karador, Ghost Chieftain", []model.Color{model.ColorWhite, model.ColorBlack, model.ColorGreen}},
	{"Kellogg, Dangerous Mind", []model.Color{model.ColorBlack, model.ColorRed}},
	{"Elmar, Ulvenwald Informant", []model.Color{model.ColorRed, model.ColorGreen}},
}

// simulationExcluded are cards of the catalog the decks leave out: they have a player announce a value or choose among what the agent doesn't, or aren't a card a deck plays for a game: Biotransference and Bedrock Tortoise are in the catalog for the layer tests, and would change the seeded games of every deck.
var simulationExcluded = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Walking Ballista", "Void Winnower", "Omniscience", "Humility", "Opalescence", "Biotransference", "Bedrock Tortoise",
}

var basicLands = [...]string{ //nolint:gochecknoglobals // a read-only lookup table
	model.ColorWhite: "Plains", model.ColorBlue: "Island", model.ColorBlack: "Swamp", model.ColorRed: "Mountain", model.ColorGreen: "Forest",
}

// simulatedLibraries returns the library of each of the first players decks of simulatedDecks, of size cards: five eighths spells, the first by name of the cards that are legal (see simulationLegal)
// so that a card added to the catalog moves few of them, then basic lands of the deck's colors.
func simulatedLibraries(all []*model.OracleCard, players, size int) [][]string {
	byName := slices.SortedFunc(slices.Values(all), func(x, y *model.OracleCard) int { return strings.Compare(x.Front().Name, y.Front().Name) })
	libraries := make([][]string, players)
	for p, deck := range simulatedDecks[:players] {
		var identity model.Colors
		for _, c := range deck.colors {
			identity |= model.NewColors(c)
		}
		library := make([]string, 0, size)
		for _, card := range byName {
			if len(library) == size*5/8 {
				break
			}
			if name := card.Front().Name; name != deck.commander && simulationLegal(card, identity) {
				library = append(library, name)
			}
		}
		for i := 0; len(library) < size; i++ {
			library = append(library, basicLands[deck.colors[i%len(deck.colors)]])
		}
		libraries[p] = library
	}
	return libraries
}

// simulationLegal reports whether the card may be in a deck of the color identity: within it (903.4), and not a land (the decks have basic ones), nor a card with another way to cast
// (split, adventure, modal double-faced: the agent casts the front only), nor one with Phyrexian mana (#133), nor one of simulationExcluded.
func simulationLegal(card *model.OracleCard, identity model.Colors) bool {
	f := card.Front()
	return !f.Types.Has(model.CardTypeLand) && len(card.Forms()) == 0 && f.ColorIdentity()&^identity == 0 &&
		!slices.ContainsFunc(f.ManaCost.Phyrexian[:], func(n int) bool { return n > 0 }) && !slices.Contains(simulationExcluded, f.Name)
}

// mustNewSimulatedGame starts the game of the seed with the libraries, whose chooser is the default one, or waits for every choice.
func mustNewSimulatedGame(tb testing.TB, seed uint64, libraries [][]string, waits bool) *engine.Game {
	tb.Helper()

	cfg := engine.Config{Format: engine.FormatCommander, Seed: seed, Catalog: mustCatalog(tb), Players: make([]engine.PlayerConfig, len(libraries))}
	if waits {
		cfg.Chooser = deferring{}
	}
	for p, library := range libraries {
		cfg.Players[p] = engine.PlayerConfig{Commanders: []string{simulatedDecks[p].commander}, Library: library}
	}
	g, err := engine.NewGame(cfg)
	if err != nil {
		tb.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	return g
}

// deferring has every choice waited for, as a simulator that answers them itself does: the game then does again the acts it kept (see [engine.Game.Answer]).
type deferring struct{}

func (deferring) Choose(*engine.Game, engine.Choice) (chosen []int, now bool) { return nil, false }

// playStats counts what a played game did.
type playStats struct {
	acts         int // acts of the agent in the game
	clones       int
	cloneActs    int // acts of the agent in the clones
	answers      int // choices answered, those the chooser waited for
	casts        int
	refusedCasts int // casts the game refused though the agent chose them (#134)
	attackers    int // creatures declared as attackers
}

func (s *playStats) add(o playStats) {
	s.acts += o.acts
	s.clones += o.clones
	s.cloneActs += o.cloneActs
	s.answers += o.answers
	s.casts += o.casts
	s.refusedCasts += o.refusedCasts
	s.attackers += o.attackers
}

// simulation plays a game by its agent, and counts what was done in stats.
type simulation struct {
	agent        *agent
	stopAfter    int // the turn after which the game is left as it is
	rolloutEvery int // the game is cloned as every turn that many begins, and the clone played to the end of the turn; 0 for never
	stats        playStats
}

func newSimulation(stopAfter, rolloutEvery int) *simulation {
	s := &simulation{stopAfter: stopAfter, rolloutEvery: rolloutEvery}
	s.agent = &agent{stats: &s.stats}
	return s
}

// play has the agent play the game until it ends or the turn is past stopAfter; a game that neither ends nor lets a player act is an error, in a clone as in the game.
func (s *simulation) play(g *engine.Game) error {
	if err := s.answerAll(g); err != nil {
		return err
	}
	for alive(g) > 1 && g.Turn() <= s.stopAfter {
		if s.agent.beginTurn(g) && s.rolloutEvery > 0 && g.Turn()%s.rolloutEvery == 0 {
			if err := s.rollout(g); err != nil {
				return err
			}
		}
		if !s.agent.act(g) {
			return fmt.Errorf("the game neither ended nor let a player act on turn %d", g.Turn())
		}
		s.stats.acts++
		if err := s.answerAll(g); err != nil {
			return err
		}
	}
	return nil
}

// answerAll answers the choices the game waits for, as the default chooser would.
func (s *simulation) answerAll(g *engine.Game) error {
	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		chosen, _ := engine.DefaultChooser{}.Choose(g, c)
		if err := g.Answer(chosen); err != nil {
			return err
		}
		s.stats.answers++
	}
	return nil
}

// rollout plays a clone of the game to the end of the turn, as a simulator that looks ahead does, before the game goes on.
func (s *simulation) rollout(g *engine.Game) error {
	ahead := newSimulation(g.Turn(), 0)
	ahead.agent.copyFrom(s.agent)
	if err := ahead.play(g.Clone()); err != nil {
		return fmt.Errorf("playing a clone: %w", err)
	}
	ahead.stats.cloneActs, ahead.stats.acts, ahead.stats.clones = ahead.stats.acts, 0, 1
	s.stats.add(ahead.stats)
	return nil
}

// alive returns the players who haven't lost.
func alive(g *engine.Game) (n int) {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if !g.HasLost(p) {
			n++
		}
	}
	return n
}

// agent plays a player's turn simply: it plays a land, casts what it can pay, most expensive first, with every creature that has been under its control since the turn began attacking the opponent
// with the least life, and blocks nothing. It has no randomness, so that a game is the same each time; it keeps what it saw of the turn, so a clone of the game needs a copy of it.
type agent struct {
	turn   int
	before map[engine.ObjectID]bool // the permanents there were as the turn began, which aren't summoning sick (302.6)
	failed map[engine.ObjectID]bool // the cards a cast was refused for since the step began
	step   engine.Step
	stats  *playStats
}

// copyFrom has the agent be as the other is, for the clone of the game the other plays.
func (a *agent) copyFrom(o *agent) {
	a.turn, a.before, a.failed, a.step = o.turn, o.before, maps.Clone(o.failed), o.step
}

// beginTurn notes the permanents of a turn that has just begun, and reports whether it has.
func (a *agent) beginTurn(g *engine.Game) bool {
	if g.Turn() == a.turn {
		return false
	}
	a.turn, a.before, a.failed = g.Turn(), map[engine.ObjectID]bool{}, map[engine.ObjectID]bool{}
	for p := range engine.PlayerID(g.PlayerCount()) {
		for _, id := range g.Permanents(p) {
			a.before[id] = true
		}
	}
	return true
}

// act does what the player the game waits for does next, and reports whether there was one.
func (a *agent) act(g *engine.Game) bool {
	if p, ok := g.DeclaringPlayer(); ok {
		var attacks []engine.Attack
		if g.Step() == engine.StepDeclareAttackers {
			attacks = a.attacks(g, p)
		}
		declare := func(attacks []engine.Attack) error {
			if g.Step() != engine.StepDeclareAttackers {
				return g.DeclareBlockers(p, nil)
			}
			return g.DeclareAttackers(p, attacks)
		}
		if declare(attacks) != nil { // a creature that can't attack, as one that came under control with haste or changed control
			return declare(nil) == nil
		}
		a.stats.attackers += len(attacks)
		return true
	}
	p, ok := g.PriorityPlayer()
	if !ok {
		return false
	}
	if a.step != g.Step() {
		a.step, a.failed = g.Step(), map[engine.ObjectID]bool{}
	}
	main := g.Step() == engine.StepPrecombatMain || g.Step() == engine.StepPostcombatMain
	if main && g.ActivePlayer() == p && len(g.Stack()) == 0 && a.playOrCast(g, p) {
		return true
	}
	g.PassPriority()
	return true
}

// attacks sends every creature the player controls that was under their control as the turn began, and untapped, at the opponent with the least life.
// There is one: the game is over otherwise.
func (a *agent) attacks(g *engine.Game, p engine.PlayerID) []engine.Attack {
	var opponents []engine.PlayerID
	for q := range engine.PlayerID(g.PlayerCount()) {
		if q != p && !g.HasLost(q) {
			opponents = append(opponents, q)
		}
	}
	target := slices.MinFunc(opponents, func(x, y engine.PlayerID) int { return g.Life(x) - g.Life(y) })
	var attacks []engine.Attack
	for _, id := range g.Permanents(p) {
		if tapped, _ := g.IsTapped(id); a.before[id] && !tapped && g.Power(id) > 0 {
			attacks = append(attacks, engine.Attack{Attacker: id, Defender: target})
		}
	}
	return attacks
}

// playOrCast has the player play a land, or else cast the most expensive card they can pay for, and reports whether one was.
func (a *agent) playOrCast(g *engine.Game, p engine.PlayerID) bool {
	actions := g.Actions(p)
	for _, act := range actions {
		if act.Kind == engine.ActionKindPlayLand && !a.failed[act.Object] {
			if _, err := g.PlayLandAs(p, act.Object, act.Way.Form); err == nil {
				return true
			}
			a.failed[act.Object] = true
		}
	}
	casts := slices.DeleteFunc(actions, func(act engine.Action) bool {
		return act.Kind != engine.ActionKindCast || !act.Payable || a.failed[act.Object]
	})
	slices.SortStableFunc(casts, func(x, y engine.Action) int { return y.Cost.Mana.ManaValue() - x.Cost.Mana.ManaValue() })
	for _, act := range casts {
		choices := engine.CastChoices{Proposal: act.Proposal, X: act.X.Min()}
		if !a.choose(g, p, act.Object, &choices) {
			a.failed[act.Object] = true
			continue
		}
		cast := g.CastSpell
		if slices.Contains(g.CommandZone(p), act.Object) {
			cast = g.CastCommander
		}
		err := cast(p, act.Object, choices)
		if errors.Is(err, engine.ErrNotEnoughMana) { // #134: the mana the game taps for the cost isn't always of the right colors, which the player then taps themselves: all they have
			for _, id := range g.Permanents(p) {
				_ = g.TapForMana(p, id, engine.ManaChoice{})
			}
			err = cast(p, act.Object, choices)
		}
		if err != nil {
			a.failed[act.Object] = true
			a.stats.refusedCasts++
			continue
		}
		a.stats.casts++
		return true
	}
	return false
}

// choose chooses the modes and targets of the spell: the first modes it must have, and for each target the candidates that aren't the player's, if there are any. It reports whether there is a legal choice.
func (a *agent) choose(g *engine.Game, p engine.PlayerID, id engine.ObjectID, choices *engine.CastChoices) bool {
	options := g.CastOptions(p, id, *choices)
	need := max(options.Least, 1)
	if len(options.Modes) < need {
		return false
	}
	if len(options.Modes) == 1 && options.Modes[0].Text == "" {
		need = 1
	} else {
		for _, m := range options.Modes[:need] {
			choices.Modes = append(choices.Modes, m.Mode)
		}
	}
	for _, m := range options.Modes[:need] {
		for _, t := range m.Targets {
			var targets []engine.Target
			for _, c := range t.Candidates {
				if len(targets) < max(t.Least, 1) && !a.mine(g, p, c) {
					targets = append(targets, c)
				}
			}
			for _, c := range t.Candidates {
				if len(targets) < t.Least && !slices.Contains(targets, c) {
					targets = append(targets, c)
				}
			}
			choices.Targets = append(choices.Targets, targets)
		}
	}
	return true
}

// mine reports whether the target is the player or what they control.
func (a *agent) mine(g *engine.Game, p engine.PlayerID, t engine.Target) bool {
	if t.Object == 0 {
		return t.Player == p
	}
	c, ok := g.Controller(t.Object)
	return ok && c == p
}

// TestSimulatedGameComesToItsEnd plays a seeded game of two players with 40-card decks to its end, the same game with and without clones played ahead, in a game that waits for each choice (#106).
// The game checks the layer cache on each read, which is slow, so it is a small one, and the decks are as BenchmarkGame's but for their size.
func TestSimulatedGameComesToItsEnd(t *testing.T) {
	t.Parallel()

	libraries := simulatedLibraries(cards.All(), 2, 40)
	play := func(rolloutEvery int) (*engine.Game, playStats) {
		g := mustNewSimulatedGame(t, 1, libraries, true)
		s := newSimulation(simulationTurnCap, rolloutEvery)
		if err := s.play(g); err != nil {
			t.Fatalf("play() with a clone every %d turns returned unexpected error: %v", rolloutEvery, err)
		}
		return g, s.stats
	}

	alone, _ := play(0)
	g, stats := play(3)

	if alive(g) > 1 {
		t.Fatalf("%d players are still in the game on turn %d, want it to have come to an end", alive(g), g.Turn())
	}
	if _, won := g.Winner(); !won {
		t.Errorf("the game ended in a draw, want a winner")
	}
	if !lostByDamage(g) {
		t.Errorf("no player has lost with no life left, want the game to be won by damage, not by decking")
	}
	if stats.casts == 0 || stats.attackers == 0 {
		t.Errorf("played %d casts and %d attackers, want some", stats.casts, stats.attackers)
	}
	if stats.clones == 0 || stats.cloneActs == 0 {
		t.Errorf("played %d clones for %d acts, want some", stats.clones, stats.cloneActs)
	}
	if stats.answers == 0 {
		t.Errorf("answered %d choices, want the game to have waited for some", stats.answers)
	}
	if got, want := engine.Fingerprint(g), engine.Fingerprint(alone); got != want {
		t.Errorf("the game with clones played ahead came to\n%s, want what it comes to without them\n%s", got, want)
	}
}

// lostByDamage reports whether a player has lost the game with no life left.
func lostByDamage(g *engine.Game) bool {
	for p := range engine.PlayerID(g.PlayerCount()) {
		if g.HasLost(p) && g.Life(p) <= 0 {
			return true
		}
	}
	return false
}
