// Package zonechange puts objects into zones, each as a new object (400.7) unless it is a card moved within its library, or has them cease to exist, keeping what they were
// as their last known information (608.2h).
// It makes cards, tokens (111), emblems (114), copies of cards (707.12) and of spells (707.10) and abilities into objects too. It keeps nothing: the objects are the table's.
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks]: a function that takes none only reads,
// or changes what the shared state holds and records nothing.
package zonechange

import (
	"cmp"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/engine/internal/world"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// entering is how what enters is settled before it moves, and what it then gets (303.4f, 614.12, 122.6).
type entering interface {
	// AttachingAsItEnters settles what the object enters attached to (303.4f-h), and returns it, what happened to an Aura that doesn't enter, and whether it does.
	AttachingAsItEnters(m objects.ZoneChange) (attachTo model.ObjectID, left model.LeftZone, enters bool)
	EnterAttached(id, to model.ObjectID) // to what AttachingAsItEnters settled
	// CountersItEntersWith returns those the object, which would enter in the state st, its controller having paid life for that many Phyrexian mana symbols of its cost,
	// enters with, c being those the replacement effects of its entering gave it.
	CountersItEntersWith(id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters
	PutEntersWith(putter model.PlayerID, id model.ObjectID, c model.Counters) // on the permanent that entered (614.1c)
	// CopyUntil gives what entered as a copy for a duration the copy effect (611.2a).
	CopyUntil(id model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face)
}

// knowing is how those who know a card are told of what becomes of it (400.2).
type knowing interface {
	ShownOnTop(id model.ObjectID)                          // a card about to leave a library: those an effect shows it to know it (401.5)
	KnownMoved(was, now model.ObjectID)                    // the players who know the card follow it; now being 0 for one that moved to no zone
	Arranged(owner model.PlayerID, cards []model.ObjectID) // put into a library at one time, in an order the others aren't told (401.4)
}

// goading is what taking last known information asks: which permanents are goaded is read from the rules in force (701.15b, 613.11).
type goading interface {
	IsGoaded(id model.ObjectID) bool
}

// Asks is what the zone changes ask of the others: of the mechanics, of the replacement effects and, as they record events, what closing a batch asks.
type Asks interface {
	eventbatch.Closing
	entering
	replacement.Asks // the replacement effects of zone changes apply (614, 616)
	knowing
	goading
	RemoveLeaverFromCombat(id model.ObjectID)                                // 506.4, 608.2h
	OpponentBecameMonarchSince(p model.PlayerID, at cardtext.Timestamp) bool // 610.3
}

// PutCard puts a card that is in no zone yet into the zone, on top of it, as a new object under the controller's control, and returns its ID.
// For a zone each player has their own of, it is the owner's. Once the card is in a zone, it moves only through [Move].
func PutCard(w *world.State, c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID {
	return putObject(w, objects.Spec{Zone: to, Controller: controller, Card: c, EnteredTurn: w.Turn.Number()})
}

// PutAbility puts the triggered or activated ability of the source on top of the stack under the controller's control (603.3, 602.2a), as an object without any card (405.1), and returns its ID.
// The source is the object that has the ability, which granted it or not (113.7).
func PutAbility(w *world.State, source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return putObject(w, objects.Spec{Zone: model.ZoneStack, Controller: controller, Source: source, Ability: ability, EnteredTurn: w.Turn.Number(), SourceTurnedOver: w.Objects.Object(source).TurnedOver()})
}

// putObject adds the new object to the table and on top of its zone, and returns its ID.
func putObject(w *world.State, o objects.Spec) model.ObjectID {
	o.Timestamp = w.Layers.Tick() // 613.7d
	id := w.Objects.Add(o)
	tellLayers(w, o.Zone)
	if w.Objects.IsCommander(id) { // 903.3
		w.Layers.ChangedIfRead(layers.Commanders)
	}
	return id
}

// CreateToken creates a token of the definition and has it enter the battlefield as enters says, which names no object: under the control of its controller, who
// owns it (111.2). It returns the permanent it becomes; 0 if it doesn't enter:
// an Aura with nothing to enchant isn't created (303.4g), and one a replacement effect puts elsewhere is created there (614.6), where it ceases to exist (111.7). The token enters the battlefield as an object does, through [Move], so that the replacement effects that apply to its entering do (614.16)
// and what triggers on it entering sees it so (603.6a). Made within one batch ([eventbatch.Batch.Begin]), several tokens are created at once.
func CreateToken(w *world.State, g Asks, def *cardtext.Entry, enters objects.ZoneChange) model.ObjectID {
	controller := enters.Enters.Controller
	c := w.Objects.NewCard(def, controller, false)
	w.Objects.MarkToken(c)
	id := w.Objects.Add(objects.Spec{Zone: objects.ZoneNone, Controller: controller, Card: c, EnteredTurn: w.Turn.Number(), Timestamp: w.Layers.Tick()})
	enters.ID = id
	left := Move(w, g, enters)
	if left.To != model.ZoneBattlefield {
		return 0
	}
	w.Record(model.TokenCreated{Player: controller, Token: left.Became}, g)
	return left.Became
}

// CreateEmblem puts an emblem of the definition into the command zone, owned and controlled by the player (114.2). It records no event: no ability triggers
// on an emblem being put there.
func CreateEmblem(w *world.State, g eventbatch.Closing, def *cardtext.Entry, player model.PlayerID) {
	c := w.Objects.NewCard(def, player, false)
	w.Objects.MarkEmblem(c)
	w.Batch.Begin()
	defer w.End(g)
	PutCard(w, c, model.ZoneCommand, player)
	w.Layers.Changed() // its static abilities apply from there (114.4)
}

// CopyCard creates a copy of the card in the zone the card is in, which the card doesn't leave (707.12), owned by the card's owner, and returns the object it is; 0 if the card isn't in a zone
// a card is in other than the stack and the battlefield. The copy has the copiable values of the card (707.2): it shares its definition. It isn't put there, so that nothing triggers on it.
func CopyCard(w *world.State, g eventbatch.Closing, id model.ObjectID) model.ObjectID {
	in := w.Zone(id)
	if in == model.ZoneBattlefield || in == model.ZoneStack || in == objects.ZoneNone || in == objects.ZonePhasedOut { // a phased-out permanent is on the battlefield (702.26d)
		return 0
	}
	c := w.Objects.NewCard(w.Objects.Entry(id), w.Owner(id), false)
	w.Objects.MarkCopy(c)
	w.Batch.Begin() // a copy put into a graveyard changes what the layers read, and a batch must close after it
	defer w.End(g)
	return PutCard(w, c, in, w.Owner(id))
}

// Move makes the zone change, as the replacement effects that apply to it make it ([replacement.Replace]), and returns what really happened (400.7): the object that left,
// the new object it became, the zone it came from, and the zone it actually went to, which a replacement effect may have changed: a card with "If [this] would be put
// into a graveyard from anywhere, exile it instead", or a spell cast through a permission that exiles it instead, as Kess's, goes to its owner's exile (614.1a).
// Every zone change goes through it, [MoveAll] or [MoveInTurn]; an object that ceases to exist without moving goes through [RemoveObject].
//
// It records the zone change as two events of one batch, one for the object that left and one for the object it became; several moves made within
// one batch are one event (603.10a, 614.12b). A permanent that leaves the battlefield leaves combat (506.4).
// A card moved within its library changes no zone (400.7): it stays the object it is, which the returned LeftZone gives as both, and nothing is recorded.
//
// An object that doesn't move returns the zero LeftZone: one that has ceased to exist, its card being another object now (400.7),
// a token that has left the battlefield (111.8), a phased-out permanent, which nothing can affect (702.26b), and an Aura that can't enter attached, which stays where it is
// (attaching.AsItEnters); a move a replacement skips (614.6) will too.
// A token created enters through it as well, from no zone ([CreateToken], 614.16): it records only the entering.
// It is the lone-move form of [MoveAll], with its steps: proposed ([proposeZoneChange]), replaced through the one replacement process ([replacement.Replace]), then made
// ([settle], [performZoneChange]), in one batch as [MoveAll] makes them; it saves the allocations of a batch of one.
func Move(w *world.State, g Asks, m objects.ZoneChange) model.LeftZone {
	p, ok := proposeZoneChange(w, m)
	if !ok {
		return model.LeftZone{}
	}
	w.Batch.Begin()
	defer w.End(g)
	p.event = replacement.Replace(w, g, replacement.NewZoneChangeProcess(w, p.event, m.Enters))
	s := settle(w, g, p)
	if !s.moves {
		return s.left
	}
	if p.from == model.ZoneLibrary {
		g.ShownOnTop(m.ID)
	}
	left := performZoneChange(w, g, s)
	if left.To == model.ZoneLibrary {
		putInLibraries(w, g, []arrival{{id: left.Became, at: s.event.Position}})
	}
	return left
}

// MoveAll makes the zone changes at once, as one event (608.2f, 603.10a), each as [Move] makes it, and returns what really happened, in their order.
// The replacement effects of all of them are applied before any is made, the choices players make for them in APNAP order (616.1, 101.4, [replacement.ReplaceAll]):
// when a spell returns the commanders of several players to their owners' hands, the active player chooses first whether theirs goes to the command zone (903.9b).
// An object given more than once moves once, with one LeftZone, as a permanent both the legend rule and its toughness of 0 put into the graveyard (704.3):
// once it has changed zones it is a new object, and the one given is gone (400.7).
//
// From the replacement effects read before them (614.4) to their events recorded, one batch (603.10a, 614.12b). All that says how an object enters is settled
// before any of them is made ([settle]), so that what enters with it changes none of it (614.12). The game settles as the batch closes.
func MoveAll(w *world.State, g Asks, ms []objects.ZoneChange) []model.LeftZone {
	if len(ms) == 0 {
		return nil
	}
	w.Batch.Begin()
	defer w.End(g)
	proposed := proposeAll(w, ms)
	events := make([]replacement.Process[model.ProposedZoneChange], len(ms))
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			events[i] = replacement.NewZoneChangeProcess(w, proposed[i].event, proposed[i].m.Enters)
		}
	}
	replacement.ReplaceAll(w, g, events)
	together := movingTogether(proposed)
	KnowTogether(w, g, together)
	settled := make([]settledZoneChange, len(ms))
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			proposed[i].event = events[i].Event
			settled[i] = settle(w, g, proposed[i])
		}
	}
	return makeAll(w, g, ms, settled, together)
}

