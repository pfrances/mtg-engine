package engine

import (
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// card is a physical card in the game, or a token, which isn't one (111.6), indexed by its ID in [objectTable.cards].
type card struct {
	entry     *cardtext.Entry
	owner     PlayerID // the player who owns it (108.3)
	commander bool     // it is its owner's commander (903.3)
	// token reports whether it is a token (111.1), which an effect creates ([Game.createToken]) and which ceases to exist anywhere but on the battlefield (704.5d).
	token bool
	// copy reports whether it is a copy of a card (707.12), which an effect creates ([Game.copyCard]) and which ceases to exist in a zone other than the stack and the battlefield (704.5e, 707.10a);
	// as a permanent spell resolves, it becomes a token (608.3f).
	copy bool
	// triggerZones are the zones its triggered abilities function in (113.6), and triggerKinds the kinds of events they can trigger on.
	triggerZones model.ZoneSet
	triggerKinds model.EventKinds
	// commandZoneCasts is the number of times its owner cast it from the command zone this game, for the commander tax (903.8).
	commandZoneCasts int
}

// castRecord is what was chosen and paid as a spell was cast (601.2b-h), or an ability activated (602.2b) or put on the stack (603.3c-d): its modes, targets
// and X, the alternative cost paid and what was sacrificed or chosen to pay, and the replacement effects of the permission it was cast through. It isn't read
// by the layers, so it is no part of the [layers.ObjectState]. The permanent a spell becomes keeps only the costs paid (400.7d): its X is 0 (107.3m), and it has
// no modes or targets; a copy of a spell would copy it all (707.10). Its slices are read-only once chosen, so shared by clones.
type castRecord struct {
	// modes are the modes chosen (601.2b, 603.3c), by index and in the order printed (700.2d), and targets the targets chosen for each instance of the word
	// "target" in them (601.2c, 603.3d), in order (115.1).
	modes   []int
	targets [][]Target
	x       int // the value announced for X (107.3a)
	// alternativeCost is the alternative cost paid to cast the spell (118.9a, 601.2b); 0 for none.
	alternativeCost model.AlternativeCostKind
	// paid are the objects sacrificed or chosen as an additional cost (601.2b, 601.2h).
	paid []ObjectID
	// lifeSymbols is the number of Phyrexian mana symbols of its cost its caster paid life for (107.4f), which a permanent with compleated reads (702.150a, 400.7d).
	lifeSymbols int
	// replacements are the replacement effects of the permission the spell was cast through, which apply to it while it is that spell (614.1): Kess's.
	replacements []replacementOf[model.ProposedMove]
}

// object is an object in the game (109.1), indexed by its ID in [objectTable.byID].
// An object stays in [objectTable.byID] once it has ceased to exist, so that what it last was can still be read (last known information, 608.2h).
type object struct {
	layers.Object
	castRecord

	card CardID // 0, no card, for an ability on the stack (405.1)
	// ability is what an ability on the stack is (113.1c): an ability of its source, or [noAbility]; nil for a card. It is shared, so read-only.
	ability onStack
	// triggering is the time a triggered ability on the stack triggered (603.2c), with what that determined; nil for anything else, and for an ability the engine itself puts on the stack, such as warp's.
	triggering *model.Triggering
	// warped reports whether the card in exile is a warped card (702.185b).
	warped bool
	tapped bool
	// loyaltyActivatedTurn is the turn a loyalty ability of the permanent was last activated (606.3); 0 if none has been.
	loyaltyActivatedTurn int
	damage               int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// deathtouched reports whether a source with deathtouch has dealt it damage since state-based actions were last checked (704.5h).
	deathtouched bool
	// stayedOutOfCommandZone reports whether the owner of this commander chose to leave it in the graveyard or exile it was put into (903.9a).
	stayedOutOfCommandZone bool
	// enteredTurn is the turn it came under its controller's control, which a change of control resets ([Game.noteControlChanges]);
	// 0 for a permanent set up as there since before the game began, or that a start ([NewGameAt]) says isn't summoning sick.
	enteredTurn int
	// turnedOver counts the times the permanent has transformed (701.27g); sourceTurnedOver is, for an ability on the stack, the number its source had when it was put there.
	turnedOver, sourceTurnedOver int
	// phased is how the permanent phased out, while it is phased out ([zonePhasedOut]).
	phased phasedOutStatus
}

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id ObjectID) string {
	if !g.objects.known(id) {
		return ""
	}
	return g.characteristics(id).Name
}

