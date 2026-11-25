package engine

import (
	"slices"

	"mtg-engine/model"
)

// EffectKind is what an instruction of a spell or ability does as it resolves (608.2c).
type EffectKind int

const (
	// EffectKindLoseLife has each of the effect's players lose life of the effect's amount (119.3).
	EffectKindLoseLife EffectKind = iota + 1
	// EffectKindGainLife has each of the effect's players gain life of the effect's amount (119.3).
	EffectKindGainLife
	// EffectKindProliferate has the controller of the spell or ability proliferate (701.34).
	EffectKindProliferate
	// EffectKindDraw has each of the effect's players draw cards of the effect's amount (121.1).
	EffectKindDraw
	// EffectKindExile exiles the effect's target (406.2).
	EffectKindExile
	// EffectKindCounter counters the effect's target, a spell, putting it into its owner's graveyard (701.6a).
	EffectKindCounter
	// EffectKindSearchToBattlefield has each of the effect's players search their library for a card matching the effect's filter (701.23),
	// put the card they find onto the battlefield under their control, tapped if the effect says so, then shuffle (701.24).
	EffectKindSearchToBattlefield
	// EffectKindSearchToHand has each of the effect's players search their library for a card matching the effect's filter (701.23),
	// put the card they find into their hand, then shuffle (701.24).
	EffectKindSearchToHand
	// EffectKindGetCounters has each of the effect's players get counters of the effect's kind, as many as its amount (122.6), such as poison counters.
	EffectKindGetCounters
	// EffectKindDestroy destroys the effect's target, a permanent, moving it to its owner's graveyard (701.8a), unless it has indestructible (702.12b).
	EffectKindDestroy
	// EffectKindPutCounters puts counters of the effect's kind, as many as its amount, on each permanent matching the effect's filter that one of the effect's players controls (122.6):
	// "put a -1/-1 counter on each creature target player controls".
	EffectKindPutCounters
	// EffectKindSacrifice has each of the effect's players sacrifice permanents they control matching the effect's filter, as many as its amount, which they choose (701.21a):
	// "each opponent sacrifices a creature or planeswalker of their choice". Each player chooses in APNAP order (101.4), then all of them are sacrificed at once.
	EffectKindSacrifice
	// EffectKindModifyPT has the effect's target, a creature, get a change to its power and toughness until end of turn (611.2a, 613.4c):
	// its PT for each one of its amount, as in "target creature gets -4/-4 until end of turn".
	EffectKindModifyPT
	// EffectKindModifyEachPT has each permanent matching the effect's filter that one of the effect's players controls get a change to its power and toughness
	// until end of turn (611.2a, 613.4c), as [EffectKindModifyPT] does, its amount worked out for each one: "all creatures get -X/-X until end of turn".
	// The permanents it affects are those as it resolves; one that enters the battlefield later doesn't get the change (611.2c).
	EffectKindModifyEachPT
	// EffectKindCustom follows the effect's own resolver, for an instruction the other kinds don't describe.
	EffectKindCustom
)

// Effect is an instruction a spell or ability follows as it resolves (608.2c). Which fields mean something depends on its kind.
type Effect struct {
	Kind EffectKind
	// Amount is how much the effect does: the life lost or gained, the cards drawn.
	Amount Amount
	// Players are the players the effect affects, for an effect that affects players.
	Players PlayerRef
	// Target is the index, among the targets of the spell or ability, of the one the effect acts on or refers to:
	// the object it exiles, or the object whose controller [PlayersTargetController] designates.
	Target int
	// Filter is what a card searched for must be, a permanent the effect puts counters on or modifies, or a permanent its players sacrifice.
	Filter ObjectFilter
	// Tapped reports whether a permanent the effect puts onto the battlefield enters tapped.
	Tapped bool
	// Counter is the kind of counters the effect gives.
	Counter CounterKind
	// PT is the change to power and toughness an effect that modifies them gives for each one of its amount. A fixed change is written whole with the amount 1,
	// "gets -4/-4" being Fixed(1) with -4/-4; a change that varies is written for one with the amount that varies, "gets -X/-X" being ValueOfX() with -1/-1.
	// [checkDefinition] rejects any other fixed amount, 0 included.
	PT PTChange
	// Resolve is what an EffectKindCustom effect does. It reads and changes the game only through ctx, so that every change goes through the engine's paths;
	// it must keep no state of its own between calls, as [Game.Clone] shares it.
	Resolve func(ctx *ResolveCtx)
}

