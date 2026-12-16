package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrCantCastNow is returned when a player casts a noninstant spell outside a main phase of their turn or while the stack isn't empty (117.1a).
var ErrCantCastNow = errors.New("can't cast this spell now")

// ErrCantCastLand is returned when a player tries to cast a land card, which is played instead (305.1, 305.9).
var ErrCantCastLand = errors.New("a land can't be cast")

// CastChoices holds the choices a player makes as they cast a spell or activate an ability (601.2b-c); its zero value makes none, which is all a spell without modes or targets needs.
// [Game.CastOptions] lists what can be chosen.
type CastChoices struct {
	// Proposal is the way the player casts the card, the permission and the optional costs (601.2a-b, 601.3), as an [Action] lists them;
	// its zero value is the card's mana cost, as itself, from where it is, through the only permission that allows it.
	Proposal

	// Modes are the modes the player chooses for a modal spell (601.2b), by index and in the order printed, one several times if it may be (700.2d); none for another spell.
	Modes []int
	// Targets are the targets the player chooses for the spell (601.2c): a list for each instance of the word "target" in the modes chosen, in order.
	Targets [][]Target
	// X is the value the player announces for X in the spell's mana cost or additional cost (107.3a, 601.2b); it must be 0 for a spell without one.
	X int
	// Paid is what the player names for the cost, if it asks for some (601.2b, 602.2b): the permanent to tap, those to sacrifice (118.3), or the object to choose for a spell's additional cost (118.8).
	Paid []ObjectID
}

// clone returns choices that share nothing with it.
func (c CastChoices) clone() CastChoices {
	c.Modes = slices.Clone(c.Modes)
	c.Paid = slices.Clone(c.Paid)
	c.Optional = slices.Clone(c.Optional)
	c.Targets = slices.Clone(c.Targets)
	for i := range c.Targets {
		c.Targets[i] = slices.Clone(c.Targets[i])
	}
	return c
}

// ErrIllegalX is returned when a player announces a negative value for X (107.3a), which can't be paid (107.1b),
// or a value other than 0 for a spell or ability without X in its cost (107.3).
var ErrIllegalX = errors.New("illegal value for X")

// CastSpell has the player cast a card (601.2) from the zone it is in, which a permission must allow (601.3), with the choices they make for it.
// A refusal at one of the stages of casting is a [*CastError] that says its [CastStage]; [errors.Is] and [errors.AsType] reach the reason through it:
// [ErrNoPermission], [ErrNoSuchWay] or [ErrWhichPermission], [ErrCantCastNow], [ErrCantCastLand] or a [*ProhibitedError], [ErrIllegalX],
// [ErrIllegalPaid], [ErrNotEnoughMana] or [ErrNotEnoughLife]. Other refusals, such as [ErrNoPriority] or one for the targets or the modes, aren't a [*CastError].
func (g *Game) CastSpell(p PlayerID, id ObjectID, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error {
		return g.spellCasting.castSpell((*spellCastingPort)(g), p, id, choices, castMode{})
	})
}

// TotalCost is the total cost of a spell for the choices it would be cast with (601.2f), and whether the player can pay it.
type TotalCost struct {
	Cost Cost
	// Payable is [Action.Payable] for Cost: the one check of whether the player has the mana and the rest of the cost, which [Game.Actions] makes of the estimate.
	Payable bool
}

// CastCost returns the total cost of the card if player p cast it with the choices (601.2f): the spell proposed, its modes, X and targets announced
// and checked as [Game.CastSpell] does them (601.2a-e), which they may change, as a cost effect for the spells that target a permanent does,
// and whether p can pay it as [Action.Payable] says (601.2g-h): Diplomatic Relations listed payable at {2}{G} may not be when it targets Charix, the Raging Isle, then {4}{G}.
// It is exact where [Action.Cost], determined before any target, is an estimate. It doesn't check that p has priority,
// nor that what choices.Paid names for the spell's additional cost is legal, which [Game.CastSpell] refuses with [ErrIllegalPaid],
// and it changes nothing: the card stays where it is. A refusal is the one [Game.CastSpell] would return before payment: up to 601.2e,
// or a value of X for a total cost without X (107.3, 118.9d).
func (g *Game) CastCost(p PlayerID, id ObjectID, choices CastChoices) (TotalCost, error) {
	if err := g.checkInGame(p); err != nil {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	if !g.objects.Exists(id) {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), refused(CastStagePermission, ErrNoPermission))
	}
	cc := newCastCtx(p, id)
	cand, _, err := g.spellCasting.propose((*spellCastingPort)(g), cc, choices.clone()) // 601.3, 601.2b-e
	if err != nil {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	cost, _ := g.spellCasting.costToCast((*spellCastingPort)(g), cc, cand) // 601.2f
	if !legalX(cost, choices.X) {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), refused(CastStageCost, ErrIllegalX)) // X for a total cost without X (107.3, 118.9d)
	}
	return TotalCost{Cost: cost, Payable: g.spellCasting.canAffordCast((*spellCastingPort)(g), cc, cand, cost, g.mana.manaAvailable((*costsPort)(g), p))}, nil
}

// costStage returns the stage of casting at which [costs.checkCost] refuses a cost with the error.
func costStage(err error) CastStage {
	if errors.Is(err, ErrIllegalX) {
		return CastStageCost // X for a total cost without X (107.3)
	}
	return CastStagePayment
}

// spellAbilityIn returns the spell ability an instant or sorcery with the characteristics has (113.3a), which it follows as it resolves (608.2);
// nil for one without one, and for a permanent spell, which has none (113.3a).
func spellAbilityIn(c layers.Characteristics) *cardtext.SpellDef {
	if !c.Types.Has(CardTypeInstant) && !c.Types.Has(CardTypeSorcery) {
		return nil
	}
	for _, h := range c.Abilities {
		if a, ok := h.Def.(*cardtext.SpellDef); ok {
			return a
		}
	}
	return nil
}

// Stack returns the objects on the stack, from the bottom up: the last one is on top (405.2).
// A triggered ability on the stack is an object of its own (113.1c), named after its source; see [Game.Source].
func (g *Game) Stack() []ObjectID { return slices.Clone(g.objects.Stack()) }

// Source returns the source of the object (113.7): for an ability on the stack, the object whose ability it is, which may have ceased to exist since;
// for any other object, the object itself. It returns 0 for an ID no object has had.
func (g *Game) Source(id ObjectID) ObjectID {
	if !g.objects.Known(id) {
		return 0
	}
	if g.objects.IsAbility(id) {
		return g.objects.Object(id).Source
	}
	return id
}

// notAsAdventure covers a spell that isn't cast as its Adventure: a card exiled on an adventure can't be cast as the Adventure again (716.3d).
func notAsAdventure(_ model.View, c model.Casting) bool { return c.Spell.Form != model.FormAdventure }
