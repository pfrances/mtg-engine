package engine

import (
	"slices"

	"mtg-engine/engine/internal/combat"
	"mtg-engine/model"
)

// The errors of a declaration of attackers or blockers, as [combat] returns them.
var (
	// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
	ErrCantDeclareNow = combat.ErrCantDeclareNow
	// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, that's declared twice (508.1a),
	// or that a restriction in force keeps from attacking (508.1c), such as defender (702.3b), or from attacking the player or planeswalker it is declared on.
	ErrCantAttack = combat.ErrCantAttack
	// ErrCantExert is returned when a declaration of attackers exerts a creature no rule in force lets its player exert (701.43d).
	ErrCantExert = combat.ErrCantExert
	// ErrUnobeyedRequirement is returned when a declaration of attackers obeys fewer requirements to attack than it could without disobeying a restriction or paying a cost (508.1d),
	// such as "attacks each combat if able".
	ErrUnobeyedRequirement = combat.ErrUnobeyedRequirement
	// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player (802.2, 800.4a).
	ErrNotDefending = combat.ErrNotDefending
	// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
	// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction in force keeps it from blocking (509.1b), such as flying (702.9b),
	// or too few creatures block an attacker with a minimum, such as menace (702.111b).
	ErrCantBlock = combat.ErrCantBlock
)

// The values of [DamageStep].
const (
	DamageStepNone        = combat.DamageStepNone        // not in a combat damage step
	DamageStepFirstStrike = combat.DamageStepFirstStrike // the first of two, for creatures with first strike or double strike (702.7b, 702.4b)
	DamageStepRegular     = combat.DamageStepRegular     // the only one, or the second of two
)

type (
	// DamageStep tells the combat damage steps apart: when an attacking or blocking creature has first strike or double strike as the combat damage step begins,
	// a first one is for those creatures only, and a second one for the others follows (510.4); otherwise there is only one.
	// The one that is only or second is the regular one: no rule names both, and Oracle does, in the reminder text of double strike, "first-strike and regular combat damage".
	DamageStep = combat.DamageStep
	// Attack is an attacking creature, or one to declare as an attacker, with the player or planeswalker it attacks (508.1b, 508.4).
	// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
	Attack = combat.Attack
	// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
	Block = combat.Block
)

// DamageStep reports which combat damage step the game is in (510.4), or DamageStepNone outside a combat damage step.
func (g *Game) DamageStep() DamageStep { return g.combat.DamageStep((*combatPort)(g)) }

// DeclareAttackers has the active player declare which creatures attack and which player each attacks, as the declare attackers step begins (508.1).
// An empty declaration attacks with nothing, which is legal only if no creature is required to attack ([Game.MustAttack]). The active player then receives priority (508.2).
// A declaration that asks for a payment ([Game.AttackCost]) has the player activate mana abilities and pay it (508.1h-j): if they don't, it is refused and reversed (508.1, 734.1),
// but for the mana abilities that can't be, which [ErrNotReversed] tells of.
func (g *Game) DeclareAttackers(p model.PlayerID, attacks []Attack) error {
	attacks = slices.Clone(attacks)
	return g.act(func(g *Game) error { return g.combat.DeclareAttackers((*combatPort)(g), p, attacks) })
}

// CanAttack reports whether the active player can declare the permanent as an attacker: a creature they control that [Game.DeclareAttackers] accepts,
// untapped (508.1a), not summoning sick (302.6, 702.10b) and kept from attacking by no restriction in force (508.1c). A creature they gained control of this turn is summoning sick unless it has haste.
func (g *Game) CanAttack(id model.ObjectID) bool {
	return g.combat.CanDeclareAsAttacker((*combatPort)(g), id)
}

// CanExert reports whether the active player may exert the permanent as they declare it attacking ([Attack].Exert, 508.1g): a creature they can declare ([Game.CanAttack])
// that a rule in force lets them exert (701.43d).
func (g *Game) CanExert(id model.ObjectID) bool {
	return g.combat.CanExert((*combatPort)(g), id)
}

// AttackCost returns what the active player has to pay to declare the attacks, the zero cost for attacks that are free (508.1h), such as {2} for each creature attacking
// the controller of a Propaganda. It counts the attacks of their creatures alone.
func (g *Game) AttackCost(attacks []Attack) model.ManaCost {
	return g.combat.AttackCost((*combatPort)(g), attacks)
}

// MustAttack reports whether every declaration of attackers [Game.DeclareAttackers] accepts holds the permanent: a creature the active player can declare ([Game.CanAttack])
// that a requirement in force has attack, such as "attacks each combat if able", by an attack that asks for no payment (508.1d).
func (g *Game) MustAttack(id model.ObjectID) bool { return g.combat.MustAttack((*combatPort)(g), id) }

// AttackOptions returns the attacks player p may declare while the game waits on them to declare attackers (508.1), none at another time: each creature they can declare ([Game.CanAttack])
// on each player or planeswalker no restriction keeps it from attacking (508.1c) and on which it obeys at least as many requirements to attack as it can without paying (508.1d), in the order of the permanents as they entered the battlefield, then of the players in turn order,
// each followed by their planeswalkers. A declaration is legal if it holds no more than one of them for each creature, and one for each creature that must attack ([Game.MustAttack]),
// and if its cost ([Game.AttackCost]) is paid. Any of them may also exert its creature if [Game.CanExert] says so.
func (g *Game) AttackOptions(p model.PlayerID) []Attack {
	return g.combat.AttackOptions((*combatPort)(g), p)
}

// BlockOptions returns the blocks player p may declare while the game waits on them to declare blockers (509.1), none at another time: each an untapped creature they control
// on a creature attacking them or a planeswalker they control that the rules in force let it block (509.1a-b), in the order of the attacks, then of the permanents as they entered the battlefield.
// It lists none on an attacker they can't block with as many creatures as it needs ([Game.MinimumBlockers]). A declaration is legal if it holds no more than one of them for each creature,
// and for each attacker it blocks, as many as that attacker needs (509.1a, 702.111b).
func (g *Game) BlockOptions(p model.PlayerID) []Block {
	return g.combat.BlockOptions((*combatPort)(g), p)
}

// MinimumBlockers returns the fewest creatures that can block the attacking creature, if any does: 1, or more for one with menace (702.111b) or with another minimum in force (509.1b).
// It returns 0 for an ID no object has had.
func (g *Game) MinimumBlockers(attacker model.ObjectID) int {
	if !g.objects.Known(attacker) {
		return 0
	}
	return g.combat.MinimumBlockers((*combatPort)(g), attacker)
}

// DeclareBlockers has a defending player declare which creatures block and which attacker each blocks, as the declare blockers step begins (509.1).
// Each attacked player declares in turn, in APNAP order (802.4); see [Game.DeclaringPlayer]. An empty declaration blocks with nothing.
// Once the last of them has declared, the active player receives priority (509.2).
func (g *Game) DeclareBlockers(p model.PlayerID, blocks []Block) error {
	blocks = slices.Clone(blocks)
	return g.act(func(g *Game) error { return g.combat.DeclareBlockers((*combatPort)(g), p, blocks) })
}
