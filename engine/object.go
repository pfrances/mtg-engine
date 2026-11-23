package engine

import (
	"fmt"
	"slices"
)

// CardID identifies a physical card for the whole game, whichever zone it is in and however many objects it has been (400.7).
type CardID int

// card is a physical card in the game, indexed by its ID in [Game.cards].
type card struct {
	def       *CardDef
	owner     PlayerID // the player who owns it (108.3)
	commander bool     // it is its owner's commander (903.3)
	// commandZoneCasts is the number of times its owner cast it from the command zone this game, for the commander tax (903.8).
	commandZoneCasts int
}

// zone is a zone of the game (400.1).
type zone int

const (
	zoneLibrary zone = iota + 1
	zoneHand
	zoneBattlefield
	zoneGraveyard
	zoneStack
	zoneExile
	zoneCommand
)

// ObjectID identifies an object in the game. A card that changes zones becomes a new object with a new ID (400.7), and no ID is ever used twice.
// No object has ID 0.
type ObjectID int

// object is an object in the game (109.1), indexed by its ID in [Game.objects].
// An object stays in the table once it has ceased to exist, so that what it last was can still be read (last known information, 608.2h).
type object struct {
	card CardID
	zone zone // the zone it is in, or was last in once gone
	// gone reports whether the object has ceased to exist: its card moved to another zone, becoming a new object (400.7), or left the game (800.4a).
	gone bool
	// controller is the player who controls it (108.4); for a permanent, the player whose permanent it is (110.2).
	controller PlayerID
	tapped     bool
	damage     int // the damage marked on it (120.3e), until the cleanup step (120.6)
	counters   counters
	// stayedOutOfCommandZone reports whether the owner of this commander chose to leave it in the graveyard or exile it was put into (903.9a).
	stayedOutOfCommandZone bool
	// enteredTurn is the turn it came under its controller's control; 0 for a permanent set up as there since before the game began.
	// TODO(#3): a change of control would have to reset it once control can change.
	enteredTurn int
}

// Name returns the name of the object (201.1); an object that has ceased to exist keeps the name it last had.
// It returns "" for an ID no object has had.
func (g *Game) Name(id ObjectID) string {
	if !g.known(id) {
		return ""
	}
	return g.characteristics(id).name
}

// characteristics holds what an object is (109.3): the characteristics printed on its card, as modified by what applies to it.
// Its subtypes and abilities are the slices of the card's [CardDef], which every copy of the card shares: they are read-only, so copy one before modifying it.
type characteristics struct {
	name       string
	cost       ManaCost
	supertypes SupertypeSet
	types      TypeSet
	subtypes   []string
	keywords   KeywordSet
	abilities  []Ability
	power      int
	toughness  int
}

// characteristics returns the object's characteristics, the only way the engine reads them: its card's (109.3), its power and toughness less its -1/-1 counters (122.1a, 613.4c).
// An object that has ceased to exist keeps the ones it last had (608.2h).
func (g *Game) characteristics(id ObjectID) characteristics {
	o := &g.objects[id]
	def := g.cards[o.card].def
	return characteristics{
		name:       def.Name,
		cost:       def.Cost,
		supertypes: def.Supertypes,
		types:      def.Types,
		subtypes:   def.Subtypes,
		keywords:   def.Keywords,
		abilities:  def.Abilities,
		power:      def.Power - o.counters[CounterKindMinusOneMinusOne],
		toughness:  def.Toughness - o.counters[CounterKindMinusOneMinusOne],
	}
}

// controller returns the player who controls the object (108.4), the only way the engine reads it.
func (g *Game) controller(id ObjectID) PlayerID { return g.objects[id].controller }

// owner returns the player who owns the object (108.3).
func (g *Game) owner(id ObjectID) PlayerID { return g.cards[g.objects[id].card].owner }

// isCommander reports whether the object is its owner's commander (903.3).
func (g *Game) isCommander(id ObjectID) bool { return g.cards[g.objects[id].card].commander }

// isCreature reports whether the object is a creature (302).
func (g *Game) isCreature(id ObjectID) bool { return g.characteristics(id).types.Has(CardTypeCreature) }

// dies reports whether the object is a creature that state-based actions put into its owner's graveyard:
// one with toughness 0 or less (704.5f), or with lethal damage marked on it (704.5g).
func (g *Game) dies(id ObjectID) bool {
	c := g.characteristics(id)
	return c.types.Has(CardTypeCreature) && (c.toughness <= 0 || g.objects[id].damage >= c.toughness)
}

// label returns the object's name for an error message, or its ID if no object has it.
func (g *Game) label(id ObjectID) string {
	if !g.exists(id) {
		return fmt.Sprintf("object %d", id)
	}
	return g.Name(id)
}

