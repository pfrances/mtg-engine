// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
//
// Each read of an ordered zone lists its objects from the bottom up, the last one on top: a library (401.2), a graveyard (404.1) and the stack (405.2).
// Each read of another zone lists them in the order they were put there: a hand, exile and the command zone, and the battlefield in the order its permanents entered it.
// These reads are the referee's: they show every zone, the hidden ones included (400.2).
package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/combat"
	"mtg-engine/engine/internal/continuous"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/engine/internal/monarch"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/opening"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/players"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/triggering"
	"mtg-engine/engine/internal/turn"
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

// ErrNoPriority is returned when a player without priority casts a spell (117.1) or activates a mana ability (605.3a).
var ErrNoPriority = rules.ErrNoPriority

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control, and by [Game.ActivateAbility] for any object they neither control nor,
// it having no controller, own (602.2).
var ErrNoSuchPermanent = rules.ErrNoSuchPermanent

type Game struct {
	format  model.Format
	players players.Players
	turn    turn.Turn
	// outcome is whether the game is over and who won it.
	outcome players.Outcome
	objects objects.Table
	// batch is what happens at once (603.2), after which the game settles.
	batch eventbatch.Batch
	// layers are the layers (613): the clock of the timestamp order, and what was deduced of the game.
	layers layers.Layers
	combat combat.Combat
	// monarch is the player who is the monarch (726), if any.
	monarch monarch.Monarch
	// permanents keeps who controlled each permanent as the game last settled: the permanents themselves are the objects'.
	permanents permanents.Permanents
	// casting keeps the spells cast this turn.
	casting casting.Casting
	// stackResolving keeps whether a spell or ability is resolving.
	stackResolving resolving.Resolving
	// effects are the continuous effects resolutions create.
	effects continuous.Effects
	// triggers are the triggered abilities that wait to be put on the stack and the delayed ones.
	triggers triggering.Abilities
	catalog  *Catalog
	pcg      *rand.PCG  // the state of rng, which Clone copies
	rng      *rand.Rand // the game's only random source, seeded from the Config

	driver driver
	checks Checks
	// sampled counts the reads of the game's own fast paths that [Checks.RecomputeEvery] samples.
	sampled sampleCounts
	// waiting is the choice being made, or waited for; nil if there is none.
	waiting *Choice
	// tellingGoaded is whether the game is telling whether a permanent is goaded ([Game.IsGoaded]), which a card's read of it can't start again from inside.
	tellingGoaded bool
}

// Config describes how a game is played.
type Config struct {
	// Format is the kind of game, which decides the starting life total of a game [NewGame] starts, whether commanders are allowed and whether commander damage makes a player lose;
	// the zero value is none, which both constructors refuse.
	Format model.Format
	// Seed seeds the game's random source, so that the same configuration plays out the same game from the same decks or start.
	Seed uint64
	// Catalog holds the cards the players' decks can name; nil holds none, so a game can't be started with a card from it.
	Catalog *Catalog
	// Chooser makes the choices players make while the game performs something; nil means [DefaultChooser].
	Chooser Chooser
	// Unreplayable has the game not keep what it takes to be cloned in the middle of a choice, or to wait for one: each choice is made at once, and a clone made during one can't go on.
	// It is for playing games out fast; see [Game.SetUnreplayable].
	Unreplayable bool
	// Checks are the checks the game runs as it is played; the zero value runs none.
	Checks Checks
}

// Deck is a player's deck as the game starts (100.2): their commanders and the cards that become their library (103.3). [opening.Deck] documents its fields.
type Deck = opening.Deck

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
		opening.DrawHands((*openingPort)(g)) // 103.5
		g.players.ResetCardsDrawn()          // they are drawn in no turn
		g.turn.BeginStep((*turnPort)(g), model.StepUntap)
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
		g.players.StartWithLife(p, cfg.Format.StartingLife(len(decks)))
		if err := opening.PutDeck((*openingPort)(g), p, decks[p]); err != nil {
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
	if !cfg.Format.Known() {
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
		objects: objects.NewTable(n),
		catalog: cfg.Catalog,
		pcg:     pcg,

		driver: driver{unreplayable: cfg.Unreplayable, actsKept: actsKept},
		checks: cfg.Checks,

		rng: rand.New(pcg), //nolint:gosec // a game replays from its seed, so its randomness must be reproducible; nothing secret depends on it
	}
	g.SetChooser(cfg.Chooser)
	return g, nil
}

// SetChooser has c make the choices of the game from then on, those of an act under way that are left to ask included, and returns the chooser it replaces:
// the one who performs an action so has its choices made as they are announced (601.2b-d, 602.2b). nil is [DefaultChooser]. A clone starts with its game's chooser.
func (g *Game) SetChooser(c Chooser) (was Chooser) {
	if c == nil {
		c = DefaultChooser{}
	}
	was, g.driver.chooser = g.driver.chooser, c
	return was
}

