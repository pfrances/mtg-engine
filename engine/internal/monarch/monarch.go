// Package monarch keeps which player is the monarch (726), a designation a player has: none until an effect says so (726.1), and one player at a time (726.3).
// It asks the game for each thing that is another's, through the interfaces it declares.
package monarch

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// crowning is what making a player the monarch asks.
type crowning interface {
	InGame(p model.PlayerID) bool
	Tick() cardtext.Timestamp // when the player becomes it, for what lasts until an opponent does (610.3)
	LayersChanged()           // what says "if you're the monarch" is computed again
	BeginSimultaneous()       // the batch the change is one of, whose close settles the game
	EndSimultaneous()
}

// succeeding is what passing the monarch on as they leave the game asks.
type succeeding interface {
	crowning
	Active() model.PlayerID // whose turn it is, who may have left (800.4j)
	NextInGame(p model.PlayerID) model.PlayerID
}

// writer is what writing the monarch for the fingerprint asks.
type writer interface {
	Num(n int)
	Flag(v bool)
}

// Monarch is the player who is the monarch, if there is one.
type Monarch struct {
	player model.PlayerID
	held   bool // whether there is a monarch: PlayerID 0 is a player
	// since is when player became the monarch and otherSince when anyone else last did, 0 for never: enough to tell, of any player, when an opponent last did.
	since, otherSince cardtext.Timestamp
}

// Holder returns the monarch; ok is false while there is none (726.1).
func (m *Monarch) Holder() (p model.PlayerID, ok bool) { return m.player, m.held }

// Become makes the player the monarch, so the player who was is no longer (726.3).
// A player who is the monarch already doesn't become it again, and one who has left the game doesn't become it (800.4a).
func (m *Monarch) Become(g crowning, p model.PlayerID) {
	if !g.InGame(p) || m.held && m.player == p {
		return
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	m.player, m.held = p, true
	m.otherSince, m.since = m.since, g.Tick() // the one who was until now is another player
	g.LayersChanged()
}

// OpponentBecameSince reports whether an opponent of p has become the monarch after at (610.3).
func (m *Monarch) OpponentBecameSince(p model.PlayerID, at cardtext.Timestamp) bool {
	last := m.since
	if m.player == p {
		last = m.otherSince
	}
	return last > at
}

// Pass is called as players leave the game, once all those who do at once have: if the monarch is one of them, the active player becomes the monarch,
// or the next player in turn order if the active player has left too (726.4). With no player left in the game, there is no monarch.
func (m *Monarch) Pass(g succeeding) {
	if !m.held || g.InGame(m.player) {
		return
	}
	next := g.Active()
	if !g.InGame(next) {
		next = g.NextInGame(next)
	}
	m.held = false
	m.Become(g, next)
}

// Fingerprint writes who the monarch is, since when, and since when anyone else was.
func (m *Monarch) Fingerprint(w writer) {
	w.Flag(m.held)
	w.Num(int(m.player))
	w.Num(int(m.since))
	w.Num(int(m.otherSince))
}