// Power returns the object's power (208.1), counters included (122.1a); an object that has ceased to exist keeps the power it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Power(id ObjectID) int {
	if !g.objects.known(id) {
		return 0
	}
	return g.characteristics(id).Power
}

// Toughness returns the object's toughness (208.1), counters included (122.1a); an object that has ceased to exist keeps the toughness it last had.
// It returns 0 for an ID no object has had.
func (g *Game) Toughness(id ObjectID) int {
	if !g.objects.known(id) {
		return 0
	}
	return g.characteristics(id).Toughness
}

// Controller returns the player who controls the object (108.4); an object that has ceased to exist keeps the controller it last had.
// ok is false for an ID no object has had.
func (g *Game) Controller(id ObjectID) (p PlayerID, ok bool) {
	if !g.objects.known(id) {
		return 0, false
	}
	return g.controller(id), true
}

// characteristics returns the object's characteristics, the only way the engine reads them ([layers.Layers.Characteristics]).
func (g *Game) characteristics(id ObjectID) layers.Characteristics {
	return g.layers.Characteristics((*layerInput)(g), id)
}

// characteristicsIn returns the characteristics the object has in the state, or would have ([layers.Layers.CharacteristicsIn]).
func (g *Game) characteristicsIn(id ObjectID, st layers.ObjectState) layers.Characteristics {
	return g.layers.CharacteristicsIn((*layerInput)(g), id, st)
}

// layersChanged starts a new generation of the game: something [layers.Layers.BattlefieldLayers] reads has changed, and its table and its summary must be computed again.
// What the layers read of the battlefield changes only where it is called: a permanent entering or leaving it ([Game.putObject], [Game.takeOut]),
// in its state, tapped or attached ([Game.move]), its counters, tapped or untapped, what it is attached to and what its cast made it ([Game.unattach]),
// a continuous effect created or ended, a player leaving the game,
// whom the views of the others no longer count as an opponent ([Game.leave]), a new turn, whose active player the views list first ([turn.Turn.BeginStep]).
// A [model.Continuous] reads nothing else. Control is one of the continuous effects it reads: it changes with them.
// What follows from the change that the rules make at once is applied as the batch closes ([Game.settle]), which [Game.unsettled] says is left to do.
// A mutator that has no event to record calls it through [Game.changingLayers], which brackets the change so that its own batch closes; [Game.putObject], [Game.takeOut] and
// a turn beginning call it themselves, as they are inside the batch of the event they record, [Game.endAt] brackets itself and may be called anywhere, and [Game.leave] is called as a batch closes.
func (g *Game) layersChanged() {
	g.layers.Changed()
	g.unsettled = true
}

// changingLayers opens the bracket of a mutator of what the layers read, and returns the function that closes it: [Game.layersChanged], then [Game.endSimultaneous],
// so that the batch of the change closes, and the game settles ([Game.settle]), once the mutator returns, whether or not it records an event, or an action's bracket around it closes it later.
// A mutator that changes what the layers read defers it as it begins, `defer g.changingLayers()()`, so that none tells the layers without bracketing, or brackets without telling them.
func (g *Game) changingLayers() func() {
	g.beginSimultaneous()
	return func() {
		g.layersChanged()
		g.endSimultaneous()
	}
}

// controller returns the player who controls the object (108.4), the only way the engine reads it ([layers.Layers.Controller]).
func (g *Game) controller(id ObjectID) PlayerID { return g.layers.Controller((*layerInput)(g), id) }

// IsGoaded reports whether the object is goaded (701.15b); false for an ID no object has had.
// The designation of an object that has changed zones is dropped as the batch closes (400.7), so the object itself is asked about.
func (g *Game) IsGoaded(id ObjectID) bool {
	if !g.objects.exists(id) {
		return false
	}
	for _, d := range g.designations {
		if d.kind == designationGoaded && d.holder == id {
			return true
		}
	}
	return false
}

// hasKeyword reports whether the object has the keyword ability (702).
func (g *Game) hasKeyword(id ObjectID, k Keyword) bool {
	return g.layers.HasKeyword((*layerInput)(g), id, k)
}

// totalToxic returns the total toxic value of the object (702.164b).
func (g *Game) totalToxic(id ObjectID) int {
	c := g.characteristics(id)
	return c.TotalToxic()
}

