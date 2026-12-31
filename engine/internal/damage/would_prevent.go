package damage

import (
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// WouldPrevent returns what the prevention effects would prevent of the damage, were it dealt now: all of it, or what is left of the shields around its recipient (615.7).
// It counts no effect that prevents part of the damage and is no shield, and none that would change the damage or deal it to something else. It uses up no shield.
func WouldPrevent(w *world.State, g replacement.Asks, d model.ProposedDamage) (all bool, shields int) {
	if cantBePrevented(w) {
		return false, 0 // 615.12
	}
	for _, x := range replacement.For(w, d) {
		if !x.Replacement.Applies(g.ViewEntering(x.Source, x.You, nil), d) {
			continue
		}
		switch left := w.ShieldLeft(x.From); {
		case left > 0:
			shields += left
		case x.Replacement.PreventsAll: // 615.1
			return true, 0
		}
	}
	return false, shields
}
