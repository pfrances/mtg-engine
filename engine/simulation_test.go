package engine_test

import (
	"errors"
	"maps"
	"slices"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/engine"
	"mtg-engine/model"
)

// This file plays whole four-player Commander games, as a simulator that judges decks would: by a small deterministic agent, with clones of the game played ahead.
// BenchmarkGame (bench_test.go) measures them (#106); TestSimulatedGameComesToItsEnd checks that they play.

// simulationTurnCap is the turn at which a simulated game that nobody has won is given up: far beyond the turns the decks need to kill each other,
// so that a game that reaches it points at a game that doesn't come to an end (an engine limit, or a loop), which the benchmark reports.
const simulationTurnCap = 80

// simulatedDecks are the commanders of the four players, and the colors of the singleton deck each is given (903.4): their color identity, which the cards of the deck stay within.
var simulatedDecks = [4]struct { //nolint:gochecknoglobals // a read-only fixture of the simulation
	commander string
	colors    []model.Color
}{
	{"Lavinia, Azorius Renegade", []model.Color{model.ColorWhite, model.ColorBlue}},
	{"Karador, Ghost Chieftain", []model.Color{model.ColorWhite, model.ColorBlack, model.ColorGreen}},
	{"Kellogg, Dangerous Mind", []model.Color{model.ColorBlack, model.ColorRed}},
	{"Elmar, Ulvenwald Informant", []model.Color{model.ColorRed, model.ColorGreen}},
}

// simulationExcluded are cards of the catalog the decks leave out: they have a player announce a value or choose among what the agent doesn't, or aren't a card a deck plays for a game.
var simulationExcluded = []string{ //nolint:gochecknoglobals // a read-only fixture of the simulation
	"Walking Ballista", "Void Winnower", "Omniscience", "Humility", "Opalescence",
}

var basicLands = [...]string{ //nolint:gochecknoglobals // a read-only lookup table
	model.ColorWhite: "Plains", model.ColorBlue: "Island", model.ColorBlack: "Swamp", model.ColorRed: "Mountain", model.ColorGreen: "Forest",
}

// simulatedConfig returns the configuration of a Commander game of the seed with that many players, each with a commander and a library of that many cards (99 in a Commander deck),
// singleton but for the basic lands, five eighths spells: the cards of the catalog within the commander's color identity, but the commanders, the lands that aren't basic, the cards with another way to cast
// (split, adventure, modal double-faced: the agent casts the front only) and those with Phyrexian mana, whose payment a game that waits for its choices can't do again (an act done again came to "not enough mana").
func simulatedConfig(tb testing.TB, seed uint64, chooser engine.Chooser, players, size int) engine.Config {
	tb.Helper()

	cfg := engine.Config{Format: engine.FormatCommander, Seed: seed, Catalog: mustCatalog(tb), Chooser: chooser, Players: make([]engine.PlayerConfig, players)}
	for p, deck := range simulatedDecks[:players] {
		var identity model.Colors
		for _, c := range deck.colors {
			identity |= model.NewColors(c)
		}
		library := make([]string, 0, size)
		for _, card := range cards.All() {
			f := card.Front()
			if f.Types.Has(model.CardTypeLand) || f.Supertypes.Has(engine.SupertypeLegendary) || f.Name == deck.commander || slices.Contains(simulationExcluded, f.Name) ||
				f.ColorIdentity()&^identity != 0 || slices.ContainsFunc(f.ManaCost.Phyrexian[:], func(n int) bool { return n > 0 }) || len(card.Forms()) > 0 || len(library) >= size*5/8 {
				continue
			}
			library = append(library, f.Name)
		}
		for i := 0; len(library) < size; i++ {
			library = append(library, basicLands[deck.colors[i%len(deck.colors)]])
		}
		cfg.Players[p] = engine.PlayerConfig{Commanders: []string{deck.commander}, Library: library}
	}
	return cfg
}

// deferring has every choice waited for, as a simulator that answers them itself does: the game then does again the acts it kept (see [engine.Game.Answer]).
type deferring struct{}

func (deferring) Choose(*engine.Game, engine.Choice) (chosen []int, now bool) { return nil, false }

// agent plays a player's turn simply: it plays a land, casts what it can pay, most expensive first, with every creature that has been under its control since the turn began attacking the opponent
// with the least life, and blocks nothing. It has no randomness, so that a game is the same each time; it keeps what it saw of the turn, so a clone of the game needs a clone of it.
type agent struct {
	turn   int
	before map[engine.ObjectID]bool // the permanents there were as the turn began, which aren't summoning sick (302.6)
	failed map[engine.ObjectID]bool // the cards a cast was refused for since the step began
	step   engine.Step
}

func (a *agent) clone() *agent {
	return &agent{turn: a.turn, before: a.before, failed: maps.Clone(a.failed), step: a.step}
}