// PTChange is a change to a creature's power and toughness (613.4c), written +Power/+Toughness.
type PTChange struct {
	Power, Toughness int
}

// PlayerRef designates the players an effect affects, relative to the spell or ability that has the effect.
type PlayerRef int

const (
	// PlayersYou is the controller of the spell or ability (109.5), whom its text calls "you"; it is the zero value, so an effect affects them unless it says otherwise.
	PlayersYou PlayerRef = iota
	// PlayersEachOpponent is each opponent of the controller still in the game (102.3, 800.4a).
	PlayersEachOpponent
	// PlayersTargetController is the controller of the effect's target, an object: "its controller".
	// For a target illegal as the spell or ability began to resolve, no player: an effect gets no information from it (608.2b);
	// for one that has left its zone since, the controller it last had (608.2h).
	PlayersTargetController
	// PlayersTarget is the effect's target, a player.
	PlayersTarget
	// PlayersEachPlayer is each player still in the game, in turn order.
	PlayersEachPlayer
)

// amountKind is how an [Amount] is worked out.
type amountKind int

const (
	// amountFixed is a number given; it is the zero value, so that the zero Amount is the number 0.
	amountFixed amountKind = iota
	// amountPowerOfTarget is the power of a target, an object.
	amountPowerOfTarget
	// amountX is the value of X announced for the spell (107.3a).
	amountX
	// amountCount is the number of permanents matching a filter.
	amountCount
	// amountPoisonOfItsController is the number of poison counters the controller of the permanent the effect modifies has.
	amountPoisonOfItsController
)

// Amount is a number an effect uses (107.1), worked out as the effect is applied (608.2h); its zero value is the number 0.
type Amount struct {
	kind   amountKind
	n      int          // a fixed amount's number
	target int          // the index of the target whose power the amount is
	filter ObjectFilter // what the permanents a count counts must be
}

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return Amount{n: n} }

// PowerOfTarget returns the amount that is the power of the spell or ability's target of the index, an object: "equal to its power".
// For a target illegal as the spell or ability began to resolve, it is 0, as an effect gets no information from it (608.2b);
// for one that has left its zone since, it is the power it last had (608.2h).
func PowerOfTarget(target int) Amount { return Amount{kind: amountPowerOfTarget, target: target} }

// ValueOfX returns the amount that is X, as announced for the spell as it was cast (107.3a).
func ValueOfX() Amount { return Amount{kind: amountX} }

// CountOf returns the amount that is the number of permanents matching the filter, relative to the controller of the spell or ability: "for each creature you control".
func CountOf(f ObjectFilter) Amount { return Amount{kind: amountCount, filter: f} }

// PoisonCountersOfItsController returns the amount that is the number of poison counters (122.1f) the controller of each permanent the effect modifies has,
// worked out for each one: "each creature your opponents control gets -1/-1 for each poison counter its controller has".
// Only an effect that modifies permanents can use it: [EffectKindModifyPT], [EffectKindModifyEachPT] and [EffectKindPutCounters].
func PoisonCountersOfItsController() Amount { return Amount{kind: amountPoisonOfItsController} }

// ResolveCtx is what a spell or ability resolving knows about itself (608.2), and the only way a custom resolver reads and changes the game,
// so that every change it makes goes through the engine's paths.
type ResolveCtx struct {
	g          *Game
	object     ObjectID // the spell or ability resolving
	controller PlayerID // the player who controls it (109.5)
	source     ObjectID // its source (113.7)
	x          int      // the value announced for X as it was cast (107.3a)
	targets    []Target // its own copy of its targets, so that a resolver can't change those the stack object records
	legal      []bool   // whether each of its targets was still legal as it began to resolve
}

// Object returns the spell or ability resolving.
func (ctx *ResolveCtx) Object() ObjectID { return ctx.object }

