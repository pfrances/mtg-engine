// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
//
// Each read of an ordered zone lists its objects from the bottom up, the last one on top: a library (401.2), a graveyard (404.1) and the stack (405.2).
// Each read of another zone lists them in the order they were put there: a hand, exile and the command zone, and the battlefield in the order its permanents entered it.
package engine

import (
	"errors"
	"fmt"
	"iter"
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/combat"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/players"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/turn"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrTooFewPlayers is returned by [NewGame] and [NewGameAt] for a game with fewer than two players.
var ErrTooFewPlayers = errors.New("a game needs at least two players")

// ErrGameOver is returned when a player tries to act once the game has ended (104.1).
var ErrGameOver = errors.New("the game is over")

// ErrLeftGame is returned when a player who has left the game tries to act (800.4).
var ErrLeftGame = errors.New("player has left the game")

// ErrUnknownPlayer is returned when a player ID is one no player in the game has (102.1).
var ErrUnknownPlayer = errors.New("no such player")

// poisonToLose is the number of poison counters that makes a player lose (704.5c).
const poisonToLose = 10

// commanderDamageToLose is the combat damage from the same commander that makes a player lose (704.6c, 903.10a).
const commanderDamageToLose = 21

type Game struct {
	// continuousEffects are the effects resolutions create and the designations, embedded until their callers use their own methods (#277).
	continuousEffects

	format  Format
	players players.Players
	turn    turn.Turn
	over    bool
	winner  PlayerID // meaningful only once over; -1 for a draw
	objects objectTable
	// batch is what happens at once (603.2), and settling what settles as it closes.
	batch    eventBatch
	settling settling
	// layers are the layers (613): the clock of the timestamp order, and what was deduced of the game.
	layers layers.Layers
	combat combat.Combat
	// counters keeps nothing: what it changes is the objects' or the players'.
	counters counters
	// damage keeps nothing either.
	damage damage
	// attachment keeps nothing either: what a permanent is attached to is its object's.
	attachment attachment
	// pending lists the triggered abilities that have triggered and wait to be put on the stack (603.3), in the order they triggered.
	pending []pendingTrigger
	// delayed are the delayed triggered abilities that were created and haven't triggered yet (603.7), in the order they were created.
	delayed []delayedTriggeredAbility
	// triggerKinds are the kinds of events a triggered ability of one of the game's cards that functions in the zone (113.6) can trigger on, by zone;
	// not those an effect grants a permanent, which the [layers.Summary] of each generation counts.
	triggerKinds [model.ZoneCommand + 1]model.EventKinds
	// triggerings counts the abilities that have triggered, each of which it gives its ID.
	triggerings int
	catalog     *Catalog
	// castThisTurn lists the spells cast this turn, in the order they became cast (601.2i).
	castThisTurn turnSpells
	chooser      Chooser
	pcg          *rand.PCG  // the state of rng, which Clone copies
	rng          *rand.Rand // the game's only random source, seeded from the Config

	driver driver
	checks Checks
	// sampled counts the reads of the game's own fast paths that [Checks.RecomputeEvery] samples.
	sampled sampleCounts
	// waiting is the choice being made, or waited for; nil if there is none.
	waiting *Choice
	// resolving reports whether a spell or ability is resolving.
	resolving bool
}

// Config describes how a game is played.
type Config struct {
	// Format is the kind of game, which decides the starting life total of a game [NewGame] starts, whether commanders are allowed and whether commander damage makes a player lose;
	// the zero value is none, which both constructors refuse.
	Format Format
	// Seed seeds the game's random source, so that the same configuration plays out the same game from the same decks or start.
	Seed uint64
	// Catalog holds the cards the players' decks can name; nil holds none, so a game can't be started with a card from it.
	Catalog *Catalog
	// Chooser makes the choices players make while the game performs something; nil means [DefaultChooser].
	Chooser Chooser
	// Unreplayable has the game not keep what it takes to be cloned in the middle of a choice, or to wait for one: each choice is made at once, and a clone made during one can't go on.
	// It is for playing games out fast; see [Game.SetUnreplayable].
	Unreplayable bool
	// Checks are the self-checks the game runs as it is played; the zero value runs none.
	Checks Checks
}

// Deck is a player's deck as the game starts (100.2): their commanders and the cards that become their library (103.3).
type Deck struct {
	// Commanders names the player's commander, or two when a partner ability allows it (702.124a), which start in their command zone (903.6); none for a game without commanders (903.4f).
	Commanders []string
	// Library names the cards of the player's library, which is shuffled as the game starts (103.3).
	Library []string
}

// NewGame starts a game as configured, between players with the decks, in turn order: player 0 takes the first turn (101.4).
// Every card is put in its zone and every library is shuffled (103.3), each player draws a hand of seven cards and takes the mulligans they choose, asking the chooser (103.5),
// then player 0 begins their first turn. The game may wait for a choice already (see [Game.Waiting]).
// It returns [ErrTooFewPlayers] for fewer than two players, [ErrNoFormat] for the configuration's format, [ErrUnknownCard] for a card the catalog doesn't hold,
// and for a player's commanders what [CheckCommanders] does: [ErrCommandersNotAllowed], or a [*CommanderError] for the rule they break; the error names the first player it is found for.
// It also returns an error for checks that have no [Checks.Report] to tell, and for [Checks.Replay] in a game that keeps nothing to do its acts again from ([Config.Unreplayable]).
func NewGame(cfg Config, decks []Deck) (*Game, error) {
	g, err := newGame(cfg, decks)
	if err != nil {
		return nil, err
	}
	return g, g.act(func(g *Game) error {
		g.openingHands() // 103.5
		g.turn.BeginStep((*turnPort)(g), StepUntap)
		return nil
	})
}

// newGame returns the game as configured, between players with the decks, with every card in its zone and every library shuffled, before anyone has drawn.
func newGame(cfg Config, decks []Deck) (*Game, error) {
	g, err := newGameOf(cfg, len(decks))
	if err != nil {
		return nil, err
	}
	for p, deck := range decks {
		if err := CheckCommanders(cfg.Format, deck.Commanders, cfg.Catalog); err != nil {
			return nil, fmt.Errorf("starting a game: player %d: %w", p, err)
		}
	}
	for p := range g.players.Count() {
		g.players.StartWithLife(p, cfg.Format.startingLife(len(decks)))
		if err := g.setUpPlayer(p, decks[p]); err != nil {
			return nil, fmt.Errorf("starting a game: player %d: %w", p, err)
		}
	}
	return g, nil
}

// newGameOf returns the game as configured, at turn 1, of n players who have nothing yet: what both constructors build first.
func newGameOf(cfg Config, n int) (*Game, error) {
	if n < 2 {
		return nil, fmt.Errorf("starting a game of %d players: %w", n, ErrTooFewPlayers)
	}
	if !cfg.Format.known() {
		return nil, fmt.Errorf("starting a game of format %d: %w", cfg.Format, ErrNoFormat)
	}
	if cfg.Checks.checking() && cfg.Checks.Report == nil {
		return nil, errors.New("starting a game: checks with nothing to report to")
	}
	if cfg.Checks.Replay && cfg.Unreplayable {
		return nil, errors.New("starting a game: a replay checked of a game that keeps nothing to replay")
	}
	pcg := rand.NewPCG(cfg.Seed, cfg.Seed)
	g := &Game{
		format:  cfg.Format,
		players: players.New(n),
		turn:    turn.New(),
		objects: newObjectTable(n),
		chooser: cfg.Chooser,
		catalog: cfg.Catalog,
		pcg:     pcg,

		driver: driver{unreplayable: cfg.Unreplayable, actsKept: actsKept},
		checks: cfg.Checks,

		rng: rand.New(pcg), //nolint:gosec // a game replays from its seed, so its randomness must be reproducible; nothing secret depends on it
	}
	if g.chooser == nil {
		g.chooser = DefaultChooser{}
	}
	return g, nil
}

// setUpPlayer puts player p's commanders in their command zone (903.6) and the rest of their deck in their library, which it shuffles (103.3).
func (g *Game) setUpPlayer(p PlayerID, deck Deck) error {
	commanders := make([]*cardtext.Entry, len(deck.Commanders))
	for i, name := range deck.Commanders {
		commanders[i], _ = g.catalog.lookup(name) // newGame has checked the commanders, which includes that the catalog holds them (ADR 0001)
	}
	for _, def := range commanders {
		g.putCard(g.newCard(def, p, true), zoneCommand, p)
	}
	for _, name := range deck.Library {
		def, ok := g.catalog.lookup(name)
		if !ok {
			return fmt.Errorf("library card %s: %w", name, ErrUnknownCard)
		}
		g.putCard(g.newCard(def, p, false), zoneLibrary, p)
	}
	g.shuffle(p)
	return nil
}

// Clone returns a copy of the game that shares with it the catalog, which never changes, and the chooser, and otherwise only memory neither game changes in place once it is made:
// what happens in one game, including what its random source returns, doesn't happen in the other.
// That memory is what a cast, a trigger or a resolution fixed, last known information, the counters ([model.Counters]) and the timestamps of keyword counters ([stamped]),
// which a change replaces, the choice waited for, the battlefield before the batch of events being recorded, the table the layers deduced, and the game the journal keeps.
// The chooser shared by both must hold no mutable state that affects its answers (see [Chooser]).
// A clone made by the chooser while it makes a choice is the game as it is then, waiting for that choice (see [Game.Waiting]).
func (g *Game) Clone() *Game {
	c := &Game{}
	g.copyTo(c)
	c.waiting = g.waiting // which nothing changes
	c.driver.journal = g.driver.journal.lend()
	return c
}

// copyTo makes the other game a copy of the game, without a journal, a choice waited for or an act being done, in what the other holds already when it is large enough.
func (g *Game) copyTo(c *Game) {
	old := *c
	*c = *g
	c.players = g.players.CopyInto(old.players)
	c.objects = g.objects.copyInto(old.objects)
	c.batch = g.batch.copyInto(old.batch)
	c.pending = refill(old.pending, g.pending)
	c.delayed = refill(old.delayed, g.delayed)
	c.effects = refill(old.effects, g.effects) // their slices are shared, as nothing changes them once the effect is created: only what is left of a shield, a value, changes
	c.designations = refill(old.designations, g.designations)
	c.castThisTurn = refill(old.castThisTurn, g.castThisTurn)
	c.settling = g.settling.copyInto(old.settling)
	c.combat = g.combat.CopyInto(old.combat)
	c.pcg, c.rng = old.pcg, old.rng
	if c.pcg == nil {
		c.pcg = &rand.PCG{}
		c.rng = rand.New(c.pcg) //nolint:gosec // the copy continues the original's reproducible random sequence
	}
	*c.pcg = *g.pcg
	c.driver, c.waiting = g.driver.forCopy(), nil
}

// refill returns a copy of the slice, in the one given if it is large enough.
func refill[T any](into, from []T) []T { return append(into[:0], from...) }

func (g *Game) PlayerCount() int       { return int(g.players.Count()) }
func (g *Game) ActivePlayer() PlayerID { return g.turn.Active() }
func (g *Game) Step() Step             { return g.turn.Step() }
func (g *Game) Turn() int              { return g.turn.Number() }

// PriorityPlayer reports the player who has priority; ok is false once the game is over and while the game waits on a declaration of attackers or blockers, or on a choice ([Game.Waiting]).
func (g *Game) PriorityPlayer() (p PlayerID, ok bool) {
	return g.turn.PriorityPlayer((*turnPort)(g))
}

// DeclaringPlayer reports the player the game waits on to declare attackers (508.1) or blockers (509.1), depending on the step; ok is false when it waits on nobody.
// Declaring is a turn-based action that comes before priority in the step, so no player receives priority until the declarations are made.
func (g *Game) DeclaringPlayer() (p PlayerID, ok bool) {
	return g.combat.DeclaringPlayer((*combatPort)(g))
}

// LibrarySize returns the number of cards in the player's library; 0 for an ID no player has.
func (g *Game) LibrarySize(p PlayerID) int {
	if !g.players.IsPlayer(p) {
		return 0
	}
	return len(g.objects.byOwner[p].library)
}

// Library returns the objects in the player's library, the last one the card on top, which they draw next (121.1); nil for an ID no player has.
// The order is hidden from the players (401.2): this is the referee's read.
func (g *Game) Library(p PlayerID) []ObjectID {
	if !g.players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.byOwner[p].library)
}

