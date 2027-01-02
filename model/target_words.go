package model

// Target is an object or a player a spell or ability targets (115.1).
type Target struct {
	// Object is the targeted object; 0 for a targeted player: no object has ID 0.
	Object ObjectID
	// Player is the targeted player, if no object is targeted. Of a permanent that is a target for each opponent ([TargetInstance.ForEachOpponent]),
	// it is the opponent it is the target for, who must still control it as the spell or ability resolves (608.2b).
	Player PlayerID
}

// TargetObject returns the target that is the object.
func TargetObject(id ObjectID) Target { return Target{Object: id} }

// TargetPlayer returns the target that is the player.
func TargetPlayer(p PlayerID) Target { return Target{Player: p} }

// TargetKind is what a target is (115.1-2).
type TargetKind int

const (
	// TargetKindPermanent is "target [permanent]": a permanent on the battlefield matching the spec's filter, which a target is unless the text says otherwise (115.2).
	TargetKindPermanent TargetKind = iota + 1
	// TargetKindSpell is "target [spell]": a spell on the stack matching the spec's filter, which isn't an ability (113.1c).
	TargetKindSpell
	// TargetKindPlayer is "target player", a player still in the game (102.1, 800.4), whom the spec's Player says: "target opponent".
	TargetKindPlayer
	// TargetKindAbility is "target [activated or triggered ability]": an ability on the stack (113.1c).
	TargetKindAbility
	// TargetKindTriggeredAbility is "target triggered ability": an ability on the stack that triggered (113.3c), a copy of one included (707.10).
	TargetKindTriggeredAbility
	// TargetKindCard is "target [card] in [a zone]": a card matching the spec's filter in the spec's zone, a graveyard or exile.
	TargetKindCard
)

// Share is what one target receives of what is divided among the targets (601.2d).
type Share[R any] struct {
	To     R
	Amount int
}
