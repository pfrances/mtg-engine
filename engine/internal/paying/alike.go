package paying

import (
	"reflect"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// alikeReading is what telling whether two permanents are alike asks.
type alikeReading interface {
	Battlefield() []model.ObjectID
	Object(id model.ObjectID) model.Object
	Characteristics(id model.ObjectID) layers.Characteristics
}

// lookalikes tells which permanents are the same to what a cost may ask but for which is which, so that tapping one for mana is tapping another:
// their objects and characteristics are equal, and neither has a static ability that applies in a layer, whose effect has its own place in the timestamp order (613.7a).
// What singles a permanent out otherwise, as a card naming it would, it doesn't see, which the game's checks compare ([tapSampling]).
// It reads each permanent once, so it answers for the game as it was then.
type lookalikes struct {
	source model.ObjectID   // of the cost
	named  []model.ObjectID // for it
	read   map[model.ObjectID]likeness
}

// likeness is what a permanent is compared by.
type likeness struct {
	object          model.Object // with no ID
	characteristics layers.Characteristics
	apart           bool // it is like no other: the source of the cost or named for it, attached to something, with something attached to it, or with a layered static ability
}

// alike reports whether the two permanents are alike.
func (l *lookalikes) alike(g alikeReading, a, b model.ObjectID) bool {
	if l.read == nil {
		l.readAll(g)
	}
	x, y := l.read[a], l.read[b]
	return !x.apart && !y.apart && reflect.DeepEqual(x.object, y.object) && reflect.DeepEqual(x.characteristics, y.characteristics)
}

// readAll reads the permanents on the battlefield.
func (l *lookalikes) readAll(g alikeReading) {
	ids := g.Battlefield()
	l.read = make(map[model.ObjectID]likeness, len(ids))
	var hosts []model.ObjectID
	for _, id := range ids {
		o := g.Object(id)
		apart := id == l.source || slices.Contains(l.named, id) || o.AttachedTo != 0
		if o.AttachedTo != 0 {
			hosts = append(hosts, o.AttachedTo)
		}
		o.ID = 0
		c := g.Characteristics(id)
		l.read[id] = likeness{object: o, characteristics: c, apart: apart || hasLayeredStatic(c)}
	}
	for _, id := range hosts {
		host := l.read[id]
		host.apart = true
		l.read[id] = host
	}
}

// hasLayeredStatic reports whether an object with the characteristics has a static ability that applies in a layer: one of its copiable values, which
// applies in the earlier layers even once layer 6 has removed it (613.6), or one it was granted.
func hasLayeredStatic(c layers.Characteristics) bool {
	return c.Values.LayeredReach != 0 || slices.ContainsFunc(c.Abilities, func(ab cardtext.Ability) bool {
		a, ok := ab.Def.(*cardtext.StaticDef)
		return ok && a.Effect.Parts.Layers != 0
	})
}
