package engine

// What the player who has priority can do (117.1), listed once the game has done what it does first (117.5: state-based actions, then triggered abilities).
// Nothing is cached: every option, and its cost, is computed again from the game as it is when asked.

import (
	"errors"
	"slices"

	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoSuchWay is returned when a player casts a card in a way it can't be cast now: from the zone it is in, for the cost they name (601.2a-b).
var ErrNoSuchWay = errors.New("the card can't be cast that way")

// ActionKind is what an option has the player do.
type ActionKind int

const (
	ActionKindPass     ActionKind = iota + 1 // pass priority (117.3d)
	ActionKindPlayLand                       // play a land, a special action (116.2a, 305.1)
	ActionKindCast                           // cast a spell (601.2)
	ActionKindActivate                       // activate an activated ability that isn't a mana ability (602.2)
	ActionKindMana                           // activate a mana ability, which doesn't use the stack (605.3a-b)
)

// CastWay is one way a card can be cast now: from the zone it is in, for its mana cost (0) or the alternative cost of that kind (601.2a-b, 118.9),
// in the form that says which of its sets of characteristics the spell has (601.3e): its normal ones, a half of a split card, [model.FormFused], its Adventure, [model.FormPrototyped], the back face of a modal double-faced card (712.8b).
type CastWay struct {
	From            model.Zone
	AlternativeCost model.AlternativeCostKind
	Form            model.Form
}

// fromWhereItIs reports whether the way leaves the zone unsaid, as [CastChoices] may: the card is cast from the zone it is in.
func (w CastWay) fromWhereItIs() bool { return w.From == 0 }

// Proposal is how a player casts a card, as they choose it (601.2a-b): the way, the permission they cast it through (601.3),
// and the optional costs they pay, by index into the card's: Rout's {2} for flash. [Game.Actions] lists each a card may be cast with now,
// and [CastChoices] hands the one chosen back to [Game.CastSpell]; the value of X is chosen apart (601.2b).
type Proposal struct {
	// Way is the zone the card is cast from, the cost and the form. A zero From in [CastChoices] is the zone the card is in.
	Way CastWay
	// Via is the permission; the zero Permission in [CastChoices] is the only one that allows the way and the optional costs.
	Via      Permission
	Optional []int
}

// Action is one thing the player who has priority can do now.
type Action struct {
	// Proposal is, for ActionKindCast, how the card is cast: what to pass on in [CastChoices]. For ActionKindPlayLand only its Way.Form is set: the face to play as the land (712.9),
	// which [Game.PlayLandAs] takes.
	Proposal

	Kind   ActionKind
	Object model.ObjectID // the card to play or cast, or the permanent, card or emblem whose ability to activate
	// X is, for ActionKindCast of a spell with X in its mana cost, the values of X it may be cast with (601.3a); the player chooses one as they cast it.
	X       XValues
	Ability int // for ActionKindActivate and ActionKindMana, the index of the ability among the object's abilities, static ones included, as they are now
	// Cost is an estimate: the total cost as the game is now (601.2f), before any mode, X or target is chosen. It is what the player will pay
	// unless what they choose as they cast changes it, as the value of X does, or a reduction that depends on the targets: the cost is only
	// locked in after the targets (601.2c, 601.2f). [Game.CastCost] returns the exact cost for the choices.
	Cost Cost
	// Payable reports whether the player has the mana for it, in their pool and from the permanents they could tap for mana, choosing what each adds, and the rest of the cost,
	// which includes there being something to name for what it has them tap, sacrifice, discard or choose: Embrace Oblivion is not payable without an artifact or creature to sacrifice (118.3, 118.8, 601.2b).
	// It is payable only if something they could name is still nameable once the mana is there (601.2g-h): tapping a permanent for mana may disqualify another, as a creature
	// whose power then falls below what Savage Order asks of the one sacrificed, and a permanent to tap goes without its own mana.
	// It doesn't see an effect lasting "for as long as" that permanent is untapped (611.2b) end as it is tapped: the cost it listed payable is then refused.
	// A mana ability the game can't undo, which deals damage, as Ancient Tomb's, or sacrifices its permanent, as a Treasure's, isn't counted: with priority the game never activates it for them (see paying.manaSources).
	// It is computed for Cost, so it doesn't see what the modes and targets chosen change of it: under Elderwood Scion, Heartless Act may be
	// listed unpayable with {B}, though cast at the Scion it costs {B}; [TotalCost.Payable], which [Game.CastCost] returns, is the same check of the exact cost.
	// It doesn't look at whether there is a legal target either, nor at mana abilities with a cost of their own.
	Payable bool
	// AutoActivated is, for ActionKindMana, whether the game activates the ability itself as the player pays a cost with priority (601.2g);
	// false for one it can't undo, which deals damage or sacrifices its permanent, and which only performing this action or [Game.TapForMana] activates then.
	AutoActivated bool
}

// Actions returns what player p can do now, if they have priority: pass, play a land, cast the cards they can from any zone, in any of the ways they can,
// activate the abilities of their permanents, of the cards in their hand and of their emblems that function there (113.6, 113.6p), and, listed last, the mana abilities of their permanents (117.1d, 605.3a).
// A card that can be cast in several ways is listed once for each. [Game.Perform] does the action listed.
// Options it can't pay for are listed too, with Payable false, so that a player sees what is out of reach.
func (g *Game) Actions(p model.PlayerID) []Action {
	if !g.turn.HasPriority((*turnPort)(g), p) {
		return nil
	}
	actions := []Action{{Kind: ActionKindPass, Payable: true}}
	effects := rules.EffectsInForce((*rulesPort)(g)) // the one walk of the rules in force the call makes
	casting, spells, activating := (*castRulesPort)(g), (*spellCastingPort)(g), (*activationPort)(g)
	shared := g.castRules.castingRulesIn(casting, effects) // the rules in force, which the cards share
	activations := g.activation.activationRules(activating, effects, p)
	allows := func(id model.ObjectID) bool { return activations.allows(activating, id) }
	affords := paying.AffordingWith((*payingPort)(g), p, allows) // each offer counts on the same mana to be paid (601.2g)
	// One context for each card, for the lands it may be played as and the spells it may be cast as, which read its characteristics as a spell once (601.3, 116.2a).
	ids := g.castRules.castable(casting, p)
	ctxs := make([]castCtx, len(ids))
	for i, id := range ids {
		ctxs[i] = castCtx{p: p, id: id, shared: shared}
	}
	if g.turn.CanActAtSorcerySpeed((*turnPort)(g), p) && g.activation.hasLandPlayLeft(activating, effects, p) {
		for i, id := range ids { // a land is played from where it may be cast from, when a rule lets them (116.2a)
			for _, face := range g.castRules.landFaces(casting, &ctxs[i]) {
				actions = append(actions, Action{Kind: ActionKindPlayLand, Object: id, Way: CastWay{Form: face}, Payable: true})
			}
		}
	}
	for i, id := range ids {
		cc := &ctxs[i]
		candidates, _ := g.spellCasting.canBegin(spells, cc)
		for _, cand := range candidates {
			cand.x = cand.xs.Min() // the cheapest value of X, whose cost the offer shows
			cost, _ := g.spellCasting.costToCast(spells, cc, cand)
			actions = append(actions, Action{
				Kind: ActionKindCast, Object: id, Proposal: cand.Proposal, X: cand.xs, Cost: cost, Payable: g.spellCasting.canAffordCast(spells, cc, cand, cost, affords),
			})
		}
	}
	for _, id := range slices.Concat(g.permanents.ControlledBy((*permanentsPort)(g), p), g.objects.Hand(p), g.objects.CommandZone(p)) {
		if !g.layers.MayHaveActivation((*layersPort)(g), id) {
			continue
		}
		for i, ab := range g.characteristics(id).Abilities {
			a, ok := ab.Def.(*cardtext.ActivatedDef)
			if !ok || !a.Zones.Has(g.objects.Object(id).Zone) || !g.activation.canActivateNow(activating, p, id, a) || !activations.allows(activating, id) {
				continue
			}
			cost := activations.cost(activating, id, a, 0)
			actions = append(actions, Action{Kind: ActionKindActivate, Object: id, Ability: i, Cost: cost, Payable: affords(id, activations.payable(cost), 0)})
		}
	}
	for m := range paying.ManaAbilities((*payingPort)(g), p, allows) {
		actions = append(actions, Action{Kind: ActionKindMana, Object: m.Object, Ability: m.Ability, Cost: m.Cost, Payable: m.Payable, AutoActivated: m.AutoActivated})
	}
	return actions
}
