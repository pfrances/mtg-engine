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

// PlayerID identifies a player by their seat: player 0 takes the first turn, and turn order follows the IDs (101.4).
type PlayerID int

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

// commanderDamageToLose is the combat damage from the same commander that makes a player lose (704.6c, 903.10a).
const commanderDamageToLose = 21

type Game struct {
	players  []player
	active   PlayerID
	priority PlayerID
	passes   int // consecutive passes since the last action
	step     Step
	turn     int
	over     bool
	winner   PlayerID // meaningful only once over; -1 for a draw
	// cards holds every card in the game, indexed by ID.
	cards []card
	// objects holds every object the game has had, indexed by ID; index 0 is no object.
	objects []object
	// battlefield lists the permanents, of every player, in the order they entered the battlefield (403.1).
	battlefield []ObjectID
	stack       []ObjectID // the top of the stack is the last element
	exile       []ObjectID // in the order the cards were exiled
	combat      combat
}

// NewGame starts a game for n players; player 0 takes the first turn.
func NewGame(n int) (*Game, error) { return newGame(n, nil) }

// newGame starts a game for n players, player 0 taking the first turn: player p's commander is commanders[p], which starts in their command zone (903.6),
// or no player has one if commanders is nil.
func newGame(n int, commanders []string) (*Game, error) {
	if n < 2 {
		return nil, fmt.Errorf("starting a game of %d players: %w", n, ErrTooFewPlayers)
	}
	g := &Game{players: make([]player, n), turn: 1, objects: make([]object, 1)}
	for p := range g.playerCount() {
		g.players[p].life = startingLife
		if commanders != nil {
			def, _ := lookupCard(commanders[p]) // NewCommanderGame took only catalogued commanders
			g.putCard(g.newCard(def, p, true), zoneCommand, p)
		}
	}
	g.beginStep(StepUntap)
	return g, nil
}

func (g *Game) PlayerCount() int       { return len(g.players) }
func (g *Game) ActivePlayer() PlayerID { return g.active }
func (g *Game) Step() Step             { return g.step }
func (g *Game) Turn() int              { return g.turn }

// PriorityPlayer reports the player who has priority; ok is false once the game is over and while the game waits on a declaration of attackers or blockers.
func (g *Game) PriorityPlayer() (p PlayerID, ok bool) {
	if g.over || len(g.combat.declaring) > 0 {
		return 0, false
	}
	return g.priority, true
}

// DeclaringPlayer reports the player the game waits on to declare attackers (508.1) or blockers (509.1), depending on the step; ok is false when it waits on nobody.
// Declaring is a turn-based action that comes before priority in the step, so no player receives priority until the declarations are made.
func (g *Game) DeclaringPlayer() (p PlayerID, ok bool) {
	if g.over || len(g.combat.declaring) == 0 {
		return 0, false
	}
	return g.combat.declaring[0], true
}

func (g *Game) LibrarySize(p PlayerID) int { return len(g.players[p].library) }

// Hand returns the objects in the player's hand.
func (g *Game) Hand(p PlayerID) []ObjectID { return slices.Clone(g.players[p].hand) }

// Graveyard returns the objects in the player's graveyard, from the bottom up: the last one is on top (404.1).
func (g *Game) Graveyard(p PlayerID) []ObjectID { return slices.Clone(g.players[p].graveyard) }

// Exile returns the objects in exile, in the order they were exiled.
func (g *Game) Exile() []ObjectID { return slices.Clone(g.exile) }

func (g *Game) Life(p PlayerID) int { return g.players[p].life }

func (g *Game) PoisonCounters(p PlayerID) int { return g.players[p].poison }

func (g *Game) HasLost(p PlayerID) bool { return g.players[p].lost }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (g *Game) Winner() (p PlayerID, ok bool) {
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
	if s == StepDeclareBlockers && len(g.combat.attacks) == 0 {
		s = StepEndOfCombat // 508.8
	}
	g.step = s
	g.passes = 0
	// 103.8a: in a two-player game the starting player skips the draw step of their first turn; 103.8c: in a larger game nobody does.
	if s == StepDraw && len(g.players) == 2 && g.turn == 1 {
		g.beginStep(StepPrecombatMain)
		return
	}
	g.turnBasedActions(s)
	if len(g.combat.declaring) > 0 {
		return // 508.1, 509.1: declaring attackers or blockers comes before anyone receives priority
	}
	// 502.4, 514.3: no player receives priority during the untap and cleanup steps.
	// TODO(#12): 514.3a: check state-based actions during cleanup, and give priority if any are performed.
	if s == StepUntap || s == StepCleanup {
		g.endStep()
		g.beginStep(s + 1)
		return
	}
	g.giveActivePlayerPriority() // 117.3a
}