// exists reports whether an object with the ID exists, that is is in a zone.
func (g *Game) exists(id ObjectID) bool { return g.known(id) && !g.objects[id].gone }

// known reports whether an object has had the ID, whether it still exists or has ceased to (608.2h).
func (g *Game) known(id ObjectID) bool { return id > 0 && int(id) < len(g.objects) }

// inZone reports whether the object exists in the zone; for a zone each player has their own of, in player p's.
func (g *Game) inZone(id ObjectID, z zone, p PlayerID) bool {
	if !g.exists(id) || g.objects[id].zone != z {
		return false
	}
	return !z.isOwned() || g.owner(id) == p
}

// isOwned reports whether each player has their own zone of this kind, which holds only the cards they own (400.1, 404.2, 408.1).
func (z zone) isOwned() bool {
	switch z {
	case zoneLibrary, zoneHand, zoneGraveyard, zoneCommand:
		return true
	case zoneBattlefield, zoneStack, zoneExile:
		return false
	default:
		return false
	}
}

// newCard adds a card the owner owns to the game and returns its ID; it is in no zone until an object of it is put into one.
func (g *Game) newCard(def *CardDef, owner PlayerID, commander bool) CardID {
	g.cards = append(g.cards, card{def: def, owner: owner, commander: commander})
	return CardID(len(g.cards) - 1)
}

// putCard puts a card that is in no zone yet into the zone, on top of it, as a new object under the controller's control, and returns its ID.
// For a zone each player has their own of, it is the owner's. Once the card is in a zone, it moves only through [Game.moveObject].
func (g *Game) putCard(c CardID, z zone, controller PlayerID) ObjectID {
	g.objects = append(g.objects, object{card: c, zone: z, controller: controller, enteredTurn: g.turn})
	id := ObjectID(len(g.objects) - 1)
	if z == zoneStack {
		g.stack = append(g.stack, stackObject{id: id, source: id}) // a spell is its own source
		return id
	}
	list := g.zoneList(z, g.cards[c].owner)
	*list = append(*list, id)
	return id
}

// moveObject moves the object to the top of the zone, under the controller's control, and returns the new object it becomes (400.7).
// Every zone change goes through it. For a zone each player has their own of, it is the owner's, and the controller should be the owner.
// A permanent that leaves the battlefield leaves combat (506.4).
func (g *Game) moveObject(id ObjectID, to zone, controller PlayerID) ObjectID {
	g.removeObject(id)
	return g.putCard(g.objects[id].card, to, controller)
}

// removeObject takes the object out of its zone, so that it ceases to exist (400.7): it moves to another zone through [Game.moveObject], or leaves the game (800.4a).
// A permanent leaves combat too (506.4).
func (g *Game) removeObject(id ObjectID) {
	o := &g.objects[id]
	if o.zone == zoneStack {
		g.stack = slices.DeleteFunc(g.stack, func(s stackObject) bool { return s.id == id })
	} else {
		list := g.zoneList(o.zone, g.owner(id))
		*list = slices.DeleteFunc(*list, func(b ObjectID) bool { return b == id })
	}
	o.gone = true
	if o.zone == zoneBattlefield {
		g.combat.removeFromCombat(id)
	}
}

// zoneList returns the list of the objects in the zone, the top one last; for a zone each player has their own of, the owner's.
func (g *Game) zoneList(z zone, owner PlayerID) *[]ObjectID {
	pl := &g.players[owner]
	switch z {
	case zoneLibrary:
		return &pl.library
	case zoneHand:
		return &pl.hand
	case zoneGraveyard:
		return &pl.graveyard
	case zoneCommand:
		return &pl.commandZone
	case zoneBattlefield:
		return &g.battlefield
	case zoneStack:
		return nil // the stack holds stack objects, which putCard and removeObject handle themselves
	case zoneExile:
		return &g.exile
	default:
		return nil
	}
}

// permanent returns the permanent with the ID, or nil if no object with that ID is on the battlefield.
func (g *Game) permanent(id ObjectID) *object {
	if !g.exists(id) || g.objects[id].zone != zoneBattlefield {
		return nil
	}
	return &g.objects[id]
}

// permanentControlledBy returns the permanent with the ID if player p controls it, or nil.
func (g *Game) permanentControlledBy(p PlayerID, id ObjectID) *object {
	if perm := g.permanent(id); perm != nil && g.controller(id) == p {
		return perm
	}
	return nil
}

// permanentsControlledBy returns the permanents player p controls, in the order they entered the battlefield.
func (g *Game) permanentsControlledBy(p PlayerID) []ObjectID {
	var ids []ObjectID
	for _, id := range g.battlefield {
		if g.controller(id) == p {
			ids = append(ids, id)
		}
	}
	return ids
}
