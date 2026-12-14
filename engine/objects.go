package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// objectTable holds what is in the game and where (400.1): every card, every object the game has had, and the list of the objects in each zone.
// An object in a zone is in the list of that zone, and in no other ([objectTable.zoneList]); one that has ceased to exist, or a token being created ([zoneNone]), is in none.
// Only its methods put an object in a list or take one out, and change the zone of an object that is in one.
type objectTable struct {
	// cards holds every card in the game, indexed by ID; index 0 is no card, so that no object, not even object 0, is of a card that is in the game.
	cards []card
	// byID holds every object the game has had, indexed by ID; index 0 is no object.
	byID []object
	// battlefield lists the permanents, of every player, in the order they entered the battlefield (403.1), which is the order of their IDs, as each enters as a new object (400.7).
	// It lists no phased-out permanent (702.26b): phasedOut does, in the order they phased out.
	battlefield []ObjectID
	phasedOut   []ObjectID
	stack       []ObjectID // the spells and abilities on the stack (405.1); the top of the stack is the last element
	exile       []ObjectID // in the order the cards were exiled
	// byOwner holds, for each player, the lists of the zones the game keeps by owner ([listedByOwner]), of the objects they own.
	byOwner []ownedZones
	// lastKnownFree is where the next objects to cease to exist keep their last known information ([objectTable.keepLastKnown]): slots of a block no object points to yet,
	// which only this table hands out, so a copy of the table starts with none of them.
	lastKnownFree []layers.Characteristics
}

// newObjectTable returns the table of a game of n players that has no card yet.
func newObjectTable(n int) objectTable {
	none := &cardtext.Entry{}
	return objectTable{cards: []card{{entry: none}}, byID: []object{{Entry: none}}, byOwner: make([]ownedZones, n)}
}

// copyInto returns a copy of the table, in the memory of the one given where it is large enough.
// The copy shares no list with either table, nor the last known information slots of this one: it keeps those of the one given, which no object of either table points to.
func (t *objectTable) copyInto(into objectTable) objectTable {
	c := *t
	c.cards = refill(into.cards, t.cards)
	c.byID = refill(into.byID, t.byID)
	c.battlefield = refill(into.battlefield, t.battlefield)
	c.phasedOut = refill(into.phasedOut, t.phasedOut)
	c.stack = refill(into.stack, t.stack)
	c.exile = refill(into.exile, t.exile)
	c.byOwner = slices.Grow(into.byOwner[:0], len(t.byOwner))[:len(t.byOwner)]
	for p, own := range t.byOwner {
		was := &c.byOwner[p]
		own.library = refill(was.library, own.library)
		own.hand = refill(was.hand, own.hand)
		own.graveyard = refill(was.graveyard, own.graveyard)
		own.commandZone = refill(was.commandZone, own.commandZone)
		*was = own
	}
	c.lastKnownFree = into.lastKnownFree
	return c
}

// addCard adds the card to the table and returns its ID; it is in no zone until an object of it is put into one.
func (t *objectTable) addCard(c card) CardID {
	t.cards = append(t.cards, c)
	return CardID(len(t.cards) - 1)
}

// add adds the new object to the table, on top of the list of its zone, and returns its ID. A token being created is in no zone ([zoneNone]), so in no list.
func (t *objectTable) add(o object) ObjectID {
	o.Entry, o.IsAbility = t.cards[o.card].entry, o.ability != nil
	t.byID = append(t.byID, o)
	id := ObjectID(len(t.byID) - 1)
	if list := t.zoneList(o.Zone, t.owner(id)); list != nil {
		*list = append(*list, id)
	}
	return id
}

// remove takes the object out of the list of its zone, so that it has ceased to exist (400.7): it stays in the table as it last was.
func (t *objectTable) remove(id ObjectID) {
	o := &t.byID[id]
	if list := t.zoneList(o.Zone, t.owner(id)); list != nil {
		*list = slices.DeleteFunc(*list, func(b ObjectID) bool { return b == id })
	}
	o.Gone = true
}