// Clone returns a copy of the game that shares with it the catalog, which never changes, and the chooser, and otherwise only memory neither game changes in place once it is made:
// what happens in one game, including what its random source returns, doesn't happen in the other.
// That memory is what a cast, a trigger or a resolution fixed, last known information, the counters ([model.Counters]) and the timestamps of keyword counters ([objects.Table.StampCounters]),
// which a change replaces, the choice waited for, the battlefield before the batch of events being recorded, the table the layers deduced, and the game the journal keeps.
// The chooser shared by both must hold no mutable state that affects its answers (see [Chooser]); [Game.SetChooser] sets one of them apart.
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
	c.turn = g.turn.CopyInto(old.turn)
	c.objects = g.objects.CopyInto(old.objects)
	c.batch = g.batch.CopyInto(old.batch)
	c.effects = g.effects.CopyInto(old.effects)
	c.triggers = g.triggers.CopyInto(old.triggers)
	c.casting = g.casting.CopyInto(old.casting)
	c.permanents = g.permanents.CopyInto(old.permanents)
	c.combat = g.combat.CopyInto(old.combat)
	c.pcg, c.rng = old.pcg, old.rng
	if c.pcg == nil {
		c.pcg = &rand.PCG{}
		c.rng = rand.New(c.pcg) //nolint:gosec // the copy continues the original's reproducible random sequence
	}
	*c.pcg = *g.pcg
	c.driver, c.waiting = g.driver.forCopy(), nil
}

func (g *Game) PlayerCount() int             { return int(g.players.Count()) }
func (g *Game) ActivePlayer() model.PlayerID { return g.turn.Active() }
func (g *Game) Step() model.Step             { return g.turn.Step() }

// Turn returns the number of the turn under way: the turns are numbered in the order they begin, extra turns included (500.7), from 1.
func (g *Game) Turn() int { return g.turn.Number() }

// PriorityPlayer reports the player who has priority; ok is false once the game is over and while the game waits on a declaration of attackers or blockers, or on a choice ([Game.Waiting]).
func (g *Game) PriorityPlayer() (p model.PlayerID, ok bool) {
	return g.turn.PriorityPlayer((*turnPort)(g))
}

// DeclaringPlayer reports the player the game waits on to declare attackers (508.1) or blockers (509.1), depending on the step; ok is false when it waits on nobody.
// Declaring is a turn-based action that comes before priority in the step, so no player receives priority until the declarations are made.
func (g *Game) DeclaringPlayer() (p model.PlayerID, ok bool) {
	return g.combat.DeclaringPlayer((*combatPort)(g))
}

// LibrarySize returns the number of cards in the player's library; 0 for an ID no player has.
func (g *Game) LibrarySize(p model.PlayerID) int {
	return libraries.Size((*librariesPort)(g), p)
}

// Library returns the objects in the player's library, the last one the card on top, which they draw next (121.1); nil for an ID no player has.
// The order is hidden from the players (401.2): this is the referee's read.
func (g *Game) Library(p model.PlayerID) []model.ObjectID {
	return libraries.Cards((*librariesPort)(g), p)
}

// Hand returns the objects in the player's hand; nil for an ID no player has.
// The other players can't look at them (402.3): this is the referee's read.
func (g *Game) Hand(p model.PlayerID) []model.ObjectID {
	if !g.players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.Hand(p))
}

// Graveyard returns the objects in the player's graveyard, from the bottom up: the last one is on top (404.1); nil for an ID no player has.
func (g *Game) Graveyard(p model.PlayerID) []model.ObjectID {
	if !g.players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.objects.Graveyard(p))
}

// Exile returns the objects in exile, in the order they were exiled.
func (g *Game) Exile() []model.ObjectID { return slices.Clone(g.objects.Exiled()) }

// Life returns the player's life total; 0 for an ID no player has.
func (g *Game) Life(p model.PlayerID) int {
	if !g.players.IsPlayer(p) {
		return 0
	}
	return g.players.Life(p)
}

// HasLost reports whether the player has lost the game, so has left it (800.4); false for an ID no player has.
func (g *Game) HasLost(p model.PlayerID) bool { return g.players.HasLeft(p) }

// IsOver reports whether the game has ended (104.1): somebody has won, or it is a draw.
func (g *Game) IsOver() bool { return g.outcome.Over() }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p model.PlayerID, ok bool) { return g.outcome.Winner() }

// ManaInPool returns how much mana of the color is in the player's mana pool; 0 for an ID no player has.
func (g *Game) ManaInPool(p model.PlayerID, c model.Color) int {
	if !g.players.IsPlayer(p) {
		return 0
	}
	return g.players.Pool(p)[c]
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

// checkInGame returns why player p can't act: no player has that ID (102.1), the game is over (104.1), or they have left it (800.4).
func (g *Game) checkInGame(p model.PlayerID) error {
	if !g.players.IsPlayer(p) {
		return ErrUnknownPlayer
	}
	if g.outcome.Over() {
		return ErrGameOver
	}
	if !g.players.InGame(p) {
		return ErrLeftGame
	}
	return nil
}