// turnBasedActions performs the turn-based actions of the step as it begins (703.4).
func (g *Game) turnBasedActions(s Step) {
	switch s {
	case StepUntap:
		g.players[g.active].turnBegan = g.turn // the active player's most recent turn is now this one (302.6)
		g.untap(g.active)                      // 502.3
	case StepDraw:
		g.draw(g.active) // 504.1
	case StepDeclareAttackers:
		if g.canDeclareAttackers() {
			g.combat.declaring = []PlayerID{g.active} // 508.1
		}
	case StepDeclareBlockers:
		g.combat.declaring = g.blockingPlayers() // 509.1, 802.4
	case StepCombatDamage:
		g.dealCombatDamage() // 510.1, 510.2
	case StepCleanup:
		for _, id := range g.battlefield {
			g.objects[id].damage = 0 // 514.2
		}
	case StepUpkeep, StepPrecombatMain, StepBeginningOfCombat, StepEndOfCombat, StepPostcombatMain, StepEnd:
		// none the engine performs
	}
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

// retainPriority gives priority back to the player who has it after they act (117.3c), which breaks the succession of passes (117.4).
// State-based actions are checked first (704.3); if the player left the game, priority passes to the next player in turn order who's still in it (800.4a).
func (g *Game) retainPriority() {
	g.passes = 0
	g.checkStateBasedActions()
	if g.over {
		return
	}
	if g.players[g.priority].lost {
		g.priority = g.nextInGame(g.priority)
	}
}

// draw moves the top card of the player's library to their hand (121.1).
func (g *Game) draw(p PlayerID) {
	pl := &g.players[p]
	if len(pl.library) == 0 {
		pl.drewFromEmpty = true
		return
	}
	top := pl.library[len(pl.library)-1]
	g.removeObject(top)
	g.putCard(g.objects[top].card, zoneHand, p)
}

// endStep runs what happens as a step ends: unspent mana empties from every pool (500.5), and creatures leave combat as the end of combat step ends (511.3).
func (g *Game) endStep() {
	for p := range g.players {
		g.players[p].emptyPool()
	}
	if g.step == StepEndOfCombat {
		g.combat = combat{}
	}
}

// playerCount returns the number of players the game started with, as the PlayerID one past the last player's.
func (g *Game) playerCount() PlayerID { return PlayerID(len(g.players)) }

// untap untaps the permanents player p controls (502.3).
func (g *Game) untap(p PlayerID) {
	for _, id := range g.permanentsControlledBy(p) {
		g.objects[id].tapped = false
	}
}

// nextInGame returns the player after p in turn order who hasn't left the game.
func (g *Game) nextInGame(p PlayerID) PlayerID {
	for range g.players {
		p = (p + 1) % g.playerCount()
		if !g.players[p].lost {
			return p
		}
	}
	return p
}

// checkInGame returns why player p can't act: the game is over (104.1), or they have left it (800.4).
func (g *Game) checkInGame(p PlayerID) error {
	if g.over {
		return ErrGameOver
	}
	if g.players[p].lost {
		return ErrLeftGame
	}
	return nil
}

// hasPriority reports whether player p has priority.
func (g *Game) hasPriority(p PlayerID) bool {
	q, ok := g.PriorityPlayer()
	return ok && q == p
}

// canActAtSorcerySpeed reports whether it is a main phase of the player's turn and the stack is empty (117.1a, 305.1, 307.1).
func (g *Game) canActAtSorcerySpeed(p PlayerID) bool {
	return p == g.active && g.step.isMain() && len(g.stack) == 0
}

type player struct {
	library   []ObjectID // the top of the library is the last element
	hand      []ObjectID
	graveyard []ObjectID // the top of the graveyard is the last element
	// commandZone holds the objects the player owns in the command zone (408.1).
	commandZone []ObjectID

	landsPlayed int // lands played this turn
	pool        Mana
	life        int
	poison      int // poison counters (122.1f)
	// commanderDamage is the combat damage dealt to the player over the course of the game by each commander that dealt them any (903.10a).
	commanderDamage []commanderDamage
	turnBegan       int // the turn number of their most recent turn; 0 before their first turn (302.6)

	drewFromEmpty bool // attempted to draw from an empty library since the last state-based action check
	lost          bool // lost the game, so has left it (800.4)
}

// controlledSinceTurnBegan reports whether the player has controlled the permanent continuously since their most recent turn began (302.6).
// A permanent set up as there since before the game began counts as controlled since before any turn began.
func (pl *player) controlledSinceTurnBegan(perm *object) bool {
	return perm.enteredTurn == 0 || perm.enteredTurn < pl.turnBegan
}

// commanderDamageFrom returns the combat damage the commander has dealt the player over the course of the game (903.10a).
func (pl *player) commanderDamageFrom(c CardID) int {
	for _, d := range pl.commanderDamage {
		if d.commander == c {
			return d.amount
		}
	}
	return 0
}

// addCommanderDamage records combat damage the commander dealt the player (903.10a).
func (pl *player) addCommanderDamage(c CardID, amount int) {
	for i := range pl.commanderDamage {
		if pl.commanderDamage[i].commander == c {
			pl.commanderDamage[i].amount += amount
			return
		}
	}
	pl.commanderDamage = append(pl.commanderDamage, commanderDamage{commander: c, amount: amount})
}

func (pl *player) emptyPool() { pl.pool = Mana{} }

// commanderDamage is the combat damage a commander has dealt a player over the course of the game (903.10a).
type commanderDamage struct {
	commander CardID
	amount    int
}
