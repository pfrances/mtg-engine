// Package engine implements the rules of Magic: The Gathering to simulate multiplayer Commander games.
package engine

import (
	"errors"
	"fmt"
	"slices"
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

func (s Step) isMain() bool { return s == StepPrecombatMain || s == StepPostcombatMain }

// ErrTooFewPlayers is returned by NewGame for a game with fewer than two players.
var ErrTooFewPlayers = errors.New("a game needs at least two players")

// ErrGameOver is returned when a player tries to act once the game has ended (104.1).
var ErrGameOver = errors.New("the game is over")

// ErrLeftGame is returned when a player who has left the game tries to act (800.4).
var ErrLeftGame = errors.New("player has left the game")

// startingLife is the life total each player starts a Commander game with (903.7).
const startingLife = 40

// poisonToLose is the number of poison counters that makes a player lose (704.5c).
const poisonToLose = 10

type Game struct {
	players  []player
	active   int
	priority int
	passes   int // consecutive passes since the last action
	step     Step
	turn     int
	over     bool
	winner   int // meaningful only once over; -1 for a draw
	lastID   ObjectID
	stack    []spell // the top of the stack is the last element

	// declaring lists the players the game waits on to declare attackers or blockers, the next one first (508.1, 509.1, 802.4).
	// No player has priority while it isn't empty.
	declaring []int
	attacks   []Attack // the attacking creatures, in the order they were declared
	blocks    []Block  // the blocking creatures, in the order they were declared
}

// NewGame starts a game for n players; player 0 takes the first turn.
func NewGame(n int) (*Game, error) {
	if n < 2 {
		return nil, fmt.Errorf("start a game of %d players: %w", n, ErrTooFewPlayers)
	}
	g := &Game{players: make([]player, n), turn: 1}
	for p := range g.players {
		g.players[p].life = startingLife
	}
	g.beginStep(StepUntap)
	return g, nil
}

func (g *Game) PlayerCount() int  { return len(g.players) }
func (g *Game) ActivePlayer() int { return g.active }
func (g *Game) Step() Step        { return g.step }
func (g *Game) Turn() int         { return g.turn }

// PriorityPlayer reports the player who has priority; ok is false once the game is over and while the game waits on a declaration of attackers or blockers.
func (g *Game) PriorityPlayer() (p int, ok bool) {
	if g.over || len(g.declaring) > 0 {
		return 0, false
	}
	return g.priority, true
}

// DeclaringPlayer reports the player the game waits on to declare attackers (508.1) or blockers (509.1), depending on the step; ok is false when it waits on nobody.
// Declaring is a turn-based action that comes before priority in the step, so no player receives priority until the declarations are made.
func (g *Game) DeclaringPlayer() (p int, ok bool) {
	if g.over || len(g.declaring) == 0 {
		return 0, false
	}
	return g.declaring[0], true
}

func (g *Game) LibrarySize(p int) int { return len(g.players[p].library) }

// Hand returns a copy of the player's hand.
func (g *Game) Hand(p int) []string { return append([]string(nil), g.players[p].hand...) }

// Graveyard returns a copy of the player's graveyard, from the bottom up: the last card is on top (404.1).
func (g *Game) Graveyard(p int) []string { return append([]string(nil), g.players[p].graveyard...) }

func (g *Game) Life(p int) int { return g.players[p].life }

func (g *Game) PoisonCounters(p int) int { return g.players[p].poison }

func (g *Game) HasLost(p int) bool { return g.players[p].lost }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p int, ok bool) {
	if !g.over || g.winner < 0 {
		return 0, false
	}
	return g.winner, true
}

// PassPriority passes priority to the next player in turn order (117.3d).
// It does nothing when no player has priority: once the game is over, and while the game waits on a declaration (see [Game.DeclaringPlayer]).
// Once every player still in the game has passed in succession, the top object of the stack resolves, or the step ends if the stack is empty (117.4, 500.2).
func (g *Game) PassPriority() {
	if _, ok := g.PriorityPlayer(); !ok {
		return
	}
	g.passes++
	if g.passes < g.playersInGame() {
		g.giveNextPlayerPriority()
		return
	}
	if len(g.stack) > 0 {
		g.resolveTop()
		return
	}
	g.endStep()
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
		g.players[g.active].landsPlayed = 0
		s = StepUntap
	}
	if s == StepDeclareBlockers && len(g.attacks) == 0 {
		s = StepEndOfCombat // 508.8
	}
	g.step = s
	g.passes = 0
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does.
	if s == StepDraw && len(g.players) == 2 && g.turn == 1 {
		g.beginStep(StepPrecombatMain)
		return
	}
	if s == StepUntap {
		g.players[g.active].untap() // 502.3
	}
	if s == StepDraw {
		g.draw(g.active) // 504.1
	}
	if s == StepDeclareAttackers && g.canDeclareAttackers() {
		g.declaring = []int{g.active} // 508.1: the active player declares attackers before anyone receives priority
		return
	}
	if s == StepDeclareBlockers {
		g.declaring = g.blockingPlayers() // 509.1, 802.4
		if len(g.declaring) > 0 {
			return
		}
	}
	if s == StepCombatDamage {
		g.dealCombatDamage() // 510.1, 510.2
	}
	if s == StepCleanup {
		for p := range g.players {
			g.players[p].removeDamage() // 514.2
		}
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps.
	if s == StepUntap || s == StepCleanup {
		g.endStep()
		g.beginStep(s + 1)
		return
	}
	g.giveActivePlayerPriority() // 117.3a
}

