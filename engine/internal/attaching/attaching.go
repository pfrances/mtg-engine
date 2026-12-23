// Package attaching attaches Auras and Equipment to permanents (301.5, 303.4, 701.3), which protection from them forbids (702.16c-d), says which of them are attached illegally (704.5m-n) and has them become unattached (701.3d), a bestowed Aura then ceasing to be bestowed (702.103).
// It keeps nothing: what a permanent is attached to is its object's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package attaching

import (
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// attachedReading is what reading what a permanent is attached to asks (303.4b).
type attachedReading interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	AttachedTo(id model.ObjectID) model.ObjectID
}

// attachable is what telling whether an object can be attached to a permanent asks (701.3a).
type attachable interface {
	IsPermanent(id model.ObjectID) bool
	CharacteristicsIn(id model.ObjectID, st layers.ObjectState) layers.Characteristics
	Characteristics(id model.ObjectID) layers.Characteristics
	// Matcher is the game as the object sees it for the player who controls it, reading the object in the state (614.12).
	Matcher(source model.ObjectID, st layers.ObjectState) layers.Matcher
}

// attachableAsIs is what telling whether an object, as it is, can be attached to a permanent asks.
type attachableAsIs interface {
	attachable
	State(id model.ObjectID) layers.ObjectState
	Controller(id model.ObjectID) model.PlayerID
}

// attachedWriting is how what a permanent is attached to changes, which the layers read.
type attachedWriting interface {
	BeginSimultaneous()
	EndSimultaneous()
	LayersChanged()
	SetAttachedTo(id, to model.ObjectID)
}

// taking is how a permanent takes what it is attached to (701.3c).
type taking interface {
	attachedWriting
	Tick() cardtext.Timestamp // a new timestamp (613.7e)
	SetTimestamp(id model.ObjectID, at cardtext.Timestamp)
}

// attaching is what attaching asks (701.3a-c).
type attaching interface {
	attachedReading
	attachableAsIs
	taking
}

// bestowReading is what telling whether an object is bestowed asks (702.103b).
type bestowReading interface {
	AlternativeCost(id model.ObjectID) model.AlternativeCostKind // the one its cast record says was paid
	State(id model.ObjectID) layers.ObjectState
}

// unattaching is what becoming unattached asks (701.3d, 702.103f).
type unattaching interface {
	bestowReading
	attachedWriting
	EndBestow(id model.ObjectID) // the effect that made it an Aura ends
}

// hostsLeaving is what unattaching from the hosts that left asks (701.3d).
type hostsLeaving interface {
	unattaching
	AttachedTo(id model.ObjectID) model.ObjectID
	Battlefield() []model.ObjectID // in the order the permanents entered it
}

// illegality is what finding the permanents attached illegally asks (704.5m, 704.5n).
type illegality interface {
	attachedReading
	attachableAsIs
	bestowReading
	Battlefield() []model.ObjectID
	Characteristics(id model.ObjectID) layers.Characteristics
}

// enteringAttached is what settling what an entering Aura enchants asks (303.4f-g).
type enteringAttached interface {
	attachable
	Before() *replacement.Before // the battlefield as it was before the event (614.4)
	Choose(c choosing.Choice) []choosing.Option
	Zone(id model.ObjectID) model.Zone
	Move(m objects.ZoneChange) model.LeftZone
}

// AttachedTo returns the object the permanent is attached to (303.4b), 0 for one attached to nothing and for an ID that isn't a permanent's, as the engine's Game.AttachedTo does.
func AttachedTo(g attachedReading, id model.ObjectID) model.ObjectID {
	if !g.IsPermanent(id) {
		return 0
	}
	return g.AttachedTo(id)
}