// colorsOf returns the colors of the object (105.2): of a spell, or of the source of an ability.
func (g *Game) colorsOf(id ObjectID) model.Colors {
	return g.objectWith(id, g.characteristics(id)).Colors()
}

// isCreature reports whether the object is a creature (302).
func (g *Game) isCreature(id ObjectID) bool { return g.characteristics(id).Types.Has(CardTypeCreature) }

// isSummoningSick reports whether the permanent is a creature its controller hasn't controlled continuously since their most recent turn began,
// so that it can't attack nor pay a {T} cost (302.6), unless it has haste (702.10b).
func (g *Game) isSummoningSick(id ObjectID) bool {
	return g.isCreature(id) && !g.hasKeyword(id, KeywordHaste) && !g.players.ControlledSinceTurnBegan(g.controller(id), g.objects.byID[id].enteredTurn)
}

// canBeDestroyed reports whether destroying the object does something: it is a permanent without indestructible (701.8a, 702.12b).
func (g *Game) canBeDestroyed(id ObjectID) bool {
	return g.objects.permanent(id) != nil && !g.hasKeyword(id, KeywordIndestructible)
}

// hasZeroToughness reports whether the object is a creature with toughness 0 or less (704.5f).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroToughness(id ObjectID) bool {
	c := g.characteristics(id)
	return c.Types.Has(CardTypeCreature) && c.Toughness <= 0
}

// hasZeroLoyalty reports whether the object is a planeswalker with loyalty 0 (704.5i): its loyalty is the number of loyalty counters on it (306.5c).
// It is put into its owner's graveyard, not destroyed (701.8b).
func (g *Game) hasZeroLoyalty(id ObjectID) bool {
	return g.characteristics(id).Types.Has(CardTypePlaneswalker) && g.objects.byID[id].Counters.Of(CounterKindLoyalty) <= 0
}

// isLethallyDamaged reports whether the object is a creature that state-based actions destroy:
// one with toughness greater than 0 and lethal damage marked on it (704.5g) or dealt damage by a source with deathtouch (704.5h), unless it is indestructible (702.12b).
func (g *Game) isLethallyDamaged(id ObjectID) bool {
	c := g.characteristics(id)
	o := &g.objects.byID[id]
	return c.Types.Has(CardTypeCreature) && g.canBeDestroyed(id) && (o.damage >= c.Toughness || o.deathtouched)
}

// destroy destroys the permanents (701.8a), at once ([Game.moveAll]): each goes to its owner's graveyard (404.2) unless a replacement effect says otherwise.
// It reports where each went.
func (g *Game) destroy(ids ...ObjectID) []model.LeftZone {
	return g.moveAll(g.destroying(nil, ids))
}

// destroying appends to ms the moves that destroy the permanents that can be (701.8a): an indestructible one can't (702.12b).
func (g *Game) destroying(ms []zoneMove, ids []ObjectID) []zoneMove {
	for _, id := range ids {
		if g.objects.exists(id) && g.canBeDestroyed(id) {
			ms = append(ms, zoneMove{id: id, enters: layers.ObjectState{Zone: zoneGraveyard}})
		}
	}
	return ms
}

// label returns the object's name for an error message, or its ID if no object has it.
func (g *Game) label(id ObjectID) string {
	if !g.objects.exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.Name(id)
}

// newCard adds a card the owner owns to the game and returns its ID; it is in no zone until an object of it is put into one.
func (g *Game) newCard(def *cardtext.Entry, owner PlayerID, commander bool) CardID {
	c := card{entry: def, owner: owner, commander: commander}
	for _, f := range def.Faces() { // any face it may have up on the stack or the battlefield (712.6e), or as a form (601.3e), has abilities that may trigger
		g.noteTriggers(&c, f)
	}
	return g.objects.addCard(c)
}

// noteTriggers notes where the triggered abilities of the face may trigger, for the card that may have it up, or be a copy of it (707.5).
// Those an effect grants a permanent are counted by the [layers.Summary] of each generation instead.
func (g *Game) noteTriggers(c *card, f *cardtext.Face) {
	for _, h := range f.Abilities {
		a, ok := h.Def.(*cardtext.TriggeredDef)
		if !ok {
			continue
		}
		zones, kinds := a.Zones, a.Ability.Kinds()
		c.triggerZones |= zones
		c.triggerKinds |= kinds
		for z := range model.Zone(len(g.triggerKinds)) {
			if zones.Has(z) {
				g.triggerKinds[z] |= kinds
			}
		}
	}
}

