package engine

// What the player who has priority can do (117.1), listed once the game has done what it does first (117.5: state-based actions, then triggered abilities).
// Nothing is cached: every option, and its cost, is computed again from the game as it is when asked.

import (
	"slices"

	"mtg-engine/engine/internal/activating"
	"mtg-engine/engine/internal/casting"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/payment"
	"mtg-engine/engine/internal/permanents"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/special"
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
	ActionKindTurnFaceUp                       // turn a face-down permanent face up, a special action (116.2b, 701.40b, 702.37e)
)

// Action is one thing the player who has priority can do now.
type Action struct {
	// Proposal is, for ActionKindCast, how the card is cast: what to pass on in [CastChoices]. For ActionKindPlayLand only its Way.Form is set: the face to play as the land (712.9),
	// which [Game.PlayLandAs] takes.
	spellcast.Proposal

	Kind    ActionKind
	Object  model.ObjectID  // the card to play, cast or suspend, the permanent to turn face up, or the permanent, card or emblem whose ability to activate
	Ability model.AbilityID // for ActionKindActivate and ActionKindMana, which of the object's abilities
	// ByMorph is, for ActionKindTurnFaceUp, whether the player pays the permanent's morph cost (702.37e) rather than the mana cost of its manifested card (701.40b): a manifested card with morph has both (701.40c).
	ByMorph bool
	// Cost is an estimate: the total cost as the game is now (601.2f), before any mode, X or target is chosen; for ActionKindSuspend, the suspend cost (702.62a), and for ActionKindTurnFaceUp, the cost that turns it face up (701.40b, 702.37e). It is what the player will pay
	// unless what they choose as they cast changes it, as the value of X does, or a reduction that depends on the targets: the cost is only
	// locked in after the targets (601.2c, 601.2f). [Game.CastCost] returns the exact cost for the choices.
	Cost model.Cost
	// Payable reports whether the player has the mana for it, in their pool and from the permanents they could tap for mana, choosing what each adds, and the rest of the cost,
	// which includes there being something to name for what it has them tap, sacrifice, return, discard or choose: Embrace Oblivion is not payable without an artifact or creature to sacrifice (118.3, 118.8, 601.2b).
	// It is payable only if something they could name is still nameable once the mana is there (601.2g-h): tapping a permanent for mana may disqualify another, as a creature
	// whose power then falls below what Savage Order asks of the one sacrificed, and a permanent to tap goes without its own mana.
	// It doesn't see an effect lasting "for as long as" that permanent is untapped (611.2b) end as it is tapped: the cost it listed payable is then refused.
	// Every mana ability they could activate as they pay counts (601.2g), those that deal damage, as Ancient Tomb's, pay life, as Spire of Industry's, or sacrifice their permanent, as a Treasure's, included.
	// It is computed for Cost, so it doesn't see what the modes and targets chosen change of it: under Elderwood Scion, Heartless Act may be
	// listed unpayable with {B}, though cast at the Scion it costs {B}; [TotalCost.Payable], which [Game.CastCost] returns, is the same check of the exact cost.
	// It doesn't look at whether there is a legal target either.
	Payable bool
	// Irreversible is, for ActionKindMana, whether activating the ability can't be taken back, as it deals damage, pays life or sacrifices its permanent:
	// the engine then doesn't reverse it if the cast or activation it helps pay for turns out illegal (#625).
	Irreversible bool
}

// Actions returns what player p can do now, if they have priority: pass, play a land, cast the cards they can from any zone, in any of the ways they can,
// suspend the cards in their hand (702.62a), turn their face-down permanents face up (701.40b, 702.37e), activate the abilities of their permanents, of the cards in their hand and graveyard and of their emblems that function there (113.6, 113.6p), and, listed last, the mana abilities of their permanents (117.1d, 605.3a).
// A card that can be cast in several ways is listed once for each. [Game.Perform] does the action listed.
// Options it can't pay for are listed too, with Payable false, so that a player sees what is out of reach.
func (g *Game) Actions(p model.PlayerID) []Action {
	if !priority.Has(&g.world, (*asks)(g), p) {
		return nil
	}
	actions := []Action{{Kind: ActionKindPass, Payable: true}}
	effects := rules.EffectsInForce(&g.world) // the one walk of the rules in force the call makes
	activations := activating.RulesFor(&g.world, effects, p)
	allows := func(id model.ObjectID) bool { return activations.Allows(&g.world, id, false) } // mana abilities
	affords := paying.AffordingWith(&g.world, (*asks)(g), p, allows)                          // each offer counts on the same mana to be paid (601.2g)
	listing := g.casting.List(&g.world, p, effects)                                           // the lands each card may be played as and the spells it may be cast as share what they read of it
	if g.world.CanActAtSorcerySpeed(p) && special.HasLandPlayLeft(&g.world, effects, p) {
		g.casting.Lands(&g.world, listing, func(id model.ObjectID, face model.Form) {
			actions = append(actions, Action{Kind: ActionKindPlayLand, Object: id, Way: spellcast.Way{Form: face}, Payable: true})
		})
	}
	g.casting.Spells(&g.world, (*asks)(g), listing, affords, func(o casting.Offer) {
		actions = append(actions, Action{Kind: ActionKindCast, Object: o.Object, Proposal: o.Proposal, Cost: o.Cost, Payable: o.Payable})
	})
	special.Suspensions(&g.world, (*asks)(g), effects, p, g.world.Objects.Hand(p), func(id model.ObjectID, cost model.Cost, pay payment.Payment) {
		actions = append(actions, Action{Kind: ActionKindSuspend, Object: id, Cost: cost, Payable: affords(id, pay, 0)})
	})
	controlled := permanents.ControlledBy(&g.world, p)
	special.TurnFaceUps(&g.world, effects, p, controlled, func(id model.ObjectID, by special.Procedure, cost model.Cost, pay payment.Payment) {
		actions = append(actions, Action{Kind: ActionKindTurnFaceUp, Object: id, ByMorph: by == special.ProcedureByMorphCost, Cost: cost, Payable: affords(id, pay, 0)})
	})
	for _, id := range slices.Concat(controlled, g.world.Objects.Hand(p), g.world.Objects.Graveyard(p), g.world.Objects.CommandZone(p)) {
		if !g.world.Layers.MayHaveActivation(&g.world, id) {
			continue
		}
		for _, ab := range g.characteristics(id).Abilities {
			a, ok := ab.Def.(*cardtext.ActivatedDef)
			if !ok || !a.Zones.Has(g.world.Objects.Object(id).Zone) || activating.Restriction(&g.world, p, id, a, ab.Key) != nil || !activations.Allows(&g.world, id, a.Loyalty) {
				continue
			}
			cost := activations.Cost(&g.world, (*asks)(g), id, a, 0)
			actions = append(actions, Action{Kind: ActionKindActivate, Object: id, Ability: ab.ID(), Cost: cost, Payable: affords(id, activations.Payable(cost, id), 0)})
		}
	}
	for m := range paying.ManaAbilities(&g.world, (*asks)(g), p, allows) {
		actions = append(actions, Action{Kind: ActionKindMana, Object: m.Object, Ability: m.Ability, Cost: m.Cost, Payable: m.Payable, Irreversible: m.Irreversible})
	}
	return actions
}
