package engine

import "slices"

// ObjectID identifies an object in the game. A card that changes zones becomes a new object with a new ID (400.7), and no ID is ever used twice.
// No object has ID 0.
type ObjectID int

// object is an object in the game (109.1), indexed by its ID in [Game.objects].
// An object stays in the table once it has left its zone, so that what it last was can still be read (last known information, 608.2h).
type object struct {
	name  string
	owner PlayerID // the player who owns it (108.3)
	// controller is the player who controls it (108.4); for a permanent, the player whose permanent it is (110.2).
	controller    PlayerID
	onBattlefield bool
	tapped        bool
	damage        int // the damage marked on it (120.3e), until the cleanup step (120.6)
	// minusOneCounters is the number of -1/-1 counters on it, each subtracting 1 from its power and toughness (122.1a).
	minusOneCounters int
	// enteredTurn is the turn it came under its controller's control; 0 for a permanent set up as there since before the game began.
	// TODO(#3): a change of control would have to reset it once control can change.
	enteredTurn int
}

// card returns the characteristics printed on the object's card (109.3); only catalogued cards become objects.
func (o *object) card() *CardDef {
	c, _ := lookupCard(o.name)
	return c
}

// isCreature reports whether the object is a creature (302).
func (o *object) isCreature() bool { return o.card().Types.Has(CardTypeCreature) }

// power returns the object's power: its card's, less its -1/-1 counters (122.1a, 613.4c).
func (o *object) power() int { return o.card().Power - o.minusOneCounters }

// toughness returns the object's toughness: its card's, less its -1/-1 counters (122.1a, 613.4c).
func (o *object) toughness() int { return o.card().Toughness - o.minusOneCounters }

// dies reports whether the object is a creature that state-based actions put into its owner's graveyard:
// one with toughness 0 or less (704.5f), or with lethal damage marked on it (704.5g).
func (o *object) dies() bool {
	return o.isCreature() && (o.toughness() <= 0 || o.damage >= o.toughness())
}

// newObject adds the object to the table and returns its ID, which no object had before (400.7).
// It invalidates every *object taken from the table so far.
func (g *Game) newObject(o object) ObjectID {
	g.objects = append(g.objects, o)
	return ObjectID(len(g.objects) - 1)
}

// permanent returns the permanent with the ID, or nil if no object with that ID is on the battlefield.
func (g *Game) permanent(id ObjectID) *object {
	if id <= 0 || int(id) >= len(g.objects) || !g.objects[id].onBattlefield {
		return nil
	}
	return &g.objects[id]
}

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *object {
	if perm := g.permanent(id); perm != nil && perm.controller == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.battlefield {
		if g.objects[id].controller == p {
			ids = append(ids, id)
		}
	}
	return ids
}

// removeFromBattlefield takes the permanent off the battlefield; it leaves combat too (506.4).
func (g *Game) removeFromBattlefield(id ObjectID) {
	g.objects[id].onBattlefield = false
	g.battlefield = slices.DeleteFunc(g.battlefield, func(b ObjectID) bool { return b == id })
	g.combat.removeFromCombat(id)
}
