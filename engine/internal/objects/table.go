// Package objects keeps what is in a game and where (400.1): its cards, every object it has had (109.1), with what each object has besides its characteristics,
// the lists of the objects in each zone, and where the abilities of its cards can trigger (113.6). It applies no rule of its own: what changes an object is the rule of whoever asks the table.
package objects

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Table holds what is in the game and where (400.1): every card, every object the game has had, and the list of the objects in each zone.
// An object in a zone is in the list of that zone, and in no other ([Table.zoneList]); one that has ceased to exist, or a token being created ([ZoneNone]), is in none.
// Only its methods put an object in a list or take one out, and change the zone of an object that is in one.
type Table struct {
	// cards holds every card in the game, indexed by ID; index 0 is no card, so that no object, not even object 0, is of a card that is in the game.
	cards []Card
	// byID holds every object the game has had, indexed by ID; index 0 is no object.
	byID []Object
	// battlefield lists the permanents, of every player, in the order they entered the battlefield (403.1), which is the order of their IDs, as each enters as a new object (400.7).
	// It lists no phased-out permanent (702.26b): phasedOut does, in the order they phased out.
	battlefield []model.ObjectID
	phasedOut   []model.ObjectID
	stack       []model.ObjectID // the spells and abilities on the stack (405.1); the top of the stack is the last element
	exile       []model.ObjectID // in the order the cards were exiled
	// emblems lists the emblems of every player, in the order they were put into the command zone, where their abilities function (114.4). Each is in its owner's list
	// of the command zone too.
	emblems []model.ObjectID
	// byOwner holds, for each player, the lists of the zones the game keeps by owner ([ListedByOwner]), of the objects they own.
	byOwner []ownedZones
	// triggerKinds are the kinds of events a triggered ability of one of the cards that functions in the zone (113.6) can trigger on, by zone, which [Table.noteTriggers] keeps with each card's own;
	// not those an effect grants a permanent or a spell, which the [layers.Summary] of each generation counts.
	triggerKinds [model.ZoneCommand + 1]model.EventKinds
	// lastKnownFree is where the next objects to cease to exist keep their last known information ([Table.keepLastKnown]): slots of a block no object points to yet,
	// which only this table hands out, so a copy of the table starts with none of them.
	lastKnownFree []layers.Characteristics
	stacked       []stackedAbility // [Table.SetSourceAbility]
}

// NewTable returns the table of a game of n players that has no card yet.
func NewTable(n int) Table {
	none := &cardtext.Entry{}
	return Table{cards: []Card{{entry: none}}, byID: []Object{{Entry: none}}, byOwner: make([]ownedZones, n)}
}