// MoveOrCease moves those of the objects that still exist and that moves lets it to the zone of their owners at once (608.2f), and returns what happened:
// where each really went, as a replacement may put it elsewhere (614.1a). An ability ceases to exist instead. It is all one event ([MoveAll]).
func MoveOrCease(w *world.State, g Asks, ids []model.ObjectID, to model.Zone, moves func(model.ObjectID) bool) []model.LeftZone {
	var moved []model.LeftZone
	var ms []objects.ZoneChange
	w.Batch.Begin() // the abilities ceasing to exist and the moves are one event
	defer w.End(g)
	for _, id := range ids {
		if !w.Objects.Exists(id) || !moves(id) {
			continue // gone already, or not moved by this action
		}
		if w.Objects.IsAbility(id) {
			moved = append(moved, model.LeftZone{Object: id, From: w.Zone(id)})
			RemoveObject(w, g, id)
			continue
		}
		ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: to}})
	}
	return append(moved, MoveAll(w, g, ms)...)
}

// MoveInTurn is [MoveAll] with all the choices of how an object moves, those of its replacement effects and of how it enters, made before those of the next one,
// in the order of the moves: an effect that puts the cards of several players onto the battlefield gives them in APNAP order of their controllers,
// so that each makes all theirs before the next does (101.4), where [MoveAll] would ask for the counters only once every move has been replaced.
// The objects leave their zones together before the first is replaced (608.2h, 603.10a).
func MoveInTurn(w *world.State, g Asks, ms []objects.ZoneChange) []model.LeftZone {
	w.Batch.Begin()
	defer w.End(g)
	proposed := proposeAll(w, ms)
	together := movingTogether(proposed)
	KnowTogether(w, g, together)
	settled := make([]settledZoneChange, len(ms))
	for i, p := range proposed {
		if p.m.ID != 0 {
			p.event = replacement.Replace(w, g, replacement.NewZoneChangeProcess(w, p.event, p.m.Enters))
			settled[i] = settle(w, g, p)
		}
	}
	return makeAll(w, g, ms, settled, together)
}

