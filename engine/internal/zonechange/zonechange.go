// Package zonechange puts objects into zones, each as a new object (400.7), or has them cease to exist, keeping what they were as their last known information (608.2h).
// It makes cards, tokens (111), emblems (114), copies of cards (707.12) and of spells (707.10) and abilities into objects too. It keeps nothing: the objects are the table's.
// It asks the game for each thing that is another's, through the interfaces it declares.
package zonechange

import (
	"cmp"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// bracketing is how what happens at once is bracketed (603.2).
type bracketing interface {
	BeginSimultaneous()
	EndSimultaneous()
}

// cardMaking is what adding a card to the game asks.
type cardMaking interface {
	NewCard(def *cardtext.Entry, owner model.PlayerID, commander bool) model.CardID // in no zone until an object of it is put into one
}

// objectAdding is what adding an object to the table asks.
type objectAdding interface {
	Tick() cardtext.Timestamp          // a new timestamp (613.7d)
	Add(o objects.Spec) model.ObjectID // on top of its zone
}

// zoneTelling is how the layers are told of an object entering or leaving a zone the permanents' characteristics may read.
type zoneTelling interface {
	LayersChanged()
	HandChanged() // told to the layers only if they read a hand (layers.Layers.ChangedIfRead)
}

// objectPutting is what putting a new object into its zone asks.
type objectPutting interface {
	objectAdding
	zoneTelling
	IsCommander(id model.ObjectID) bool // 903.3
	CommanderMoved()                    // told to the layers only if they read where a commander is (layers.Layers.ChangedIfRead)
}

// cardPutting is what putting an object that comes under its controller's control asks.
type cardPutting interface {
	objectPutting
	Number() int // the turn it comes under its controller's control in (302.6)
}

// abilityPutting is what putting an ability on the stack asks.
type abilityPutting interface {
	cardPutting
	TurnedOver(id model.ObjectID) int // the times the permanent has transformed (701.27g)
}

// objectLocating is where an object is.
type objectLocating interface {
	Zone(id model.ObjectID) model.Zone
}

// lastKnownWriting is how what an object was as it leaves is kept (608.2h).
type lastKnownWriting interface {
	KeepLastKnown(id model.ObjectID, c layers.Characteristics, controller model.PlayerID)
}

// knowing is what keeping an object's last known information asks.
type knowing interface {
	objectLocating
	lastKnownWriting
	Controller(id model.ObjectID) model.PlayerID          // a permanent's (613.1b)
	PhasedOutController(id model.ObjectID) model.PlayerID // the one it would phase in under (702.26d)
}

// characterizedKnowing is what keeping what an object is now as its last known information asks.
type characterizedKnowing interface {
	knowing
	Characteristics(id model.ObjectID) layers.Characteristics
}

// lastKnownReading is what telling whether an object's last known information is to be kept asks.
type lastKnownReading interface {
	IsAbility(id model.ObjectID) bool // on the stack (113.1c)
	HasLastKnown(id model.ObjectID) bool
}

// togetherReading is what reading the objects that leave together asks.
type togetherReading interface {
	State(id model.ObjectID) layers.ObjectState
	Alone(id model.ObjectID, st layers.ObjectState) bool // whether its characteristics are computed without the other objects of its zone
	Table(others []model.ObjectID) []layers.Row          // of the permanents on the battlefield, the emblems and the others
}

// togetherComparing is what comparing the characteristics read together with those read alone asks of the game's checks.
type togetherComparing interface {
	Recomputes() bool // whether this read of the fast path is one engine's Checks.RecomputeEvery samples
	TableIn(id model.ObjectID, st layers.ObjectState) []layers.Row
	Report(err error)
}

// knowingTogether is what keeping the last known information of the objects that leave together asks.
type knowingTogether interface {
	characterizedKnowing
	lastKnownReading
	togetherReading
	togetherComparing
}

// departing is what becomes of a permanent that left the battlefield, and of the table of the objects.
type departing interface {
	Remove(id model.ObjectID)                 // from its zone's list, so that it ceases to exist
	RemoveLeaverFromCombat(id model.ObjectID) // 506.4, 608.2h
}

// takingOut is what taking an object out of its zone asks.
type takingOut interface {
	characterizedKnowing
	lastKnownReading
	departing
	zoneTelling
}

// ceasing is what having an object cease to exist asks.
type ceasing interface {
	takingOut
	bracketing
	following
	Record(e model.Event) // in the batch (603.2)
}

// following is what having the players who know a card follow it asks.
type following interface {
	ShownOnTop(id model.ObjectID)       // a card about to leave a library: those an effect shows it to know it (401.5)
	KnownMoved(was, now model.ObjectID) // now being 0 for a card that moved to no zone
}

// zoneChangeProposing is what telling whether an object moves, and what would happen, asks.
type zoneChangeProposing interface {
	objectLocating
	Exists(id model.ObjectID) bool
	IsToken(id model.ObjectID) bool  // 111.1
	IsEmblem(id model.ObjectID) bool // 114.1
	ControllerIn(id model.ObjectID, z model.Zone, controller model.PlayerID) model.PlayerID
}

// zoneChangeReplacementStarting is how the replacement of a zone change starts (614, 616).
type zoneChangeReplacementStarting interface {
	NewZoneChangeProcess(e model.ProposedZoneChange, enters layers.ObjectState) replacement.Process[model.ProposedZoneChange]
}

// loneReplacing is how the replacement effects of a lone zone change apply.
type loneReplacing interface {
	zoneChangeReplacementStarting
	Replace(r replacement.Process[model.ProposedZoneChange]) model.ProposedZoneChange
}

// jointReplacing is how the replacement effects of zone changes made at once apply, the choices of players in APNAP order (616.1, 101.4).
type jointReplacing interface {
	zoneChangeReplacementStarting
	ReplaceAll(rs []replacement.Process[model.ProposedZoneChange])
}

// attachingOnEntry is what attaching what enters the battlefield asks.
type attachingOnEntry interface {
	EnterAttached(id, to model.ObjectID) // to what AttachingAsItEnters settled
}

// enteringWithCounters is how what enters gets the counters it enters with (614.1c, 122.6).
type enteringWithCounters interface {
	PutEntersWith(putter model.PlayerID, id model.ObjectID, c model.Counters) // on the permanent that entered
}

// copyingOnEntry is how what enters as a copy for a duration gets the copy effect (611.2a).
type copyingOnEntry interface {
	NoteCopy(id model.ObjectID, values *cardtext.Face) // the triggered abilities its card has from then on (707.5)
	CopyUntil(id model.ObjectID, you model.PlayerID, until model.Duration, values *cardtext.Face)
}

// finishingEntry is what giving the permanent that entered what it enters with asks.
type finishingEntry interface {
	copyingOnEntry
	enteringWithCounters
	attachingOnEntry
}

// becoming is what the new object a zone change makes is made of.
type becoming interface {
	CardOf(id model.ObjectID) model.CardID
	IsCopy(id model.ObjectID) bool // a copy of a card (707.12) or of a spell (707.10)
	BecomeToken(id model.ObjectID) // the copy of a permanent spell (608.3f)
}

// arriving is what becomes of the new object in its zone.
type arriving interface {
	Owner(id model.ObjectID) model.PlayerID
	LibraryOf(p model.PlayerID) []model.ObjectID // the objects in the player's library, the top one last (401.2)
	PutInLibrary(id model.ObjectID, cardsAbove int)
	Arranged(owner model.PlayerID, cards []model.ObjectID) // put there at one time, in an order the others aren't told (401.4)
}

// settling is what settling how an object enters asks, before anything has moved (614.12).
type settling interface {
	// AttachingAsItEnters settles what the object enters attached to (303.4f-h), and returns it, what happened to an Aura that doesn't enter, and whether it does.
	AttachingAsItEnters(m objects.ZoneChange) (attachTo model.ObjectID, left model.LeftZone, enters bool)
	Characteristics(id model.ObjectID) layers.Characteristics // of the permanent copied
	// CountersItEntersWith returns those the object, which would enter in the state st, its controller having paid life for that many Phyrexian mana symbols of its cost,
	// enters with, c being those the replacement effects of its entering gave it.
	CountersItEntersWith(id model.ObjectID, st layers.ObjectState, lifeSymbols int, c model.Counters) model.Counters
	Owner(id model.ObjectID) model.PlayerID
}

// moveMaking is what making a zone change asks.
type moveMaking interface {
	takingOut
	cardPutting
	bracketing
	following
	Record(e model.Event) // in the batch (603.2)
	becoming
	arriving
	finishingEntry
}

// zoneMoving is what one zone change asks.
type zoneMoving interface {
	zoneChangeProposing
	loneReplacing
	settling
	moveMaking
}

// makingAll is what making the zone changes of one event asks, once their replacement effects can apply.
type makingAll interface {
	settling
	moveMaking
	ForgetThoseThatStayed(ids []model.ObjectID) // 303.4g
}

// zonesMoving is what zone changes made at once ask.
type zonesMoving interface {
	zoneChangeProposing
	jointReplacing
	knowingTogether
	makingAll
}

// movingInTurn is what zone changes made at once, their choices made one object after another, ask.
type movingInTurn interface {
	zoneChangeProposing
	loneReplacing
	knowingTogether
	makingAll
}

// tokenCreating is what creating a token asks.
type tokenCreating interface {
	cardMaking
	MarkToken(c model.CardID)
	zoneMoving
}

// emblemCreating is what creating an emblem asks.
type emblemCreating interface {
	cardMaking
	MarkEmblem(c model.CardID)
	cardPutting
	bracketing
}

// cardCopying is what creating a copy of a card asks.
type cardCopying interface {
	cardMaking
	cardPutting
	bracketing
	objectLocating
	Owner(id model.ObjectID) model.PlayerID
	Entry(id model.ObjectID) *cardtext.Entry // its card's definition
	MarkCopy(c model.CardID)
}

// PutCard puts a card that is in no zone yet into the zone, on top of it, as a new object under the controller's control, and returns its ID.
// For a zone each player has their own of, it is the owner's. Once the card is in a zone, it moves only through [Move].
func PutCard(g cardPutting, c model.CardID, to model.Zone, controller model.PlayerID) model.ObjectID {
	return putObject(g, objects.Spec{Zone: to, Controller: controller, Card: c, EnteredTurn: g.Number()})
}

// PutAbility puts the triggered or activated ability of the source on top of the stack under the controller's control (603.3, 602.2a), as an object without any card (405.1), and returns its ID.
// The source is the object that has the ability, which granted it or not (113.7).
func PutAbility(g abilityPutting, source model.ObjectID, ability objects.OnStack, controller model.PlayerID) model.ObjectID {
	return putObject(g, objects.Spec{Zone: model.ZoneStack, Controller: controller, Source: source, Ability: ability, EnteredTurn: g.Number(), SourceTurnedOver: g.TurnedOver(source)})
}

// putObject adds the new object to the table and on top of its zone, and returns its ID.
func putObject(g objectPutting, o objects.Spec) model.ObjectID {
	o.Timestamp = g.Tick()
	id := g.Add(o)
	tellLayers(g, o.Zone)
	if g.IsCommander(id) {
		g.CommanderMoved()
	}
	return id
}

// CreateToken creates a token of the definition and has it enter the battlefield as enters says, which names no object: under the control of its controller, who
// owns it (111.2). It returns the permanent it becomes; 0 if it doesn't enter:
// an Aura with nothing to enchant isn't created (303.4g), and one a replacement effect puts elsewhere is created there (614.6), where it ceases to exist (111.7). The token enters the battlefield as an object does, through [Move], so that the replacement effects that apply to its entering do (614.16)
// and what triggers on it entering sees it so (603.6a). Made between BeginSimultaneous and EndSimultaneous, several tokens are created at once.
func CreateToken(g tokenCreating, def *cardtext.Entry, enters objects.ZoneChange) model.ObjectID {
	controller := enters.Enters.Controller
	c := g.NewCard(def, controller, false)
	g.MarkToken(c)
	id := g.Add(objects.Spec{Zone: objects.ZoneNone, Controller: controller, Card: c, EnteredTurn: g.Number(), Timestamp: g.Tick()})
	enters.ID = id
	left := Move(g, enters)
	if left.To != model.ZoneBattlefield {
		return 0
	}
	return left.Became
}

// CreateEmblem puts an emblem of the definition into the command zone, owned and controlled by the player (114.2). It records no event: no ability triggers
// on an emblem being put there.
func CreateEmblem(g emblemCreating, def *cardtext.Entry, player model.PlayerID) {
	c := g.NewCard(def, player, false)
	g.MarkEmblem(c)
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	PutCard(g, c, model.ZoneCommand, player)
	g.LayersChanged() // its static abilities apply from there (114.4)
}

// CopyCard creates a copy of the card in the zone the card is in, which the card doesn't leave (707.12), owned by the card's owner, and returns the object it is; 0 if the card isn't in a zone
// a card is in other than the stack and the battlefield. The copy has the copiable values of the card (707.2): it shares its definition. It isn't put there, so that nothing triggers on it.
func CopyCard(g cardCopying, id model.ObjectID) model.ObjectID {
	in := g.Zone(id)
	if in == model.ZoneBattlefield || in == model.ZoneStack || in == objects.ZoneNone || in == objects.ZonePhasedOut { // a phased-out permanent is on the battlefield (702.26d)
		return 0
	}
	c := g.NewCard(g.Entry(id), g.Owner(id), false)
	g.MarkCopy(c)
	g.BeginSimultaneous() // a copy put into a graveyard changes what the layers read, and a batch must close after it
	defer g.EndSimultaneous()
	return PutCard(g, c, in, g.Owner(id))
}

// Move makes the zone change, as the replacement effects that apply to it make it ([replacement.Replace]), and returns what really happened (400.7): the object that left,
// the new object it became, the zone it came from, and the zone it actually went to, which a replacement effect may have changed: a card with "If [this] would be put
// into a graveyard from anywhere, exile it instead", or a spell cast through a permission that exiles it instead, as Kess's, goes to its owner's exile (614.1a).
// Every zone change goes through it, [MoveAll] or [MoveInTurn]; an object that ceases to exist without moving goes through [RemoveObject].
//
// It records the zone change as two events of one batch, one for the object that left and one for the object it became; several moves made between
// BeginSimultaneous and EndSimultaneous are one event (603.10a, 614.12b). A permanent that leaves the battlefield leaves combat (506.4).
//
// An object that doesn't move returns the zero LeftZone: one that has ceased to exist, its card being another object now (400.7),
// a token that has left the battlefield (111.8), a phased-out permanent, which nothing can affect (702.26b), and an Aura that can't enter attached, which stays where it is
// (attaching.AsItEnters); a move a replacement skips (614.6) will too.
// A token created enters through it as well, from no zone ([CreateToken], 614.16): it records only the entering.
// It is the lone-move form of [MoveAll], with its steps: proposed ([proposeZoneChange]), replaced through the one replacement process ([replacement.Replace]), then made
// ([settle], [performZoneChange]), in one batch as [MoveAll] makes them; it saves the allocations of a batch of one.
func Move(g zoneMoving, m objects.ZoneChange) model.LeftZone {
	p, ok := proposeZoneChange(g, m)
	if !ok {
		return model.LeftZone{}
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	p.event = g.Replace(g.NewZoneChangeProcess(p.event, m.Enters))
	s := settle(g, p)
	if !s.moves {
		return s.left
	}
	if p.from == model.ZoneLibrary {
		g.ShownOnTop(m.ID)
	}
	left := performZoneChange(g, s)
	if left.To == model.ZoneLibrary {
		putInLibraries(g, []arrival{{id: left.Became, at: s.event.Position}})
	}
	return left
}

// MoveAll makes the zone changes at once, as one event (608.2f, 603.10a), each as [Move] makes it, and returns what really happened, in their order.
// The replacement effects of all of them are applied before any is made, the choices players make for them in APNAP order (616.1, 101.4, [replacement.ReplaceAll]):
// when a spell returns the commanders of several players to their owners' hands, the active player chooses first whether theirs goes to the command zone (903.9b).
// An object given more than once moves once, with one LeftZone: once it has moved it is a new object, and the one given is gone (400.7), as a permanent
// both the legend rule and its toughness of 0 put into the graveyard (704.3).
//
// From the replacement effects read before them (614.4) to their events recorded, one batch (603.10a, 614.12b). All that says how an object enters is settled
// before any of them is made ([settle]), so that what enters with it changes none of it (614.12). The game settles as the batch closes.
func MoveAll(g zonesMoving, ms []objects.ZoneChange) []model.LeftZone {
	if len(ms) == 0 {
		return nil
	}
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	proposed := proposeAll(g, ms)
	events := make([]replacement.Process[model.ProposedZoneChange], len(ms))
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			events[i] = g.NewZoneChangeProcess(proposed[i].event, proposed[i].m.Enters)
		}
	}
	g.ReplaceAll(events)
	together := movingTogether(proposed)
	KnowTogether(g, together)
	settled := make([]settledZoneChange, len(ms))
	for i := range proposed {
		if proposed[i].m.ID != 0 {
			proposed[i].event = events[i].Event
			settled[i] = settle(g, proposed[i])
		}
	}
	return makeAll(g, ms, settled, together)
}

