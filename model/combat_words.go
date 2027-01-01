package model

import "fmt"

// DamageStep tells the combat damage steps apart: when an attacking or blocking creature has first strike or double strike as the combat damage step begins,
// a first one is for those creatures only, and a second one for the others follows (510.4); otherwise there is only one.
// The one that is only or second is the regular one: no rule names both, and Oracle does, in the reminder text of double strike, "first-strike and regular combat damage".
type DamageStep int

const (
	DamageStepNone        DamageStep = iota // not in a combat damage step
	DamageStepFirstStrike                   // the first of two, for creatures with first strike or double strike (702.7b, 702.4b)
	DamageStepRegular                       // the only one, or the second of two
)

func (d DamageStep) String() string {
	switch d {
	case DamageStepNone:
		return "None"
	case DamageStepFirstStrike:
		return "FirstStrike"
	case DamageStepRegular:
		return "Regular"
	default:
		return fmt.Sprintf("DamageStep(%d)", int(d))
	}
}

// Attack is an attacking creature, or one to declare as an attacker, with the player or planeswalker it attacks (508.1b, 508.4).
// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
type Attack struct {
	Attacker ObjectID
	// Defender is the defending player (508.5): the player it attacks, or the controller of the planeswalker it attacks.
	Defender PlayerID
	// Planeswalker is the planeswalker it attacks, one Defender controls; 0 if it attacks the player (506.3). No object has ID 0.
	Planeswalker ObjectID
	// Exert has the creature exerted as it is declared, an optional cost to attack (508.1g, 701.43d). It is a choice of the declaration, which nothing reads once the creature is attacking.
	Exert bool
}

// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
type Block struct {
	Blocker  ObjectID
	Attacker ObjectID
}

// Fighters are two creatures that fight each other (701.14a).
type Fighters struct{ One, Other ObjectID }

// CombatDamage is combat damage dealt (510.2), with the controller of its source as it dealt it: "that creature's controller", "that opponent".
type CombatDamage struct {
	DamageDealt

	Controller PlayerID
}