// Controller returns the player who controls the spell or ability resolving (109.5), whom its text calls "you".
func (ctx *ResolveCtx) Controller() PlayerID { return ctx.controller }

// Source returns the source of the spell or ability resolving (113.7): the spell itself, or the object whose ability it is,
// which may have ceased to exist, in which case the getters read its last known information (608.2h).
func (ctx *ResolveCtx) Source() ObjectID { return ctx.source }

// X returns the value announced for X as the spell was cast or the ability activated (107.3a); 0 for one without X, and for a triggered ability.
func (ctx *ResolveCtx) X() int { return ctx.x }

// Target returns the target of the index, as chosen when the spell or ability was put on the stack (601.2c, 603.3d), in the order of its target specs;
// see [ResolveCtx.Legal].
func (ctx *ResolveCtx) Target(i int) Target { return ctx.targets[i] }

// Legal reports whether the target of the index was still legal as the spell or ability began to resolve, which it checks once then (608.2b):
// an effect doesn't act on an illegal target, nor get any information from it. A target an effect of the spell or ability itself moves stays legal,
// so that a later effect still refers to it, as in "exile target creature; its controller gains life equal to its power".
func (ctx *ResolveCtx) Legal(i int) bool { return ctx.legal[i] }

// Name returns the name of the object, as [Game.Name] does.
func (ctx *ResolveCtx) Name(id ObjectID) string { return ctx.g.Name(id) }

// Power returns the object's power, as [Game.Power] does.
func (ctx *ResolveCtx) Power(id ObjectID) int { return ctx.g.Power(id) }

// Toughness returns the object's toughness, as [Game.Toughness] does.
func (ctx *ResolveCtx) Toughness(id ObjectID) int { return ctx.g.Toughness(id) }

// ControllerOf returns the player who controls the object, as [Game.Controller] does.
func (ctx *ResolveCtx) ControllerOf(id ObjectID) (p PlayerID, ok bool) { return ctx.g.Controller(id) }

// PoisonCounters returns the number of poison counters player p has, as [Game.PoisonCounters] does.
func (ctx *ResolveCtx) PoisonCounters(p PlayerID) int { return ctx.g.PoisonCounters(p) }

// Apply has the spell or ability resolving apply the effect, as if it were one of its own instructions (608.2c).
func (ctx *ResolveCtx) Apply(e Effect) { ctx.g.apply(e, ctx) }

// DealDamage has the source deal damage of the amount to the target, a player or a permanent (120.1), as the spell or ability resolving directs.
func (ctx *ResolveCtx) DealDamage(source ObjectID, to Target, amount int) {
	ctx.g.dealDamage([]damage{{source: source, amount: amount, player: to.Player, permanent: to.Object}})
}