// proposeAll returns the zone changes that would happen for the moves ([proposeZoneChange]), in their order, the zero one for an object that doesn't move
// or that an earlier move is given for.
func proposeAll(w *world.State, ms []objects.ZoneChange) []proposedZoneChange {
	proposed := make([]proposedZoneChange, len(ms))
	for i, m := range ms {
		if p, ok := proposeZoneChange(w, m); ok && !givenBefore(ms, i) {
			proposed[i] = p
		}
	}
	return proposed
}

// makeAll makes the zone changes of one event as settled, and returns what really happened, in their order.
func makeAll(w *world.State, g Asks, ms []objects.ZoneChange, settled []settledZoneChange, together []model.ObjectID) []model.LeftZone {
	moved := make([]model.LeftZone, 0, len(ms))
	var arrivals []arrival
	for i := range settled {
		if settled[i].moves && settled[i].from == model.ZoneLibrary {
			g.ShownOnTop(settled[i].m.ID) // before any leaves, which would put the next one on top
		}
	}
	for i := range settled {
		switch {
		case settled[i].moves:
			left := performZoneChange(w, g, settled[i])
			if left.To == model.ZoneLibrary {
				arrivals = append(arrivals, arrival{id: left.Became, at: settled[i].event.Position})
			}
			moved = append(moved, left)
		case !givenBefore(ms, i):
			moved = append(moved, settled[i].left)
		}
	}
	putInLibraries(w, g, arrivals)
	w.Objects.ForgetThoseThatStayed(together) // 303.4g, 400.7
	return moved
}