// Hand returns the objects in the player's hand; nil for an ID no player has.
func (g *Game) Hand(p PlayerID) []ObjectID {
	if !g.players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.byOwner[p].hand)
}

// Graveyard returns the objects in the player's graveyard, from the bottom up: the last one is on top (404.1); nil for an ID no player has.
func (g *Game) Graveyard(p PlayerID) []ObjectID {
	if !g.players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.byOwner[p].graveyard)
}

// Exile returns the objects in exile, in the order they were exiled.
func (g *Game) Exile() []ObjectID { return slices.Clone(g.objects.exile) }

// Life returns the player's life total; 0 for an ID no player has.
func (g *Game) Life(p PlayerID) int {
	if !g.players.IsPlayer(p) {
		return 0
	}
	return g.players.Life(p)
}

// HasLost reports whether the player has lost the game, so has left it (800.4); false for an ID no player has.
func (g *Game) HasLost(p PlayerID) bool { return g.players.HasLeft(p) }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p PlayerID, ok bool) {
	if !g.over || g.winner < 0 {
		return 0, false
	}
	return g.winner, true
}

// PassPriority passes priority to the next player in turn order (117.3d).
// It does nothing when no player has priority: once the game is over, and while the game waits on a declaration (see [Game.DeclaringPlayer]) or a choice (see [Game.Waiting]).
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func (g *Game) PassPriority() {
	_ = g.act(func(g *Game) error { // it fails only when no player has priority
		g.turn.PassPriority((*turnPort)(g))
		return nil
	})
}