// playStats counts what a played game did.
type playStats struct {
	clones    int
	cloneActs int
	answers   int // choices answered by the agent, those the chooser waited for
	castsFail int
	stuck     bool // the game neither ended nor let a player act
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

// answerAll answers the choices the game waits for, as the default chooser would.
func (s *playStats) answerAll(g *engine.Game) error {
	for c, ok := g.Waiting(); ok; c, ok = g.Waiting() {
		chosen, _ := engine.DefaultChooser{}.Choose(g, c)
		if err := g.Answer(chosen); err != nil {
			return err
		}
		s.answers++
	}
	return nil
}

// play has the agent play the game until it ends, or the turn is past stopAfter: acts are counted in acts. If rolloutEvery is above 0, the game is cloned as every turn that many begins,
// and the clone played to the end of the turn, as a simulator that looks ahead does, before the game goes on.
func (s *playStats) play(g *engine.Game, a *agent, stopAfter int, rolloutEvery int, acts *int) (err error) {
	if err := s.answerAll(g); err != nil {
		return err
	}
	for alive(g) > 1 {
		if g.Turn() > stopAfter {
			return nil
		}
		if g.Turn() != a.turn {
			a.turn, a.before, a.failed = g.Turn(), map[engine.ObjectID]bool{}, map[engine.ObjectID]bool{}
			for p := range engine.PlayerID(g.PlayerCount()) {
				for _, id := range g.Permanents(p) {
					a.before[id] = true
				}
			}
			if rolloutEvery > 0 && g.Turn()%rolloutEvery == 0 {
				clone, other := g.Clone(), &playStats{}
				if err := other.play(clone, a.clone(), g.Turn(), 0, &s.cloneActs); err != nil {
					return err
				}
				s.clones++
				s.castsFail += other.castsFail
			}
		}
		if !a.act(g, s) {
			s.stuck = true
			return nil
		}
		*acts++
		if err := s.answerAll(g); err != nil {
			return err
		}
	}
	return nil
}

// act does what the player the game waits for does next, and reports whether there was one.
func (a *agent) act(g *engine.Game, s *playStats) bool {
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
	if main && g.ActivePlayer() == p && len(g.Stack()) == 0 && a.playOrCast(g, p, s) {
		return true
	}
	g.PassPriority()
	return true
}

// attacks sends every creature the player controls that was under their control as the turn began, and untapped, at the opponent with the least life.
func (a *agent) attacks(g *engine.Game, p engine.PlayerID) []engine.Attack {
	target, found := engine.PlayerID(0), false
	for q := range engine.PlayerID(g.PlayerCount()) {
		if q != p && !g.HasLost(q) && (!found || g.Life(q) < g.Life(target)) {
			target, found = q, true
		}
	}
	var attacks []engine.Attack
	for _, id := range g.Permanents(p) {
		if tapped, _ := g.IsTapped(id); a.before[id] && !tapped && g.Power(id) > 0 && found {
			attacks = append(attacks, engine.Attack{Attacker: id, Defender: target})
		}
	}
	return attacks
}

// playOrCast has the player play a land, or else cast the most expensive card they can pay for, and reports whether one was.
func (a *agent) playOrCast(g *engine.Game, p engine.PlayerID, s *playStats) bool {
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
		if errors.Is(err, engine.ErrNotEnoughMana) { // the mana the game taps for the cost isn't always of the right colors, which the player then taps themselves: all they have
			for _, id := range g.Permanents(p) {
				_ = g.TapForMana(p, id, engine.ManaChoice{})
			}
			err = cast(p, act.Object, choices)
		}
		if err != nil {
			a.failed[act.Object] = true
			s.castsFail++
			continue
		}
		return true
	}
	return false
}

// choose chooses the modes and targets of the spell: the first modes it must have, and for each target the candidates that aren't the player's, if there are any. It reports whether there is a legal choice.
func (a *agent) choose(g *engine.Game, p engine.PlayerID, id engine.ObjectID, choices *engine.CastChoices) bool {
	options := g.CastOptions(p, id, *choices)
	need := max(options.Least, 1)
	if len(options.Modes) < need || (len(options.Modes) == 0 && options.Least > 0) {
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

// newSimulatedGame starts the game of the seed, whose chooser is the default one, or waits for every choice.
func newSimulatedGame(tb testing.TB, seed uint64, players, size int, waits bool) *engine.Game {
	tb.Helper()

	var chooser engine.Chooser
	if waits {
		chooser = deferring{}
	}
	g, err := engine.NewGame(simulatedConfig(tb, seed, chooser, players, size))
	if err != nil {
		tb.Fatalf("NewGame() returned unexpected error: %v", err)
	}
	return g
}

// TestSimulatedGameComesToItsEnd plays a seeded game of two players with 40-card decks to its end, as BenchmarkGame plays four with 99-card ones (#106), the same way twice: the game is cloned
// as every third turn begins and the clone played to the end of the turn, in a game that waits for each choice, which the test answers, so that the harness covers cloning and doing the acts again.
// The game checks the layer cache on each read, which is slow, so it is a small one.
func TestSimulatedGameComesToItsEnd(t *testing.T) {
	t.Parallel()

	var fingerprint string
	for range 2 { // the same game twice: the agent and the game are deterministic
		g := newSimulatedGame(t, 1, 2, 40, true)
		var s playStats
		acts := 0
		if err := s.play(g, &agent{}, simulationTurnCap, 3, &acts); err != nil {
			t.Fatalf("play() returned unexpected error: %v", err)
		}
		if s.stuck {
			t.Fatalf("the game neither ended nor let a player act on turn %d", g.Turn())
		}
		if alive(g) > 1 {
			t.Fatalf("%d players are still in the game on turn %d, want it to have come to an end", alive(g), g.Turn())
		}
		if s.clones == 0 || s.cloneActs == 0 {
			t.Errorf("played %d clones for %d acts, want some", s.clones, s.cloneActs)
		}
		if fingerprint == "" {
			fingerprint = engine.Fingerprint(g)
		} else if got := engine.Fingerprint(g); got != fingerprint {
			t.Errorf("the same game came to\n%s, want\n%s", got, fingerprint)
		}
	}
}
