// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
package engine

import (
	"errors"
	"fmt"
)

// Step is a step of the turn, or a phase that has no steps (rule 500).
// The constants are declared in turn order, and the engine relies on that order to move from one step to the next.
type Step int

const (
	StepUntap Step = iota + 1
	StepUpkeep
	StepDraw
	StepPrecombatMain
	StepBeginningOfCombat
	StepDeclareAttackers
	StepDeclareBlockers
	StepCombatDamage
	StepEndOfCombat
	StepPostcombatMain
	StepEnd
	StepCleanup
)

func (s Step) String() string {
	switch s {
	case StepUntap:
		return "Untap"
	case StepUpkeep:
		return "Upkeep"
	case StepDraw:
		return "Draw"
	case StepPrecombatMain:
		return "PrecombatMain"
	case StepBeginningOfCombat:
		return "BeginningOfCombat"
	case StepDeclareAttackers:
		return "DeclareAttackers"
	case StepDeclareBlockers:
		return "DeclareBlockers"
	case StepCombatDamage:
		return "CombatDamage"
	case StepEndOfCombat:
		return "EndOfCombat"
	case StepPostcombatMain:
		return "PostcombatMain"
	case StepEnd:
		return "End"
	case StepCleanup:
		return "Cleanup"
	default:
		return fmt.Sprintf("Step(%d)", int(s))
	}
}

// ErrTooFewPlayers is returned by NewGame for a game with fewer than two players.
var ErrTooFewPlayers = errors.New("a game needs at least two players")

type Game struct {
	players  []player
	active   int
	priority int
	passes   int // consecutive passes since the last action
	step     Step
	turn     int
	over     bool
	winner   int // meaningful only once over; -1 for a draw
}

// NewGame starts a game for n players; player 0 takes the first turn.
func NewGame(n int) (*Game, error) {
	if n < 2 {
		return nil, fmt.Errorf("start a game of %d players: %w", n, ErrTooFewPlayers)
	}
	g := &Game{players: make([]player, n), turn: 1}
	g.beginStep(StepUntap)
	return g, nil
}

func (g *Game) PlayerCount() int    { return len(g.players) }
func (g *Game) ActivePlayer() int   { return g.active }
func (g *Game) PriorityPlayer() int { return g.priority }
func (g *Game) Step() Step          { return g.step }
func (g *Game) Turn() int           { return g.turn }

func (g *Game) LibrarySize(p int) int { return len(g.players[p].library) }

// Hand returns a copy of the player's hand.
func (g *Game) Hand(p int) []string { return append([]string(nil), g.players[p].hand...) }

func (g *Game) HasLost(p int) bool { return g.players[p].lost }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p int, ok bool) {
	if !g.over || g.winner < 0 {
		return 0, false
	}
	return g.winner, true
}

// PassPriority passes priority to the next player in turn order (117.3d).
// Once every player still in the game has passed in succession with an empty stack, the step ends (500.2).
func (g *Game) PassPriority() {
	if g.over {
		return
	}
	g.passes++
	if g.passes < g.playersInGame() {
		// TODO(#1): check state-based actions before the next player receives priority.
		g.priority = g.nextInGame(g.priority)
		return
	}
	g.beginStep(g.step + 1)
}

func (g *Game) playersInGame() int {
	n := 0
	for _, pl := range g.players {
		if !pl.lost {
			n++
		}
	}
	return n
}

func (g *Game) beginStep(s Step) {
	if s > StepCleanup {
		g.active = g.nextInGame(g.active) // 800.4k
		g.turn++
		s = StepUntap
	}
	g.step = s
	g.passes = 0
	g.priority = g.active
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does.
	if s == StepDraw && len(g.players) == 2 && g.turn == 1 {
		g.beginStep(StepPrecombatMain)
		return
	}
	if s == StepDraw {
		g.draw(g.active) // 504.1
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps.
	if s == StepUntap || s == StepCleanup {
		g.beginStep(s + 1)
		return
	}
	g.checkStateBasedActions()
	if g.over {
		return
	}
	if g.players[g.priority].lost {
		g.priority = g.nextInGame(g.priority) // 800.4j
	}
}

// draw moves the top card of the player's library to their hand (121.1).
func (g *Game) draw(p int) {
	pl := &g.players[p]
	if len(pl.library) == 0 {
		pl.drewFromEmpty = true
		return
	}
	top := pl.library[len(pl.library)-1]
	pl.library = pl.library[:len(pl.library)-1]
	pl.hand = append(pl.hand, top)
}

// checkStateBasedActions runs whenever a player would receive priority (704.3).
func (g *Game) checkStateBasedActions() {
	for p := range g.players {
		pl := &g.players[p]
		if pl.drewFromEmpty {
			pl.lost = true // 704.5b; TODO(#2): the objects they own leave the game too.
			pl.drewFromEmpty = false
		}
	}
	switch g.playersInGame() {
	case 0: // 104.4a: everyone left lost at once
		g.over, g.winner = true, -1
	case 1: // 104.2a
		g.over = true
		for p, pl := range g.players {
			if !pl.lost {
				g.winner = p
			}
		}
	}
}

// nextInGame returns the player after p in turn order who hasn't left the game.
func (g *Game) nextInGame(p int) int {
	for range g.players {
		p = (p + 1) % len(g.players)
		if !g.players[p].lost {
			return p
		}
	}
	return p
}

type player struct {
	library []string // the top of the library is the last element
	hand    []string

	drewFromEmpty bool // attempted to draw from an empty library since the last state-based action check
	lost          bool // lost the game, so has left it (800.4)
}
