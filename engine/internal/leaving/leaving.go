// Package leaving has players leave the game (800.4a), looked back on as they do (603.10f), and exiles what a player who left would be left controlling (800.4c). It keeps nothing: what leaves is the objects' and the players'.
// It asks the game for each thing that is another's, through the interfaces it declares.
package leaving

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/model"
)

// ownedZones is what is in the zones each player has their own of.
type ownedZones interface {
	Library(p model.PlayerID) []model.ObjectID
	Hand(p model.PlayerID) []model.ObjectID
	Graveyard(p model.PlayerID) []model.ObjectID
	CommandZone(p model.PlayerID) []model.ObjectID
}

// collecting is what finding the objects a leaving player owns asks (800.4a).
type collecting interface {
	ownedZones
	Battlefield() []model.ObjectID
	PhasedOut() []model.ObjectID // the phased-out permanents
	Stack() []model.ObjectID     // from the bottom up, the table's own: copied before objects leave it
	Exiled() []model.ObjectID
	IsAbility(id model.ObjectID) bool
	Owner(id model.ObjectID) model.PlayerID
}

// phasedControlReading is what telling which phased-out permanents a player controls asks (702.26n).
type phasedControlReading interface {
	PhasedOut() []model.ObjectID
	PhasedOutController(id model.ObjectID) model.PlayerID // the one it would phase in under (702.26d)
}

// controlledReading is what finding what a leaving player still controls asks (800.4a).
type controlledReading interface {
	phasedControlReading
	Controller(id model.ObjectID) model.PlayerID
	ControlledBy(p model.PlayerID) []model.ObjectID // the permanents, in the order they entered the battlefield
}

// triggeringAbilities is how the abilities that trigger on what is about to happen are found.
type triggeringAbilities interface {
	CollectTriggered(events []model.Event)
	LookBackAtPermanents()
}

// exilingAfterwards is how the triggered abilities are told of the permanents exiled once the players' effects have ended (800.4a).
type exilingAfterwards interface {
	ExiledAfterwards(permanents []model.ObjectID)
}

// quitting is how a player leaves their seat and what they gave ends (800.4a).
type quitting interface {
	bracketing
	Leave(p model.PlayerID)
	EndEffectsOfLeaving(p model.PlayerID)
	LayersChanged()
	PassMonarch() // if the monarch has left (726.4)
}

// bracketing is how what leaves with a player is bracketed, as one event (800.4a).
type bracketing interface {
	BeginSimultaneous()
	EndSimultaneous()
}

// knowingObjects is how what leaves together is known as it was (608.2h).
type knowingObjects interface {
	KnowTogether(ids []model.ObjectID)
}

// lookingBack is what reading the game as it is before players leave it asks (603.10f, 608.2h).
type lookingBack interface {
	collecting
	knowingObjects
	triggeringAbilities
}

// exilingObjects is how objects are exiled together (800.4a, 800.4c).
type exilingObjects interface {
	knowingObjects
	Move(m objects.ZoneChange) model.LeftZone
}

// departingObjects is how the objects of a leaving player leave with them or are exiled (800.4a).
type departingObjects interface {
	exilingObjects
	RemoveObject(id model.ObjectID)
}

// departing is what the departure of the players looked back on asks (800.4a).
type departing interface {
	collecting
	controlledReading
	quitting
	departingObjects
	exilingAfterwards
}

// playerLeaving is what a player leaving the game asks, what is looked back on included.
type playerLeaving interface {
	lookingBack
	departing
}

// leftControl is what telling who would be left controlling a permanent asks (800.4c).
type leftControl interface {
	IsPermanent(id model.ObjectID) bool // on the battlefield
	IsPhasedOut(id model.ObjectID) bool
	Controller(id model.ObjectID) model.PlayerID
	PhasedOutController(id model.ObjectID) model.PlayerID // the one it would phase in under (702.26d)
	HasLeft(p model.PlayerID) bool
}