// putCard puts a card that is in no zone yet into the zone, on top of it, as a new object under the controller's control, and returns its ID.
// For a zone each player has their own of, it is the owner's. Once the card is in a zone, it moves only through [Game.move].
func (g *Game) putCard(c CardID, z zone, controller PlayerID) ObjectID {
	return g.putObject(object{Zone: z, Controller: controller, card: c, enteredTurn: g.turn.Number()})
}

// putAbility puts the triggered or activated ability of the source on top of the stack under the controller's control (603.3, 602.2a), as an object without any card (405.1), and returns its ID.
// The source is the object that has the ability, which granted it or not (113.7).
func (g *Game) putAbility(source ObjectID, ability onStack, controller PlayerID) ObjectID {
	return g.putObject(object{Zone: zoneStack, Controller: controller, Source: source, ability: ability, enteredTurn: g.turn.Number(), sourceTurnedOver: g.objects.byID[source].turnedOver})
}

// putObject adds the new object to the table and on top of its zone, and returns its ID.
func (g *Game) putObject(o object) ObjectID {
	o.Timestamp = g.layers.Tick()
	id := g.objects.add(o)
	if o.Zone == zoneBattlefield {
		g.layersChanged()
	}
	return id
}

// zoneNone is where a token is as it is created (111.1), before it enters the battlefield: no zone, so that it enters through [Game.move] as any object does.
const zoneNone zone = 0

// createToken creates a token of the definition under the controller's control, owned by them (111.2), and returns the permanent it becomes; 0 if it doesn't enter
// (111.5, 614.1). The token enters the battlefield as an object does, through [Game.move], so that the replacement effects that apply to its entering do (614.16)
// and what triggers on it entering sees it so (603.6a). Made between [Game.beginSimultaneous] and [Game.endSimultaneous], several tokens are created at once.
func (g *Game) createToken(def *cardtext.Entry, controller PlayerID) ObjectID {
	c := g.newCard(def, controller, false)
	g.objects.cards[c].token = true
	id := g.objects.add(object{Zone: zoneNone, Controller: controller, card: c, enteredTurn: g.turn.Number(), Timestamp: g.layers.Tick()})
	return g.move(zoneMove{id: id, enters: layers.ObjectState{Zone: zoneBattlefield, Controller: controller}}).Became
}

// zoneMove is a zone change to make (400.7): the object, the zone it is put into, on top, and what it is as it enters there.
// A new object a zone change creates is made as it enters, before the events of the move are recorded, so that what triggers on it entering,
// and looks back at it then, sees it as it is (603.6a, 603.10).
type zoneMove struct {
	id ObjectID
	// enters is the state it enters in (400.7): the zone it is put into and, on the battlefield or the stack, who controls it (108.4, 110.2), the form it has
	// (a prototyped spell becomes a prototyped permanent, 719.3b; a land enters with the face played up, 712.9) and what its cast made it (702.103b), which the
	// permanent a spell becomes keeps (400.7a). In another zone, an object is its owner's and itself (108.4a, 400.3), whatever it says.
	enters layers.ObjectState
	// cast is the record of the spell's cast it enters with: the spell put on the stack has the choices made casting it (601.2b-h), and the permanent it becomes
	// the costs paid (400.7d). It is dropped in another zone.
	cast     castRecord
	tapped   bool     // it enters the battlefield tapped (110.5b), as the instruction says: "put it onto the battlefield tapped"
	attachTo ObjectID // it enters the battlefield attached to that permanent, as an Aura spell resolving does (303.4b, 608.3c); 0 for an Aura has its player choose (303.4f)
	bottom   bool     // it is put on the bottom of its owner's library rather than on top (401.4)
	// ofPhasedOut reports that a rule that mentions phased-out permanents moves this one (800.4a, 702.26n); [Game.move] moves no other phased-out object (702.26b).
	ofPhasedOut bool
}

