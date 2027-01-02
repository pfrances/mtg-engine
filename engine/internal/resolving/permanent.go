package resolving

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it (attaching.Attach), bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
// It returns whether the spell resolved.
func (r *Resolving) resolveAura(w *world.State, g Asks, id model.ObjectID) bool {
	if _, _, legal := r.legalTargets(w, g, id, g.TargetingIn(w.Characteristics(id)), g.ResolvingSight(id)); !legal {
		if g.Bestowed(id) {
			m := asPermanent(w, id)
			m.Enters.Becomes = nil // 702.103e: it ceases to be bestowed, and resolves as a creature spell
			g.Move(m)
			return true
		}
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
		return false
	}
	m := asPermanent(w, id)
	m.AttachTo = model.RecipientObject(w.Objects.Object(id).Cast().Targets[0][0].Object)
	if w.Characteristics(id).EnchantPlayer != nil {
		m.AttachTo = model.RecipientPlayer(w.Objects.Object(id).Cast().Targets[0][0].Player)
	}
	g.Move(m)
	return true
}

// asPermanent returns the move of the permanent spell resolving onto the battlefield (608.3a): it enters in the state it has on the stack, under its
// controller's control, in the form it was cast in (719.3b) and still what its cast made it (400.7a), with who cast it and the costs paid to cast it (400.7d), the life paid for its Phyrexian mana symbols included.
// The rest of its cast isn't the permanent's: its X is 0 (107.3m), and it has no modes, targets, or replacement effects that came with the spell.
func asPermanent(w *world.State, id model.ObjectID) objects.ZoneChange {
	st, cast := w.Objects.Object(id).ObjectState, w.Objects.Object(id).Cast()
	st.Zone = model.ZoneBattlefield
	return objects.ZoneChange{ID: id, Enters: st, Cast: objects.CastRecord{CastBy: cast.CastBy, AlternativeCost: cast.AlternativeCost, OptionalPaid: cast.OptionalPaid, Paid: cast.Paid, LifeSymbols: cast.LifeSymbols}}
}
