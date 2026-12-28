package resolving

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// permanentSpellMoving is what putting a permanent spell onto the battlefield asks (608.3a, 400.7).
type permanentSpellMoving interface {
	State(id model.ObjectID) layers.ObjectState
	Cast(id model.ObjectID) objects.CastRecord
	Move(m objects.ZoneChange) model.LeftZone
}

// auraSpellResolving is what resolving an Aura spell asks (608.3b-c, 702.103e).
type auraSpellResolving interface {
	permanentSpellMoving
	targetsRechecking
	Characteristics(id model.ObjectID) layers.Characteristics
	SightOf(id model.ObjectID) Sight
	Bestowed(id model.ObjectID) bool
	TargetingIn(c layers.Characteristics) objects.OnStack
}

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it (attaching.Attach), bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
func (r *Resolving) resolveAura(g auraSpellResolving, id model.ObjectID) {
	if _, _, legal := r.legalTargets(g, id, g.TargetingIn(g.Characteristics(id)), g.SightOf(id)); !legal {
		if g.Bestowed(id) {
			m := r.asPermanent(g, id)
			m.Enters.Becomes = nil // 702.103e: it ceases to be bestowed, and resolves as a creature spell
			g.Move(m)
			return
		}
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
		return
	}
	m := r.asPermanent(g, id)
	m.AttachTo = g.Cast(id).Targets[0][0].Object
	g.Move(m)
}

// asPermanent returns the move of the permanent spell resolving onto the battlefield (608.3a): it enters in the state it has on the stack, under its
// controller's control, in the form it was cast in (719.3b) and still what its cast made it (400.7a), with the costs paid to cast it (400.7d), the life paid for its Phyrexian mana symbols included.
// The rest of its cast isn't the permanent's: its X is 0 (107.3m), and it has no modes, targets, or replacement effects that came with the spell.
func (*Resolving) asPermanent(g permanentSpellMoving, id model.ObjectID) objects.ZoneChange {
	st, cast := g.State(id), g.Cast(id)
	st.Zone = model.ZoneBattlefield
	return objects.ZoneChange{ID: id, Enters: st, Cast: objects.CastRecord{AlternativeCost: cast.AlternativeCost, OptionalPaid: cast.OptionalPaid, Paid: cast.Paid, LifeSymbols: cast.LifeSymbols}}
}