// move makes the zone change, as the replacement effects that apply to it make it ([replace]), and returns what really happened (400.7): the object that left,
// the new object it became, the zone it came from, and the zone it actually went to, which a replacement effect may have changed: a card with "If [this] would be put
// into a graveyard from anywhere, exile it instead", or a spell cast through a permission that exiles it instead, as Kess's, goes to its owner's exile (614.1a).
// Every zone change goes through it or [Game.moveAll]; an object that ceases to exist without moving goes through [Game.removeObject].
//
// It records the zone change as two events of one batch, one for the object that left and one for the object it became; several moves made between
// [Game.beginSimultaneous] and [Game.endSimultaneous] are one event (603.10a, 614.12b). A permanent that leaves the battlefield leaves combat (506.4).
//
// An object that doesn't move returns the zero LeftZone: one that has ceased to exist, its card being another object now (400.7),
// a token that has left the battlefield (111.8), a phased-out permanent, which nothing can affect (702.26b), and an Aura that can't enter attached, which stays where it is
// ([Game.attachingAsItEnters]); a move a replacement skips (614.6) will too.
// A token created enters through it as well, from no zone ([Game.createToken], 614.16): it records only the entering.
// It is the lone-move form of [Game.moveAll], with its steps: proposed ([Game.proposeMove]), replaced through the one replacement process ([replace]), then made
// ([Game.performMove]), in one batch as [Game.moveAll] makes them; it saves the allocations of a batch of one.
func (g *Game) move(m zoneMove) model.LeftZone {
	p, ok := g.proposeMove(m)
	if !ok {
		return model.LeftZone{}
	}
	g.beginSimultaneous()
	defer g.endSimultaneous()
	p.event = replace(g, g.replacingMove(m, p.event))
	return g.performMove(p)
}

// moveAll makes the zone changes at once, as one event (608.2f, 603.10a), each as [Game.move] makes it, and returns what really happened, in their order.
// The replacement effects of all of them are applied before any is made, the choices players make for them in APNAP order (616.1, 101.4, [replaceAll]):
// when a spell returns the commanders of several players to their owners' hands, the active player chooses first whether theirs goes to the command zone (903.9b).
// An object given more than once moves once, with one LeftZone: once it has moved it is a new object, and the one given is gone (400.7), as a permanent
// both the legend rule and its toughness of 0 put into the graveyard (704.3).
//
// From the replacement effects read before them (614.4) to their events recorded, one batch (603.10a, 614.12b): the counters a permanent enters with read the replacements
// of the same battlefield as its zone change (614.12). The game settles as the batch closes.
func (g *Game) moveAll(ms []zoneMove) []model.LeftZone {
	if len(ms) == 0 {
		return nil
	}
	given := func(i int) bool {
		return slices.ContainsFunc(ms[:i], func(o zoneMove) bool { return o.id == ms[i].id })
	}
	g.beginSimultaneous()
	defer g.endSimultaneous()
	proposed := make([]proposedMove, len(ms))
	events := make([]replacementProcess[model.ProposedMove], len(ms))
	for i, m := range ms {
		if p, ok := g.proposeMove(m); ok && !given(i) {
			proposed[i], events[i] = p, g.replacingMove(m, p.event)
		}
	}
	replaceAll(g, events)
	together := movingTogether(proposed)
	g.knowTogether(together)
	moved := make([]model.LeftZone, 0, len(ms))
	for i := range proposed {
		switch {
		case proposed[i].m.id != 0:
			proposed[i].event = events[i].e
			moved = append(moved, g.performMove(proposed[i]))
		case !given(i):
			moved = append(moved, model.LeftZone{})
		}
	}
	g.objects.forgetThoseThatStayed(together)
	return moved
}

// movingTogether returns the objects of a batch of zone changes that move, which leave their zones together, so that each is known as it was with all of them still there
// (608.2h, 603.10a).
func movingTogether(proposed []proposedMove) []ObjectID {
	var ids []ObjectID
	for i := range proposed {
		if proposed[i].m.id != 0 {
			ids = append(ids, proposed[i].m.id)
		}
	}
	return ids
}

// proposedMove is a zone change that would happen (614.6): the move to make, the zone its object is in, and the event the replacement effects modify.
type proposedMove struct {
	m     zoneMove
	from  zone
	event model.ProposedMove
}

