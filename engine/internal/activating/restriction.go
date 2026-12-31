package activating

import (
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Restriction returns [ErrCantActivateNow] if a restriction on the use of the ability of the object forbids player p to activate it now (602.5b): a sorcery-speed ability,
// only in a main phase of their turn with the stack empty (602.5d), a loyalty ability too only if none of that permanent's loyalty abilities has been activated
// this turn (606.3), an ability with a condition only while it holds, and one activated once each turn only if it hasn't been.
// k is the instance of the ability (602.5c).
func Restriction(w *world.State, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef, k cardtext.AbilityKey) error {
	switch {
	case (a.SorcerySpeed || a.Loyalty) && !w.CanActAtSorcerySpeed(p):
		return ErrCantActivateNow
	case a.Loyalty && w.Objects.Object(id).LoyaltyActivatedTurn() == w.Turn.Number():
		return ErrCantActivateNow
	case a.OncePerTurn && w.Objects.UsedIn(id, k, w.Turn.Number()):
		return ErrCantActivateNow
	case a.Condition != nil && !a.Condition(w.View(id, p)):
		return ErrCantActivateNow
	}
	return nil
}