// giveActivePlayerPriority checks state-based actions (704.3), then gives priority to the active player,
// or to the next player in turn order if the active player has left the game (800.4j).
func (g *Game) giveActivePlayerPriority() {
	g.checkStateBasedActions()
	if g.over {
		return
	}
	g.priority = g.active
	if g.players[g.priority].lost {
		g.priority = g.nextInGame(g.priority)
	}
}

// giveNextPlayerPriority checks state-based actions (704.3), then gives priority to the next player in turn order still in the game (117.3d).
func (g *Game) giveNextPlayerPriority() {
	if g.checkStateBasedActions() {
		// A player left, so the passes so far no longer tell whether everyone left has passed in succession.
		// Starting over may ask a player to pass twice, but never ends a step or resolves an object before everyone has passed.
		g.passes = 0
	}
	if g.over {
		return
	}
	g.priority = g.nextInGame(g.priority)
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

// endStep runs what happens as a step ends: unspent mana empties from every pool (500.5), and creatures leave combat as the end of combat step ends (511.3).
func (g *Game) endStep() {
	for p := range g.players {
		g.players[p].emptyPool()
	}
	if g.step == StepEndOfCombat {
		g.attacks, g.blocks = nil, nil
	}
}

// checkStateBasedActions runs whenever a player would receive priority (704.3); it reports whether a player left the game.
func (g *Game) checkStateBasedActions() (left bool) {
	for p := range g.players {
		pl := &g.players[p]
		if pl.lost {
			continue
		}
		// 704.5a, 704.5b, 704.5c; TODO(#2): the objects they own leave the game too.
		if pl.life <= 0 || pl.drewFromEmpty || pl.poison >= poisonToLose {
			pl.lost = true
			left = true
		}
		pl.drewFromEmpty = false
		pl.battlefield = slices.DeleteFunc(pl.battlefield, func(perm Permanent) bool {
			c, _ := cardNamed(perm.Name)
			if c.cardType != cardTypeCreature || (perm.toughness() > 0 && perm.Damage < perm.toughness()) {
				return false
			}
			// 704.5f, or 704.5g and 701.8a: destroyed; either way it goes to its owner's graveyard,
			// and a permanent's owner is its controller until control can change (TODO(#3)).
			pl.graveyard = append(pl.graveyard, perm.Name)
			return true
		})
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
	return left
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

// checkInGame returns why player p can't act: the game is over (104.1), or they have left it (800.4).
func (g *Game) checkInGame(p int) error {
	if g.over {
		return ErrGameOver
	}
	if g.players[p].lost {
		return ErrLeftGame
	}
	return nil
}

// hasPriority reports whether player p has priority.
func (g *Game) hasPriority(p int) bool {
	q, ok := g.PriorityPlayer()
	return ok && q == p
}

// canActAtSorcerySpeed reports whether it is a main phase of the player's turn and the stack is empty (117.1a, 305.1, 307.1).
func (g *Game) canActAtSorcerySpeed(p int) bool {
	return p == g.active && g.step.isMain() && len(g.stack) == 0
}

type player struct {
	library   []string // the top of the library is the last element
	hand      []string
	graveyard []string // the top of the graveyard is the last element

	battlefield []Permanent // the permanents the player controls
	landsPlayed int         // lands played this turn
	pool        manaPool
	life        int
	poison      int // poison counters (122.1f)

	drewFromEmpty bool // attempted to draw from an empty library since the last state-based action check
	lost          bool // lost the game, so has left it (800.4)
}

func (pl *player) permanent(id ObjectID) *Permanent {
	for i := range pl.battlefield {
		if pl.battlefield[i].ID == id {
			return &pl.battlefield[i]
		}
	}
	return nil
}

func (pl *player) untap() {
	for i := range pl.battlefield {
		pl.battlefield[i].Tapped = false
	}
}

func (pl *player) removeDamage() {
	for i := range pl.battlefield {
		pl.battlefield[i].Damage = 0
	}
}

func (pl *player) emptyPool() { pl.pool = manaPool{} }
