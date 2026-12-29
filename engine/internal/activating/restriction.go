package activating

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// restrictionReading is what checking the restrictions on the use of an activated ability asks (602.5b, 602.5d, 606.3).
type restrictionReading interface {
	CanActAtSorcerySpeed(p model.PlayerID) bool
	LoyaltyActivatedTurn(id model.ObjectID) int
	ActivatedIn(id model.ObjectID, k cardtext.AbilityKey, turn int) bool
	Number() int
	View(source model.ObjectID, you model.PlayerID) model.View
}

// Restriction returns [ErrCantActivateNow] if a restriction on the use of the ability of the object forbids player p to activate it now (602.5b): a sorcery-speed ability,
// only in a main phase of their turn with the stack empty (602.5d), a loyalty ability too only if none of that permanent's loyalty abilities has been activated
// this turn (606.3), an ability with a condition only while it holds, and one activated once each turn only if it hasn't been.
// k is the instance of the ability (602.5c).
func Restriction(g restrictionReading, p model.PlayerID, id model.ObjectID, a *cardtext.ActivatedDef, k cardtext.AbilityKey) error {
	switch {
	case (a.SorcerySpeed || a.Loyalty) && !g.CanActAtSorcerySpeed(p):
		return ErrCantActivateNow
	case a.Loyalty && g.LoyaltyActivatedTurn(id) == g.Number():
		return ErrCantActivateNow
	case a.OncePerTurn && g.ActivatedIn(id, k, g.Number()):
		return ErrCantActivateNow
	case a.Condition != nil && !a.Condition(g.View(id, p)):
		return ErrCantActivateNow
	}
	return nil
}
