package engine

import (
	"testing"
)

// TestPlayersDoAsTheGameDid checks that each method of the players does what the method of the game it replaces does, on each state of the corpus.
// It goes with the old methods.
func TestPlayersDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	for _, s := range corpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			requireSame(t, s, readPlayers(oldPlayers), readPlayers(newPlayers))
			for _, call := range []func(playerCalls, *Game, PlayerID) any{
				func(c playerCalls, g *Game, p PlayerID) any {
					return []int{c.gainLife(g, p, -1), c.gainLife(g, p, 0), c.gainLife(g, p, 3), g.players[p].life}
				},
				func(c playerCalls, g *Game, p PlayerID) any {
					return []int{c.loseLife(g, p, -1), c.loseLife(g, p, 0), c.loseLife(g, p, 3), g.players[p].life}
				},
				func(c playerCalls, g *Game, p PlayerID) any { return c.payableLife(g, p) },
				func(c playerCalls, g *Game, p PlayerID) any {
					c.addCounters(g, p, CounterKindPoison, 1)
					c.addCounters(g, p, CounterKindPoison, 1) // added to the one before, not in its place
					return g.players[p].counters.Of(CounterKindPoison)
				},
			} {
				requireSame(t, s, eachPlayer(oldPlayers, call), eachPlayer(newPlayers, call))
			}
		})
	}
}

// playerCalls are the players' methods, old or new, as a call of a game.
type playerCalls struct {
	count                 func(g *Game) PlayerID
	isPlayer, inGame      func(g *Game, p PlayerID) bool
	inGameCount           func(g *Game) int
	seatAfter, nextInGame func(g *Game, p PlayerID) PlayerID
	inAPNAPOrder          func(g *Game) []PlayerID
	apnap                 func(g *Game, among []PlayerID) []PlayerID
	apnapRank             func(g *Game, p PlayerID) int
	gainLife, loseLife    func(g *Game, p PlayerID, n int) int
	payableLife           func(g *Game, p PlayerID) int
	addCounters           func(g *Game, p PlayerID, kind CounterKind, n int)
}

var oldPlayers = playerCalls{ //nolint:gochecknoglobals // a read-only table of the test
	count:        (*Game).playerCount,
	isPlayer:     (*Game).isPlayer,
	inGame:       (*Game).inGame,
	inGameCount:  (*Game).playersInGame,
	seatAfter:    (*Game).seatAfter,
	nextInGame:   (*Game).nextInGame,
	inAPNAPOrder: (*Game).inAPNAPOrder,
	apnap:        (*Game).apnap,
	apnapRank:    (*Game).apnapRank,
	gainLife:     (*Game).gainLife,
	loseLife:     (*Game).loseLife,
	payableLife:  (*Game).payableLife,
	addCounters:  (*Game).addPlayerCounters,
}

var newPlayers = playerCalls{ //nolint:gochecknoglobals // a read-only table of the test
	count:        func(g *Game) PlayerID { return g.players.count() },
	isPlayer:     func(g *Game, p PlayerID) bool { return g.players.isPlayer(p) },
	inGame:       func(g *Game, p PlayerID) bool { return g.players.inGame(p) },
	inGameCount:  func(g *Game) int { return g.players.inGameCount() },
	seatAfter:    func(g *Game, p PlayerID) PlayerID { return g.players.seatAfter(p) },
	nextInGame:   func(g *Game, p PlayerID) PlayerID { return g.players.nextInGame(p) },
	inAPNAPOrder: func(g *Game) []PlayerID { return g.players.inAPNAPOrder(g.active) },
	apnap:        func(g *Game, among []PlayerID) []PlayerID { return g.players.apnap(g.active, among) },
	apnapRank:    func(g *Game, p PlayerID) int { return g.players.apnapRank(g.active, p) },
	gainLife:     func(g *Game, p PlayerID, n int) int { return g.players.gainLife((*playersPort)(g), p, n) },
	loseLife:     func(g *Game, p PlayerID, n int) int { return g.players.loseLife((*playersPort)(g), p, n) },
	payableLife:  func(g *Game, p PlayerID) int { return g.players.payableLife((*playersPort)(g), p) },
	addCounters:  func(g *Game, p PlayerID, kind CounterKind, n int) { g.players.addCounters(p, kind, n) },
}

// readPlayers reads all the methods tell of the players, of every ID a player has and of the two next to them.
func readPlayers(c playerCalls) func(g *Game) any {
	return func(g *Game) any {
		read := []any{c.count(g), c.inGameCount(g), c.inAPNAPOrder(g)}
		for p := PlayerID(-1); p <= PlayerID(len(g.players)); p++ {
			read = append(read, p, c.isPlayer(g, p), c.inGame(g, p), c.seatAfter(g, p), c.nextInGame(g, p), c.apnapRank(g, p))
			for q := p + 1; q <= PlayerID(len(g.players)); q++ {
				read = append(read, c.apnap(g, []PlayerID{q, p}))
			}
		}
		return read
	}
}

// eachPlayer makes the call for each player still in the game, and returns what each returned.
func eachPlayer(c playerCalls, call func(playerCalls, *Game, PlayerID) any) func(g *Game) any {
	return func(g *Game) any {
		var results []any
		for p := range PlayerID(len(g.players)) {
			if !g.players[p].left {
				results = append(results, call(c, g, p))
			}
		}
		return results
	}
}
