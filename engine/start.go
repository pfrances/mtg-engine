package engine

import (
	"fmt"

	"mtg-engine/model"
)

// Start is a game as one of its steps begins (500), which [NewGameAt] begins a game at: whose turn and which step it is, and what each player has.
// It holds no history, which is reached by playing from it: no spell or ability on the stack, no continuous effect a resolution created and no link one made (611.2, 607.2a),
// no designation (701.15), no combat, nothing done earlier in the turn (lands played 305.2, spells cast, loyalty abilities activated 606.3), no mana in a pool (500.5),
// no player who has left the game (800.4a), no object as it was before it last changed zones (400.7), and no card in exile that an effect keeps a permission or a link for,
// such as a warped card (702.185b).
type Start struct {
	// Turn is the turn's number, from 1. The active player of turn 1 is the starting player, who skips the draw step of a two-player game (103.8a).
	Turn int
	// Active is the active player, whose turn it is (102.1).
	Active PlayerID
	// Step is the step the game begins. It can be any step but the declare blockers and combat damage steps, which a turn without attacking creatures skips (508.8), and a start has no combat.
	Step Step
	// Players are the players in the game, in turn order (101.4): Players[i] is player i; at least two.
	// Their cards are the game's objects by player in turn order: each player's library, hand, graveyard and exile, in the order they list them.
	Players []PlayerStart
}

// PlayerStart is what a player of a [Start] has.
type PlayerStart struct {
	// Life is the player's life total (119.1), with no default: a format's starting life total is for a game's beginning (103.4), not a start's.
	// It may be 0 or less: the game performs state-based actions before the step begins ([NewGameAt]).
	Life int
	// Counters are the counters the player has (122.1), poison counters included (122.1f).
	Counters model.Counters
	// Library names the cards of the player's library from the bottom up, the last one on top, which they draw next (121.1), as [Game.Library] lists them. It isn't shuffled.
	Library []string
	// Hand names the cards in the player's hand.
	Hand []string
	// Graveyard names the cards of the player's graveyard from the bottom up, the last one on top (404.1).
	Graveyard []string
	// Exile names the cards the player owns in exile, face up (406.3), in the order they were exiled. [Game.Exile] lists each player's in turn.
	Exile []string
}

// NewGameAt starts a game at the start, as configured.
// In one act it first performs state-based actions until none applies, as the last priority before the step would have (704.3); the abilities they trigger wait for the first priority (603.3),
// which comes after the step's turn-based actions: at a declare attackers step, after the attackers are declared.
// Then it begins the step as a game does: the step's turn-based actions (703.4), the abilities that trigger at its beginning, then state-based actions
// and triggered abilities before the active player receives priority (117.3a, 117.5). An untap step goes on to the upkeep (502.4).
// An active player who has lost by then at an untap or upkeep step left the game before their turn began, which doesn't begin (800.4k): the next player's turn begins,
// numbered as the start's. From the draw step on, their turn goes on without them (800.4j).
// The game may already be waiting for a choice ([Game.Waiting]), or be over. The start's objects are new objects (400.7), whose IDs follow the order [Start] gives.
// It returns [ErrTooFewPlayers] for fewer than two players, then the errors [NewGame] returns for the configuration, [ErrNoFormat] and those of its checks, before the start's other errors:
// an error for a start whose fields break their own docs, wrapping [ErrUnknownCard] where it applies.
func NewGameAt(cfg Config, s Start) (*Game, error) {
	g, err := newGameAt(cfg, s)
	if err != nil {
		return nil, err
	}
	return g, g.act(func(g *Game) error {
		g.performStateBasedActionsUntilNone()
		switch {
		case g.endIfDecided():
		case s.Step <= StepUpkeep && !g.inGame(s.Active):
			beginNextTurn(g)
		default:
			g.beginStep(s.Step)
		}
		return nil
	})
}

// newGameAt returns the game at the start, as configured, with every object of the start put in its place and the game settled, before any state-based action.
func newGameAt(cfg Config, s Start) (*Game, error) {
	g, err := newGameOf(cfg, len(s.Players))
	if err != nil {
		return nil, err
	}
	if err := s.check(); err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	g.turn, g.active, g.step = s.Turn, s.Active, s.Step
	g.beginSimultaneous() // one batch, so that the game settles once everything is in place
	err = putStart(g, s)
	g.endSimultaneous()
	if err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	return g, nil
}

// check returns why the start breaks the docs of its fields, nil if it doesn't, for what can be told without the catalog or the game; it has at least two players.
func (s Start) check() error {
	switch {
	case s.Turn < 1:
		return fmt.Errorf("turn %d: turns are numbered from 1", s.Turn)
	case !s.isPlayer(s.Active):
		return fmt.Errorf("active player %d: no such player", s.Active)
	case s.Step < StepUntap || s.Step > StepCleanup:
		return fmt.Errorf("step %d: no such step", s.Step)
	case s.Step == StepDeclareBlockers || s.Step == StepCombatDamage:
		return fmt.Errorf("step %v: a turn without attacking creatures skips it (508.8)", s.Step)
	}
	return nil
}

// isPlayer reports whether a player of the start has the ID.
func (s Start) isPlayer(p PlayerID) bool { return p >= 0 && int(p) < len(s.Players) }

// putStart puts the objects of the start in their zones, in the order the start gives them.
func putStart(g *Game, s Start) error {
	for p, ps := range s.Players {
		if err := putPlayer(g, PlayerID(p), ps); err != nil {
			return fmt.Errorf("player %d: %w", p, err)
		}
	}
	return nil
}

// putPlayer gives player p their life total and counters, and puts their cards in their zones, each list from its first card.
func putPlayer(g *Game, p PlayerID, ps PlayerStart) error {
	pl := &g.players[p]
	pl.life, pl.counters = ps.Life, ps.Counters
	zones := []struct {
		name  string
		zone  zone
		cards []string
	}{{"library", zoneLibrary, ps.Library}, {"hand", zoneHand, ps.Hand}, {"graveyard", zoneGraveyard, ps.Graveyard}, {"exile", zoneExile, ps.Exile}}
	for _, z := range zones {
		for _, name := range z.cards {
			def, ok := g.catalog.lookup(name)
			if !ok {
				return fmt.Errorf("%s card %s: %w", z.name, name, ErrUnknownCard)
			}
			g.putCard(g.newCard(def, p, false), z.zone, p)
		}
	}
	return nil
}

// beginNextTurn begins the next player's turn in place of the start's, which doesn't begin: its active player left the game before it began (800.4k).
// The turn before the start's was the last to begin, so the next player's takes the start's number.
func beginNextTurn(g *Game) {
	g.turn--
	g.beginStep(StepCleanup + 1)
}
