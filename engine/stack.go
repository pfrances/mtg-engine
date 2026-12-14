package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/replacement"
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
	// Paid is the permanent to sacrifice, or the object to choose, for the spell's additional cost, if it has one of those (118.8, 601.2b, 601.2h).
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
// [ErrNotEnoughMana] or [ErrNotEnoughLife]. Other refusals, such as [ErrNoPriority] or one for the targets or the modes, aren't a [*CastError].
func (g *Game) CastSpell(p PlayerID, id ObjectID, choices CastChoices) error {
	choices = choices.clone()
	return g.act(func(g *Game) error { return g.castSpell(p, id, choices, castMode{}) })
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
	cand, _, err := g.propose(cc, choices.clone()) // 601.3, 601.2b-e
	if err != nil {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	cost, _ := g.costToCast(cc, cand) // 601.2f
	if !legalX(cost, choices.X) {
		return TotalCost{}, fmt.Errorf("costing %s: %w", g.targeting.label((*targetingPort)(g), id), refused(CastStageCost, ErrIllegalX)) // X for a total cost without X (107.3, 118.9d)
	}
	return TotalCost{Cost: cost, Payable: g.canAffordCast(cc, cand, cost, g.manaAvailable(p))}, nil
}

// castSpell is the one sequence of 601.2 (601.2a-i), whether the player casts with priority or as an effect has them cast a spell as another resolves (608.2g):
// the mode says which, and is the only thing that differs. The choices are those the player made, or the Chooser made for them.
func (g *Game) castSpell(p PlayerID, id ObjectID, choices CastChoices, mode castMode) error {
	if err := g.checkInGame(p); err != nil {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	if !mode.duringResolution && !g.turn.HasPriority((*turnPort)(g), p) {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), ErrNoPriority) // 117.1; 608.2g needs none
	}
	if !g.objects.Exists(id) {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), refused(CastStagePermission, ErrNoPermission)) // it is nowhere a permission could name
	}
	cc := newCastCtxIn(p, id, mode)
	if mode.granted != nil {
		choices.Via = Permission{mode.granted.Ref} // through it and no other (608.2g)
	}
	cand, choices, err := g.propose(cc, choices) // 601.3, 601.2b-e
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	if err = g.checkPaid(p, id, cand.Way.Form, choices.Paid); err != nil { // what they name to pay doesn't depend on the mana, so it is checked before mana abilities are activated
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	total, applied := g.costToCast(cc, cand) // 601.2f, with the modes and targets chosen
	cost := g.payable(cc, total, cand)       // 609.4b
	if err = g.checkAffordable(p, id, cost, choices.X); err != nil {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	cost, err = g.payWithManaAbilities(p, id, cost, choices.X, false) // 601.2b, 601.2g
	if err != nil {
		return fmt.Errorf("casting %s: %w", g.targeting.label((*targetingPort)(g), id), err)
	}
	g.putOnStack(p, cand, choices, cost, applied, mode)
	return nil
}

// checkCostAtStage returns what [Game.checkCost] refuses the cost with, as a [CastError] at the stage of casting it is refused at.
func (g *Game) checkCostAtStage(p PlayerID, id ObjectID, c payment, x int, sources []manaSource) error {
	if err := g.checkCost(p, id, c, x, sources); err != nil {
		return refused(costStage(err), err)
	}
	return nil
}

// costStage returns the stage of casting at which [Game.checkCost] refuses a cost with the error.
func costStage(err error) CastStage {
	if errors.Is(err, ErrIllegalX) {
		return CastStageCost // X for a total cost without X (107.3)
	}
	return CastStagePayment
}

// putOnStack moves the object player p casts to the top of the stack as their spell (601.2a), with the targets they chose (601.2c),
// and has them pay its total cost (601.2h), the cost determined before it moved (601.2f), after which it becomes cast (601.2i);
// they then receive priority (117.3c), unless the spell is cast as another resolves, when no player does (608.2g).
// It records the spell as cast this turn, through the permission it is cast through, and a commander cast from the command zone against its tax (903.8).
// The effects its cost applied are used up once the cost is paid (611.2f): the spell is on the stack, where they bind to it, and its cost is determined (601.2f);
// no player gets priority until it is cast (601.2g allows only mana abilities in between), so doing it here can't be told from doing it as it moves.
// A cast that is refused returns before this, and uses nothing up.
func (g *Game) putOnStack(p PlayerID, cand candidate, choices CastChoices, cost payment, applied appliedEffects, mode castMode) {
	id := cand.id
	if cand.Way.From == zoneCommand {
		g.objects.CountCommandZoneCast(id)
	}
	record := objects.CastRecord{Modes: choices.Modes, Targets: choices.Targets, X: choices.X, AlternativeCost: cand.Way.AlternativeCost, Paid: choices.Paid, LifeSymbols: cost.phyrexianLife / phyrexianLife, Replacements: replacement.ForPermission(cand.perm.Mod.ExileInstead, cand.perm.View.Source(), cand.perm.View.You())}
	spell := g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: id, Enters: g.castState(id, p, cand.Way), Cast: record}).Became // 601.2a-c, 601.3e, 702.103b: what it was evaluated as
	g.recordTargeted(spell)                                                                                                                 // 601.2c
	g.payCost(p, spell, cost, choices.X)
	if cost.SacrificeN.N > 0 {
		g.sacrificeAsCost(choices.Paid...) // 601.2h
	}
	g.castThisTurn = append(g.castThisTurn, spellCast{player: p, spell: g.view(spell, p).Object(spell), via: cand.perm.Ref})
	for e := range applied.ids() {
		g.effects.endAt((*effectsPort)(g), usedUp(e)) // 611.2f
	}
	g.batch.record((*batchPort)(g), model.SpellCast{Spell: spell}) // 601.2i
	if !mode.duringResolution {
		g.turn.RetainPriority((*turnPort)(g)) // 608.2g: no player receives priority as a spell is cast as another resolves
	}
}