// putOnBottom moves the card just put on top of its owner's library to the bottom of it (401.4).
func (t *objectTable) putOnBottom(id ObjectID) {
	library := t.zoneList(zoneLibrary, t.owner(id))
	copy((*library)[1:], (*library)[:len(*library)-1])
	(*library)[0] = id
}

// phaseOut moves the permanents, in that order, from the list of the battlefield to that of the phased-out permanents, whose zone is [zonePhasedOut] (702.26b).
func (t *objectTable) phaseOut(ids []ObjectID) {
	t.battlefield = slices.DeleteFunc(t.battlefield, func(id ObjectID) bool { return slices.Contains(ids, id) })
	for _, id := range ids {
		t.byID[id].Zone = zonePhasedOut
		t.phasedOut = append(t.phasedOut, id)
	}
}

// phaseIn moves the phased-out permanents back to the battlefield, each to its place in the order the permanents entered it, which phasing isn't (702.26d).
func (t *objectTable) phaseIn(ids []ObjectID) {
	t.phasedOut = slices.DeleteFunc(t.phasedOut, func(id ObjectID) bool { return slices.Contains(ids, id) })
	for _, id := range ids {
		t.byID[id].Zone = zoneBattlefield
		at, _ := slices.BinarySearch(t.battlefield, id) // the order the permanents entered the battlefield in is that of their IDs, as each enters as a new object
		t.battlefield = slices.Insert(t.battlefield, at, id)
	}
}

// inZone reports whether the object exists in the zone; for a zone each player has their own of (400.1), in player p's.
func (t *objectTable) inZone(id ObjectID, z zone, p PlayerID) bool {
	if !t.exists(id) || t.byID[id].Zone != z {
		return false
	}
	return z.IsShared() || t.owner(id) == p
}

// permanent returns the permanent with the ID, or nil if no object with that ID is on the battlefield.
func (t *objectTable) permanent(id ObjectID) *object {
	if !t.exists(id) || t.byID[id].Zone != zoneBattlefield {
		return nil
	}
	return &t.byID[id]
}

// isPhasedOut reports whether the object is a phased-out permanent (702.26b).
func (t *objectTable) isPhasedOut(id ObjectID) bool {
	return t.exists(id) && t.byID[id].Zone == zonePhasedOut
}

// exists reports whether an object with the ID exists, that is is in a zone.
func (t *objectTable) exists(id ObjectID) bool { return t.known(id) && !t.byID[id].Gone }

// known reports whether an object has had the ID, whether it still exists or has ceased to (608.2h).
func (t *objectTable) known(id ObjectID) bool { return id > 0 && int(id) < len(t.byID) }

// objectIn returns the object as a card sees it, with those characteristics, in the state it is, or would be, in: its zone, its controller, and its form,
// the face that's up of a double-faced card (712.6b-e). Its mana value is calculated as c.mv says: the back face of a nonmodal one has that of its front face (202.3b), a copy of it 0.
func (t *objectTable) objectIn(id ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	o := &t.byID[id]
	obj := model.Object{
		Name: c.Name, ManaCost: c.Cost, Supertypes: c.Supertypes, Types: c.Types, Subtypes: c.Subtypes,
		Keywords: c.Keywords, Restrictions: c.Restrictions, Power: c.Power, Toughness: c.Toughness, ColorIndicator: c.ColorIndicator,
		ID: id, Kind: t.kind(id), Token: t.cards[o.card].token, Zone: seenZone(st.Zone),
		Owner: t.owner(id), Controller: st.Controller, Counters: o.Counters, Tapped: o.tapped, X: o.x, Warped: o.warped,
		AlternativeCost: o.alternativeCost, AttachedTo: o.AttachedTo, Form: st.Form, Commander: t.cards[o.card].commander,
	}
	switch c.MV {
	case layers.MVFront:
		obj.Transformed, obj.FrontCost = true, t.cards[o.card].entry.ManaCost
	case layers.MVZero:
		obj.Transformed = true // with no mana cost to calculate it from
	case layers.MVOwn:
	}
	return obj
}