// proposeMove returns the zone change that would happen for the move, and false for an object that doesn't move: one that has ceased to exist, a phased-out permanent
// a rule that mentions phased-out permanents doesn't move (702.26b), or a token that has left the battlefield (111.8), which stays where it is until it ceases to exist.
func (g *Game) proposeMove(m zoneMove) (proposedMove, bool) {
	id := m.id
	if !g.objects.exists(id) || g.objects.byID[id].Zone == zonePhasedOut && !m.ofPhasedOut {
		return proposedMove{}, false
	}
	from := g.objects.byID[id].Zone
	if from != zoneNone && from != zoneBattlefield && g.objects.cards[g.objects.byID[id].card].token {
		return proposedMove{}, false
	}
	event := model.ProposedMove{Object: id, From: seenZone(from), To: m.enters.Zone, Controller: g.layers.ControllerIn((*layerInput)(g), id, m.enters.Zone, m.enters.Controller), Tapped: m.tapped, Bottom: m.bottom}
	return proposedMove{m: m, from: from, event: event}, true
}

// performMove makes the zone change as the replacement effects have modified it, and returns what really happened ([Game.move]).
// The rules see it come from no zone for a phased-out permanent, so that nothing triggers on it leaving the battlefield (702.26d).
func (g *Game) performMove(pm proposedMove) model.LeftZone {
	m, from, p := pm.m, pm.from, pm.event
	id, seen, to := m.id, seenZone(from), p.To
	m.enters.Zone, m.enters.Controller = to, p.Controller
	if to != zoneBattlefield && to != zoneStack {
		m.enters, m.cast = layers.ObjectState{Zone: to, Controller: g.objects.owner(id)}, castRecord{} // 108.4a, 400.3, 400.7
	}
	if left, enters := g.attachingAsItEnters(&m); !enters {
		return left
	}
	if to == zoneBattlefield && p.AsCopy != nil {
		m.enters.CopiedFace = g.copiedFace(p.AsCopy)
	}
	if to == zoneBattlefield && g.objects.cards[g.objects.byID[id].card].copy {
		g.objects.cards[g.objects.byID[id].card].copy, g.objects.cards[g.objects.byID[id].card].token = false, true // 608.3f: a copy of a permanent spell becomes a token as it is put onto the battlefield
	}
	g.takeOut(id)
	if from == zoneNone && to != zoneBattlefield {
		return model.LeftZone{} // 111.5: a token that doesn't enter the battlefield isn't created
	}
	o := object{ObjectState: m.enters, castRecord: m.cast, card: g.objects.byID[id].card, enteredTurn: g.turn.Number()}
	if to == zoneBattlefield {
		o.tapped = p.Tapped
	}
	moved := g.putObject(o)
	if o.CopiedFace != nil {
		g.noteTriggers(&g.objects.cards[o.card], o.CopiedFace)
	}
	if to == zoneLibrary && p.Bottom {
		g.objects.putOnBottom(moved) // 401.4
	}
	if to == zoneBattlefield {
		g.entersWithCounters(moved, p.Counters)
	}
	if m.attachTo != 0 {
		g.attach(moved, m.attachTo) // 303.4b, 701.3a; only a permanent is attached, so an Aura going elsewhere attaches to nothing; what can't be attached enters unattached (301.5e, 303.4h). It ticks the clock again (613.7e), harmless: the Aura only receives a later timestamp than it entered with, before anything reads it
	}
	left := model.LeftZone{Object: id, Became: moved, From: seen, To: to}
	if from != zoneNone {
		g.record(left) // a token being created leaves nothing
	}
	g.record(model.EnteredZone{Object: moved, Was: id, From: seen, To: to})
	return left
}

// entersWithCounters has the permanent that entered put on itself the counters it enters with (614.1c, 122.6), at once, through the replacement effects that apply
// to counters put on it (122.6a): its controller puts them. They are those the replacement effects of its entering gave it, and, for a planeswalker, as many loyalty counters
// as its printed loyalty (306.5b); with compleated, two fewer for each Phyrexian mana symbol of its cost its caster paid life for (702.150a).
func (g *Game) entersWithCounters(id ObjectID, c model.Counters) {
	if f := g.layers.FaceUp((*layerInput)(g), id); f.Types.Has(CardTypePlaneswalker) {
		n := f.Loyalty
		if g.hasKeyword(id, KeywordCompleated) {
			n -= compleatedLoyalty * g.objects.byID[id].lifeSymbols
		}
		c = c.With(CounterKindLoyalty, c.Of(CounterKindLoyalty)+n)
	}
	if !c.IsZero() {
		g.counters.putCountersOn((*countersPort)(g), g.controller(id), id, c)
	}
}

// compleatedLoyalty is the loyalty a Phyrexian mana symbol paid with life takes from what a planeswalker with compleated enters with (702.150a).
const compleatedLoyalty = 2