// setChoices gives the spell or ability on the stack the modes chosen (601.2b, 603.3c) and makes the objects and players chosen its targets (601.2c, 603.3d),
// recording each object becoming a target as an event, once for an object chosen for several instances of the word "target".
func (g *Game) setChoices(id ObjectID, modes []int, targets [][]Target) {
	g.objects.SetChoices(id, modes, targets)
	g.recordTargeted(id)
}

// recordTargeted records each object the spell or ability on the stack targets becoming its target as an event (601.2c, 603.3d),
// once for an object chosen for several instances of the word "target".
func (g *Game) recordTargeted(id ObjectID) {
	all := slices.Concat(g.objects.Object(id).Cast().Targets...)
	g.batch.begin()
	for i, t := range all {
		if t.Object != 0 && !slices.ContainsFunc(all[:i], func(o Target) bool { return o.Object == t.Object }) {
			g.batch.record((*batchPort)(g), model.BecameTarget{Object: t.Object, Of: id})
		}
	}
	g.batch.end((*batchPort)(g))
}

// pay has player p pay the cost from their mana pool, which can pay it (118.3a): each symbol with mana of its own type, the generic part with the mana they choose.
// The object is what it is the cost of.
func (g *Game) pay(p PlayerID, id ObjectID, cost ManaCost) {
	g.players.SpendMana(p, cost.Symbols)
	if cost.Generic == 0 {
		return
	}
	c := Choice{Player: p, Object: id, Purpose: model.Purpose{Action: model.ActionPayMana}, Least: cost.Generic, Most: cost.Generic}
	pool := g.players.Pool(p)
	for _, color := range [...]Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		c.Options = append(c.Options, slices.Repeat([]Option{{Kind: OptionKindMana, Color: color}}, pool[color])...)
	}
	var generic Mana
	for _, o := range g.choose(c) {
		generic[o.Color]++
	}
	g.players.SpendMana(p, generic)
}

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (g *Game) resolveTop() {
	top := g.objects.Stack()[len(g.objects.Stack())-1]
	ability := g.objects.Object(top).Ability()
	if ability == nil {
		ability = targetingIn(g.characteristics(top))
	}
	g.resolving = true
	switch {
	case g.objects.IsAbility(top):
		g.resolve(top, ability)
		g.zoneChanges.removeObject((*zoneChangesPort)(g), top) // 608.2n: an ability ceases to exist
	case g.isAuraSpell(top):
		g.resolveAura(top) // 608.3b-c
	case g.characteristics(top).Types.IsPermanent():
		perm := g.zoneChanges.move((*zoneChangesPort)(g), g.asPermanent(top)).Became // 608.3a
		if g.objects.Object(perm).Cast().AlternativeCost == model.AlternativeCostKindWarp {
			g.triggers.createDelayed((*triggersPort)(g), perm, g.controller(perm), warpExile(perm)) // 702.185a
		}
	default:
		g.resolve(top, ability)
		switch {
		case g.isAdventure(top):
			card := g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: top, Enters: layers.ObjectState{Zone: zoneExile}}).Became
			g.effects.create((*effectsPort)(g), top, g.controller(top), model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{{
				Scope: model.TheseObjects{card},
				Mod:   model.CastPermission{From: zoneExile, Spells: notAsAdventure}, // 716.3d
			}}})
		default:
			g.zoneChanges.move((*zoneChangesPort)(g), objects.ZoneMove{ID: top, Enters: layers.ObjectState{Zone: zoneGraveyard}}) // 608.2n
		}
	}
	g.resolving = false
	g.turn.AfterResolving((*turnPort)(g)) // 117.3b
}

// asPermanent returns the move of the permanent spell resolving onto the battlefield (608.3a): it enters in the state it has on the stack, under its
// controller's control, in the form it was cast in (719.3b) and still what its cast made it (400.7a), with the costs paid to cast it (400.7d), the life paid for its Phyrexian mana symbols included.
// The rest of its cast isn't the permanent's: its X is 0 (107.3m), and it has no modes, targets, or replacement effects of the permission it was cast through.
func (g *Game) asPermanent(id ObjectID) objects.ZoneMove {
	o := g.objects.Object(id)
	st, cast := o.ObjectState, o.Cast()
	st.Zone = zoneBattlefield
	return objects.ZoneMove{ID: id, Enters: st, Cast: objects.CastRecord{AlternativeCost: cast.AlternativeCost, Paid: cast.Paid, LifeSymbols: cast.LifeSymbols}}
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

// isAdventure reports whether the spell was cast as an Adventure (716.3).
func (g *Game) isAdventure(id ObjectID) bool {
	return g.objects.Object(id).Form == model.FormAdventure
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

// notAsAdventure covers a spell that isn't cast as its Adventure: a card exiled on an adventure is cast as the creature, not as the Adventure again (716.3d).
func notAsAdventure(_ model.View, c model.Casting) bool { return c.Spell.Form != model.FormAdventure }
