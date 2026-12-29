package combat

import (
	"errors"

	"mtg-engine/engine/choices"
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

// recipientOf returns what the attack is on: the planeswalker if it attacks one, the player otherwise (508.1b).
func recipientOf(a model.Attack) model.Recipient {
	if a.Planeswalker != 0 {
		return model.RecipientObject(a.Planeswalker)
	}
	return model.RecipientPlayer(a.Defender)
}

// damageTo returns the combat damage the source would deal the option, a player or a permanent.
func damageTo(source model.ObjectID, amount int, to choices.Option) model.ProposedDamage {
	return model.ProposedDamage{Source: source, Amount: amount, To: choosing.RecipientOf(to), Combat: true}
}
