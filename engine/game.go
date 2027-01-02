// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
//
// Each read of an ordered zone lists its objects from the bottom up, the last one on top: a library (401.2), a graveyard (404.1) and the stack (405.2).
// Each read of another zone lists them in the order they were put there: a hand, exile and the command zone, and the battlefield in the order its permanents entered it.
// These reads are the referee's: they show every zone, the hidden ones included (400.2); [PlayerView] has a player's.
package engine

import (
	"errors"
	"fmt"
	"math/rand/v2"
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/combat"
	"mtg-engine/engine/internal/knowing"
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
	"mtg-engine/engine/internal/world"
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

// ErrNoPriority is returned when a player without priority acts (117.1): casts a spell, activates an ability, a mana ability included (605.3a), takes a special action (116.2)
// or passes (117.3d).
var ErrNoPriority = rules.ErrNoPriority

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control, and by [Game.ActivateAbility] for any object they neither control nor,
// it having no controller, own (602.2).
var ErrNoSuchPermanent = rules.ErrNoSuchPermanent

type Game struct {
	format model.Format
	// world is the state the mechanics share.
	world world.State
	// outcome is whether the game is over and who won it.
	outcome players.Outcome
	combat  combat.Combat
	// monarch is the player who is the monarch (726), if any.
	monarch monarch.Monarch
	// knowledge is what the players know of the cards in the hidden zones and of those exiled face down, besides what the rules let them look at at any time.
	knowledge knowing.Knowledge
	// permanents keeps who controlled each permanent as the game last settled: the permanents themselves are the objects'.
	permanents permanents.Permanents
	// casting keeps the spells cast this turn.
	casting casting.Casting
	// stackResolving keeps whether a spell or ability is resolving.
	stackResolving resolving.Resolving
	// triggers are the triggered abilities that wait to be put on the stack and the delayed ones.
	triggers triggering.Abilities
	catalog  *Catalog
	pcg      *rand.PCG  // the state of rng, which Clone copies
	rng      *rand.Rand // the game's only random source, seeded from the Config

	driver driver
	checks Checks
	// waiting is the choice being made, or waited for; nil if there is none.
	waiting *choices.Choice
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
	// Observer is told what happens in the game, the opening hands included; nil means nothing is kept. A clone of the game is observed by nobody.
	Observer Observer
	// Unreplayable has the game not keep what it takes to be cloned in the middle of a choice, or to wait for one: each choice is made at once, and a clone made during one can't go on.
	// It is for playing games out fast.
	Unreplayable bool
	// Checks are the checks the game runs as it is played; the zero value runs none.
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
// and begins with the cards of it on the battlefield that they may and choose to (103.6a), then player 0 begins their first turn. The game may wait on a choice already (see [Game.WaitsOn]).
// It returns [ErrTooFewPlayers] for fewer than two players, [ErrNoFormat] for the configuration's format, [ErrUnknownCard] for a card the catalog doesn't hold,
// and for a player's commanders what [CheckCommanders] does: [ErrCommandersNotAllowed], or a [*CommanderError] for the rule they break; the error names the first player it is found for.
// It also returns an error for checks that have no [Checks.Report] to tell, and for [Checks.Replay] in a game that keeps nothing to do its acts again from ([Config.Unreplayable]).
func NewGame(cfg Config, decks []Deck) (*Game, error) {
	g, err := newGame(cfg, decks)
	if err != nil {
		return nil, err
	}
	return g, g.act(drawingHands{})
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
	for p := range g.world.Players.Count() {
		g.world.Players.StartWithLife(p, cfg.Format.StartingLife(len(decks)))
		if err := opening.PutDeck(&g.world, (*asks)(g), p, opening.Deck(decks[p])); err != nil {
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
		format: cfg.Format,
		world: world.State{
			Objects: objects.NewTable(n),
			Players: players.New(n),
			Turn:    turn.New(),
		},
		catalog: cfg.Catalog,
		pcg:     pcg,

		driver: driver{unreplayable: cfg.Unreplayable, actsKept: actsKept, observation: observation{observer: cfg.Observer}},

		rng: rand.New(pcg), //nolint:gosec // a game replays from its seed, so its randomness must be reproducible; nothing secret depends on it
	}
	g.world.Bind((*cardViews)(g))
	g.setChecks(cfg.Checks)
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
// The chooser shared by both must hold no mutable state that affects what it chooses (see [Chooser]); [Game.SetChooser] sets one of them apart.
// A clone made while the chooser makes a choice, by one that holds the game, is the game as it is then, waiting for that choice (see [Game.WaitsOn]).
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
	c.world = g.world.CopyInto(old.world)
	c.world.Bind((*cardViews)(c))
	c.triggers = g.triggers.CopyInto(old.triggers)
	c.casting = g.casting.CopyInto(old.casting)
	c.permanents = g.permanents.CopyInto(old.permanents)
	c.combat = g.combat.CopyInto(old.combat)
	c.knowledge = g.knowledge.CopyInto(old.knowledge)
	c.pcg, c.rng = old.pcg, old.rng
	if c.pcg == nil {
		c.pcg = &rand.PCG{}
		c.rng = rand.New(c.pcg) //nolint:gosec // the copy continues the original's reproducible random sequence
	}
	*c.pcg = *g.pcg
	c.driver, c.waiting = g.driver.forCopy(), nil
}

func (g *Game) PlayerCount() int             { return int(g.world.Players.Count()) }
func (g *Game) ActivePlayer() model.PlayerID { return g.world.Turn.Active() }
func (g *Game) Step() model.Step             { return g.world.Turn.Step() }

// Turn returns the number of the turn under way: the turns are numbered in the order they begin, extra turns included (500.7), from 1.
func (g *Game) Turn() int { return g.world.Turn.Number() }

// Library returns the objects in the player's library, the last one on top; nil for an ID no player has. A token put there is among them until state-based actions
// are performed (704.5d), though it is no card (108.2b): the card a player draws next is the last that isn't a token (121.1).
// The order is hidden from the players (401.2): this is the referee's read, and [PlayerView.Library] a player's.
func (g *Game) Library(p model.PlayerID) []model.ObjectID {
	return libraries.Cards(&g.world, p)
}

// Hand returns the objects in the player's hand; nil for an ID no player has.
// The other players can't look at them (402.3): this is the referee's read, and [PlayerView.Hand] a player's.
func (g *Game) Hand(p model.PlayerID) []model.ObjectID {
	if !g.world.Players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.world.Objects.Hand(p))
}

// Graveyard returns the objects in the player's graveyard, from the bottom up: the last one is on top (404.1); nil for an ID no player has.
func (g *Game) Graveyard(p model.PlayerID) []model.ObjectID {
	if !g.world.Players.IsPlayer(p) {
		return nil
	}
	return slices.Clone(g.world.Objects.Graveyard(p))
}

// Exile returns the objects in exile, in the order they were exiled.
func (g *Game) Exile() []model.ObjectID { return slices.Clone(g.world.Objects.Exiled()) }

// IsOver reports whether the game has ended (104.1): somebody has won, or it is a draw.
func (g *Game) IsOver() bool { return g.outcome.Over() }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p model.PlayerID, ok bool) { return g.outcome.Winner() }

// PassPriority has player p, who has priority, pass it to the next player in turn order (117.3d); it is [Game.Perform] of the pass.
// It returns [ErrNoPriority] if p doesn't have priority, as no player does while the game waits on a declaration (see [Game.WaitsOn]),
// [ErrActUnderWay] while an act is under way, as while it waits on a choice or an [Observer] is being called, and [ErrUnknownPlayer], [ErrGameOver] or [ErrLeftGame] as any act does.
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func (g *Game) PassPriority(p model.PlayerID) error {
	return g.act(passing{player: p})
}

// checkInGame returns why player p can't act: no player has that ID (102.1), the game is over (104.1), or they have left it (800.4).
func (g *Game) checkInGame(p model.PlayerID) error {
	if !g.world.Players.IsPlayer(p) {
		return ErrUnknownPlayer
	}
	if g.outcome.Over() {
		return ErrGameOver
	}
	if !g.world.Players.InGame(p) {
		return ErrLeftGame
	}
	return nil
}