// MoveOrCease moves those of the objects that still exist and that moves lets it to the zone of their owners at once (608.2f), and returns what happened:
// where each really went, as a replacement may put it elsewhere (614.1a). An ability ceases to exist instead. It is all one event ([MoveAll]).
func MoveOrCease(g zonesMoving, ids []model.ObjectID, to model.Zone, moves func(model.ObjectID) bool) []model.LeftZone {
	var moved []model.LeftZone
	var ms []objects.ZoneChange
	g.BeginSimultaneous() // the abilities ceasing to exist and the moves are one event
	defer g.EndSimultaneous()
	for _, id := range ids {
		if !g.Exists(id) || !moves(id) {
			continue // gone already, or not moved by this action
		}
		if g.IsAbility(id) {
			moved = append(moved, model.LeftZone{Object: id, From: g.Zone(id)})
			RemoveObject(g, id)
			continue
		}
		ms = append(ms, objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: to}})
	}
	return append(moved, MoveAll(g, ms)...)
}

// MoveInTurn is [MoveAll] with all the choices of how an object moves, those of its replacement effects and of how it enters, made before those of the next one,
// in the order of the moves: an effect that puts the cards of several players onto the battlefield gives them in APNAP order of their controllers,
// so that each makes all theirs before the next does (101.4), where [MoveAll] would ask for the counters only once every move has been replaced.
// The objects leave their zones together before the first is replaced (608.2h, 603.10a).
func MoveInTurn(g movingInTurn, ms []objects.ZoneChange) []model.LeftZone {
	g.BeginSimultaneous()
	defer g.EndSimultaneous()
	proposed := proposeAll(g, ms)
	together := movingTogether(proposed)
	KnowTogether(g, together)
	settled := make([]settledZoneChange, len(ms))
	for i, p := range proposed {
		if p.m.ID != 0 {
			p.event = g.Replace(g.NewZoneChangeProcess(p.event, p.m.Enters))
			settled[i] = settle(g, p)
		}
	}
	return makeAll(g, ms, settled, together)
}