// CopyInto returns a copy of the table, in the memory of the one given where it is large enough.
// The copy shares no list with either table, nor the last known information slots of this one: it keeps those of the one given, which no object of either table points to.
func (t *Table) CopyInto(into Table) Table {
	c := *t
	c.cards = refill(into.cards, t.cards)
	c.byID = refill(into.byID, t.byID)
	c.battlefield = refill(into.battlefield, t.battlefield)
	c.phasedOut = refill(into.phasedOut, t.phasedOut)
	c.stack = refill(into.stack, t.stack)
	c.exile = refill(into.exile, t.exile)
	c.emblems = refill(into.emblems, t.emblems)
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

// CommanderObjects returns the objects that exist of the player's commanders' cards (903.3).
func (t *Table) CommanderObjects(p model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	for i := range t.byID {
		o := &t.byID[i]
		if c := &t.cards[o.card]; c.commander && c.owner == p && !o.CeasedToExist {
			ids = append(ids, model.ObjectID(i))
		}
	}
	return ids
}

// Object returns the object of the ID, which the table has had ([Table.Known]).
// It points into the table: it is read, or written by the layers, before an object is added.
func (t *Table) Object(id model.ObjectID) *Object { return &t.byID[id] }

// IDs returns the ID one past that of the last object the table has had.
func (t *Table) IDs() model.ObjectID { return model.ObjectID(len(t.byID)) }

// Card returns the card of the ID, 0 for no card. It points into the table: it is used before a card is added.
func (t *Table) Card(c model.CardID) *Card { return &t.cards[c] }

// Cards returns every card of the game, by ID, index 0 being no card. The slice is the table's, not to be modified.
func (t *Table) Cards() []Card { return t.cards }

// IsCard reports whether the ID is that of a card (108.2), which no token (108.2b), copy of a card or of a spell (707.10, 707.12) or emblem (114.5) is.
func (t *Table) IsCard(c model.CardID) bool {
	if c <= 0 || int(c) >= len(t.cards) {
		return false
	}
	card := &t.cards[c]
	return !card.token && !card.copy && !card.emblem
}

// Commanders returns the commander cards player p owns (903.3).
func (t *Table) Commanders(p model.PlayerID) []model.CardID {
	var commanders []model.CardID
	for c := range t.cards {
		if card := &t.cards[c]; card.IsCommander() && card.Owner() == p {
			commanders = append(commanders, model.CardID(c))
		}
	}
	return commanders
}

// Entry returns the definition of the card of the object.
func (t *Table) Entry(id model.ObjectID) *cardtext.Entry { return t.cards[t.byID[id].card].entry }

// Battlefield returns the permanents in the order they entered the battlefield, without the phased-out ones. The slice, as that of each list below, is the table's:
// only its methods modify it, and the shuffle of a library.
func (t *Table) Battlefield() []model.ObjectID { return t.battlefield }

// BattlefieldAndGraveyards returns a copy of the battlefield followed by the cards of each player's graveyard, and how many of them are permanents.
func (t *Table) BattlefieldAndGraveyards() (ids []model.ObjectID, onBattlefield int) {
	n := len(t.battlefield)
	for p := range t.byOwner {
		n += len(t.byOwner[p].graveyard)
	}
	ids = append(make([]model.ObjectID, 0, n), t.battlefield...)
	for p := range t.byOwner {
		ids = append(ids, t.byOwner[p].graveyard...)
	}
	return ids, len(t.battlefield)
}

// PhasedOut returns the phased-out permanents (702.26b), in the order they phased out.
func (t *Table) PhasedOut() []model.ObjectID { return t.phasedOut }

// Stack returns the spells and abilities on the stack, the top one last (405.2).
func (t *Table) Stack() []model.ObjectID { return t.stack }

// Exiled returns the cards in exile, in the order they were exiled.
func (t *Table) Exiled() []model.ObjectID { return t.exile }

// Emblems returns the emblems, in the order they were put into the command zone.
func (t *Table) Emblems() []model.ObjectID { return t.emblems }

// Library returns the objects in player p's library, the top one last (401.2): its cards, and any token put there, which stays until state-based actions are performed (704.5d).
func (t *Table) Library(p model.PlayerID) []model.ObjectID { return t.byOwner[p].library }

// LibraryCards returns the cards of player p's library, the top one last (401.2): its objects but the tokens, which are no cards (108.2b, 111.6). It is not to be modified.
func (t *Table) LibraryCards(p model.PlayerID) []model.ObjectID {
	library := t.byOwner[p].library
	if !slices.ContainsFunc(library, t.IsToken) {
		return library
	}
	return slices.DeleteFunc(slices.Clone(library), t.IsToken)
}

// Hand returns the cards in player p's hand.
func (t *Table) Hand(p model.PlayerID) []model.ObjectID { return t.byOwner[p].hand }

// Graveyard returns the cards in player p's graveyard, the top one last (404.1).
func (t *Table) Graveyard(p model.PlayerID) []model.ObjectID { return t.byOwner[p].graveyard }

// CommandZone returns the objects player p owns in the command zone.
func (t *Table) CommandZone(p model.PlayerID) []model.ObjectID { return t.byOwner[p].commandZone }

// Listed returns the objects in the zone, the top one last; for a zone the game keeps by owner (see [ListedByOwner]), the owner's.
func (t *Table) Listed(z model.Zone, owner model.PlayerID) []model.ObjectID {
	return *t.zoneList(z, owner)
}

// NewCard adds a card of the definition the player owns, their commander if said (903.3), to the table and returns its ID; it is in no zone until an object of it is put into one.
func (t *Table) NewCard(def *cardtext.Entry, owner model.PlayerID, commander bool) model.CardID {
	c := Card{entry: def, owner: owner, commander: commander}
	for _, f := range def.Faces() { // any face it may have up on the stack or the battlefield (712.6e), or as a form (601.3e), has abilities that may trigger
		t.noteTriggers(&c, f)
	}
	t.cards = append(t.cards, c)
	return model.CardID(len(t.cards) - 1)
}

// Add adds the new object the spec describes to the table, on top of the list of its zone, and returns its ID. The card of one that enters as a copy has the triggered abilities of the face copied too (707.5).
// A token being created is in no zone ([ZoneNone]), so in no list.
func (t *Table) Add(n Spec) model.ObjectID {
	t.byID = append(t.byID, Object{
		ObjectState: n.ObjectState, Entry: t.cards[n.Card].entry, IsAbility: n.Ability != nil, Source: n.Source, Timestamp: n.Timestamp,
		cast: n.Cast, card: n.Card, ability: n.Ability, tapped: n.Tapped, controlledSinceTurn: n.EnteredTurn, sourceTurnedOver: n.SourceTurnedOver,
		enteredTurn: n.EnteredTurn, died: n.Died,
	})
	if n.CopiedFace != nil {
		t.noteTriggers(&t.cards[n.Card], n.CopiedFace)
	}
	id := model.ObjectID(len(t.byID) - 1)
	if n.Was != 0 {
		t.byID[n.Was].became = id
	}
	if list := t.zoneList(n.Zone, t.Owner(id)); list != nil {
		*list = append(*list, id)
	}
	if t.cards[n.Card].emblem {
		t.emblems = append(t.emblems, id)
	}
	return id
}

// Became returns the object id became as it left its zone (400.7); 0 if it has become none.
func (t *Table) Became(id model.ObjectID) model.ObjectID {
	if !t.Known(id) {
		return 0
	}
	return t.byID[id].became
}

// NoteCopy notes the triggered abilities of the face the permanent is becoming a copy of, which its card has from then on (707.4).
func (t *Table) NoteCopy(id model.ObjectID, f *cardtext.Face) {
	t.noteTriggers(&t.cards[t.byID[id].card], f)
}

// NoteGrant notes the triggered abilities an effect has the card in exile gain, which the card has from then on, as far as looking for them goes: a card in exile
// is looked through only for what its card's abilities can trigger on, unlike a permanent or a spell, for which the layers say what may be granted (613.1f).
func (t *Table) NoteGrant(id model.ObjectID, parts *cardtext.Parts) {
	card := &t.cards[t.byID[id].card]
	for _, m := range parts.Mods {
		if g, ok := m.(cardtext.Grant); ok {
			t.noteTrigger(card, g.Def)
		}
	}
}

// noteTriggers notes where the triggered abilities of the face function (113.6), and what they can trigger on, for the card that may have it up, or be a copy of it (707.5).
func (t *Table) noteTriggers(c *Card, f *cardtext.Face) {
	for _, ab := range f.Abilities {
		t.noteTrigger(c, ab.Def)
	}
}

// noteTrigger is [Table.noteTriggers] for one ability, which notes nothing of one that isn't triggered.
func (t *Table) noteTrigger(c *Card, def cardtext.AbilityDef) {
	a, ok := def.(*cardtext.TriggeredDef)
	if !ok {
		return
	}
	zones, kinds := a.Zones, a.Ability.Kinds()
	c.triggerZones |= zones
	c.triggerKinds |= kinds
	for z := range model.Zone(len(t.triggerKinds)) {
		if zones.Has(z) {
			t.triggerKinds[z] |= kinds
		}
	}
}

// Remove takes the object out of the list of its zone, so that it has ceased to exist (400.7): it stays in the table as it last was.
func (t *Table) Remove(id model.ObjectID) {
	o := &t.byID[id]
	if list := t.zoneList(o.Zone, t.Owner(id)); list != nil {
		*list = slices.DeleteFunc(*list, func(b model.ObjectID) bool { return b == id })
	}
	if t.cards[o.card].emblem {
		t.emblems = slices.DeleteFunc(t.emblems, func(b model.ObjectID) bool { return b == id })
	}
	o.CeasedToExist = true
}

// Renew has the object cease to exist and a new one, otherwise as it was, take its place in the list of its zone (400.7), and returns it.
// Unlike an object that changes zones ([Spec.Was]), the old one became none.
func (t *Table) Renew(id model.ObjectID) model.ObjectID {
	o := t.byID[id]
	o.LastKnown = nil
	t.byID = append(t.byID, o)
	renewed := model.ObjectID(len(t.byID) - 1)
	list := t.zoneList(o.Zone, t.Owner(id))
	(*list)[slices.Index(*list, id)] = renewed
	t.byID[id].CeasedToExist = true
	return renewed
}

// PutInLibrary moves the card within its owner's library, so that it has that many cards above it.
func (t *Table) PutInLibrary(id model.ObjectID, cardsAbove int) {
	library := t.zoneList(model.ZoneLibrary, t.Owner(id))
	*library = slices.DeleteFunc(*library, func(card model.ObjectID) bool { return card == id })
	*library = slices.Insert(*library, len(*library)-cardsAbove, id)
}

// PhaseOut moves the permanents, in that order, from the list of the battlefield to that of the phased-out permanents, whose zone is [ZonePhasedOut] (702.26b).
func (t *Table) PhaseOut(ids []model.ObjectID) {
	t.battlefield = slices.DeleteFunc(t.battlefield, func(id model.ObjectID) bool { return slices.Contains(ids, id) })
	for _, id := range ids {
		t.byID[id].Zone = ZonePhasedOut
		t.phasedOut = append(t.phasedOut, id)
	}
}

// PhaseIn moves the phased-out permanents back to the battlefield, each to its place in the order the permanents entered it, which phasing isn't (702.26d).
func (t *Table) PhaseIn(ids []model.ObjectID) {
	t.phasedOut = slices.DeleteFunc(t.phasedOut, func(id model.ObjectID) bool { return slices.Contains(ids, id) })
	for _, id := range ids {
		t.byID[id].Zone = model.ZoneBattlefield
		at, _ := slices.BinarySearch(t.battlefield, id) // the order the permanents entered the battlefield in is that of their IDs, as each enters as a new object
		t.battlefield = slices.Insert(t.battlefield, at, id)
	}
}

// InZone reports whether the object exists in the zone; for a zone each player has their own of (400.1), in player p's.
func (t *Table) InZone(id model.ObjectID, z model.Zone, p model.PlayerID) bool {
	if !t.Exists(id) || t.byID[id].Zone != z {
		return false
	}
	return z.IsShared() || t.Owner(id) == p
}

// Permanent returns the permanent with the ID, or nil if no object with that ID is on the battlefield.
func (t *Table) Permanent(id model.ObjectID) *Object {
	if !t.Exists(id) || t.byID[id].Zone != model.ZoneBattlefield {
		return nil
	}
	return &t.byID[id]
}

// IsPhasedOut reports whether the object is a phased-out permanent (702.26b).
func (t *Table) IsPhasedOut(id model.ObjectID) bool {
	return t.Exists(id) && t.byID[id].Zone == ZonePhasedOut
}

// Exists reports whether an object with the ID exists, that is is in a zone.
func (t *Table) Exists(id model.ObjectID) bool { return t.Known(id) && !t.byID[id].CeasedToExist }

// Known reports whether an object has had the ID, whether it still exists or has ceased to (608.2h).
func (t *Table) Known(id model.ObjectID) bool { return id > 0 && int(id) < len(t.byID) }

// ObjectIn returns the object as a card sees it, with those characteristics, in the state it is, or would be, in: its zone, its controller, and its form,
// the face that's up of a double-faced card (712.6b-e). Its mana value is calculated as c.mv says: the back face of a nonmodal one has that of its front face (202.3b), a copy of it 0.
func (t *Table) ObjectIn(id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) model.Object {
	o := &t.byID[id]
	obj := model.Object{
		Name: c.Name, ManaCost: c.Cost, Supertypes: c.Supertypes, Types: c.Types, Subtypes: c.Subtypes,
		Keywords: c.Keywords, Restrictions: c.Restrictions, Colors: c.Colors, Power: c.Power, Toughness: c.Toughness, ColorIndicator: c.ColorIndicator,
		ID: id, Kind: t.kind(id), Token: t.cards[o.card].token, Zone: SeenZone(st.Zone),
		Owner: t.Owner(id), Controller: st.Controller, Counters: o.CountersIn(st), Tapped: o.tapped, Monstrous: o.monstrous, X: o.cast.X, Warped: o.warped, DiscardedTurn: o.discardedTurn,
		AlternativeCost: o.cast.AlternativeCost, OptionalPaid: o.cast.OptionalPaid, CastBy: o.cast.CastBy, ColorsSpent: o.cast.ColorsSpent, AttachedTo: o.AttachedTo, AttachedPlayer: o.AttachedPlayer, Form: st.Form, Chosen: st.Chosen, Commander: t.cards[o.card].commander,
		CommandZoneCasts: t.cards[o.card].commandZoneCasts,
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

// Indicates reports whether the filter matches the object as a card sees it, with those characteristics, in the state ([Table.ObjectIn]).
func (t *Table) Indicates(filter func(v model.View, o model.Object) bool, v model.View, id model.ObjectID, c *layers.Characteristics, st layers.ObjectState) bool {
	return filter(v, t.ObjectIn(id, c, st))
}

// kind returns what the object is (109.1), or last was.
func (t *Table) kind(id model.ObjectID) model.ObjectKind {
	switch o := &t.byID[id]; {
	case o.ability != nil:
		return model.ObjectKindAbility
	case t.cards[o.card].emblem:
		return model.ObjectKindEmblem
	case o.Zone == model.ZoneBattlefield:
		return model.ObjectKindPermanent
	case o.Zone == model.ZoneStack:
		return model.ObjectKindSpell
	default:
		return model.ObjectKindCard
	}
}

// OnTopOfLibrary reports whether the card is the top card of its owner's library: the only one a player may play from it, as "the top of your library" says (Bolas's Citadel).
func (t *Table) OnTopOfLibrary(id model.ObjectID) bool { return id == t.TopCard(t.Owner(id)) }

// Owner returns the player who owns the object (108.3).
// An ability on the stack isn't a card, so nobody owns it (108.3): Owner returns its controller, the player its rules text calls "you" (109.5).
// Rules that treat an ability differently, such as a player leaving the game (800.4a), check [Table.IsAbility] rather than its owner.
func (t *Table) Owner(id model.ObjectID) model.PlayerID {
	o := &t.byID[id]
	if o.ability != nil {
		return o.Controller // raw on purpose: an ability is never on the battlefield, so no layer changes its controller
	}
	return t.cards[o.card].owner
}

// IsAbility reports whether the object is an ability on the stack (113.1c) rather than a card.
func (t *Table) IsAbility(id model.ObjectID) bool { return t.byID[id].ability != nil }

// IsCommander reports whether the object is its owner's commander (903.3).
func (t *Table) IsCommander(id model.ObjectID) bool { return t.cards[t.byID[id].card].commander }

// CardTriggers returns the zones the triggered abilities of the object's card function in (113.6), and the kinds of events they can trigger on.
func (t *Table) CardTriggers(id model.ObjectID) (model.ZoneSet, model.EventKinds) {
	c := &t.cards[t.byID[id].card]
	return c.triggerZones, c.triggerKinds
}

// TriggerKinds returns the kinds of events a triggered ability of one of the game's cards that functions in the zone (113.6) can trigger on.
func (t *Table) TriggerKinds(z model.Zone) model.EventKinds { return t.triggerKinds[z] }

// SetTriggered gives the ability on the stack what it was triggered by (603.3), when, and its value of X (107.3m).
func (t *Table) SetTriggered(id model.ObjectID, triggering *model.Triggering, at cardtext.Timestamp, x int) {
	o := &t.byID[id]
	o.triggering, o.triggeredAt, o.cast.X = triggering, at, x
}

// SetColorsSpent notes the colors of the mana spent to cast the spell (601.2h).
func (t *Table) SetColorsSpent(id model.ObjectID, c model.Colors) { t.byID[id].cast.ColorsSpent = c }

// SetConvoked notes the creatures that convoked the spell (702.51c).
func (t *Table) SetConvoked(id model.ObjectID, creatures []model.ObjectID) {
	t.byID[id].cast.Convoked = creatures
}

// SetSourceTurnedOver sets the number of transformations the ability on the stack counts its source's from (701.27g).
func (t *Table) SetSourceTurnedOver(id model.ObjectID, n int) { t.byID[id].sourceTurnedOver = n }

// SetChoices notes the modes chosen for the spell or ability on the stack, their targets and what is divided among those (601.2b-d, 603.3c-d).
func (t *Table) SetChoices(id model.ObjectID, modes []int, targets [][]model.Target, division [][]int) {
	o := &t.byID[id]
	o.cast.Modes, o.cast.Targets, o.cast.Division = modes, targets, division
}

// SetTargets changes the targets of the spell or ability on the stack (115.7d).
func (t *Table) SetTargets(id model.ObjectID, targets [][]model.Target) {
	t.byID[id].cast.Targets = targets
}

// SetX notes the value announced for the X of the ability on the stack (107.3a).
func (t *Table) SetX(id model.ObjectID, x int) { t.byID[id].cast.X = x }

// SetPaid notes what was sacrificed, returned, discarded or chosen to pay for the ability on the stack (602.2b).
func (t *Table) SetPaid(id model.ObjectID, paid []model.ObjectID) { t.byID[id].cast.Paid = paid }

// ExertedIn reports whether the permanent was exerted during the turn (701.43a).
func (t *Table) ExertedIn(id model.ObjectID, turn int) bool { return t.byID[id].exertedTurn == turn }

// SetExertedTurn notes the turn the permanent was last exerted (701.43a).
func (t *Table) SetExertedTurn(id model.ObjectID, turn int) {
	t.byID[id].exertedTurn = turn
}

// Monstrous reports whether the permanent is monstrous (701.37b).
func (t *Table) Monstrous(id model.ObjectID) bool { return t.byID[id].monstrous }

// SetMonstrous gives the permanent the monstrous designation (701.37a).
func (t *Table) SetMonstrous(id model.ObjectID) { t.byID[id].monstrous = true }

// SetLoyaltyActivatedTurn notes the turn a loyalty ability of the permanent was last activated (606.3).
func (t *Table) SetLoyaltyActivatedTurn(id model.ObjectID, turn int) {
	t.byID[id].loyaltyActivatedTurn = turn
}

// MarkDiscarded notes the turn in which the card was discarded, on the object the discard made (701.9a).
func (t *Table) MarkDiscarded(id model.ObjectID, turn int) { t.byID[id].discardedTurn = turn }

// MarkWarped marks the card in exile as a warped card (702.185b).
func (t *Table) MarkWarped(id model.ObjectID) { t.byID[id].warped = true }

// SetStayedOutOfCommandZone notes whether the owner of the commander chose to leave it where it is (903.9a).
func (t *Table) SetStayedOutOfCommandZone(id model.ObjectID, stayed bool) {
	t.byID[id].stayedOutOfCommandZone = stayed
}

// SetCommander has the card of the object be its owner's commander (903.3), cast from the command zone that many times (903.8).
func (t *Table) SetCommander(id model.ObjectID, casts int) {
	c := &t.cards[t.byID[id].card]
	c.commander, c.commandZoneCasts = true, casts
}

// CountCommandZoneCast notes that the commander is cast from the command zone once more (903.8).
func (t *Table) CountCommandZoneCast(id model.ObjectID) { t.cards[t.byID[id].card].commandZoneCasts++ }

// CommandZoneCasts returns how many times the card was cast from the command zone as a commander (903.8).
func (t *Table) CommandZoneCasts(id model.ObjectID) int {
	return t.cards[t.byID[id].card].commandZoneCasts
}

// SetTimestamp gives the object a new timestamp (613.7e-g). The effects of its static abilities have it as well, or keep the later one of the effect that granted each,
// in the same relative order (613.7a): see [layers.StaticStamp]. Its caller has opened the bracket of a change of what the layers read.
func (t *Table) SetTimestamp(id model.ObjectID, at cardtext.Timestamp) { t.byID[id].Timestamp = at }

// ForgetFrom takes out of the table the objects from id on, which are in no zone. The game keeps every object it has had, for what it last was (608.2h),
// so only a caller that never reads them again may, as a benchmark that resolves one ability over and over.
func (t *Table) ForgetFrom(id model.ObjectID) { t.byID = t.byID[:id] }

// SetCounters has the object have n counters of the kind (122.1), none for n at 0 or less.
func (t *Table) SetCounters(id model.ObjectID, kind model.CounterKind, n int) {
	o := &t.byID[id]
	o.Counters = o.Counters.With(kind, n)
}

// StampCounters has the object's counters of the keyword kind receive the timestamp (613.7c).
func (t *Table) StampCounters(id model.ObjectID, kind model.CounterKind, at cardtext.Timestamp) {
	o := &t.byID[id]
	o.KeywordStamps = stamped(o.KeywordStamps, layers.CounterStamp{Kind: kind, At: at})
}

// UnstampCounters takes from the object the timestamp of its counters of the kind, of which none is left.
func (t *Table) UnstampCounters(id model.ObjectID, kind model.CounterKind) {
	o := &t.byID[id]
	o.KeywordStamps = unstamped(o.KeywordStamps, kind)
}

// MarkDamage marks n more damage on the permanent (120.3e).
func (t *Table) MarkDamage(id model.ObjectID, n int) { t.Permanent(id).damage += n }

// SetAttachedTo has the permanent attached to the permanent or player, or to nothing for the zero recipient.
func (t *Table) SetAttachedTo(id model.ObjectID, to model.Recipient) {
	o := &t.byID[id]
	o.AttachedTo, _ = to.Object()
	o.AttachedPlayer = model.Recipient{}
	if _, ok := to.Player(); ok {
		o.AttachedPlayer = to
	}
}

// EndBestow ends the effect that made the bestowed Aura an Aura (702.103e-f).
func (t *Table) EndBestow(id model.ObjectID) { t.byID[id].Becomes = nil }

// SetPhased notes how the permanent phased out (702.26a, 702.26g), or that it has phased in for the zero value.
func (t *Table) SetPhased(id model.ObjectID, s PhasedOutStatus) { t.byID[id].phased = s }

// SetForm has the permanent have the face or form up (701.27a).
func (t *Table) SetForm(id model.ObjectID, form model.Form) { t.byID[id].Form = form }

// SetFacing has the card in exile, or the permanent, be face down or face up (110.5, 406.3, 406.3a).
func (t *Table) SetFacing(id model.ObjectID, f layers.Facing) { t.byID[id].Facing = f }

// CountTransformation notes that the permanent has transformed once more (701.27g).
func (t *Table) CountTransformation(id model.ObjectID) { t.byID[id].turnedOver++ }

// SetControlledSinceTurn notes the turn since which the permanent has been under its controller's control (302.6).
func (t *Table) SetControlledSinceTurn(id model.ObjectID, turn int) {
	t.byID[id].controlledSinceTurn = turn
}

// SetEnteredBeforeTheGame notes that the object has been in its zone since before the game began, or before its first turn (103.6a), so that it entered during no turn.
func (t *Table) SetEnteredBeforeTheGame(id model.ObjectID) { t.byID[id].enteredTurn = 0 }

// SetControlledSinceBeforeTheGame notes that the permanent has been under its controller's control since before any turn (103.6a, 302.6).
func (t *Table) SetControlledSinceBeforeTheGame(id model.ObjectID) {
	t.byID[id].controlledSinceTurn = 0
}

// EnteredIn reports whether the object entered its zone during the turn of the number.
func (t *Table) EnteredIn(id model.ObjectID, turn int) bool { return t.byID[id].enteredTurn == turn }

// DiedIn reports whether the object was put into its graveyard from the battlefield during the turn of the number (700.4).
func (t *Table) DiedIn(id model.ObjectID, turn int) bool {
	return t.byID[id].died && t.EnteredIn(id, turn)
}

// ClearDeathtouched forgets that a source with deathtouch has dealt the permanent damage: only damage since a check of state-based actions counts at the next one (704.5h).
func (t *Table) ClearDeathtouched(id model.ObjectID) { t.byID[id].deathtouched = false }

// MarkDeathtouched marks the permanent as dealt damage by a source with deathtouch (702.2b).
func (t *Table) MarkDeathtouched(id model.ObjectID) { t.byID[id].deathtouched = true }

// SetController sets the player no effect gives the object to: as it is about to be exiled, the one who keeps it as it doesn't change to the control of a player who left (800.4b).
func (t *Table) SetController(id model.ObjectID, p model.PlayerID) { t.byID[id].Controller = p }

// SetTapped taps or untaps the permanent (701.26a).
func (t *Table) SetTapped(id model.ObjectID, tapped bool) { t.byID[id].tapped = tapped }

// KeepLastKnownOf keeps the characteristics, the controller and whether it was goaded (701.15b) as the object's last known information (608.2h).
func (t *Table) KeepLastKnownOf(id model.ObjectID, c layers.Characteristics, controller model.PlayerID, goaded bool) {
	o := &t.byID[id]
	o.LastKnown, o.LastKnownController, o.LastKnownGoaded = t.keepLastKnown(c), controller, goaded
}

// IsToken reports whether the object is a token (111.1).
func (t *Table) IsToken(id model.ObjectID) bool { return t.cards[t.byID[id].card].token }

// IsCopy reports whether the object is a copy of a card (707.12) or of a spell (707.10).
func (t *Table) IsCopy(id model.ObjectID) bool { return t.cards[t.byID[id].card].copy }

// IsEmblem reports whether the object is an emblem (114.1).
func (t *Table) IsEmblem(id model.ObjectID) bool { return t.cards[t.byID[id].card].emblem }

// MarkToken notes that the card is a token's (111.1).
func (t *Table) MarkToken(c model.CardID) { t.cards[c].token = true }

// MarkCopy notes that the card is a copy of a card (707.12) or of a spell (707.10).
func (t *Table) MarkCopy(c model.CardID) { t.cards[c].copy = true }

// MarkEmblem notes that the card is an emblem's (114.1).
func (t *Table) MarkEmblem(c model.CardID) { t.cards[c].emblem = true }

// BecomeToken has the object, a copy of a card or of a spell, be a token (608.3f).
func (t *Table) BecomeToken(id model.ObjectID) {
	c := &t.cards[t.byID[id].card]
	c.copy, c.token = false, true
}

// zoneList returns the list of the objects in the zone, the top one last; for a zone the game keeps by owner (see [ListedByOwner]), the owner's.
func (t *Table) zoneList(z model.Zone, owner model.PlayerID) *[]model.ObjectID {
	own := &t.byOwner[owner]
	switch z {
	case model.ZoneLibrary:
		return &own.library
	case model.ZoneHand:
		return &own.hand
	case model.ZoneGraveyard:
		return &own.graveyard
	case model.ZoneCommand:
		return &own.commandZone
	case model.ZoneBattlefield:
		return &t.battlefield
	case model.ZoneStack:
		return &t.stack
	case model.ZoneExile:
		return &t.exile
	case ZonePhasedOut:
		return &t.phasedOut
	default:
		return nil
	}
}

// TopOf returns the top n cards of player p's library, the top one first, or all of them if there are fewer. A token there is none of them (108.2b, 111.6).
func (t *Table) TopOf(p model.PlayerID, n int) []model.ObjectID {
	library := t.byOwner[p].library
	n = min(max(n, 0), len(library))
	top := make([]model.ObjectID, 0, n)
	for i := len(library) - 1; len(top) < n && i >= 0; i-- {
		if !t.IsToken(library[i]) {
			top = append(top, library[i])
		}
	}
	return top
}

// TopCard returns the top card of player p's library, 0 if it has none. A token there is no card (108.2b, 111.6).
func (t *Table) TopCard(p model.PlayerID) model.ObjectID {
	for _, id := range slices.Backward(t.byOwner[p].library) {
		if !t.IsToken(id) {
			return id
		}
	}
	return 0
}

// ArrangeTop puts the cards of player p's library that are among ids on top of it, in that order, the first one on top, without moving them from their zone:
// the player puts back what they looked at (401.4). A card that isn't in the library anymore is left out.
func (t *Table) ArrangeTop(p model.PlayerID, ids []model.ObjectID) {
	library := &t.byOwner[p].library
	kept := slices.DeleteFunc(slices.Clone(ids), func(id model.ObjectID) bool { return !slices.Contains(*library, id) })
	*library = slices.DeleteFunc(*library, func(id model.ObjectID) bool { return slices.Contains(kept, id) })
	for _, id := range slices.Backward(kept) {
		*library = append(*library, id)
	}
}

// StackEmpty reports whether no spell or ability is on the stack (405).
func (t *Table) StackEmpty() bool { return len(t.stack) == 0 }

// RemoveDamage removes the damage marked on every permanent, the phased-out ones included (514.2).
func (t *Table) RemoveDamage() {
	for _, permanents := range [...][]model.ObjectID{t.battlefield, t.phasedOut} {
		for _, id := range permanents {
			t.byID[id].damage = 0
		}
	}
}

// PhaseInAfterLeft has the permanents phased out under the control of player left, who has left the game, phase in during the untap step of player next,
// which is the next one after left's turn would have begun (702.26n).
func (t *Table) PhaseInAfterLeft(left, next model.PlayerID) {
	for _, id := range t.phasedOut {
		if o := &t.byID[id]; o.phased.InUntapStepOf == left {
			o.phased.InUntapStepOf = next
		}
	}
}

// EnteredATurnEarlier has each permanent of player p's that entered at the turn count as having entered at the one before it (302.6).
func (t *Table) EnteredATurnEarlier(turn int, p model.PlayerID, controller func(model.ObjectID) model.PlayerID) {
	for id := model.ObjectID(1); int(id) < len(t.byID); id++ { // object 0 is none
		if o := &t.byID[id]; o.Zone == model.ZoneBattlefield && o.controlledSinceTurn == turn && controller(id) == p {
			o.controlledSinceTurn = turn - 1
		}
	}
}

// lastKnownBlock is how many objects' last known information a game allocates room for at once: objects cease to exist at every zone change.
const lastKnownBlock = 64

// keepLastKnown returns where the characteristics are kept as the last known information of an object that ceases to exist, which nothing changes afterwards.
func (t *Table) keepLastKnown(c layers.Characteristics) *layers.Characteristics {
	if len(t.lastKnownFree) == 0 {
		t.lastKnownFree = make([]layers.Characteristics, lastKnownBlock)
	}
	kept := &t.lastKnownFree[0]
	*kept = c
	t.lastKnownFree = t.lastKnownFree[1:]
	return kept
}

// ForgetThoseThatStayed drops the last known information kept of those of the objects that didn't leave their zones after all: an Aura put onto
// the battlefield with nothing it can enchant stays where it is (303.4g), and a card moved within its library changes no zone (400.7): each is the object it was,
// which the effects that apply to it go on changing.
func (t *Table) ForgetThoseThatStayed(ids []model.ObjectID) {
	for _, id := range ids {
		if o := &t.byID[id]; !o.CeasedToExist {
			o.LastKnown, o.LastKnownController, o.LastKnownGoaded = nil, 0, false
		}
	}
}

// ownedZones are the lists of the zones the game keeps for a player, of the objects they own ([ListedByOwner]).
type ownedZones struct {
	library   []model.ObjectID // the top of the library is the last element
	hand      []model.ObjectID
	graveyard []model.ObjectID // the top of the graveyard is the last element
	// commandZone holds the objects the player owns in the command zone, which all players share (400.1): the game keeps it by owner.
	commandZone []model.ObjectID
}

// ListedByOwner reports whether the game keeps a list of the zone for each player, of the objects they own, which [Table.Listed] returns:
// the zones each player has their own of (400.1), and the command zone, which all players share but which the game keeps by owner.
// The phased-out permanents are one list for all players ([ZonePhasedOut]).
func ListedByOwner(z model.Zone) bool {
	return z != ZonePhasedOut && (!z.IsShared() || z == model.ZoneCommand)
}

// refill returns a copy of the slice, in the one given if it is large enough.
func refill[T any](into, from []T) []T { return append(into[:0], from...) }
