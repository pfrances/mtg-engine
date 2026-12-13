package engine

import (
	"slices"

	"mtg-engine/model"
)

// players are the game's players, by ID (102.1): their seats in turn order, who is still in the game (800.4), their life (119) and their counters (122.1).
type players []player

// playersGame is what the players ask the game: the rules in force about a player's life (119.7, 119.8).
type playersGame interface {
	cantGainLife(p PlayerID) bool
	cantLoseLife(p PlayerID) bool
}

// count returns the number of players the game started with, as the PlayerID one past the last player's.
func (ps players) count() PlayerID { return PlayerID(len(ps)) }

// isPlayer reports whether a player has the ID.
func (ps players) isPlayer(p PlayerID) bool { return p >= 0 && p < ps.count() }

// inGame reports whether player p is one, still in the game: they haven't left it (800.4).
func (ps players) inGame(p PlayerID) bool { return ps.isPlayer(p) && !ps[p].left }

// inGameCount returns the number of players still in the game.
func (ps players) inGameCount() int {
	n := 0
	for _, pl := range ps {
		if !pl.left {
			n++
		}
	}
	return n
}

// seatAfter returns the player after p in turn order, whether or not they have left the game.
func (ps players) seatAfter(p PlayerID) PlayerID { return (p + 1) % ps.count() }

// nextInGame returns the player after p in turn order who hasn't left the game.
func (ps players) nextInGame(p PlayerID) PlayerID {
	for range ps {
		p = ps.seatAfter(p)
		if ps.inGame(p) {
			return p
		}
	}
	return p
}

// inAPNAPOrder returns the players still in the game in APNAP order (101.4), from the active player.
func (ps players) inAPNAPOrder(active PlayerID) []PlayerID {
	order := make([]PlayerID, 0, len(ps))
	for i := range ps.count() {
		if p := (active + i) % ps.count(); ps.inGame(p) {
			order = append(order, p)
		}
	}
	return order
}

// apnap returns the players, those among them still in the game, in APNAP order (101.4): the active player first, then the others in turn order.
func (ps players) apnap(active PlayerID, among []PlayerID) []PlayerID {
	return slices.DeleteFunc(ps.inAPNAPOrder(active), func(p PlayerID) bool { return !slices.Contains(among, p) })
}

// apnapRank returns the place of player p in APNAP order (101.4), the active player's 0: the earlier the player chooses.
func (ps players) apnapRank(active, p PlayerID) int {
	return int((p - active + ps.count()) % ps.count())
}

// gainLife has the player gain n life (119.3), and returns the life they gained: none if a rule in force says they can't gain life (119.7), which no replacement effect sees (614.17c). Every gain of life goes through it.
func (ps players) gainLife(g playersGame, p PlayerID, n int) int {
	if n <= 0 || g.cantGainLife(p) {
		return 0
	}
	ps[p].life += n
	return n
}

// loseLife has the player lose n life (119.3), and returns the life they lost: none if a rule in force says they can't lose life (119.8). Every loss of life goes through it.
func (ps players) loseLife(g playersGame, p PlayerID, n int) int {
	if n <= 0 || g.cantLoseLife(p) {
		return 0
	}
	ps[p].life -= n
	return n
}

// payableLife returns the most life the player can pay (119.4): their life total, or none if they can't lose life, as paying life is losing it (119.8);
// 0 life can always be paid (118.3b).
func (ps players) payableLife(g playersGame, p PlayerID) int {
	if g.cantLoseLife(p) {
		return 0
	}
	return ps[p].life
}

// addCounters gives the player n counters of the kind, the last step of giving them (122.6), as [Game.addCounters] is for an object's.
func (ps players) addCounters(p PlayerID, kind CounterKind, n int) {
	pl := &ps[p]
	pl.counters = pl.counters.With(kind, pl.counters.Of(kind)+n)
}

type player struct {
	landsPlayed int // lands played this turn
	pool        Mana
	life        int
	counters    model.Counters
	// commanderDamage is the combat damage dealt to the player over the course of the game by each commander that dealt them any (903.10a).
	commanderDamage []commanderDamage
	turnBegan       int // the turn number of their most recent turn; 0 before their first turn, and in a game begun at a start ([NewGameAt]) before their first turn after it (302.6)

	drewFromEmpty bool // attempted to draw from an empty library since the last state-based action check
	left          bool // has left the game (800.4), as a player does who loses it (104.3)
}

// controlledSinceTurnBegan reports whether the player has controlled the permanent continuously since their most recent turn began (302.6).
// A permanent set up as there since before the game began, or that a start ([NewGameAt]) says isn't summoning sick, counts as controlled since before any turn began.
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
