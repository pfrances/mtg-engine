package engine

import (
	"fmt"
	"strconv"
	"testing"
)

// TestPlayersDoAsTheGameDid checks #277: each method of the players does what the method of the game it replaces does, on each state of the corpus.
// It goes with the old methods.
func TestPlayersDoAsTheGameDid(t *testing.T) {
	t.Parallel()

	mutators := []struct {
		name string
		call func(c playerCalls, g *Game, p PlayerID) string
	}{
		{name: "gainLife", call: func(c playerCalls, g *Game, p PlayerID) string {
			return fmt.Sprint(c.gainLife(g, p, -1), c.gainLife(g, p, 0), c.gainLife(g, p, 3), g.players[p].life)
		}},
		{name: "loseLife", call: func(c playerCalls, g *Game, p PlayerID) string {
			return fmt.Sprint(c.loseLife(g, p, -1), c.loseLife(g, p, 0), c.loseLife(g, p, 3), g.players[p].life)
		}},
		{name: "payableLife", call: func(c playerCalls, g *Game, p PlayerID) string { return strconv.Itoa(c.payableLife(g, p)) }},
		{name: "addCounters", call: func(c playerCalls, g *Game, p PlayerID) string {
			c.addCounters(g, p, CounterKindPoison, 1)
			c.addCounters(g, p, CounterKindPoison, 1) // added to the one before, not in its place
			return strconv.Itoa(g.players[p].counters.Of(CounterKindPoison))
		}},
	}
	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, readPlayers(oldPlayers), readPlayers(newPlayers)); diff != "" {
				t.Errorf("%s: what the players tell mismatch (-old +new):\n%s", s.name, diff)
			}
			for _, m := range mutators {
				if diff := mustCompare(t, s, eachPlayer(oldPlayers, m.name, m.call), eachPlayer(newPlayers, m.name, m.call)); diff != "" {
					t.Errorf("%s: %s mismatch (-old +new):\n%s", s.name, m.name, diff)
				}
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

// readPlayers reads all the methods tell of the players, of every ID a player has and of the two next to them, a line for each call.
func readPlayers(c playerCalls) func(g *Game) any {
	return func(g *Game) any {
		var read []string
		tell := func(call string, result any) { read = append(read, fmt.Sprintf("%s = %v", call, result)) }
		tell("count()", c.count(g))
		tell("inGameCount()", c.inGameCount(g))
		tell("inAPNAPOrder()", c.inAPNAPOrder(g))
		for p := PlayerID(-1); p <= PlayerID(len(g.players)); p++ {
			tell(fmt.Sprintf("isPlayer(%d)", p), c.isPlayer(g, p))
			tell(fmt.Sprintf("inGame(%d)", p), c.inGame(g, p))
			tell(fmt.Sprintf("seatAfter(%d)", p), c.seatAfter(g, p))
			tell(fmt.Sprintf("nextInGame(%d)", p), c.nextInGame(g, p))
			tell(fmt.Sprintf("apnapRank(%d)", p), c.apnapRank(g, p))
			for q := p + 1; q <= PlayerID(len(g.players)); q++ {
				tell(fmt.Sprintf("apnap(%d, %d)", q, p), c.apnap(g, []PlayerID{q, p}))
			}
		}
		return read
	}
}

// eachPlayer makes the call of the name for each player still in the game, a line for each.
func eachPlayer(c playerCalls, name string, call func(playerCalls, *Game, PlayerID) string) func(g *Game) any {
	return func(g *Game) any {
		var results []string
		for p := range PlayerID(len(g.players)) {
			if !g.players[p].left {
				results = append(results, fmt.Sprintf("%s(%d) = %s", name, p, call(c, g, p)))
			}
		}
		return results
	}
}