// controlKeeping is how an object that would change to the control of a player who left doesn't (800.4b).
type controlKeeping interface {
	SetController(id model.ObjectID, p model.PlayerID) // the one no effect has changed
	LayersChanged()
}

// leftControlExiling is what exiling what left players control asks (800.4c).
type leftControlExiling interface {
	leftControl
	controlKeeping
	exilingObjects
}

// LookBack reads of the players about to leave the game what is as immediately before they do, even if something else happens at once with their leaving,
// before [Depart] (704.8): the last known information of what they own (608.2h), the abilities that trigger on their losing the game, which look back in time (603.10f),
// and the controller and abilities of each permanent, which sees what leaves as it is now (603.10a).
// So what those are, who controls them (603.3a) and what their trigger conditions read is as it is now, for the permanents that stay as for those that leave.
// The players must then leave in the same event ([Depart]): what is kept isn't taken again, and the controller of a permanent is written down over the one
// it entered the battlefield under, which only an object about to leave can bear.
func LookBack(g lookingBack, leavers []model.PlayerID) {
	if len(leavers) == 0 {
		return
	}
	g.KnowTogether(ownedBy(g, leavers))
	lost := make([]model.Event, len(leavers))
	for i, p := range leavers {
		lost[i] = model.PlayerLost{Player: p} // 603.9
	}
	g.CollectTriggered(lost)
	g.LookBackAtPermanents() // after the collecting, which forgets what was looked back at
}

// Leave has the players who leave the game at once leave it (800.4), as soon as they lose it (104.3): what is looked back on is read ([LookBack]), then they depart ([Depart]).
func Leave(g playerLeaving, leavers []model.PlayerID) {
	LookBack(g, leavers)
	Depart(g, leavers)
}

// Depart has the players who were looked back on ([LookBack]) leave the game at once (800.4). Following 800.4a, for all of them together:
//   - at once, every object they own leaves the game with them, wherever it is, even a permanent another player controls, and the effects of resolutions that give them
//     control of objects end (`EndEffectsOfLeaving`), so a permanent they stole that way goes back to the player it was controlled by before. What leaves is known as it was before
//     those effects ended (608.2h). A static ability's control effect, as that of a Control Magic they control but don't own, gives nothing once they have left
//     (the layers' modify), so the permanent goes back too;
//   - then every object on the stack they control that isn't a card, an ability, ceases to exist;
//   - then every object they still control is exiled, all together: the permanents and spells they control but don't own (Hostage Taker's card, cast from exile),
//     phased-out ones too (702.26n, [phasedOutControlledBy]).
//
// Phased-out permanents they own leave with them (702.26k); what phased out indirectly with one of them, and that another player owns, stays phased out (702.26g).
//
// A permanent that leaves the battlefield leaves combat too (506.4).
func Depart(g departing, leavers []model.PlayerID) {
	if len(leavers) == 0 {
		return
	}
	g.BeginSimultaneous() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	defer func() {
		g.LayersChanged()
		g.EndSimultaneous()
	}()
	owned := ownedBy(g, leavers)
	g.KnowTogether(owned) // they leave together, each as it was with the others there and the effects that end with them still in force (608.2h)
	for _, p := range leavers {
		g.Leave(p)
		g.EndEffectsOfLeaving(p)
	}
	g.PassMonarch()
	g.LayersChanged() // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone
	for _, id := range owned {
		g.RemoveObject(id)
	}
	for _, id := range slices.Clone(g.Stack()) {
		if g.IsAbility(id) && slices.Contains(leavers, g.Controller(id)) {
			g.RemoveObject(id)
		}
	}

	var permanents, phasedOut []model.ObjectID // only permanents they don't own are left
	for _, p := range leavers {
		permanents = append(permanents, g.ControlledBy(p)...)
		phasedOut = append(phasedOut, phasedOutControlledBy(g, p)...)
	}
	var spells []model.ObjectID
	for _, id := range g.Stack() { // only spells they don't own are left
		if slices.Contains(leavers, g.Controller(id)) {
			spells = append(spells, id)
		}
	}
	g.ExiledAfterwards(permanents)
	exileTogether(g, permanents, phasedOut, spells)
}