// resolve has the spell or ability on the stack, unless the condition of its intervening "if" clause no longer holds (608.2a), follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b);
// a target that has left the zone it was in is now another object, if any (400.7), so is illegal.
func (g *Game) resolve(id ObjectID, ability *Ability) {
	v := g.viewOf(id)
	o := &g.objects[id]
	if t := o.triggering; t != nil && !t.If(g.viewOf(id)) {
		return // 608.2a, 603.4
	}
	legal, resolves := g.legalTargets(id, ability, v)
	if !resolves {
		return
	}
	ctx := &ResolveCtx{g: g, object: id, controller: v.you, source: v.source, x: v.x}
	effect := ability.effect
	if o.triggering != nil {
		effect = o.triggering.Effect()
	}
	if effect != nil {
		r := &resolution{view: *v, ctx: ctx}
		defer r.end()
		effect.Resolve(r, o.modes, legal)
		return
	}
	for i, chosen := range o.targets {
		ctx.targets = append(ctx.targets, chosen[0])
		ctx.legal = append(ctx.legal, len(legal[i]) > 0)
	}
	for _, e := range ability.Effects {
		g.apply(e, ctx)
	}
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// resolves is false if it has targets and none is.
func (g *Game) legalTargets(id ObjectID, ability *Ability, v *view) (legal [][]Target, resolves bool) {
	o := &g.objects[id]
	instances := targetInstances(ability.announcement(o.triggering), o.modes)
	legal = make([][]Target, len(o.targets))
	chosen, left := 0, 0
	for i, targets := range o.targets {
		for _, t := range targets {
			if g.isLegalTarget(instances[i], t, v, id) {
				legal[i] = append(legal[i], t)
			}
		}
		chosen += len(targets)
		left += len(legal[i])
	}
	return legal, chosen == 0 || left > 0
}

// apply has the spell or ability resolving apply the effect (608.2c).
// An effect that acts on or refers to a target illegal as the spell or ability began to resolve does nothing, as it can't act on that target (608.2b).
func (g *Game) apply(e Effect, ctx *ResolveCtx) {
	if e.targetUse() != targetUseNone && !ctx.Legal(e.Target) {
		return
	}
	switch e.Kind {
	case EffectKindLoseLife:
		for _, p := range g.affected(e, ctx) {
			g.loseLife(p, g.amount(e.Amount, ctx))
		}
	case EffectKindGainLife:
		for _, p := range g.affected(e, ctx) {
			g.gainLife(p, g.amount(e.Amount, ctx))
		}
	case EffectKindProliferate:
		g.proliferate(ctx.controller, ctx.object)
	case EffectKindDraw:
		for _, p := range g.affected(e, ctx) {
			for range g.amount(e.Amount, ctx) {
				g.draw(p)
			}
		}
	case EffectKindExile:
		id := ctx.targets[e.Target].Object
		g.moveObject(id, zoneExile, g.owner(id))
	case EffectKindCounter: // 701.6a
		id := ctx.targets[e.Target].Object
		if g.canBeCountered(id) {
			g.moveObject(id, zoneGraveyard, g.owner(id))
		}
	case EffectKindDestroy:
		g.destroy(ctx.targets[e.Target].Object)
	case EffectKindSearchToBattlefield, EffectKindSearchToHand:
		for _, p := range g.affected(e, ctx) {
			found := g.search(p, e.Filter, ctx.object)
			switch {
			case found == 0:
			case e.Kind == EffectKindSearchToHand:
				g.moveObject(found, zoneHand, p)
			default:
				g.putOntoBattlefield(found, p, e.Tapped)
			}
			g.shuffle(p)
		}
	case EffectKindGetCounters:
		for _, p := range g.affected(e, ctx) {
			g.addPlayerCounters(p, e.Counter, g.amount(e.Amount, ctx))
		}
	case EffectKindPutCounters:
		g.putCountersOnEach(e, ctx)
	case EffectKindSacrifice:
		g.sacrificeEach(g.affected(e, ctx), func(p PlayerID, id ObjectID) bool { return g.view(ctx.source, p).matches(&e.Filter, id) }, g.amount(e.Amount, ctx), ctx.object)
	case EffectKindModifyPT:
		id := ctx.targets[e.Target].Object
		n := g.amountFor(e.Amount, ctx, id)
		g.modifyPT([]ObjectID{id}, n*e.PT.Power, n*e.PT.Toughness)
	case EffectKindModifyEachPT:
		g.modifyEachPT(e, ctx)
	case EffectKindCustom:
		e.Resolve(ctx)
	}
}

// canBeCountered reports whether the object is a spell or ability (701.6a) without "can't be countered" (113.6g).
func (g *Game) canBeCountered(id ObjectID) bool {
	return g.objects[id].zone == zoneStack && !g.characteristics(id).restrictions.Has(model.RestrictionCantBeCountered)
}

// destroy moves the permanent from the battlefield to its owner's graveyard (701.8a), unless it has indestructible (702.12b).
func (g *Game) destroy(id ObjectID) {
	if !g.hasKeyword(id, KeywordIndestructible) {
		g.moveObject(id, zoneGraveyard, g.owner(id))
	}
}

// putCountersOnEach puts the effect's counters on each permanent matching its filter that one of its players controls (122.6), all at once,
// as many on each as the effect's amount, worked out for that permanent (608.2h).
func (g *Game) putCountersOnEach(e Effect, ctx *ResolveCtx) {
	for _, id := range g.permanentsAffected(e, ctx) {
		g.addCounters(id, e.Counter, g.amountFor(e.Amount, ctx, id))
	}
}

// modifyEachPT has each permanent matching the effect's filter that one of its players controls get the effect's change to its power and toughness until end of turn,
// once for each one of the effect's amount, which is worked out for each permanent (608.2h). Permanents that get the same change share an effect.
func (g *Game) modifyEachPT(e Effect, ctx *ResolveCtx) {
	type group struct {
		n   int
		ids []ObjectID
	}
	var groups []group
	for _, id := range g.permanentsAffected(e, ctx) {
		n := g.amountFor(e.Amount, ctx, id)
		i := slices.IndexFunc(groups, func(gr group) bool { return gr.n == n })
		if i < 0 {
			groups = append(groups, group{n: n})
			i = len(groups) - 1
		}
		groups[i].ids = append(groups[i].ids, id)
	}
	for _, gr := range groups {
		g.modifyPT(gr.ids, gr.n*e.PT.Power, gr.n*e.PT.Toughness)
	}
}

// permanentsAffected returns the permanents matching the effect's filter that one of its players controls, in the order they entered the battlefield.
func (g *Game) permanentsAffected(e Effect, ctx *ResolveCtx) []ObjectID {
	players := g.affected(e, ctx)
	var ids []ObjectID
	for _, id := range g.battlefield {
		if slices.Contains(players, g.controller(id)) && g.view(ctx.source, ctx.controller).matches(&e.Filter, id) {
			ids = append(ids, id)
		}
	}
	return ids
}

// amount returns the amount as the effect is applied (608.2h); a calculation that yields a negative number gives 0 instead (107.1b),
// such as the power of a creature with -1/-1 counters.
func (g *Game) amount(a Amount, ctx *ResolveCtx) int { return g.amountFor(a, ctx, 0) }

// amountFor returns the amount as the effect is applied to the permanent it modifies, as [Game.amount] does; it is 0, no permanent, for an effect that modifies none,
// which [checkDefinition] rules out for an amount that reads that permanent.
func (g *Game) amountFor(a Amount, ctx *ResolveCtx, it ObjectID) int {
	return max(g.calculate(a, ctx, it), 0)
}

// calculate works out the amount as the effect is applied to the permanent it modifies, if any (608.2h), which may yield a negative number.
func (g *Game) calculate(a Amount, ctx *ResolveCtx, it ObjectID) int {
	switch a.kind {
	case amountFixed:
		return a.n
	case amountPowerOfTarget:
		if !ctx.Legal(a.target) {
			return 0 // 608.2b: an effect gets no information from an illegal target
		}
		return g.characteristics(ctx.targets[a.target].Object).power
	case amountX:
		return ctx.x
	case amountCount:
		n := 0
		for _, id := range g.battlefield {
			if g.view(ctx.source, ctx.controller).matches(&a.filter, id) {
				n++
			}
		}
		return n
	case amountPoisonOfItsController:
		if it == 0 {
			return 0
		}
		return g.players[g.controller(it)].counters[CounterKindPoison]
	default:
		return 0
	}
}

// readsIt reports whether the amount reads the permanent the effect it is the amount of modifies: "its controller".
func (a Amount) readsIt() bool { return a.kind == amountPoisonOfItsController }

// modifiesPT reports whether the effect changes power and toughness (613.4c).
func (e Effect) modifiesPT() bool {
	return e.Kind == EffectKindModifyPT || e.Kind == EffectKindModifyEachPT
}

// modifiesPermanents reports whether the effect modifies permanents, working its amount out for each one it modifies (608.2h).
func (e Effect) modifiesPermanents() bool {
	return e.Kind == EffectKindModifyPT || e.Kind == EffectKindModifyEachPT || e.Kind == EffectKindPutCounters
}

// targetUse is how an effect uses the target its Target field designates.
type targetUse int

const (
	// targetUseNone is an effect that uses no target by its Target field.
	targetUseNone targetUse = iota
	// targetUseObject is an effect that uses an object: the one it exiles, destroys, counters or modifies, or the one whose controller is the player it affects.
	targetUseObject
	// targetUsePlayer is an effect that uses a player: the one it affects.
	targetUsePlayer
)

// targetUse returns how the effect uses the target its Target field designates.
func (e Effect) targetUse() targetUse {
	switch {
	case e.Kind == EffectKindExile, e.Kind == EffectKindCounter, e.Kind == EffectKindDestroy, e.Kind == EffectKindModifyPT, e.Players == PlayersTargetController:
		return targetUseObject
	case e.Players == PlayersTarget:
		return targetUsePlayer
	default:
		return targetUseNone
	}
}

// affected returns the players the effect affects, in turn order.
func (g *Game) affected(e Effect, ctx *ResolveCtx) []PlayerID {
	switch e.Players {
	case PlayersYou:
		return []PlayerID{ctx.controller}
	case PlayersEachOpponent:
		var opponents []PlayerID
		for p := range g.playerCount() {
			if p != ctx.controller && !g.players[p].lost { // 102.3, 800.4a: a player who left is no longer an opponent
				opponents = append(opponents, p)
			}
		}
		return opponents
	case PlayersTarget:
		return []PlayerID{ctx.targets[e.Target].Player}
	case PlayersEachPlayer:
		var players []PlayerID
		for p := range g.playerCount() {
			if !g.players[p].lost {
				players = append(players, p)
			}
		}
		return players
	case PlayersTargetController:
		return []PlayerID{g.controller(ctx.targets[e.Target].Object)}
	default:
		return nil
	}
}

// search has player p search their library for a card matching the filter (701.23a) and returns the one they find; 0 if they find none.
// A search for a card with a stated quality may find none even if the library holds one (701.23b); a search for any card finds one if there is any (701.23d).
func (g *Game) search(p PlayerID, f ObjectFilter, resolving ObjectID) ObjectID {
	var found []ObjectID
	for _, id := range g.players[p].library {
		if g.view(0, p).matches(&f, id) {
			found = append(found, id)
		}
	}
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionSearch}, Options: objectOptions(found), Least: min(len(found), 1), Most: min(len(found), 1)}
	if !f.IsZero() {
		c.Least = 0
	}
	o, _ := first(g.choose(c))
	return o.Object
}

