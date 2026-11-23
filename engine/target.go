package engine

import "slices"

// Target is an object or a player a spell or ability targets (115.1).
type Target struct {
	// Object is the targeted object; 0 for a targeted player: no object has ID 0.
	Object ObjectID
	// Player is the targeted player, if no object is targeted.
	Player PlayerID
}

// TargetObject returns the target that is the object.
func TargetObject(id ObjectID) Target { return Target{Object: id} }

// TargetPlayer returns the target that is the player.
func TargetPlayer(p PlayerID) Target { return Target{Player: p} }

// TargetKind is what a target is (115.1): a permanent, a spell or a player.
type TargetKind int

const (
	// TargetKindPermanent is "target [permanent]": a permanent on the battlefield matching the spec's filter.
	TargetKindPermanent TargetKind = iota + 1
)

// TargetSpec describes what one instance of the word "target" in a spell or ability's text can target (115.1).
type TargetSpec struct {
	Kind TargetKind
	// Filter is what the target must be, such as a creature: "target creature".
	Filter ObjectFilter
}

// ObjectFilter describes the objects matching some characteristics; its zero value matches every object.
type ObjectFilter struct {
	// Types holds the card types an object must have at least one of; the empty set allows any.
	Types TypeSet
}

// Targets returns the targets of the spell or ability on the stack (115.1), in the order of the instances of the word "target" in its text;
// nil for an object that isn't on the stack or has no target.
func (g *Game) Targets(id ObjectID) []Target {
	if !g.inZone(id, zoneStack, 0) {
		return nil
	}
	return slices.Clone(g.objects[id].targets)
}
