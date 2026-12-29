package combat

import (
	"errors"
	"fmt"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
var ErrCantDeclareNow = errors.New("player can't declare now")

// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, that's declared twice (508.1a),
// or that a restriction in force keeps from attacking (508.1c), such as defender (702.3b), or from attacking the player or planeswalker it is declared on.
var ErrCantAttack = errors.New("permanent can't attack")

// ErrCantExert is returned when a declaration of attackers exerts a creature no rule in force lets its player exert (701.43d).
var ErrCantExert = errors.New("creature can't be exerted")

// ErrUnobeyedRequirement is returned when a declaration of attackers obeys fewer requirements to attack than it could without disobeying a restriction or paying a cost (508.1d).
var ErrUnobeyedRequirement = errors.New("a requirement to attack isn't obeyed")

// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player: the attacking player, or a player who has left the game (802.2, 800.4a).
var ErrNotDefending = errors.New("not a defending player")

// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction in force keeps it from blocking (509.1b), such as flying (702.9b),
// or too few creatures block an attacker with a minimum, such as menace (702.111b).
var ErrCantBlock = errors.New("permanent can't block that")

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
	Attacker model.ObjectID
	// Defender is the defending player (508.5): the player it attacks, or the controller of the planeswalker it attacks.
	Defender model.PlayerID
	// Planeswalker is the planeswalker it attacks, one Defender controls; 0 if it attacks the player (506.3). No object has ID 0.
	Planeswalker model.ObjectID
	// Exert has the creature exerted as it is declared, an optional cost to attack (508.1g, 701.43d). It is a choice of the declaration, which nothing reads once the creature is attacking.
	Exert bool
}

// recipient returns what the attack is on: the planeswalker if it attacks one, the player otherwise (508.1b).
func (a Attack) recipient() model.Recipient {
	if a.Planeswalker != 0 {
		return model.RecipientObject(a.Planeswalker)
	}
	return model.RecipientPlayer(a.Defender)
}

// damageTo returns the combat damage the source would deal the option, a player or a permanent.
func damageTo(source model.ObjectID, amount int, to choosing.Option) model.ProposedDamage {
	return model.ProposedDamage{Source: source, Amount: amount, To: choosing.RecipientOf(to), Combat: true}
}

// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
type Block struct {
	Blocker  model.ObjectID
	Attacker model.ObjectID
}
