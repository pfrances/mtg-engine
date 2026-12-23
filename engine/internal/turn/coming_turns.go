package turn

import "mtg-engine/model"

// comingTurns is which turns are to come: those of the turn order (102.3) and the extra turns effects have added (500.7).
type comingTurns struct {
	seat  model.PlayerID   // whose turn was the last one that came from the turn order, not from an effect: the order resumes after theirs
	extra []model.PlayerID // who is to take each extra turn, the next one last (500.7)
}

// add gives player p an extra turn, directly after the current one, so before those given earlier (500.7).
func (c *comingTurns) add(p model.PlayerID) { c.extra = append(c.extra, p) }

// take takes off the turns up to the next one that begins, and returns its player, with the players of those before it that don't begin, as they have left the game (800.4k), in the order
// those turns would have.
func (c *comingTurns) take(g seats) (next model.PlayerID, lapsed []model.PlayerID) {
	for len(c.extra) > 0 {
		p := c.extra[len(c.extra)-1]
		c.extra = c.extra[:len(c.extra)-1]
		if g.InGame(p) {
			return p, lapsed
		}
		lapsed = append(lapsed, p)
	}
	from := c.seat
	c.seat = g.NextInGame(from)
	// Every seat strictly between the two has left the game, as NextInGame skips those alone.
	for q := g.SeatAfter(from); q != c.seat; q = g.SeatAfter(q) {
		lapsed = append(lapsed, q)
	}
	return c.seat, lapsed
}

// copyInto returns a copy of the turns to come, in the memory of the one given if it is large enough.
func (c *comingTurns) copyInto(into comingTurns) comingTurns {
	copied := *c
	copied.extra = refill(into.extra, c.extra)
	return copied
}

// refill returns a copy of the slice, in the one given if it is large enough.
func refill[T any](into, from []T) []T { return append(into[:0], from...) }

func (c *comingTurns) fingerprint(w fingerprintWriter) {
	w.Num(int(c.seat))
	w.Num(len(c.extra))
	for _, p := range c.extra {
		w.Num(int(p))
	}
}