// discardToMaximumHandSize has the player discard cards of their hand, which they choose (701.9b), until it holds no more than their maximum hand size (514.1, 402.2).
// They are discarded as one action, the player choosing all of them first (514.1).
func (g *Game) discardToMaximumHandSize(p PlayerID) {
	held := len(g.objects.byOwner[p].hand)
	if held == 0 {
		return // no maximum is below 0, so the rules in force are read only for a hand that holds a card
	}
	size := g.maximumHandSize(p)
	if size.NoMaximum || held <= size.Cards {
		return
	}
	excess := held - size.Cards
	discard := Choice{Player: p, Purpose: model.Purpose{Action: model.ActionDiscard}, Options: choosing.ObjectOptions(g.objects.byOwner[p].hand), Least: excess, Most: excess}
	g.batch.begin()
	for _, o := range g.choose(discard) {
		g.move(zoneMove{id: o.Object, enters: layers.ObjectState{Zone: zoneGraveyard}})
	}
	g.batch.end((*batchPort)(g))
}

// draw moves the top card of the player's library to their hand (121.1), and returns what happened; ok is false if there is none.
func (g *Game) draw(p PlayerID) (left model.LeftZone, ok bool) {
	library := g.objects.byOwner[p].library
	if len(library) == 0 {
		g.players.NoteDrawFromEmpty(p)
		return left, false
	}
	top := library[len(library)-1]
	return g.move(zoneMove{id: top, enters: layers.ObjectState{Zone: zoneHand}}), true
}

