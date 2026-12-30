package engine

// What the player who has priority can do (117.1), listed once the game has done what it does first (117.5: state-based actions, then triggered abilities).
// Nothing is cached: every option, and its cost, is computed again from the game as it is when asked.

import (
	"slices"

	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/spellcast"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ActionKind is what an option has the player do.
type ActionKind int

const (
	ActionKindPass       ActionKind = iota + 1 // pass priority (117.3d)
	ActionKindPlayLand                         // play a land, a special action (116.2a, 305.1)
	ActionKindCast                             // cast a spell (601.2)
	ActionKindActivate                         // activate an activated ability that isn't a mana ability (602.2)
	ActionKindMana                             // activate a mana ability, which doesn't use the stack (605.3a-b)
	ActionKindSuspend                          // suspend a card, a special action (116.2f, 702.62a)
	ActionKindTurnFaceUp                       // turn a face-down permanent face up, a special action (116.2b, 701.40b)
)

// Action is one thing the player who has priority can do now.
type Action struct {
	// Proposal is, for ActionKindCast, how the card is cast: what to pass on in [CastChoices]. For ActionKindPlayLand only its Way.Form is set: the face to play as the land (712.9),
	// which [Game.PlayLandAs] takes.
	spellcast.Proposal

	Kind    ActionKind
	Object  model.ObjectID // the card to play, cast or suspend, the permanent to turn face up, or the permanent, card or emblem whose ability to activate
	Ability int            // for ActionKindActivate and ActionKindMana, the index of the ability among the object's abilities, static ones included, as they are now
	// Cost is an estimate: the total cost as the game is now (601.2f), before any mode, X or target is chosen; for ActionKindSuspend, the suspend cost (702.62a), and for ActionKindTurnFaceUp, the mana cost of the card (701.40b). It is what the player will pay
	// unless what they choose as they cast changes it, as the value of X does, or a reduction that depends on the targets: the cost is only
	// locked in after the targets (601.2c, 601.2f). [Game.CastCost] returns the exact cost for the choices.
	Cost model.Cost
	// Payable reports whether the player has the mana for it, in their pool and from the permanents they could tap for mana, choosing what each adds, and the rest of the cost,
	// which includes there being something to name for what it has them tap, sacrifice, return, discard or choose: Embrace Oblivion is not payable without an artifact or creature to sacrifice (118.3, 118.8, 601.2b).
	// It is payable only if something they could name is still nameable once the mana is there (601.2g-h): tapping a permanent for mana may disqualify another, as a creature
	// whose power then falls below what Savage Order asks of the one sacrificed, and a permanent to tap goes without its own mana.
	// It doesn't see an effect lasting "for as long as" that permanent is untapped (611.2b) end as it is tapped: the cost it listed payable is then refused.
	// A mana ability the game can't undo, which deals damage, as Ancient Tomb's, pays life, as Spire of Industry's, or sacrifices its permanent, as a Treasure's, isn't counted: with priority the game never activates it for them (see paying.manaSources).
	// It is computed for Cost, so it doesn't see what the modes and targets chosen change of it: under Elderwood Scion, Heartless Act may be
	// listed unpayable with {B}, though cast at the Scion it costs {B}; [TotalCost.Payable], which [Game.CastCost] returns, is the same check of the exact cost.
	// It doesn't look at whether there is a legal target either.
	Payable bool
	// AutoActivated is, for ActionKindMana, whether the game activates the ability itself as the player pays a cost with priority (601.2g);
	// false for one it can't undo, which deals damage, pays life or sacrifices its permanent, and which only performing this action or [Game.TapForMana] activates then.
	AutoActivated bool
}

// Actions returns what player p can do now, if they have priority: pass, play a land, cast the cards they can from any zone, in any of the ways they can,
// suspend the cards in their hand (702.62a), turn their manifested permanents face up (701.40b), activate the abilities of their permanents, of the cards in their hand and graveyard and of their emblems that function there (113.6, 113.6p), and, listed last, the mana abilities of their permanents (117.1d, 605.3a).
// A card that can be cast in several ways is listed once for each. [Game.Perform] does the action listed.
// Options it can't pay for are listed too, with Payable false, so that a player sees what is out of reach.
func (g *Game) Actions(p model.PlayerID) []Action {
	if !g.turn.HasPriority((*turnPort)(g), p) {
		return nil
	}
	actions := []Action{{Kind: ActionKindPass, Payable: true}}
	effects := rules.EffectsInForce((*rulesPort)(g)) // the one walk of the rules in force the call makes
	port := (*activatingPort)(g)
	activations := activating.RulesFor(port, effects, p)
	allows := func(id model.ObjectID) bool { return activations.Allows(port, id, false) } // mana abilities
	affords := paying.AffordingWith((*payingPort)(g), p, allows)                          // each offer counts on the same mana to be paid (601.2g)
	listing := g.casting.List((*castingPort)(g), p, effects)                              // the lands each card may be played as and the spells it may be cast as share what they read of it
	if g.turn.CanActAtSorcerySpeed((*turnPort)(g), p) && activating.HasLandPlayLeft(port, effects, p) {
		g.casting.Lands((*castingPort)(g), listing, func(id model.ObjectID, face model.Form) {
			actions = append(actions, Action{Kind: ActionKindPlayLand, Object: id, Way: spellcast.Way{Form: face}, Payable: true})
		})
	}
	g.casting.Spells((*castingPort)(g), listing, affords, func(o casting.Offer) {
		actions = append(actions, Action{Kind: ActionKindCast, Object: o.Object, Proposal: o.Proposal, Cost: o.Cost, Payable: o.Payable})
	})
	activating.Suspensions(port, effects, p, g.objects.Hand(p), func(id model.ObjectID, cost model.Cost, pay payment.Payment) {
		actions = append(actions, Action{Kind: ActionKindSuspend, Object: id, Cost: cost, Payable: affords(id, pay, 0)})
	})
	permanents := g.permanents.ControlledBy((*permanentsPort)(g), p)
	activating.TurnFaceUps(port, effects, p, permanents, func(id model.ObjectID, cost model.Cost, pay payment.Payment) {
		actions = append(actions, Action{Kind: ActionKindTurnFaceUp, Object: id, Cost: cost, Payable: affords(id, pay, 0)})
	})
	for _, id := range slices.Concat(permanents, g.objects.Hand(p), g.objects.Graveyard(p), g.objects.CommandZone(p)) {
		if !g.layers.MayHaveActivation((*layersPort)(g), id) {
			continue
		}
		for i, ab := range g.characteristics(id).Abilities {
			a, ok := ab.Def.(*cardtext.ActivatedDef)
			if !ok || !a.Zones.Has(g.objects.Object(id).Zone) || activating.Restriction(port, p, id, a, ab.Key) != nil || !activations.Allows(port, id, a.Loyalty) {
				continue
			}
			cost := activations.Cost(port, id, a, 0)
			actions = append(actions, Action{Kind: ActionKindActivate, Object: id, Ability: i, Cost: cost, Payable: affords(id, activations.Payable(cost, id), 0)})
		}
	}
	for m := range paying.ManaAbilities((*payingPort)(g), p, allows) {
		actions = append(actions, Action{Kind: ActionKindMana, Object: m.Object, Ability: m.Ability, Cost: m.Cost, Payable: m.Payable, AutoActivated: m.AutoActivated})
	}
	return actions
}