// removeObject has the object cease to exist without moving to another zone: it leaves the game (800.4a), or it is an ability that leaves the stack (608.2n).
// It records the change as an event, whose new object and destination are 0, and whose origin is 0 for a phased-out permanent, so that nothing triggers on it (702.26k).
// A permanent leaves combat too (506.4).
func (g *Game) removeObject(id ObjectID) {
	from := g.objects.byID[id].Zone
	g.beginSimultaneous() // it leaves and the event is recorded as one
	defer g.endSimultaneous()
	g.takeOut(id)
	g.record(model.LeftZone{Object: id, From: seenZone(from)})
}

// takeOut takes the object out of its zone, so that it ceases to exist (400.7). What it was as it left, from whatever zone, is kept as its last known information (608.2h),
// so that the effects that applied to it no longer change it once they end, and those that begin later never do. A permanent leaves combat too (506.4),
// and what is attached to it becomes unattached as the event ends ([Game.unattachFromLeft], 701.3d).
func (g *Game) takeOut(id ObjectID) {
	if g.objects.byID[id].Zone == zoneNone {
		g.objects.remove(id)
		return
	}
	if o := &g.objects.byID[id]; o.ability == nil && o.LastKnown == nil { // one that leaves with others is known already ([Game.knowTogether])
		g.know(id)
	}
	g.objects.remove(id)
	if g.objects.byID[id].Zone == zoneBattlefield {
		g.combat.removeFromCombat(id)
		g.leftHosts = append(g.leftHosts, id)
		g.layersChanged()
	}
}

// know keeps what the object is now as its last known information (608.2h), as it is about to leave its zone: its characteristics ([Game.knowAs]).
func (g *Game) know(id ObjectID) { g.knowAs(id, g.characteristics(id)) }

// knowAs keeps the characteristics as the object's last known information (608.2h), with, for a permanent, the controller the layers give it now (613.1b),
// or, phased out, the one it would phase in under (702.26d), written to the raw field, which is what a gone object's controller reads.
func (g *Game) knowAs(id ObjectID, c layers.Characteristics) {
	if z := g.objects.byID[id].Zone; z == zoneBattlefield {
		g.objects.byID[id].Controller = g.controller(id)
	} else if z == zonePhasedOut {
		g.objects.byID[id].Controller = g.layers.PhasedOutController((*layerInput)(g), id)
	}
	g.objects.byID[id].LastKnown = g.objects.keepLastKnown(c)
}

// knowTogether keeps the last known information of objects that leave together, as each was with all of them still there (608.2h, 603.10a): before the first leaves,
// as [Game.takeOut] would one by one. The permanents read the table of the battlefield, which stays as it is until the first leaves; the objects of other zones
// whose characteristics read it share one table, computed once rather than as each leaves, which [Checks.RecomputeEvery] compares with the table of each.
// A single object is known here too, before what happens between this and its leaving, as the end of the effects that leave the game with its owner (800.4a).
func (g *Game) knowTogether(ids []ObjectID) {
	var eachRoom, tabledRoom [4]ObjectID // most batches are a few objects: no allocation for them
	each, tabled := eachRoom[:0], tabledRoom[:0]
	for _, id := range ids {
		if o := &g.objects.byID[id]; o.ability == nil && o.Zone != zoneNone && o.LastKnown == nil {
			if o.Zone == zoneBattlefield || g.layers.Alone((*layerInput)(g), id, o.ObjectState) {
				each = append(each, id)
			} else {
				tabled = append(tabled, id)
			}
		}
	}
	var table []layers.Row
	if len(tabled) > 0 {
		table = g.layers.Table((*layerInput)(g), tabled) // before a permanent's controller is written down
	}
	for _, id := range each {
		g.know(id)
	}
	for _, id := range tabled {
		c := *layers.RowOf(table, id).Characteristics
		if g.recomputes(&g.sampled.together) {
			g.recomputeTogether(id, c)
		}
		g.knowAs(id, c)
	}
}

// setTapped taps or untaps the permanent (701.26a); every change to whether a permanent is tapped goes through it.
func (g *Game) setTapped(id ObjectID, tapped bool) {
	defer g.changingLayers()() // an effect's filter may read it
	g.objects.byID[id].tapped = tapped
}

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *object {
	if perm := g.objects.permanent(id); perm != nil && g.controller(id) == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.objects.battlefield {
		if g.controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