// CanBeAttached reports whether the object, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows (702.5a, 303.4j),
// unless it is also a creature (303.4d); an Equipment to a creature, unless it is also one (301.5, 301.5c); neither to itself (303.4d, 301.5c),
// nor to a permanent with protection from it (702.16c-d).
// Anything else can't be attached (701.3b). It reads the object in whatever zone it is, so that an Aura about to enter the battlefield attached is checked as it is there.
// "You" in an enchant ability is the controller of the Aura as the layers make it (109.5, 613.1b): a permanent's is that of layer 2, as a control effect changes it.
// A player as what an Aura enchants (303.4b) and reconfigure (702.151) are not supported: no card of the catalog needs them.
func CanBeAttached(g attachableAsIs, id, to model.ObjectID) bool {
	return canBeAttachedIn(g, id, g.State(id), g.Controller(id), to)
}

// canBeAttachedIn reports whether the object, in the state, could be attached to the permanent, as [CanBeAttached] does, if player you controlled it: an Aura about to enter
// the battlefield is read as it would exist there (614.12), under the control of the player who would control it, which no effect has changed yet.
func canBeAttachedIn(g attachable, id model.ObjectID, st layers.ObjectState, you model.PlayerID, to model.ObjectID) bool {
	if id == to || !g.IsPermanent(to) {
		return false
	}
	c := g.CharacteristicsIn(id, st)
	st.Controller = you
	host := g.Characteristics(to)
	return CanBeAttachedAs(g.Matcher(id, st), id, &c, &host, to)
}

// CanBeAttachedAs reports whether the attachment id, which is as c and whose view v is, can be attached to the permanent to, which is as host: the one decision (701.3a),
// whichever the state the attachment and the permanent are read in, the game's or the table of the layers'.
func CanBeAttachedAs(v layers.Matcher, id model.ObjectID, c, host *layers.Characteristics, to model.ObjectID) bool {
	if c.Types.Has(model.CardTypeCreature) {
		return false // 303.4d, 301.5c
	}
	switch {
	case layers.IsAura(*c):
		if !v.Matches(c.Enchant, to) {
			return false
		}
	case c.Subtypes.Has(model.SubtypeEquipment):
		if !host.Types.Has(model.CardTypeCreature) {
			return false // 301.5
		}
	default:
		return false
	}
	return !host.ProtectedFrom(id, v) // 702.16c-d
}

// IllegalAttachments returns the permanents on the battlefield attached illegally ([CanBeAttached]) or, for an Aura, to nothing:
// the Auras that state-based actions put into their owners' graveyards (704.5m, 303.4c-d), and the others, which become unattached (704.5n, 301.5c),
// as a bestowed Aura does, which ceases to be bestowed then (702.103f).
func IllegalAttachments(g illegality) (graveyard, unattached []model.ObjectID) {
	for _, id := range g.Battlefield() {
		host := g.AttachedTo(id)
		aura := layers.IsAura(g.Characteristics(id))
		if host == 0 && !aura || host != 0 && CanBeAttached(g, id, host) {
			continue
		}
		if aura && !Bestowed(g, id) {
			graveyard = append(graveyard, id)
		} else {
			unattached = append(unattached, id)
		}
	}
	return graveyard, unattached
}

// Attach attaches the Aura or Equipment to the permanent (701.3a), and reports whether it moved: it doesn't if it can't be attached to it (701.3b, [CanBeAttached]),
// nor if it is already attached to it, the effect then doing nothing (701.3b). Attached to a new object, it receives a new timestamp (701.3c, 613.7e).
func Attach(g attaching, id, to model.ObjectID) bool {
	if !g.IsPermanent(id) || g.AttachedTo(id) == to || !CanBeAttached(g, id, to) {
		return false
	}
	take(g, id, to)
	return true
}

// EnterAttached has the permanent that entered the battlefield be attached to what [AsItEnters] settled before it did (303.4b, 303.4f, 608.3c), whatever
// entered with it: an Aura that can't enchant it any longer is then for the state-based actions to put into the graveyard (704.5m).
func EnterAttached(g taking, id, to model.ObjectID) { take(g, id, to) }

// take has the permanent be attached to the other, with a new timestamp (701.3c, 613.7e).
func take(g taking, id, to model.ObjectID) {
	g.BeginSimultaneous() // the change and what it has the layers read are one event
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	g.SetAttachedTo(id, to)
	g.SetTimestamp(id, g.Tick())
}