// keepInLibrary makes the move of a card within its owner's library, which changes no zone, so that it stays the object it is and nothing is recorded (400.7).
// It is taken up to the top, from where it goes to its position as those that arrive do ([putInLibraries]), and is followed as they are (401.4).
//
// TODO(#659): make a revealed card reordered below the top of its library a new object (701.20d).
func keepInLibrary(w *world.State, g Asks, id model.ObjectID) model.LeftZone {
	w.Objects.PutInLibrary(id, 0)
	g.KnownMoved(id, id)
	return model.LeftZone{Object: id, Became: id, From: model.ZoneLibrary, To: model.ZoneLibrary}
}

// arrival is a card that has been put on top of its owner's library, and the position it goes to from there.
type arrival struct {
	id model.ObjectID
	at model.LibraryPosition // as the replacement effects have left it
}

// putInLibraries puts the cards that arrived in libraries at once at their positions, those of one library at the same one in the order given, the first one the highest (401.4).
// A position counts the cards that were there already, above the card; a library with too few of them has it on its bottom (401.7).
func putInLibraries(w *world.State, g Asks, arrivals []arrival) {
	for len(arrivals) > 0 {
		owner := w.Owner(arrivals[0].id)
		var theirs, others []arrival
		for _, a := range arrivals {
			if w.Owner(a.id) == owner {
				theirs = append(theirs, a)
			} else {
				others = append(others, a)
			}
		}
		there := model.LibraryPosition(len(w.Objects.Library(owner)) - len(theirs))
		for i := range theirs {
			if theirs[i].at == model.LibraryPositionBottom || theirs[i].at > there {
				theirs[i].at = there
			}
		}
		slices.SortStableFunc(theirs, func(a, b arrival) int { return cmp.Compare(a.at, b.at) })
		// The deepest first, each with the i cards yet to be put above it: those go above it, or right above it at the same position.
		for i, a := range slices.Backward(theirs) {
			w.Objects.PutInLibrary(a.id, i+int(a.at))
		}
		if len(theirs) > 1 {
			cards := make([]model.ObjectID, len(theirs))
			for i, a := range theirs {
				cards[i] = a.id
			}
			g.Arranged(owner, cards)
		}
		arrivals = others
	}
}

// givenBefore reports whether the object of the i-th move has an earlier one.
func givenBefore(ms []objects.ZoneChange, i int) bool {
	return slices.ContainsFunc(ms[:i], func(o objects.ZoneChange) bool { return o.ID == ms[i].ID })
}

// movingTogether returns the objects of a batch of zone changes that move, which leave their zones together, so that each is known as it was with all of them still there
// (608.2h, 603.10a).
func movingTogether(proposed []proposedZoneChange) []model.ObjectID {
	var ids []model.ObjectID
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			ids = append(ids, proposed[i].m.ID)
		}
	}
	return ids
}

