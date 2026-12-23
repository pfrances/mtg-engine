package players

import "mtg-engine/model"

// Outcome is how the game ends (104.1): whether it is over and who won it. Its zero value is a game that goes on.
type Outcome struct {
	over   bool
	winner model.PlayerID // meaningful only once over; -1 for a draw
}

// Decide ends the game if one player or none is left in it (104.2a, 104.4a), and reports whether it is over. One that has ended keeps its outcome (104.1).
func (o *Outcome) Decide(ps Players) bool {
	if o.over {
		return true
	}
	switch ps.InGameCount() {
	case 0: // 104.4a: everyone left lost at once
		o.over, o.winner = true, -1
	case 1: // 104.2a
		o.over = true
		for p := range ps.Count() {
			if ps.InGame(p) {
				o.winner = p
			}
		}
	}
	return o.over
}

// Win ends the game with the player as its winner (104.2b), unless it has ended already: a game ends once (104.1).
func (o *Outcome) Win(p model.PlayerID) {
	if !o.over {
		o.over, o.winner = true, p
	}
}

// Draw ends the game as a draw (104.4c), unless it has ended already (104.1).
func (o *Outcome) Draw() {
	if !o.over {
		o.over, o.winner = true, -1
	}
}

// Over reports whether the game has ended (104.1).
func (o *Outcome) Over() bool { return o.over }

// Winner reports the player who won; ok is false while the game goes on and when it ended in a draw.
func (o *Outcome) Winner() (p model.PlayerID, ok bool) {
	if !o.over || o.winner < 0 {
		return 0, false
	}
	return o.winner, true
}

// Fingerprint writes whether the game is over and who won it.
func (o *Outcome) Fingerprint(w fingerprintWriter) {
	w.Flag(o.over)
	w.Num(int(o.winner))
}
