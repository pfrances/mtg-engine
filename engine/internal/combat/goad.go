package combat

import (
	"slices"

	"mtg-engine/model"
)

// goadsObeyed returns how many of goad's requirements the attack on the recipient obeys for the attacking creature (701.15b, 508.1d): for each player who goaded it,
// that it attacks, and that it attacks a player other than them, which attacking a planeswalker doesn't obey, as a planeswalker isn't a player.
// A player's goads count once, however many there are (701.15c, 701.15d).
func (in *combatRules) goadsObeyed(attacker model.Object, attacked model.Recipient) int {
	var room [8]model.PlayerID
	goaders := room[:0]
	n := 0
	for i := range in.goads {
		r := &in.goads[i]
		by := r.View.You()
		if slices.Contains(goaders, by) || !r.Covers(attacker) {
			continue
		}
		goaders = append(goaders, by)
		n++
		if p, ok := attacked.Player(); ok && p != by {
			n++
		}
	}
	return n
}
