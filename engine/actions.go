package engine

// PROTOTYPE (explore/options): at each priority, after the game has done what it does first (117.5: state-based actions, then triggered abilities),
// the engine lists what the player can do. Nothing is cached: every option, and its cost, is computed again from the game as it is when asked.

import (
	"errors"
	"slices"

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
	Object ObjectID // the card to play or cast, or the permanent whose ability to activate
	// X is, for ActionKindCast of a spell with X in its mana cost, the values of X it may be cast with (601.3a); the player chooses one as they cast it.
	X       XValues
	Ability int // for ActionKindActivate, the index of the ability among the permanent's abilities, static ones included, as they are now
	// Cost is an estimate: the total cost as the game is now (601.2f), before any mode, X or target is chosen. It is what the player will pay
	// unless what they choose as they cast changes it, as the value of X does, or a reduction that depends on the targets: the cost is only
	// locked in after the targets (601.2c, 601.2f). [Game.CastCost] returns the exact cost for the choices.
	Cost Cost
	// Payable reports whether the player has the mana for it, in their pool and from the permanents they could tap for mana, choosing what each adds, and the rest of the cost,
	// which includes there being something to name for what it has them tap, sacrifice or choose: Embrace Oblivion is not payable without an artifact or creature to sacrifice (118.3, 118.8, 601.2b).
	// A mana ability the game can't undo, which deals damage, as Ancient Tomb's, or sacrifices its permanent, as a Treasure's, isn't counted: the game never activates it for them (see [Game.activateManaAbilities]).
	// It is computed for Cost, so it doesn't see what the modes and targets chosen change of it: under Elderwood Scion, Heartless Act may be
	// listed unpayable with {B}, though cast at the Scion it costs {B}; [TotalCost.Payable], which [Game.CastCost] returns, is the same check of the exact cost.
	// It doesn't look at whether there is a legal target either, nor at mana abilities with a cost of their own.
	Payable bool
}

// Actions returns what player p can do now, if they have priority: pass, play a land, cast the cards they can from any zone, in any of the ways they can,
// and activate the abilities of their permanents. A card that can be cast in several ways is listed once for each.
// Options it can't pay for are listed too, with Payable false, so that a player sees what is out of reach.
func (g *Game) Actions(p PlayerID) []Action {
	if !g.turn.HasPriority((*turnPort)(g), p) {
		return nil
	}
	actions := []Action{{Kind: ActionKindPass, Payable: true}}
	var buf [32]rules.Effect
	effects := g.rulesEffectsInto(buf[:0]) // the one walk of the rules in force the call makes
	shared := g.castingRulesIn(effects)    // the rules in force, which the cards share
	activations := g.activationRules(effects, p)
	sources := g.manaSourcesWith(p, false, &activations) // what each offer counts on to be paid (601.2g)
	// One context for each card, for the lands it may be played as and the spells it may be cast as, which read its characteristics as a spell once (601.3, 116.2a).
	ids := g.castable(p)
	ctxs := make([]castCtx, len(ids))
	for i, id := range ids {
		ctxs[i] = castCtx{p: p, id: id, shared: shared}
	}
	if g.turn.CanActAtSorcerySpeed((*turnPort)(g), p) && g.players.LandsPlayed(p) == 0 {
		for i, id := range ids { // a land is played from where it may be cast from, when a rule lets them (116.2a)
			for _, face := range g.landFaces(&ctxs[i]) {
				actions = append(actions, Action{Kind: ActionKindPlayLand, Object: id, Way: CastWay{Form: face}, Payable: true})
			}
		}
	}
	for i, id := range ids {
		cc := &ctxs[i]
		cands, _ := g.canBegin(cc)
		for _, cand := range cands {
			cand.x = cand.xs.Min() // the cheapest value of X, whose cost the offer shows
			cost, _ := g.costToCast(cc, cand)
			actions = append(actions, Action{
				Kind: ActionKindCast, Object: id, Proposal: cand.Proposal, X: cand.xs, Cost: cost, Payable: g.canAffordCast(cc, cand, cost, sources),
			})
		}
	}
	for _, id := range g.permanentsControlledBy(p) {
		for i, h := range g.characteristics(id).Abilities {
			a, ok := h.Def.(*cardtext.ActivatedDef)
			if !ok || !g.canActivateNow(p, id, a) || !activations.allows(id) {
				continue
			}
			cost := activations.cost(id, a, 0)
			actions = append(actions, Action{Kind: ActionKindActivate, Object: id, Ability: i, Cost: cost, Payable: g.canAfford(p, id, activations.payable(cost), 0, sources)})
		}
	}
	return actions
}

// castable returns the cards player p might cast from where they are, which [Game.canBegin] then narrows: their hand, their graveyard, the top of their library,
// their command zone, and every card in exile, as an effect may let them cast another player's (Hostage Taker).
func (g *Game) castable(p PlayerID) []ObjectID {
	ids := slices.Concat(g.objects.Hand(p), g.objects.Graveyard(p), g.objects.CommandZone(p), g.objects.Exiled())
	if library := g.objects.Library(p); len(library) > 0 {
		ids = append(ids, library[len(library)-1])
	}
	return ids
}

// canAffordCast reports whether the player of the context could pay the total cost of casting the candidate, with its value of X, as [Game.canAfford] says of the cost they would pay (609.4b):
// the one check of [Action.Payable] and [TotalCost.Payable].
func (g *Game) canAffordCast(cc *castCtx, cand candidate, total Cost, sources []manaSource) bool {
	return g.canAfford(cc.p, cand.id, g.payable(cc, total, cand), cand.x, sources)
}

// canAfford reports whether player p could pay the cost of the object, with X at x: that there is something to tap, sacrifice or choose for what the cost has them name (118.3, 118.8),
// as many to sacrifice as it has them, and the mana in their pool and that of the sources, which they could tap for mana first,
// except the object itself when the cost taps it (see [withoutTapped]): the one payment [Game.payWithManaAbilities] makes.
func (g *Game) canAfford(p PlayerID, id ObjectID, c payment, x int, sources []manaSource) bool {
	if c.TapUntapped != nil && len(g.tapCandidates(p, id, c.Cost)) == 0 {
		return false
	}
	if n := 0; c.SacrificeN.N > 0 {
		for range g.sacrificable(p, id, c.Cost) {
			if n++; n == c.SacrificeN.N {
				break
			}
		}
		if n < c.SacrificeN.N {
			return false
		}
	}
	sources = withoutTapped(sources, id, c.Cost) // the payment never taps what its cost taps
	if g.checkCost(p, id, c, x, sources) != nil {
		return false
	}
	if c.Choose == nil {
		return true
	}
	for range g.choosable(p, id, c.Cost) { // a spell's additional cost that chooses needs something to choose (118.8, 601.2b); it comes last, as it allocates the view the filter reads
		return true
	}
	return false
}

// withoutTapped returns the sources but for the permanent whose ability the cost is, when the cost taps it: its {T} can't also be spent for its mana.
// It is the only place that excludes it. A permanent the cost has the player name to tap (118.3, [Cost.TapUntapped]) isn't excluded: no card combines that with mana to pay,
// and the exclusion needs the permanent they named, which [Game.canAfford] doesn't have.
func withoutTapped(sources []manaSource, id ObjectID, c Cost) []manaSource {
	if !c.Tap {
		return sources
	}
	return slices.DeleteFunc(slices.Clone(sources), func(s manaSource) bool { return s.id == id })
}