// proposeAll returns the zone changes that would happen for the moves ([proposeZoneChange]), in their order, the zero one for an object that doesn't move
// or that an earlier move is given for.
func proposeAll(g zoneChangeProposing, ms []objects.ZoneChange) []proposedZoneChange {
	proposed := make([]proposedZoneChange, len(ms))
	for i, m := range ms {
		if p, ok := proposeZoneChange(g, m); ok && !givenBefore(ms, i) {
			proposed[i] = p
		}
	}
	return proposed
}

// makeAll makes the zone changes of one event as settled, and returns what really happened, in their order.
func makeAll(g makingAll, ms []objects.ZoneChange, settled []settledZoneChange, together []model.ObjectID) []model.LeftZone {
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
			left := performZoneChange(g, settled[i])
			if left.To == model.ZoneLibrary {
				arrivals = append(arrivals, arrival{id: left.Became, at: settled[i].event.Position})
			}
			moved = append(moved, left)
		case !givenBefore(ms, i):
			moved = append(moved, settled[i].left)
		}
	}
	putInLibraries(g, arrivals)
	g.ForgetThoseThatStayed(together)
	return moved
}

// arrival is a card that has been put on top of its owner's library, and the position it goes to from there.
type arrival struct {
	id model.ObjectID
	at model.LibraryPosition // as the replacement effects have left it
}

