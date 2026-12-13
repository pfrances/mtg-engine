package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/choosing"
	"mtg-engine/model"
)

// ErrCantDeclareNow is returned when a player declares attackers or blockers while the game doesn't wait on them to (508.1, 509.1).
var ErrCantDeclareNow = errors.New("player can't declare now")

// ErrCantAttack is returned when a declaration of attackers names a permanent that can't attack: one that isn't an untapped creature, or that's declared twice (508.1a).
var ErrCantAttack = errors.New("permanent can't attack")

// ErrNotDefending is returned when an attacker is declared attacking a player who isn't a defending player: the attacking player, or a player who has left the game (802.2, 800.4a).
var ErrNotDefending = errors.New("not a defending player")

// ErrCantBlock is returned when a declaration of blockers names a permanent that can't block: one that isn't an untapped creature, or that's declared twice,
// or when it blocks a creature that isn't attacking the declaring player (509.1a, 802.4a) or that a restriction in force keeps it from blocking (509.1b), such as flying (702.9b),
// or too few creatures block an attacker with a minimum, such as menace (702.111b).
var ErrCantBlock = errors.New("permanent can't block that")

// DamageStep tells the combat damage steps apart: when an attacking or blocking creature has first strike or double strike as the combat damage step begins,
// a first one is for those creatures only, and a regular one for the others follows (510.4); otherwise the only one is regular.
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

// DamageStep reports which combat damage step the game is in (510.4), or DamageStepNone outside a combat damage step.
func (g *Game) DamageStep() DamageStep { return g.combat.currentDamageStep((*combatPort)(g)) }

// Attack is a creature declared as an attacker, with the player or planeswalker it attacks (508.1b).
// In Commander, the active player may attack any opponent, so every opponent is a defending player (802.1, 802.2).
type Attack struct {
	Attacker ObjectID
	// Defender is the defending player (508.5): the player it attacks, or the controller of the planeswalker it attacks.
	Defender PlayerID
	// Planeswalker is the planeswalker it attacks, one Defender controls; 0 if it attacks the player (506.3). No object has ID 0.
	Planeswalker ObjectID
}

// DeclareAttackers has the active player declare which creatures attack and which player each attacks, as the declare attackers step begins (508.1).
// An empty declaration attacks with nothing. The active player then receives priority (508.2).
func (g *Game) DeclareAttackers(p PlayerID, attacks []Attack) error {
	attacks = slices.Clone(attacks)
	return g.act(func(g *Game) error { return g.combat.declareAttackers((*combatPort)(g), p, attacks) })
}

// recipient returns what the attack is on: the planeswalker if it attacks one, the player otherwise (508.1b).
func (a Attack) recipient() model.Recipient {
	if a.Planeswalker != 0 {
		return model.RecipientObject(a.Planeswalker)
	}
	return model.RecipientPlayer(a.Defender)
}

// damageTo returns the combat damage the source would deal the option, a player or a permanent.
func damageTo(source ObjectID, amount int, to Option) model.ProposedDamage {
	return model.ProposedDamage{Source: source, Amount: amount, To: choosing.RecipientOf(to), Combat: true}
}

// CanAttack reports whether the active player can declare the permanent as an attacker: a creature they control that [Game.DeclareAttackers] accepts,
// untapped (508.1a) and not summoning sick (302.6, 702.10b). A creature they gained control of this turn is summoning sick unless it has haste.
func (g *Game) CanAttack(id ObjectID) bool {
	return g.combat.canDeclareAsAttacker((*combatPort)(g), id)
}

// Block is a creature declared as a blocker, with the attacking creature it blocks (509.1a).
type Block struct {
	Blocker  ObjectID
	Attacker ObjectID
}

// BlockOptions returns the blocks player p may declare while the game waits on them to declare blockers (509.1), none at another time: each an untapped creature they control
// on a creature attacking them or a planeswalker they control that the rules in force let it block (509.1a-b), in the order of the attacks, then of the permanents as they entered the battlefield.
// Each is legal alone; a declaration of several must still block with each creature once and give each attacker as many blockers as it needs (509.1a, 702.111b).
func (g *Game) BlockOptions(p PlayerID) []Block { return g.combat.blockOptions((*combatPort)(g), p) }

// DeclareBlockers has a defending player declare which creatures block and which attacker each blocks, as the declare blockers step begins (509.1).
// Each attacked player declares in turn, in APNAP order (802.4); see [Game.DeclaringPlayer]. An empty declaration blocks with nothing.
// Once the last of them has declared, the active player receives priority (509.2).
func (g *Game) DeclareBlockers(p PlayerID, blocks []Block) error {
	blocks = slices.Clone(blocks)
	return g.act(func(g *Game) error { return g.combat.declareBlockers((*combatPort)(g), p, blocks) })
}
