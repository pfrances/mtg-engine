package engine

import (
	"slices"

	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrCantCastNow is returned when a player casts a noninstant spell outside a main phase of their turn or while the stack isn't empty (117.1a).
var ErrCantCastNow = casting.ErrCantCastNow

// ErrIllegalTimes is returned when a player announces a number of times to pay an optional cost that is negative or above 65536, the most the engine counts,
// or more numbers than the spell has costs paid any number of times, or any for an ability (601.2b).
var ErrIllegalTimes = rules.ErrIllegalTimes

// ErrNotAnOpponent is returned when a player paying the gift cost of a spell chooses no opponent of theirs still in the game (702.174a).
var ErrNotAnOpponent = casting.ErrNotAnOpponent

// ErrCantCastLand is returned when a player tries to cast a land card, which is played instead (305.1, 305.9).
var ErrCantCastLand = casting.ErrCantCastLand

// ErrNoPermission is returned when no rule allows the player to cast the card from the zone it is in, as they cast it (601.3):
// none covers it, or none allows its mana value.
var ErrNoPermission = casting.ErrNoPermission

// ErrWhichPermission is returned when a player doesn't say which permission they cast a card through, and several allow the way they cast it.
var ErrWhichPermission = casting.ErrWhichPermission

// ErrNoSuchWay is returned when a player casts a card in a way it can't be cast now: from the zone it is in, for the cost they name (601.2a-b).
var ErrNoSuchWay = casting.ErrNoSuchWay

// CastChoices holds the choices a player makes as they cast a spell or activate an ability (601.2b-d); its zero value makes none, which is all a spell without modes or targets needs.
// [Game.CastOptions] lists what can be chosen.
type CastChoices struct {
	// Proposal is the way the player casts the card, the permission, the additional cost chosen and the optional costs paid once (601.2a-b, 601.3), as an [Action] lists them;
	// its zero value is the card's mana cost, as itself, from where it is, through the only permission that allows it.
	spellcast.Proposal

	// Announced is what they announce then: the modes, the targets and their division, the value of X, the number of times they pay each cost paid any number of times,
	// the opponent they promise a gift and what they name for the cost (601.2b-d, 602.2b).
	spellcast.Announced
}

// clone returns choices that share nothing with it.
func (c CastChoices) clone() CastChoices {
	c.Modes = slices.Clone(c.Modes)
	c.Paid = slices.Clone(c.Paid)
	c.Times = slices.Clone(c.Times)
	c.Optional = slices.Clone(c.Optional)
	c.Targets = slices.Clone(c.Targets)
	for i := range c.Targets {
		c.Targets[i] = slices.Clone(c.Targets[i])
	}
	c.Division = slices.Clone(c.Division)
	for i := range c.Division {
		c.Division[i] = slices.Clone(c.Division[i])
	}
	return c
}

// CastSpell has the player cast a card (601.2) from the zone it is in, which a permission must allow (601.3), with the choices they make for it.
// It is [Game.Perform] of the cast with those choices given at once rather than asked.
// A refusal at one of the stages of casting is a [*spellcast.Error] that says its [spellcast.Stage]; [errors.Is] and [errors.AsType] reach the reason through it:
// [ErrNoPermission], [ErrNoSuchWay] or [ErrWhichPermission], [ErrCantCastNow], [ErrCantCastLand] or a [*spellcast.ProhibitedError], [ErrIllegalX], [ErrIllegalTimes],
// [ErrNotAnOpponent], [ErrIllegalPaid], [ErrNotEnoughMana] or [ErrNotEnoughLife]. Other refusals, such as [ErrNoPriority] or one for the targets, the division or the modes, aren't a [*spellcast.Error].
func (g *Game) CastSpell(p model.PlayerID, id model.ObjectID, chosen CastChoices) error {
	chosen = chosen.clone()
	return g.act(castingSpell{player: p, card: id, choices: chosen})
}

// TotalCost is the total cost of a spell for the choices it would be cast with (601.2f), and whether the player can pay it.
type TotalCost struct {
	Cost model.Cost
	// Payable is [Action.Payable] for Cost: the one check of whether the player has the mana and the rest of the cost, which [Game.Actions] makes of the estimate.
	Payable bool
}

// CastCost returns the total cost of the card if player p cast it with the choices (601.2f): the spell proposed, its modes, X and targets announced
// and checked as [Game.CastSpell] does them (601.2a-e), which they may change, as a cost effect for the spells that target a permanent does,
// and whether p can pay it as [Action.Payable] says (601.2g-h): Diplomatic Relations listed payable at {2}{G} may not be when it targets Charix, the Raging Isle, then {4}{G}.
// It is exact where [Action.Cost], determined before any target, is an estimate. It doesn't check that p has priority,
// nor that what chosen.Paid names for the spell's total cost is legal, which [Game.CastSpell] refuses with [ErrIllegalPaid],
// and it changes nothing: the card stays where it is. A refusal is the one [Game.CastSpell] would return before payment: up to 601.2e,
// or a value of X for a total cost without X (107.3, 118.9d).
func (g *Game) CastCost(p model.PlayerID, id model.ObjectID, chosen CastChoices) (TotalCost, error) {
	proposed := chosen.clone()
	cost, payable, err := g.casting.Cost(&g.world, (*asks)(g), p, id, proposed.Proposal, proposed.Announced)
	if err != nil {
		return TotalCost{}, err
	}
	return TotalCost{Cost: cost, Payable: payable}, nil
}

// spellAbilityIn returns the spell ability an instant or sorcery with the characteristics has (113.3a), which it follows as it resolves (608.2);
// nil for one without one, and for a permanent spell, which has none (113.3a).
func spellAbilityIn(c layers.Characteristics) *cardtext.SpellDef {
	if !c.Types.Has(model.CardTypeInstant) && !c.Types.Has(model.CardTypeSorcery) {
		return nil
	}
	for _, ab := range c.Abilities {
		if a, ok := ab.Def.(*cardtext.SpellDef); ok {
			return a
		}
	}
	return nil
}

// Stack returns the objects on the stack, from the bottom up: the last one is on top (405.2).
// A triggered ability on the stack is an object of its own (113.1c), named after its source ([Object.Source]).
func (g *Game) Stack() []model.ObjectID { return slices.Clone(g.world.Objects.Stack()) }

// source returns the source of the object (113.7): for an ability on the stack, the object whose ability it is, which may have ceased to exist since;
// for any other object, the object itself.
func (g *Game) source(id model.ObjectID) model.ObjectID {
	if g.world.Objects.IsAbility(id) {
		return g.world.Objects.Object(id).Source
	}
	return id
}