// putInLibraries puts the cards that arrived in libraries at once at their positions, those of one library at the same one in the order given, the first one the highest (401.4).
// A position counts the cards that were there already, above the card; a library with too few of them has it on its bottom (401.7).
func putInLibraries(g arriving, arrivals []arrival) {
	for len(arrivals) > 0 {
		owner := g.Owner(arrivals[0].id)
		var theirs, others []arrival
		for _, a := range arrivals {
			if g.Owner(a.id) == owner {
				theirs = append(theirs, a)
			} else {
				others = append(others, a)
			}
		}
		there := model.LibraryPosition(len(g.LibraryOf(owner)) - len(theirs))
		for i := range theirs {
			if theirs[i].at == model.LibraryPositionBottom || theirs[i].at > there {
				theirs[i].at = there
			}
		}
		slices.SortStableFunc(theirs, func(a, b arrival) int { return cmp.Compare(a.at, b.at) })
		// The deepest first, each with the i cards yet to be put above it: those go above it, or right above it at the same position.
		for i, a := range slices.Backward(theirs) {
			g.PutInLibrary(a.id, i+int(a.at))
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
func proposeZoneChange(g zoneChangeProposing, m objects.ZoneChange) (proposedZoneChange, bool) {
	id := m.ID
	if !g.Exists(id) || g.IsEmblem(id) || g.Zone(id) == objects.ZonePhasedOut && !m.OfPhasedOut {
		return proposedZoneChange{}, false
	}
	from := g.Zone(id)
	if from != objects.ZoneNone && from != model.ZoneBattlefield && g.IsToken(id) {
		return proposedZoneChange{}, false
	}
	event := model.ProposedZoneChange{Object: id, From: objects.SeenZone(from), To: m.Enters.Zone, Controller: g.ControllerIn(id, m.Enters.Zone, m.Enters.Controller), Tapped: m.Tapped, Counters: m.Counters, Position: m.Position, Discard: m.Discard}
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
func settle(g settling, pm proposedZoneChange) settledZoneChange {
	m, p := pm.m, pm.event
	id, to := m.ID, p.To
	m.Enters.Zone, m.Enters.Controller = to, p.Controller
	if to != model.ZoneBattlefield && to != model.ZoneStack {
		m.Enters, m.Cast = layers.ObjectState{Zone: to, Controller: g.Owner(id)}, objects.CastRecord{} // 108.4a, 400.3, 400.7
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
			m.Enters.CopiedFace = replacement.CopiedFace(g, p.AsCopy)
			if p.AsCopy.Lasting != nil {
				lasting = replacement.CopiedFace(g, p.AsCopy.Lasting)
			}
		}
		counters = g.CountersItEntersWith(id, m.Enters, m.Cast.LifeSymbols, p.Counters)
	}
	pm.m = m
	return settledZoneChange{proposedZoneChange: pm, moves: true, counters: counters, lasting: lasting}
}

// performZoneChange makes the settled zone change, and returns what really happened ([Move]).
// The rules see it come from no zone for a phased-out permanent, so that nothing triggers on it leaving the battlefield (702.26d).
func performZoneChange(g moveMaking, s settledZoneChange) model.LeftZone {
	m, from, p := s.m, s.from, s.event
	id, seen, to := m.ID, objects.SeenZone(from), p.To
	if to == model.ZoneBattlefield && g.IsCopy(id) {
		g.BecomeToken(id) // 608.3f: a copy of a permanent spell becomes a token as it is put onto the battlefield
	}
	var sacrificer model.PlayerID
	if m.Sacrifice {
		sacrificer = g.Controller(id) // read before it leaves
	}
	takeOut(g, id)
	o := objects.Spec{ObjectState: m.Enters, Cast: m.Cast, Card: g.CardOf(id), Was: id, EnteredTurn: g.Number()}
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
	moved := putObject(g, o)
	g.KnownMoved(id, moved)
	if copied != nil {
		g.NoteCopy(moved, copied)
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
		g.Record(left) // a token being created leaves nothing
	}
	g.Record(model.EnteredZone{Object: moved, Was: id, From: seen, To: to})
	if m.Sacrifice {
		g.Record(model.Sacrificed{Player: sacrificer, Object: id}) // 701.21a: whatever zone it was put into
	}
	if m.Discard != 0 {
		g.Record(model.Discarded{Player: g.Owner(moved), Object: moved, To: to, ExiledThisWay: p.ExiledThisWay}) // 701.9a: whatever zone it was put into
	}
	return left
}

// RemoveObject has the object cease to exist without moving to another zone: it leaves the game (800.4a), or it is an ability that leaves the stack (608.2n).
// It records the change as an event, whose new object and destination are 0, and whose origin is 0 for a phased-out permanent, so that nothing triggers on it (702.26k).
// A permanent leaves combat too (506.4).
func RemoveObject(g ceasing, id model.ObjectID) {
	from := g.Zone(id)
	g.BeginSimultaneous() // it leaves and the event is recorded as one
	defer g.EndSimultaneous()
	takeOut(g, id)
	g.KnownMoved(id, 0)
	g.Record(model.LeftZone{Object: id, From: objects.SeenZone(from)})
}

// takeOut takes the object out of its zone, so that it ceases to exist (400.7). What it was as it left, from whatever zone, is kept as its last known information (608.2h),
// so that the effects that applied to it no longer change it once they end, and those that begin later never do. A permanent leaves combat too (506.4),
// and what is attached to it becomes unattached as the event ends (attaching.UnattachFrom, 701.3d).
func takeOut(g takingOut, id model.ObjectID) {
	if g.Zone(id) == objects.ZoneNone {
		g.Remove(id)
		return
	}
	if !g.IsAbility(id) && !g.HasLastKnown(id) { // one that leaves with others is known already ([KnowTogether])
		know(g, id)
	}
	g.Remove(id)
	in := g.Zone(id)
	if in == model.ZoneBattlefield {
		g.RemoveLeaverFromCombat(id)
	}
	tellLayers(g, in)
}

// tellLayers tells the layers that an object entered or left the zone, if the permanents' characteristics may read it (611.3a).
func tellLayers(g zoneTelling, z model.Zone) {
	switch {
	case alwaysRenews(z):
		g.LayersChanged()
	case z == model.ZoneHand:
		g.HandChanged()
	}
}

// alwaysRenews reports whether an object entering or leaving the zone always changes what the layers read (611.3a), as the permanents' characteristics read the objects
// of the battlefield and of the graveyards, whose cards an effect may count, as Soulless One's does: for the other zones the layers are told only of what an effect has read.
func alwaysRenews(z model.Zone) bool {
	return z == model.ZoneBattlefield || z == model.ZoneGraveyard
}

// know keeps what the object is now as its last known information (608.2h), as it is about to leave its zone: its characteristics ([knowAs]).
func know(g characterizedKnowing, id model.ObjectID) {
	knowAs(g, id, g.Characteristics(id))
}

// knowAs keeps the characteristics as the object's last known information (608.2h), with its controller: the one the layers give it now (613.1b),
// or, phased out, the one it would phase in under (702.26d). Nothing the layers read of it changes, as what leaves with it is still to be known.
func knowAs(g knowing, id model.ObjectID, c layers.Characteristics) {
	var controller model.PlayerID
	if g.Zone(id) == objects.ZonePhasedOut {
		controller = g.PhasedOutController(id)
	} else {
		controller = g.Controller(id)
	}
	g.KeepLastKnown(id, c, controller)
}

// KnowTogether keeps the last known information of objects that leave together, as each was with all of them still there (608.2h, 603.10a): before the first leaves,
// as [takeOut] would one by one. The permanents read the table of the battlefield, which stays as it is until the first leaves; the objects of other zones
// whose characteristics read it share one table, computed once rather than as each leaves, which engine's Checks.RecomputeEvery compares with the table of each.
// A single object is known here too, before what happens between this and its leaving, as the end of the effects that leave the game with its owner (800.4a).
func KnowTogether(g knowingTogether, ids []model.ObjectID) {
	var eachRoom, tabledRoom [4]model.ObjectID // most batches are a few objects: no allocation for them
	each, tabled := eachRoom[:0], tabledRoom[:0]
	for _, id := range ids {
		if in := g.Zone(id); !g.IsAbility(id) && in != objects.ZoneNone && !g.HasLastKnown(id) {
			if in == model.ZoneBattlefield || g.Alone(id, g.State(id)) {
				each = append(each, id)
			} else {
				tabled = append(tabled, id)
			}
		}
	}
	var table []layers.Row
	if len(tabled) > 0 {
		table = g.Table(slices.Clone(tabled)) // a clone, as what a role is given escapes to the heap, and tabled is on the stack
	}
	for _, id := range each {
		know(g, id)
	}
	for _, id := range tabled {
		c := *layers.RowOf(table, id).Characteristics
		if g.Recomputes() {
			recomputeTogether(g, id, c)
		}
		knowAs(g, id, c)
	}
}

// recomputeTogether compares the characteristics of the object read from the table it shares with the others leaving together with its row of the table computed for it alone:
// a static ability that modifies them from a zone other than the battlefield, which the layers don't read from there, leaves them different.
func recomputeTogether(g interface {
	togetherComparing
	State(id model.ObjectID) layers.ObjectState
}, id model.ObjectID, together layers.Characteristics,
) {
	if r := layers.RowOf(g.TableIn(id, g.State(id)), id); !layers.SameCharacteristics(together, *r.Characteristics) {
		g.Report(fmt.Errorf("%w: the characteristics of object %d (%s) read together are %+v, want %+v", layers.ErrRecomputed, id, r.Characteristics.Name, together, *r.Characteristics))
	}
}