// indicates reports whether the filter matches the object as a card sees it, with those characteristics, in the state ([objectTable.objectIn]).
func (t *objectTable) indicates(filter func(v model.View, o model.Object) bool, v model.View, id ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return filter(v, t.objectIn(id, c, st))
}

// kind returns what the object is (109.1), or last was.
func (t *objectTable) kind(id ObjectID) model.ObjectKind {
	switch o := &t.byID[id]; {
	case o.ability != nil:
		return model.ObjectKindAbility
	case o.Zone == zoneBattlefield:
		return model.ObjectKindPermanent
	case o.Zone == zoneStack:
		return model.ObjectKindSpell
	default:
		return model.ObjectKindCard
	}
}

// onTopOfLibrary reports whether the card is the top card of its owner's library: the only one a player may play from it, as "the top of your library" says (Bolas's Citadel).
func (t *objectTable) onTopOfLibrary(id ObjectID) bool {
	lib := t.byOwner[t.owner(id)].library
	return len(lib) > 0 && lib[len(lib)-1] == id
}

// owner returns the player who owns the object (108.3).
// An ability on the stack isn't a card, so nobody owns it (108.3): owner returns its controller, the player its rules text calls "you" (109.5).
// Rules that treat an ability differently, such as a player leaving the game (800.4a), check [objectTable.isAbility] rather than its owner.
func (t *objectTable) owner(id ObjectID) PlayerID {
	o := &t.byID[id]
	if o.ability != nil {
		return o.Controller // raw on purpose: an ability is never on the battlefield, so no layer changes its controller
	}
	return t.cards[o.card].owner
}

// isAbility reports whether the object is an ability on the stack (113.1c) rather than a card.
func (t *objectTable) isAbility(id ObjectID) bool { return t.byID[id].ability != nil }

// isCommander reports whether the object is its owner's commander (903.3).
func (t *objectTable) isCommander(id ObjectID) bool { return t.cards[t.byID[id].card].commander }

// cardTriggers returns the zones the triggered abilities of the object's card function in (113.6), and the kinds of events they can trigger on.
func (t *objectTable) cardTriggers(id ObjectID) (model.ZoneSet, model.EventKinds) {
	c := &t.cards[t.byID[id].card]
	return c.triggerZones, c.triggerKinds
}

// setTriggered gives the ability on the stack what it was triggered by (603.3) and its value of X (107.3m).
func (t *objectTable) setTriggered(id ObjectID, triggering *model.Triggering, x int) {
	o := &t.byID[id]
	o.triggering, o.x = triggering, x
}

// setCounters has the object have n counters of the kind (122.1), none for n at 0 or less.
func (t *objectTable) setCounters(id ObjectID, kind CounterKind, n int) {
	o := &t.byID[id]
	o.Counters = o.Counters.With(kind, n)
}

// stampCounters has the object's counters of the keyword kind receive the timestamp (613.7c).
func (t *objectTable) stampCounters(id ObjectID, kind CounterKind, at cardtext.Timestamp) {
	o := &t.byID[id]
	o.KeywordStamps = stamped(o.KeywordStamps, layers.CounterStamp{Kind: kind, At: at})
}

// unstampCounters takes from the object the timestamp of its counters of the kind, of which none is left.
func (t *objectTable) unstampCounters(id ObjectID, kind CounterKind) {
	o := &t.byID[id]
	o.KeywordStamps = unstamped(o.KeywordStamps, kind)
}

// markDamage marks n more damage on the permanent (120.3e).
func (t *objectTable) markDamage(id ObjectID, n int) { t.permanent(id).damage += n }