// proposedZoneChange is a zone change that would happen (614.6): the move to make, the zone its object is in, and the event the replacement effects modify.
type proposedZoneChange struct {
	m     objects.ZoneChange
	from  model.Zone
	event model.ProposedZoneChange
}

// proposeZoneChange returns the zone change that would happen for the move, and false for an object that doesn't move: one that has ceased to exist, a phased-out permanent
// a rule that mentions phased-out permanents doesn't move (702.26b), an emblem, which is no card nor permanent that an instruction could move (114.5),
// or a token that has left the battlefield (111.8), which stays where it is until it ceases to exist.
func proposeZoneChange(w *world.State, m objects.ZoneChange) (proposedZoneChange, bool) {
	id := m.ID
	if !w.Objects.Exists(id) || w.Objects.IsEmblem(id) || w.Zone(id) == objects.ZonePhasedOut && !m.OfPhasedOut {
		return proposedZoneChange{}, false
	}
	from := w.Zone(id)
	if from != objects.ZoneNone && from != model.ZoneBattlefield && w.Objects.IsToken(id) {
		return proposedZoneChange{}, false
	}
	event := model.ProposedZoneChange{Object: id, From: objects.SeenZone(from), To: m.Enters.Zone, Controller: w.Layers.ControllerIn(w, id, m.Enters.Zone, m.Enters.Controller), Tapped: m.Tapped, Counters: m.Counters, Position: m.Position, Discard: m.Discard}
	return proposedZoneChange{m: m, from: from, event: event}, true
}

// settledZoneChange is a zone change with all that says how its object enters settled, on the game as it is before anything of its event has moved (614.12).
type settledZoneChange struct {
	proposedZoneChange

	moves    bool           // it is to be made, its replacement effects and what follows from them settled
	left     model.LeftZone // what happened to an object that doesn't enter as it would (303.4g)
	counters model.Counters // those it enters with (614.1c, 122.6)
	lasting  *cardtext.Face // the copiable values left to it once the copy it enters with until a point ends (611.2a), nil for none
}

// settle settles the zone change as the replacement effects have modified it: what an Aura entering enchants (303.4f-g), what a permanent entering as a copy
// acquires (707.5) and the counters it enters with, through their own replacement effects (614.12, 122.6).
func settle(w *world.State, g Asks, pm proposedZoneChange) settledZoneChange {
	m, p := pm.m, pm.event
	id, to := m.ID, p.To
	m.Enters.Zone, m.Enters.Controller = to, p.Controller
	if to != model.ZoneBattlefield && to != model.ZoneStack {
		m.Enters, m.Cast = layers.ObjectState{Zone: to, Controller: w.Owner(id)}, objects.CastRecord{} // 108.4a, 400.3, 400.7
	}
	attachTo, left, enters := g.AttachingAsItEnters(m)
	if !enters {
		return settledZoneChange{left: left}
	}
	m.AttachTo = attachTo
	var counters model.Counters
	var lasting *cardtext.Face
	if to == model.ZoneBattlefield {
		m.Enters.Chosen = p.Chosen
		if p.AsCopy != nil {
			m.Enters.CopiedFace = replacement.CopiedFace(w, p.AsCopy)
			if p.AsCopy.Lasting != nil {
				lasting = replacement.CopiedFace(w, p.AsCopy.Lasting)
			}
		}
		counters = g.CountersItEntersWith(id, m.Enters, m.Cast.LifeSymbols, p.Counters)
	}
	pm.m = m
	return settledZoneChange{proposedZoneChange: pm, moves: true, counters: counters, lasting: lasting}
}

