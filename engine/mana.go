package engine

import (
	"mtg-engine/engine/internal/paying"
	"mtg-engine/model"
)

// The errors of paying a cost and of activating a mana ability, as [paying] returns them.
var (
	// ErrNotEnoughMana is returned when a player casts a spell or activates an ability whose mana cost the mana in their pool and what their mana abilities add can't pay (118.3, 601.2g).
	ErrNotEnoughMana = paying.ErrNotEnoughMana
	// ErrNotReversed is returned, along with why, when a cast, an activation, a special action or a declaration of attackers or blockers is refused after its player activated
	// a mana ability that can't be reversed (734.1): what can't be reversed stays done. The player retains priority (734.2); a declaration is still waited for.
	ErrNotReversed = paying.ErrNotReversed
	// ErrNotEnoughLife is returned when a player activates an ability or casts a spell whose cost has them pay more life than their life total (119.4),
	// or any life when a rule in force says they can't lose life (119.8).
	ErrNotEnoughLife = paying.ErrNotEnoughLife
	// ErrNotEnoughCounters is returned when a player activates an ability whose cost removes more counters than the permanent has,
	// or than there are among the permanents the cost names (118.3).
	ErrNotEnoughCounters = paying.ErrNotEnoughCounters
	// ErrCantPutCounters is returned when a player activates an ability whose cost puts counters on its permanent, none of which a rule in force lets be put (614.17b, 601.2h).
	ErrCantPutCounters = paying.ErrCantPutCounters
	// ErrCantBeSacrificed is returned when a player activates an ability whose cost sacrifices a permanent that can't be sacrificed (101.2, 118.3).
	ErrCantBeSacrificed = paying.ErrCantBeSacrificed
	// ErrUndefinedCost is returned when a player activates an ability whose cost refers to a number that is undefined for them: that of the colors of the color identity of a commander they don't have (903.4f).
	ErrUndefinedCost = paying.ErrUndefinedCost
	// ErrIllegalPaid is returned when a player names for the cost of a spell or an ability something other than what it asks for: those to tap, to sacrifice or to return, the cards to discard or the object to choose,
	// matching what its text says, or any for a cost that has them name none (118.3, 118.8, 601.2b, 602.2b).
	ErrIllegalPaid = paying.ErrIllegalPaid
	// ErrTapped is returned when a {T} cost names a permanent that's already tapped (107.5).
	ErrTapped = paying.ErrTapped
	// ErrSummoningSick is returned when a player activates the {T} ability of a creature they haven't controlled continuously since their most recent turn began (302.6).
	ErrSummoningSick = paying.ErrSummoningSick
	// ErrNoManaAbility is returned when a player taps for mana a permanent that has no "{T}: Add ..." mana ability (605.1a).
	ErrNoManaAbility = paying.ErrNoManaAbility
	// ErrActivationCondition is returned when a player activates a mana ability whose "Activate only if" condition doesn't hold (602.5b).
	ErrActivationCondition = paying.ErrActivationCondition
	// ErrNoColorChosen is returned when a player activates a mana ability that adds mana of a color, or type of mana (106.1b), they choose without choosing one (605.3b).
	ErrNoColorChosen = paying.ErrNoColorChosen
	// ErrColorCantBeAdded is returned when a player chooses a type of mana that the mana ability they activate can't add, such as colorless for one that adds mana of any color (106.1a).
	ErrColorCantBeAdded = paying.ErrColorCantBeAdded
	// ErrColorCombination is returned when a player chooses, for a mana ability that adds mana in any combination of colors, more or fewer mana than it adds.
	ErrColorCombination = paying.ErrColorCombination
	// ErrColorNotInIdentity is returned when a player chooses a color outside their commander's color identity for an ability that adds mana of a color in it (903.4).
	ErrColorNotInIdentity = paying.ErrColorNotInIdentity
)

// ManaChoice names the mana ability a player activates and holds the choices they make as it resolves (605.3b);
// its zero value activates the first ability and makes no other choice, which is all a basic land needs.
type ManaChoice struct {
	// Ability is the index, among the permanent's abilities as they are now, static ones included, of the mana ability the player activates; 0, the first, is a basic land's only one.
	Ability int
	// Color is the color, or type of mana (106.1b), the player chooses for an ability that adds one mana of one of their choice,
	// such as Birds of Paradise's "{T}: Add one mana of any color" or Arcane Signet's "{T}: Add one mana of any color in your commander's color identity" (903.4);
	// an ability that makes no choice ignores it.
	Color model.Color
	// Combination is the mana the player chooses for an ability that adds mana in any combination of colors, such as Orb of Dragonkind's "Add two mana in any combination
	// of colors" (105.4): as many mana as it adds. Another ability ignores it.
	Combination model.Mana
}
