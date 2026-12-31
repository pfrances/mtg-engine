// Package leaving has players leave the game (800.4a), looked back on as they do (603.10f), and exiles what a player who left would be left controlling (800.4c). It keeps nothing: what leaves is the objects' and the players'.
//
// It reads and writes the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package leaving

import (
	"slices"

	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// triggers is how the abilities that trigger on what leaves with a player are found, looked back on (603.10a, 603.10f).
type triggers interface {
	LookBackAtPermanents()
	ExiledAfterwards(permanents []model.ObjectID) // those exiled once the players' effects have ended (800.4a)
}

// zoneChanges is how the objects of a leaving player leave with them or are exiled (800.4a, 800.4c).
type zoneChanges interface {
	KnowTogether(ids []model.ObjectID) // what leaves together is known as it was (608.2h)
	Move(m objects.ZoneChange) model.LeftZone
	RemoveObject(id model.ObjectID)
}

// Asks is what leaving the game asks of the others, and, as it is one event, what closing a batch asks.
type Asks interface {
	eventbatch.Closing
	triggers
	zoneChanges
	ControlledBy(p model.PlayerID) []model.ObjectID // the permanents, in the order they entered the battlefield
	EndEffectsOfLeaving(p model.PlayerID)           // the effects of resolutions that give the player control of objects (800.4a)
	PassMonarch()                                   // if the monarch has left (726.4)
}

// LookBack reads of the players about to leave the game what is as immediately before they do, even if something else happens at once with their leaving,
// before [Depart] (704.8): the last known information of what they own (608.2h), the abilities that trigger on their losing the game, which look back in time (603.10f),
// and the controller and abilities of each permanent, which sees what leaves as it is now (603.10a).
// So what those are, who controls them (603.3a) and what their trigger conditions read is as it is now, for the permanents that stay as for those that leave.
// The players must then leave in the same event ([Depart]): what is kept isn't taken again, and the controller of a permanent is written down over the one
// it entered the battlefield under, which only an object about to leave can bear.
func LookBack(w *world.State, g Asks, leavers []model.PlayerID) {
	if len(leavers) == 0 {
		return
	}
	g.KnowTogether(ownedBy(w, leavers))
	lost := make([]model.Event, len(leavers))
	for i, p := range leavers {
		lost[i] = model.PlayerLost{Player: p} // 603.9
	}
	g.Observe(lost) // no batch records it, which would close once they have left
	g.CollectTriggered(lost)
	g.LookBackAtPermanents() // after the collecting, which forgets what was looked back at
}

// Leave has the players who leave the game at once leave it (800.4), as soon as they lose it (104.3): what is looked back on is read ([LookBack]), then they depart ([Depart]).
func Leave(w *world.State, g Asks, leavers []model.PlayerID) {
	LookBack(w, g, leavers)
	Depart(w, g, leavers)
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
func Depart(w *world.State, g Asks, leavers []model.PlayerID) {
	if len(leavers) == 0 {
		return
	}
	w.Batch.Begin() // all of it is one batch: the game settles once every object is gone, not between the effects ending and the objects leaving (800.4a, "then")
	defer func() {
		w.Layers.Changed()
		w.End(g)
	}()
	owned := ownedBy(w, leavers)
	g.KnowTogether(owned) // they leave together, each as it was with the others there and the effects that end with them still in force (608.2h)
	for _, p := range leavers {
		w.Players.Leave(p)
		g.EndEffectsOfLeaving(p)
	}
	g.PassMonarch()
	w.Layers.Changed() // what follows reads the layers: a view of another player's no longer counts them among its opponents, and what they gave is gone
	for _, id := range owned {
		g.RemoveObject(id)
	}
	for _, id := range slices.Clone(w.Objects.Stack()) {
		if w.Objects.IsAbility(id) && slices.Contains(leavers, w.Controller(id)) {
			g.RemoveObject(id)
		}
	}

	var permanents, phasedOut []model.ObjectID // only permanents they don't own are left
	for _, p := range leavers {
		permanents = append(permanents, g.ControlledBy(p)...)
		phasedOut = append(phasedOut, phasedOutControlledBy(w, p)...)
	}
	var spells []model.ObjectID
	for _, id := range w.Objects.Stack() { // only spells they don't own are left
		if slices.Contains(leavers, w.Controller(id)) {
			spells = append(spells, id)
		}
	}
	g.ExiledAfterwards(permanents)
	exileTogether(g, permanents, phasedOut, spells)
}

// ownedBy returns the objects the players own, in every zone, which leave the game with them (800.4a); abilities aren't owned.
func ownedBy(w *world.State, players []model.PlayerID) []model.ObjectID {
	var owned []model.ObjectID
	for _, p := range players {
		for _, id := range slices.Concat(w.Objects.Library(p), w.Objects.Hand(p), w.Graveyard(p), w.Objects.CommandZone(p), w.Battlefield(), w.PhasedOut(), w.Objects.Stack(), w.Objects.Exiled()) { // phased-out permanents too (702.26k)
			if !w.Objects.IsAbility(id) && w.Owner(id) == p {
				owned = append(owned, id)
			}
		}
	}
	return owned
}

// phasedOutControlledBy returns the phased-out permanents that player p, who is leaving the game, still controls once the effects that gave them control ended and what they own
// left, which [Depart] exiles (800.4a, 702.26n): those that no effect in force gives to another player, so that they phase in under p, the player they entered the battlefield
// under, whoever they phased out under. One that a third player's Control Magic, still in force, gave them and that phased out with it isn't theirs ([layers.Layers.PhasedOutController]).
func phasedOutControlledBy(w *world.State, p model.PlayerID) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range w.PhasedOut() {
		if w.Layers.PhasedOutController(w, id) == p {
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
func ExileWhatLeftPlayersControl(w *world.State, g Asks, changed []objects.Controlled) {
	var exiled, phasedOut []model.ObjectID
	var kept []objects.Controlled
	for _, c := range changed {
		switch {
		case w.Objects.Permanent(c.ID()) != nil && w.Players.HasLeft(w.Controller(c.ID())): // on the battlefield
			exiled = append(exiled, c.ID())
		case w.Objects.IsPhasedOut(c.ID()) && w.Players.HasLeft(w.Layers.PhasedOutController(w, c.ID())): // it would phase in under the player who left (702.26n)
			phasedOut = append(phasedOut, c.ID())
		default:
			continue
		}
		kept = append(kept, c)
	}
	// Only once all are judged: the effect of one kept, as a Control Magic's, gives its host to a player in the game again, until both are exiled.
	for _, c := range kept {
		keepControl(w, c)
	}
	exileTogether(g, exiled, phasedOut, nil)
}

// keepControl leaves the permanent with the player who had it, as it doesn't change to the control of a player who left (800.4b): the player it entered the battlefield under,
// who left, gives way to them, and no effect in force gives it to another. Its own effects then apply as that player's.
func keepControl(w *world.State, c objects.Controlled) {
	w.Objects.SetController(c.ID(), c.By()) // the one no effect has changed
	w.Layers.Changed()
}

// exileTogether exiles the permanents, the phased-out ones and the spells at once, each known as it was with the others there (608.2h).
func exileTogether(g zoneChanges, permanents, phasedOut, spells []model.ObjectID) {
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
