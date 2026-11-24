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