// setAttachedTo has the permanent attached to the object, or to nothing for 0.
func (t *objectTable) setAttachedTo(id, to ObjectID) { t.byID[id].AttachedTo = to }

// endBestow ends the effect that made the bestowed Aura an Aura (702.103e-f).
func (t *objectTable) endBestow(id ObjectID) { t.byID[id].Becomes = nil }

// setPhased notes how the permanent phased out (702.26a, 702.26g), or that it has phased in for the zero value.
func (t *objectTable) setPhased(id ObjectID, s phasedOutStatus) { t.byID[id].phased = s }

// setForm has the permanent have the face or form up (701.27a).
func (t *objectTable) setForm(id ObjectID, form model.Form) { t.byID[id].Form = form }

// countTransformation notes that the permanent has transformed once more (701.27g).
func (t *objectTable) countTransformation(id ObjectID) { t.byID[id].turnedOver++ }

// setEnteredTurn notes the turn since which the permanent has been under its controller's control (302.6).
func (t *objectTable) setEnteredTurn(id ObjectID, turn int) { t.byID[id].enteredTurn = turn }

// markDeathtouched marks the permanent as dealt damage by a source with deathtouch (702.2b).
func (t *objectTable) markDeathtouched(id ObjectID) { t.byID[id].deathtouched = true }

// setController notes the player the object's last known information gives as its controller (608.2h).
func (t *objectTable) setController(id ObjectID, p PlayerID) { t.byID[id].Controller = p }

// setTapped taps or untaps the permanent (701.26a).
func (t *objectTable) setTapped(id ObjectID, tapped bool) { t.byID[id].tapped = tapped }

// keepLastKnownOf keeps the characteristics as the object's last known information (608.2h).
func (t *objectTable) keepLastKnownOf(id ObjectID, c layers.Characteristics) {
	t.byID[id].LastKnown = t.keepLastKnown(c)
}

// isToken reports whether the object is a token (111.1).
func (t *objectTable) isToken(id ObjectID) bool { return t.cards[t.byID[id].card].token }

// isCopy reports whether the object is a copy of a card (707.12).
func (t *objectTable) isCopy(id ObjectID) bool { return t.cards[t.byID[id].card].copy }

// markToken notes that the card is a token's (111.1).
func (t *objectTable) markToken(c CardID) { t.cards[c].token = true }

// markCopy notes that the card is a copy of a card (707.12).
func (t *objectTable) markCopy(c CardID) { t.cards[c].copy = true }

// becomeToken has the object, a copy of a card, be a token (608.3f).
func (t *objectTable) becomeToken(id ObjectID) {
	c := &t.cards[t.byID[id].card]
	c.copy, c.token = false, true
}

// zoneList returns the list of the objects in the zone, the top one last; for a zone the game keeps by owner (see [listedByOwner]), the owner's.
func (t *objectTable) zoneList(z zone, owner PlayerID) *[]ObjectID {
	own := &t.byOwner[owner]
	switch z {
	case zoneLibrary:
		return &own.library
	case zoneHand:
		return &own.hand
	case zoneGraveyard:
		return &own.graveyard
	case zoneCommand:
		return &own.commandZone
	case zoneBattlefield:
		return &t.battlefield
	case zoneStack:
		return &t.stack
	case zoneExile:
		return &t.exile
	case zonePhasedOut:
		return &t.phasedOut
	default:
		return nil
	}
}

// topOf returns the top n cards of player p's library, the top one first, or all of them if there are fewer.
func (t *objectTable) topOf(p PlayerID, n int) []ObjectID {
	library := t.byOwner[p].library
	n = min(max(n, 0), len(library))
	top := slices.Clone(library[len(library)-n:])
	slices.Reverse(top)
	return top
}

