package model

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
	// TargetKindSpell is "target [spell]": a spell on the stack matching the spec's filter, which isn't an ability (113.1c).
	TargetKindSpell
	// TargetKindPlayer is "target player", a player still in the game (800.4a); its filter's controller restricts who, such as "target opponent".
	TargetKindPlayer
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
	// ExcludedTypes holds the card types an object must have none of, such as land: "nonland permanent".
	ExcludedTypes TypeSet
	// Supertypes holds the supertypes an object must have every one of, such as basic: "basic land card".
	Supertypes SupertypeSet
	// Subtypes holds the subtypes an object must have at least one of, such as "a Forest or Island card"; nil allows any.
	Subtypes []string
	// Controller is whom an object must be controlled by, relative to the controller of the spell or ability; the zero value allows anyone.
	Controller ControllerFilter
}

// ControllerFilter restricts the player controlling an object, relative to the player the spell or ability's text calls "you" (109.5).
type ControllerFilter int

const (
	// ControllerAny allows any controller; it is the zero value, so a filter allows any controller unless it says otherwise.
	ControllerAny ControllerFilter = iota
	// ControllerYou is "you control".
	ControllerYou
	// ControllerOpponent is "an opponent controls", the same as "you don't control" in a game where every other player is an opponent (102.3).
	ControllerOpponent
)

// IsZero reports whether the filter is the zero value, which matches every object.
func (f ObjectFilter) IsZero() bool {
	return f.Types == 0 && f.ExcludedTypes == 0 && f.Supertypes == 0 && len(f.Subtypes) == 0 && f.Controller == ControllerAny
}

// Allows reports whether the filter allows player p, for a spell or ability player you controls.
func (f ControllerFilter) Allows(p, you PlayerID) bool {
	switch f {
	case ControllerAny:
		return true
	case ControllerYou:
		return p == you
	case ControllerOpponent:
		return p != you
	default:
		return false
	}
}