// AsItEnters settles what the object about to enter the battlefield enters attached to, which for an Aura is what it will enchant (303.4b): what the move says,
// as the target of an Aura spell resolving, or else what the player putting it there chooses among what it could enchant on the battlefield as it was before the event,
// without targeting it (303.4f): not a permanent entering with it, which the rulings of Open the Vaults (2020-08-07) say. It reports whether it enters: an Aura with nothing
// it can enchant stays where it is, or, from the stack, is put into its owner's graveyard instead, which left then says (303.4g, 303.4i). Any other move enters,
// unattached if it can't be attached to what the move says (301.5e, 303.4h).
// This is a rule of the zone change, not a replacement effect (614.1): the move runs it once the replacements have settled where the object goes and under
// whose control, so that no choice is made for a move a replacement sends elsewhere. The Aura is read as it would exist on the battlefield (614.12):
// a bestowed spell that ceased to be bestowed as it resolves enters as the creature it then is (702.103e).
// An Aura token is not created (303.4g).
func AsItEnters(g enteringAttached, m *objects.ZoneChange) (left model.LeftZone, enters bool) {
	if m.Enters.Zone != model.ZoneBattlefield {
		return model.LeftZone{}, true
	}
	if !layers.IsAura(g.CharacteristicsIn(m.ID, m.Enters)) {
		if m.AttachTo != 0 && !canBeAttachedIn(g, m.ID, m.Enters, m.Enters.Controller, m.AttachTo) {
			m.AttachTo = 0
		}
		return model.LeftZone{}, true
	}
	if m.AttachTo == 0 {
		var can []model.ObjectID
		for _, to := range g.Before().Battlefield { // 303.4f: not what enters with it; canBeAttachedIn leaves out what has left
			if canBeAttachedIn(g, m.ID, m.Enters, m.Enters.Controller, to) {
				can = append(can, to)
			}
		}
		if len(can) > 0 {
			chose := choosing.Choice{Player: m.Enters.Controller, Object: m.ID, Purpose: model.Purpose{Action: model.ActionAttach}, Options: choosing.ObjectOptions(can), Least: 1, Most: 1}
			m.AttachTo = g.Choose(chose)[0].Object
		}
	}
	if m.AttachTo != 0 && canBeAttachedIn(g, m.ID, m.Enters, m.Enters.Controller, m.AttachTo) {
		return model.LeftZone{}, true
	}
	if g.Zone(m.ID) == model.ZoneStack {
		return g.Move(objects.ZoneChange{ID: m.ID, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}), false
	}
	return model.LeftZone{}, false
}

// Unattach has the permanent become unattached (701.3d); a bestowed Aura ceases to be bestowed as it does, and the effect that made it an Aura ends (702.103f).
func Unattach(g unattaching, id model.ObjectID) {
	if Bestowed(g, id) {
		g.EndBestow(id)
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	defer g.LayersChanged()
	g.SetAttachedTo(id, 0)
}

// UnattachFrom has what is attached to one of the hosts, which have left the battlefield in the batch of events that just closed, become unattached (701.3d):
// a bestowed Aura ceases to be bestowed (702.103f), and another Aura is then attached to nothing (704.5m). It happens as the event ends, once its triggered abilities
// are found: one looking back sees what the Aura enchanted as the permanent left (603.10a), and an Aura that leaves in the same event leaves as the Aura it was.
func UnattachFrom(g hostsLeaving, hosts []model.ObjectID) {
	for _, id := range g.Battlefield() {
		if slices.Contains(hosts, g.AttachedTo(id)) {
			Unattach(g, id)
		}
	}
}

// Bestowed reports whether the spell or permanent is bestowed (702.103b): its cast record says its bestow cost was paid, which the permanent keeps
// (400.7d), and its state still has the effect that made it an Aura, until it ceases to be bestowed (702.103e-f).
func Bestowed(g bestowReading, id model.ObjectID) bool {
	return g.AlternativeCost(id) == model.AlternativeCostKindBestow && g.State(id).Becomes != nil
}