// arrangeTop puts the cards of player p's library that are among ids on top of it, in that order, the first one on top, without moving them from their zone:
// the player puts back what they looked at (401.4). A card that isn't in the library anymore is left out.
func (t *objectTable) arrangeTop(p PlayerID, ids []ObjectID) {
	library := &t.byOwner[p].library
	kept := slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !slices.Contains(*library, id) })
	*library = slices.DeleteFunc(*library, func(id ObjectID) bool { return slices.Contains(kept, id) })
	for _, id := range slices.Backward(kept) {
		*library = append(*library, id)
	}
}

// stackEmpty reports whether no spell or ability is on the stack (405).
func (t *objectTable) stackEmpty() bool { return len(t.stack) == 0 }

// removeDamage removes the damage marked on every permanent, the phased-out ones included (514.2).
func (t *objectTable) removeDamage() {
	for _, permanents := range [...][]ObjectID{t.battlefield, t.phasedOut} {
		for _, id := range permanents {
			t.byID[id].damage = 0
		}
	}
}

// phaseInAfterLeft has the permanents phased out under the control of player left, who has left the game, phase in during the untap step of player next,
// which is the next one after left's turn would have begun (702.26n).
func (t *objectTable) phaseInAfterLeft(left, next PlayerID) {
	for _, id := range t.phasedOut {
		if o := &t.byID[id]; o.phased.inUntapStepOf == left {
			o.phased.inUntapStepOf = next
		}
	}
}

// enteredATurnEarlier has each permanent of player p's that entered at the turn count as having entered at the one before it (302.6).
func (t *objectTable) enteredATurnEarlier(turn int, p PlayerID, controller func(ObjectID) PlayerID) {
	for id := ObjectID(1); int(id) < len(t.byID); id++ { // object 0 is none
		if o := &t.byID[id]; o.Zone == zoneBattlefield && o.enteredTurn == turn && controller(id) == p {
			o.enteredTurn = turn - 1
		}
	}
}

// lastKnownBlock is how many objects' last known information a game allocates room for at once: objects cease to exist at every zone change.
const lastKnownBlock = 64

// keepLastKnown returns where the characteristics are kept as the last known information of an object that ceases to exist, which nothing changes afterwards.
func (t *objectTable) keepLastKnown(c layers.Characteristics) *layers.Characteristics {
	if len(t.lastKnownFree) == 0 {
		t.lastKnownFree = make([]layers.Characteristics, lastKnownBlock)
	}
	kept := &t.lastKnownFree[0]
	*kept = c
	t.lastKnownFree = t.lastKnownFree[1:]
	return kept
}

// forgetThoseThatStayed drops the last known information [Game.knowTogether] kept of those of the objects that didn't leave their zones after all: an Aura put onto
// the battlefield with nothing it can enchant stays where it is (303.4g), the object it was, which the effects that apply to it go on changing.
// It holds for objects outside the battlefield, the only ones that can stay today: of a permanent, [Game.knowAs] has also written the controller the layers gave it
// to the raw field, which this doesn't put back, so that a permanent whose zone change a replacement skips (614.6) would keep it once the effect that gave it ends.
func (t *objectTable) forgetThoseThatStayed(ids []ObjectID) {
	for _, id := range ids {
		if o := &t.byID[id]; !o.Gone {
			o.LastKnown = nil
		}
	}
}

// ownedZones are the lists of the zones the game keeps for a player, of the objects they own ([listedByOwner]).
type ownedZones struct {
	library   []ObjectID // the top of the library is the last element
	hand      []ObjectID
	graveyard []ObjectID // the top of the graveyard is the last element
	// commandZone holds the objects the player owns in the command zone, which all players share (400.1): the game keeps it by owner.
	commandZone []ObjectID
}

// listedByOwner reports whether the game keeps a list of the zone for each player, of the objects they own, which [objectTable.zoneList] returns:
// the zones each player has their own of (400.1), and the command zone, which all players share but which the game keeps by owner.
// The phased-out permanents are one list for all players ([zonePhasedOut]).
func listedByOwner(z zone) bool { return z != zonePhasedOut && (!z.IsShared() || z == zoneCommand) }