// ownedBy returns the objects the players own, in every zone, which leave the game with them (800.4a); abilities aren't owned.
func ownedBy(g collecting, players []model.PlayerID) []model.ObjectID {
	var owned []model.ObjectID
	for _, p := range players {
		for _, id := range slices.Concat(g.Library(p), g.Hand(p), g.Graveyard(p), g.CommandZone(p), g.Battlefield(), g.PhasedOut(), g.Stack(), g.Exiled()) { // phased-out permanents too (702.26k)
			if !g.IsAbility(id) && g.Owner(id) == p {
				owned = append(owned, id)
			}
		}
	}
	return owned
}

// phasedOutControlledBy returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own
// left, which [Depart] exiles (800.4a, 702.26n): those that no effect in force gives to another player, so that they phase in under p, the player they entered the battlefield
// under, whoever they phased out under. One that a third player's Control Magic, still in force, gave them and that phased out with it isn't theirs ([layers.Layers.PhasedOutController]).
func phasedOutControlledBy(g phasedControlReading, p model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range g.PhasedOut() {
		if g.PhasedOutController(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// ExileWhatLeftPlayersControl exiles, of the permanents whose controller changed, each one that a player who has left the game controls now (800.4c):
// the effect that gave it ended, none other gives it to a player in the game, and the player it entered the battlefield under has left.
// 800.4a ended the effects the player controlled the permanents with, and removed the objects they owned, but a permanent they didn't own that another player controlled stays
// with that player until their effect ends. A phased-out one it ends for is exiled too if it would phase in under that player (702.26n). They are exiled together, once each is found.
// changed are those permanents with who controlled each before. A permanent whose controller didn't change isn't controlled by a player who has left:
// effects give such a player nothing (800.4a, 800.4b). What would change to the control of one doesn't (800.4b, [keepControl]), so each is exiled from the control of the
// player who had it, and is last known as theirs (608.2h, 603.10a).
func ExileWhatLeftPlayersControl(g leftControlExiling, changed []objects.Controlled) {
	var exiled, phasedOut []model.ObjectID
	var kept []objects.Controlled
	for _, c := range changed {
		switch {
		case g.IsPermanent(c.ID()) && g.HasLeft(g.Controller(c.ID())):
			exiled = append(exiled, c.ID())
		case g.IsPhasedOut(c.ID()) && g.HasLeft(g.PhasedOutController(c.ID())): // it would phase in under the player who left (702.26n)
			phasedOut = append(phasedOut, c.ID())
		default:
			continue
		}
		kept = append(kept, c)
	}
	// Only once all are judged: the effect of one kept, as a Control Magic's, gives its host to a player in the game again, until both are exiled.
	for _, c := range kept {
		keepControl(g, c)
	}
	exileTogether(g, exiled, phasedOut, nil)
}

// keepControl leaves the permanent with the player who had it, as it doesn't change to the control of a player who left (800.4b): the player it entered the battlefield under,
// who left, gives way to them, and no effect in force gives it to another. Its own effects then apply as that player's.
func keepControl(g controlKeeping, c objects.Controlled) {
	g.SetController(c.ID(), c.By())
	g.LayersChanged()
}

// exileTogether exiles the permanents, the phased-out ones and the spells at once, each known as it was with the others there (608.2h).
func exileTogether(g exilingObjects, permanents, phasedOut, spells []model.ObjectID) {
	g.KnowTogether(slices.Concat(permanents, phasedOut, spells))
	for _, id := range permanents {
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
	}
	for _, id := range phasedOut {
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}, OfPhasedOut: true}) // nothing triggers on it leaving (702.26k), as it comes from no zone
	}
	for _, id := range spells {
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneExile}})
	}
}