// untap untaps the permanents player p controls, as their untap step has them (502.3): the game determines which will untap, then untaps them all simultaneously.
// The decision reads the board before any of them untaps, each of which starts a generation (see [Game.setTapped]), so that one untapping changes none of the others'.
// The step then uses up the effects of resolutions that kept one of them from untapping ([Game.endAt], momentUsedUp).
func (g *Game) untap(p PlayerID) {
	var buf [32]rules.Effect
	keeping := rules.Of[model.DoesntUntap]((*rulesPort)(g), g.rulesEffectsInto(buf[:0]))
	var untapping []ObjectID
	var used []effectUse // the effects of resolutions that kept one of p's permanents from untapping, each once, with those permanents
	for _, id := range g.permanentsControlledBy(p) {
		untaps := true
		for r := range g.keepingTapped(keeping, id, p) {
			untaps = false
			if r.Ref.Origin == rules.OriginEffect {
				used = usedOn(used, r.Ref.Effect, id)
			}
		}
		if untaps {
			untapping = append(untapping, id)
		}
	}
	g.batch.begin() // they untap at once, and the step uses what kept the others tapped
	defer g.batch.end((*batchPort)(g))
	for _, id := range untapping {
		g.setTapped(id, false)
	}
	// "Its controller's next untap step" is this one for a permanent p controls now, whoever controlled it as the effect began (Frost Titan's ruling of 2010-08-15), whether or not it is tapped.
	// An effect about permanents of several players, as Frost Breath's "Those creatures don't untap during their controller's next untap step", is used up here for p's alone,
	// and goes on for the others until their controllers' next untap steps. A skipped untap step doesn't call untap, so it uses nothing (614.10a).
	for _, u := range used {
		g.endAt(usedUpFor(u.effect, u.objects)) // every effect that kept one from untapping is used up in this step, as those that keep an exerted permanent from untapping are (701.43b, by analogy)
	}
}

