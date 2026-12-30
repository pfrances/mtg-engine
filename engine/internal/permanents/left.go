package permanents

import "mtg-engine/model"

// turnDepartures are the permanents that left the battlefield this turn, in the order they did, each as it last existed there, its controller
// the player who controlled it then: what a card looking back reads (608.2h, 608.2i).
type turnDepartures []departure

// departure is one of them.
type departure struct {
	as model.Object // what the permanent was as it left the battlefield
}

// departing is what noting the permanents that left the battlefield asks of the game.
type departing interface {
	Object(id model.ObjectID) model.Object // its last known information on the battlefield (608.2h)
	DeparturesChanged()                    // told to the layers only if they read the departures
}

// NoteLeft notes the permanents the events had leave the battlefield, as their batch closes, and returns their IDs in order:
// what was attached to one becomes unattached (701.3d).
// A phased-out permanent that leaves the game records no battlefield origin and is left out (702.26d, 702.26k).
func (pm *Permanents) NoteLeft(g departing, events []model.Event) []model.ObjectID {
	var ids []model.ObjectID
	var now turnDepartures
	for _, e := range events {
		if left, ok := e.(model.LeftZone); ok && left.From == model.ZoneBattlefield {
			ids = append(ids, left.Object)
			now = append(now, departure{as: g.Object(left.Object)})
		}
	}
	if len(now) > 0 {
		pm.departures = append(pm.departures, now...)
		g.DeparturesChanged()
	}
	return ids
}

// Left returns how many of the permanents that left the battlefield this turn match, each as it last existed there.
func (pm *Permanents) Left(v model.View, f model.ObjectFilter) int {
	n := 0
	for _, d := range pm.departures {
		if f.Matches(v, d.as) {
			n++
		}
	}
	return n
}