// performZoneChange makes the settled zone change, or the move within a library ([keepInLibrary]), and returns what really happened ([Move]).
// The rules see it come from no zone for a phased-out permanent, so that nothing triggers on it leaving the battlefield (702.26d).
func performZoneChange(w *world.State, g Asks, s settledZoneChange) model.LeftZone {
	m, from, p := s.m, s.from, s.event
	id, seen, to := m.ID, objects.SeenZone(from), p.To
	if from == model.ZoneLibrary && to == model.ZoneLibrary {
		return keepInLibrary(w, g, id)
	}
	if to == model.ZoneBattlefield && w.Objects.IsCopy(id) {
		w.Objects.BecomeToken(id) // 608.3f: a copy of a permanent spell becomes a token as it is put onto the battlefield
	}
	var sacrificer model.PlayerID
	if m.Sacrifice {
		sacrificer = w.Controller(id) // read before it leaves
	}
	takeOut(w, g, id)
	o := objects.Spec{ObjectState: m.Enters, Cast: m.Cast, Card: w.Objects.Object(id).Card(), Was: id, EnteredTurn: w.Turn.Number()}
	o.Died = seen == model.ZoneBattlefield && to == model.ZoneGraveyard
	if to == model.ZoneBattlefield {
		o.Tapped = p.Tapped
	}
	// A copy for a duration is given by a continuous effect, which ends it, not by the object's state, which lasts as long as the object (611.2a)
	// and keeps the lasting copy under it, if any.
	var copied *cardtext.Face
	if p.AsCopy != nil && p.AsCopy.Until.Point != 0 {
		copied, o.CopiedFace = o.CopiedFace, s.lasting
	}
	moved := putObject(w, o)
	g.KnownMoved(id, moved)
	if from == model.ZoneStack && to == model.ZoneBattlefield {
		w.Effects.Carry(w, id, moved) // 400.7a, 400.7b: in the batch of the move, before the effects with no object left are dropped
	}
	if copied != nil {
		w.Objects.NoteCopy(moved, copied) // the triggered abilities its card has from then on (707.5)
		g.CopyUntil(moved, m.Enters.Controller, p.AsCopy.Until, copied)
	}
	if to == model.ZoneBattlefield {
		g.PutEntersWith(m.Enters.Controller, moved, s.counters)
		if m.AttachTo != 0 {
			g.EnterAttached(moved, m.AttachTo) // 303.4b, 701.3a. It ticks the clock again (613.7e), harmless: the Aura only receives a later timestamp than it entered with, before anything reads it
		}
	}
	left := model.LeftZone{Object: id, Became: moved, From: seen, To: to}
	if from != objects.ZoneNone {
		w.Record(left, g) // a token being created leaves nothing
	}
	w.Record(model.EnteredZone{Object: moved, Was: id, From: seen, To: to}, g)
	if m.Sacrifice {
		w.Record(model.Sacrificed{Player: sacrificer, Object: id}, g) // 701.21a: whatever zone it was put into
	}
	if m.Discard != 0 {
		w.Record(model.Discarded{Player: w.Owner(moved), Object: moved, To: to, ExiledThisWay: p.ExiledThisWay}, g) // 701.9a: whatever zone it was put into
	}
	return left
}

// Renew makes the object a new one without moving it (400.7), as a rule says it becomes one, and returns it; what it was is its last known information (608.2h).
// Nothing happens that anything triggers on.
func Renew(w *world.State, g goading, id model.ObjectID) model.ObjectID {
	know(w, g, id)
	return w.Objects.Renew(id)
}

// RemoveObject has the object cease to exist without moving to another zone: it leaves the game (800.4a), or it is an ability that leaves the stack (608.2n).
// It records the change as an event, whose new object and destination are 0, and whose origin is 0 for a phased-out permanent, so that nothing triggers on it (702.26k).
// A permanent leaves combat too (506.4).
func RemoveObject(w *world.State, g Asks, id model.ObjectID) {
	from := w.Zone(id)
	w.Batch.Begin() // it leaves and the event is recorded as one
	defer w.End(g)
	takeOut(w, g, id)
	g.KnownMoved(id, 0)
	w.Record(model.LeftZone{Object: id, From: objects.SeenZone(from)}, g)
}

// takeOut takes the object out of its zone, so that it ceases to exist (400.7). What it was as it left, from whatever zone, is kept as its last known information (608.2h),
// so that the effects that applied to it no longer change it once they end, and those that begin later never do. A permanent leaves combat too (506.4),
// and what is attached to it becomes unattached as the event ends (attaching.UnattachFrom, 701.3d).
func takeOut(w *world.State, g Asks, id model.ObjectID) {
	if w.Zone(id) == objects.ZoneNone {
		w.Objects.Remove(id)
		return
	}
	if !w.Objects.IsAbility(id) && w.Objects.Object(id).LastKnown == nil { // one that leaves with others is known already ([KnowTogether])
		know(w, g, id)
	}
	w.Objects.Remove(id)
	in := w.Zone(id)
	if in == model.ZoneBattlefield {
		g.RemoveLeaverFromCombat(id)
	}
	tellLayers(w, in)
}