// putOntoBattlefield puts the card onto the battlefield under player p's control, tapped if asked (110.5b).
// It is tapped as it enters, before the batch of events closes, so that triggered abilities see it tapped.
func (g *Game) putOntoBattlefield(id ObjectID, p PlayerID, tapped bool) {
	g.beginSimultaneous()
	perm := g.moveObject(id, zoneBattlefield, p)
	g.setTapped(perm, tapped)
	g.endSimultaneous()
}

// shuffle randomizes the order of player p's library (701.24a).
func (g *Game) shuffle(p PlayerID) {
	library := g.players[p].library
	g.rng.Shuffle(len(library), func(i, j int) { library[i], library[j] = library[j], library[i] })
}

// proliferate has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a),
// as the spell or ability resolving directs.
func (g *Game) proliferate(p PlayerID, resolving ObjectID) {
	c := Choice{Player: p, Object: resolving, Purpose: model.Purpose{Action: model.ActionProliferate}}
	for _, id := range g.battlefield {
		if g.objects[id].counters != (counters{}) {
			c.Options = append(c.Options, Option{Kind: OptionKindObject, Object: id})
		}
	}
	for q := range g.playerCount() {
		if !g.players[q].lost && g.players[q].counters != (counters{}) {
			c.Options = append(c.Options, Option{Kind: OptionKindPlayer, Player: q})
		}
	}
	c.Most = len(c.Options)
	chosen := g.choose(c)
	g.beginSimultaneous()
	for _, o := range chosen {
		if o.Kind == OptionKindPlayer {
			for _, kind := range g.players[o.Player].counters.kinds() {
				g.addPlayerCounters(o.Player, kind, 1)
			}
			continue
		}
		for _, kind := range g.objects[o.Object].counters.kinds() {
			g.addCounters(o.Object, kind, 1)
		}
	}
	g.record(model.Proliferated{Player: p})
	g.endSimultaneous()
}