// keepingTapped returns the rules in force that keep the permanent from untapping during the untap step of player step (502.3): every one whose scope covers it, in their order,
// whether or not it is tapped, and none in a step that isn't its controller's. In an untap step that isn't its controller's, an effect that has it untap then isn't a rule of this kind (Seedborn Muse).
// The permanent untaps if none does, and the resolutions' effects among them are used by the step, all of them, as those of an exerted permanent are (701.43b, by analogy).
// It allocates nothing only while it and its closure are inlined into [Game.untap] (go build -gcflags=-m=2 says), which keeps the closure off the heap, and it runs for each permanent in each untap step of each game:
// if a change makes it too large to inline, the allocs/game of BenchmarkGame go up.
// TODO(#194): Seedborn Muse's untapping in other players' untap steps, which is what step is for, and Winter Orb's choice among the permanents that untap (502.3).
func (g *Game) keepingTapped(keeping []rules.Rule[model.DoesntUntap], id ObjectID, step PlayerID) iter.Seq[*rules.Rule[model.DoesntUntap]] {
	return func(yield func(*rules.Rule[model.DoesntUntap]) bool) {
		if step != g.controller(id) {
			return
		}
		obj := g.lazyObject(id)
		for i := range keeping {
			if r := &keeping[i]; obj.CoveredBy(r.View, r.Scope) && !yield(r) {
				return
			}
		}
	}
}

// checkInGame returns why player p can't act: no player has that ID (102.1), the game is over (104.1), or they have left it (800.4).
func (g *Game) checkInGame(p PlayerID) error {
	if !g.players.IsPlayer(p) {
		return ErrUnknownPlayer
	}
	if g.over {
		return ErrGameOver
	}
	if !g.players.InGame(p) {
		return ErrLeftGame
	}
	return nil
}

// effectUse is a resolution's effect that an untap step uses, with the permanents it uses it for.
type effectUse struct {
	effect  cardtext.EffectID
	objects []ObjectID
}

// usedOn returns the uses with the effect used for the permanent too.
func usedOn(used []effectUse, e cardtext.EffectID, id ObjectID) []effectUse {
	i := slices.IndexFunc(used, func(u effectUse) bool { return u.effect == e })
	if i < 0 {
		return append(used, effectUse{effect: e, objects: []ObjectID{id}})
	}
	if !slices.Contains(used[i].objects, id) {
		used[i].objects = append(used[i].objects, id)
	}
	return used
}
