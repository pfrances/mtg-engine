// Package attaching attaches Auras and Equipment to permanents and Auras to players (301.5, 303.4, 701.3), which protection from them forbids (702.16c-d), says which of them are attached illegally (704.5m-n) and has them become unattached (701.3d), a bestowed Aura then ceasing to be bestowed (702.103).
// It keeps nothing: what a permanent is attached to is its object's.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks]: a function that takes none asks no other mechanic to act,
// and one that takes an [eventbatch.Closing] only records what it does.
package attaching

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what attaching asks of the others: the batch its changes close, a player's choice, the move of an Aura that can't enter, and the view an attachment has.
type Asks interface {
	eventbatch.Closing
	Choose(c choices.Choice) []choices.Option
	Move(m objects.ZoneChange) model.LeftZone
	// ViewToAttach is the game as the object sees it for the player who controls it, reading the object in the state (614.12).
	ViewToAttach(source model.ObjectID, st layers.ObjectState) layers.Matcher
	// ViewOfAttachment is the same view, as it is asked which players the object's enchant ability says (702.5d).
	ViewOfAttachment(source model.ObjectID, st layers.ObjectState) model.View
}

// CanBeAttached reports whether the object, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows (702.5a, 303.4j),
// unless it is also a creature (303.4d); an Equipment to a creature, unless it is also one (301.5, 301.5c); neither to itself (303.4d, 301.5c),
// nor to a permanent with protection from it (702.16c-d).
// Anything else can't be attached (701.3b). It reads the object in whatever zone it is, so that an Aura about to enter the battlefield attached is checked as it is there.
// "You" in an enchant ability is the controller of the Aura as the layers make it (109.5, 613.1b): a permanent's is that of layer 2, as a control effect changes it.
// [AttachToPlayer] asks the same of a player. Reconfigure (702.151) is not supported: no card of the catalog needs it.
func CanBeAttached(w *world.State, g Asks, id, to model.ObjectID) bool {
	return canBeAttachedIn(w, g, id, w.Objects.Object(id).ObjectState, w.Controller(id), to)
}

// canBeAttachedIn reports whether the object, in the state, could be attached to the permanent, as [CanBeAttached] does, if player you controlled it: an Aura about to enter
// the battlefield is read as it would exist there (614.12), under the control of the player who would control it, which no effect has changed yet.
func canBeAttachedIn(w *world.State, g Asks, id model.ObjectID, st layers.ObjectState, you model.PlayerID, to model.ObjectID) bool {
	if id == to || w.Objects.Permanent(to) == nil {
		return false
	}
	c := w.CharacteristicsIn(id, st)
	st.Controller = you
	host := w.Characteristics(to)
	return CanBeAttachedAs(g.ViewToAttach(id, st), id, &c, &host, to)
}