// tellLayers tells the layers that an object entered or left the zone, if the permanents' characteristics may read it (611.3a).
func tellLayers(w *world.State, z model.Zone) {
	switch {
	case alwaysRenews(z):
		w.Layers.Changed()
	case z == model.ZoneHand:
		w.Layers.ChangedIfRead(layers.Hands)
	case z == model.ZoneExile:
		w.Layers.ChangedIfRead(layers.LinkedCards)
	}
}

// alwaysRenews reports whether an object entering or leaving the zone always changes what the layers read (611.3a), as the permanents' characteristics read the objects
// of the battlefield and of the graveyards, whose cards an effect may count, as Soulless One's does: for the other zones the layers are told only of what an effect has read.
func alwaysRenews(z model.Zone) bool {
	return z == model.ZoneBattlefield || z == model.ZoneGraveyard
}

// know keeps what the object is now as its last known information (608.2h), as it is about to leave its zone: its characteristics ([knowAs]).
func know(w *world.State, g goading, id model.ObjectID) {
	knowAs(w, g, id, w.Characteristics(id))
}

// knowAs keeps the characteristics as the object's last known information (608.2h), with whether it is goaded now (701.15b) and its controller: the one the layers give it now (613.1b),
// or, phased out, the one it would phase in under (702.26d). Nothing the layers read of it changes, as what leaves with it is still to be known.
func knowAs(w *world.State, g goading, id model.ObjectID, c layers.Characteristics) {
	var controller model.PlayerID
	if w.Zone(id) == objects.ZonePhasedOut {
		controller = w.Layers.PhasedOutController(w, id)
	} else {
		controller = w.Controller(id)
	}
	w.Objects.KeepLastKnownOf(id, c, controller, g.IsGoaded(id))
}

// KnowTogether keeps the last known information of objects that leave together, as each was with all of them still there (608.2h, 603.10a): before the first leaves,
// as [takeOut] would one by one. The permanents read the table of the battlefield, which stays as it is until the first leaves; the objects of other zones
// whose characteristics read it share one table, computed once rather than as each leaves, which engine's Checks.RecomputeEvery compares with the table of each.
// A single object is known here too, before what happens between this and its leaving, as the end of the effects that leave the game with its owner (800.4a).
func KnowTogether(w *world.State, g goading, ids []model.ObjectID) {
	var eachRoom, tabledRoom [4]model.ObjectID // most batches are a few objects: no allocation for them
	each, tabled := eachRoom[:0], tabledRoom[:0]
	for _, id := range ids {
		if in := w.Zone(id); !w.Objects.IsAbility(id) && in != objects.ZoneNone && w.Objects.Object(id).LastKnown == nil {
			if in == model.ZoneBattlefield || w.Layers.Alone(w, id, w.Objects.Object(id).ObjectState) {
				each = append(each, id)
			} else {
				tabled = append(tabled, id)
			}
		}
	}
	var table []layers.Row
	if len(tabled) > 0 {
		table = w.Layers.Table(w, slices.Clone(tabled)) // a clone, as what is given to an interface's method escapes to the heap, and tabled is on the stack
	}
	for _, id := range each {
		know(w, g, id)
	}
	for _, id := range tabled {
		c := *layers.RowOf(table, id).Characteristics
		if w.Checks.Sampled(&w.Checks.Together) {
			recomputeTogether(w, id, c)
		}
		knowAs(w, g, id, c)
	}
}

// recomputeTogether compares the characteristics of the object read from the table it shares with the others leaving together with its row of the table computed for it alone:
// a static ability that modifies them from a zone other than the battlefield, which the layers don't read from there, leaves them different.
func recomputeTogether(w *world.State, id model.ObjectID, together layers.Characteristics) {
	if r := layers.RowOf(w.Layers.TableIn(w, id, w.Objects.Object(id).ObjectState), id); !layers.SameCharacteristics(together, *r.Characteristics) {
		w.Checks.Report(fmt.Errorf("%w: the characteristics of object %d (%s) read together are %+v, want %+v", layers.ErrRecomputed, id, r.Characteristics.Name, together, *r.Characteristics))
	}
}