// CanBeAttachedAs reports whether the attachment id, which is as c and whose view v is, can be attached to the permanent to, which is as host: the one decision (701.3a),
// whichever the state the attachment and the permanent are read in, the game's or the table of the layers'.
func CanBeAttachedAs(v layers.Matcher, id model.ObjectID, c, host *layers.Characteristics, to model.ObjectID) bool {
	if c.Types.Has(model.CardTypeCreature) {
		return false // 303.4d, 301.5c
	}
	switch {
	case layers.IsAura(*c):
		if c.Enchant == nil || !v.Matches(c.Enchant, to) { // 702.5d: one that enchants players can't be attached to a permanent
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

// IllegalAttachments returns the permanents on the battlefield attached illegally (to a permanent as [CanBeAttached] says, to a player as [AttachToPlayer] does)
// or, for an Aura, to nothing:
// the Auras that state-based actions put into their owners' graveyards (704.5m, 303.4c-d), and the others, which become unattached (704.5n, 301.5c),
// as a bestowed Aura does, which ceases to be bestowed then (702.103f).
func IllegalAttachments(w *world.State, g Asks) (graveyard, unattached []model.ObjectID) {
	for _, id := range w.Battlefield() {
		to := attachment(w, id)
		aura := layers.IsAura(w.Characteristics(id))
		if to == (model.Recipient{}) && !aura || canBeAttachedToIn(w, g, id, w.Objects.Object(id).ObjectState, w.Controller(id), to) {
			continue
		}
		if aura && !Bestowed(w, id) {
			graveyard = append(graveyard, id)
		} else {
			unattached = append(unattached, id)
		}
	}
	return graveyard, unattached
}

// attachment is what the permanent is attached to; the zero recipient for nothing.
func attachment(w *world.State, id model.ObjectID) model.Recipient {
	o := w.Objects.Object(id)
	if _, ok := o.AttachedPlayer.Player(); ok {
		return o.AttachedPlayer
	}
	return model.RecipientObject(o.AttachedTo)
}

// Attach attaches the Aura or Equipment to the permanent (701.3a), and reports whether it moved: it doesn't if it can't be attached to it (701.3b, [CanBeAttached]),
// nor if it is already attached to it, the effect then doing nothing (701.3b). Attached to a new object, it receives a new timestamp (701.3c, 613.7e).
func Attach(w *world.State, g Asks, id, to model.ObjectID) bool {
	if w.Objects.Permanent(id) == nil || w.Objects.Object(id).AttachedTo == to || !CanBeAttached(w, g, id, to) {
		return false
	}
	take(w, g, id, model.RecipientObject(to))
	return true
}

// AttachToPlayer is [Attach] to a player (303.4b), who the object, as it is, can be attached to (701.3a): an Aura, no creature (303.4d), whose enchant ability
// says them (702.5d, 303.4j), the player being in the game (303.4c) with no protection from it (702.16c).
func AttachToPlayer(w *world.State, g Asks, id model.ObjectID, p model.PlayerID) bool {
	if w.Objects.Permanent(id) == nil || w.Objects.Object(id).AttachedPlayer.Is(p) ||
		!canEnchantPlayerIn(w, g, id, w.Objects.Object(id).ObjectState, w.Controller(id), p) {
		return false
	}
	take(w, g, id, model.RecipientPlayer(p))
	return true
}

// EnterAttached has the permanent that entered the battlefield be attached to what [AsItEnters] settled before it did (303.4b, 303.4f, 608.3c), whatever
// entered with it: an Aura that can't enchant it any longer is then for the state-based actions to put into the graveyard (704.5m).
func EnterAttached(w *world.State, g eventbatch.Closing, id model.ObjectID, to model.Recipient) {
	take(w, g, id, to)
}

// take has the permanent be attached to the permanent or player, with a new timestamp (701.3c, 613.7e).
func take(w *world.State, g eventbatch.Closing, id model.ObjectID, to model.Recipient) {
	w.Batch.Begin() // the change and what it has the layers read are one event
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.SetAttachedTo(id, to)
	w.Objects.SetTimestamp(id, w.Layers.Tick())
}

// AsItEnters settles what the object about to enter the battlefield enters attached to, which for an Aura is what it will enchant (303.4b): what the move says,
// as the target of an Aura spell resolving or an instruction's "attached to", even one of nothing (303.4i), or else what the player putting it there chooses among what it could enchant on the battlefield as it was before the event,
// without targeting it (303.4f): not a permanent entering with it, which the rulings of Open the Vaults (2020-08-07) say. It reports whether it enters: an Aura with nothing
// it can enchant stays where it is, or, from the stack, is put into its owner's graveyard instead, which left then says (303.4g, 303.4i). Any other move enters,
// unattached if it can't be attached to what the move says (301.5e, 303.4h).
// This is a rule of the zone change, not a replacement effect (614.1): the move runs it once the replacements have settled where the object goes and under
// whose control, so that no choice is made for a move a replacement sends elsewhere. The Aura is read as it would exist on the battlefield (614.12):
// a bestowed spell that ceased to be bestowed as it resolves enters as the creature it then is (702.103e).
// An Aura token is not created (303.4g).
func AsItEnters(w *world.State, g Asks, m *objects.ZoneChange) (left model.LeftZone, enters bool) {
	if m.Enters.Zone != model.ZoneBattlefield {
		return model.LeftZone{}, true
	}
	if !layers.IsAura(w.CharacteristicsIn(m.ID, m.Enters)) {
		if !canBeAttachedToIn(w, g, m.ID, m.Enters, m.Enters.Controller, m.AttachTo) {
			m.AttachTo = model.Recipient{}
		}
		return model.LeftZone{}, true
	}
	if m.AttachTo == (model.Recipient{}) && !m.AttachSaid {
		chooseAttachment(w, g, m)
	}
	if canBeAttachedToIn(w, g, m.ID, m.Enters, m.Enters.Controller, m.AttachTo) {
		return model.LeftZone{}, true
	}
	if w.Zone(m.ID) == model.ZoneStack {
		return g.Move(objects.ZoneChange{ID: m.ID, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}), false
	}
	return model.LeftZone{}, false
}

// canBeAttachedToIn reports whether the object, in the state, could be attached to the permanent or player, if player you controlled it.
func canBeAttachedToIn(w *world.State, g Asks, id model.ObjectID, st layers.ObjectState, you model.PlayerID, to model.Recipient) bool {
	if p, ok := to.Player(); ok {
		return canEnchantPlayerIn(w, g, id, st, you, p)
	}
	host, ok := to.Object()
	return ok && canBeAttachedIn(w, g, id, st, you, host)
}

// chooseAttachment has the player putting the Aura onto the battlefield choose what it enchants, among what it could (303.4f).
func chooseAttachment(w *world.State, g Asks, m *objects.ZoneChange) {
	var can []choices.Option
	if w.CharacteristicsIn(m.ID, m.Enters).EnchantPlayer != nil {
		for p := range w.Count() {
			if canEnchantPlayerIn(w, g, m.ID, m.Enters, m.Enters.Controller, p) {
				can = append(can, choices.Option{Kind: choices.OptionKindPlayer, Player: p})
			}
		}
	} else {
		var hosts []model.ObjectID
		for _, to := range replacement.BeforeEvent(w).Battlefield { // 303.4f: as it was before the event (614.4), so not what enters with it; canBeAttachedIn leaves out what has left
			if canBeAttachedIn(w, g, m.ID, m.Enters, m.Enters.Controller, to) {
				hosts = append(hosts, to)
			}
		}
		can = choosing.ObjectOptions(hosts)
	}
	if len(can) == 0 {
		return
	}
	chosen := g.Choose(choices.Choice{Player: m.Enters.Controller, Object: m.ID, Purpose: model.Purpose{Action: model.ActionAttach}, Options: can, Least: 1, Most: 1})[0]
	m.AttachTo = model.RecipientObject(chosen.Object)
	if chosen.Kind == choices.OptionKindPlayer {
		m.AttachTo = model.RecipientPlayer(chosen.Player)
	}
}

// canEnchantPlayerIn reports whether the object, in the state, could be attached to the player, as [AttachToPlayer] says, if player you controlled it,
// as [canBeAttachedIn] is for a permanent.
func canEnchantPlayerIn(w *world.State, g Asks, id model.ObjectID, st layers.ObjectState, you, p model.PlayerID) bool {
	c := w.CharacteristicsIn(id, st)
	st.Controller = you
	return layers.IsAura(c) && c.EnchantPlayer != nil && !c.Types.Has(model.CardTypeCreature) && w.InGame(p) &&
		c.EnchantPlayer.Matches(g.ViewOfAttachment(id, st), p) && !w.Effects.ProtectedFrom(w, p, id)
}

// Unattach has the permanent become unattached (701.3d); a bestowed Aura ceases to be bestowed as it does, and the effect that made it an Aura ends (702.103f).
func Unattach(w *world.State, g eventbatch.Closing, id model.ObjectID) {
	if Bestowed(w, id) {
		w.Objects.EndBestow(id)
	}
	w.Batch.Begin()
	defer w.End(g)
	defer w.Layers.Changed()
	w.Objects.SetAttachedTo(id, model.Recipient{})
}

// UnattachFrom has what is attached to one of the hosts, which have left the battlefield in the batch of events that just closed, become unattached (701.3d):
// a bestowed Aura ceases to be bestowed (702.103f), and another Aura is then attached to nothing (704.5m). It happens as the event ends, once its triggered abilities
// are found: one looking back sees what the Aura enchanted as the permanent left (603.10a), and an Aura that leaves in the same event leaves as the Aura it was.
func UnattachFrom(w *world.State, g eventbatch.Closing, hosts []model.ObjectID) {
	for _, id := range w.Battlefield() {
		if slices.Contains(hosts, w.Objects.Object(id).AttachedTo) {
			Unattach(w, g, id)
		}
	}
}

// Bestowed reports whether the spell or permanent is bestowed (702.103b): its cast record says its bestow cost was paid, which the permanent keeps
// (400.7d), and its state still has the effect that made it an Aura, until it ceases to be bestowed (702.103e-f).
func Bestowed(w *world.State, id model.ObjectID) bool {
	return w.Objects.Object(id).Cast().AlternativeCost == model.AlternativeCostKindBestow && w.Objects.Object(id).Becomes != nil
}
