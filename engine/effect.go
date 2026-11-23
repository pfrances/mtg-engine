package engine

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
}

// PlayerRef designates the players an effect affects, relative to the spell or ability that has the effect.
type PlayerRef int

const (
	// PlayersYou is the controller of the spell or ability (109.5), whom its text calls "you"; it is the zero value, so an effect affects them unless it says otherwise.
	PlayersYou PlayerRef = iota
	// PlayersEachOpponent is each opponent of the controller still in the game (102.3, 800.4a).
	PlayersEachOpponent
	// PlayersTargetController is the controller of the effect's target, an object: "its controller".
	// For an object that has left its zone, the controller it last had (608.2h).
	PlayersTargetController
)

// amountKind is how an [Amount] is worked out.
type amountKind int

const (
	// amountFixed is a number given; it is the zero value, so that the zero Amount is the number 0.
	amountFixed amountKind = iota
	// amountPowerOfTarget is the power of a target, an object.
	amountPowerOfTarget
)

// Amount is a number an effect uses (107.1), worked out as the effect is applied (608.2h); its zero value is the number 0.
type Amount struct {
	kind   amountKind
	n      int // a fixed amount's number
	target int // the index of the target whose power the amount is
}

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return Amount{n: n} }

// PowerOfTarget returns the amount that is the power of the spell or ability's target of the index, an object: "equal to its power".
// For an object that has left its zone, it is the power it last had (608.2h).
func PowerOfTarget(target int) Amount { return Amount{kind: amountPowerOfTarget, target: target} }

// ResolveCtx is what a spell or ability resolving knows about itself (608.2).
type ResolveCtx struct {
	// Object is the spell or ability resolving.
	Object ObjectID
	// Controller is the player who controls it (109.5).
	Controller PlayerID
	// Targets are its targets, as chosen when it was put on the stack (601.2c, 603.3d).
	Targets []Target
}

// resolve has the spell or ability on the stack follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b).
func (g *Game) resolve(id ObjectID, ability *Ability) {
	ctx := &ResolveCtx{Object: id, Controller: g.controller(id), Targets: g.objects[id].targets}
	if len(ctx.Targets) > 0 && !g.anyLegalTarget(ability.Targets, ctx.Targets) {
		return
	}
	for _, e := range ability.Effects {
		g.apply(e, ctx)
	}
}

// apply has the spell or ability resolving apply the effect (608.2c).
func (g *Game) apply(e Effect, ctx *ResolveCtx) {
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
		g.proliferate(ctx.Controller)
	case EffectKindDraw:
		for _, p := range g.affected(e, ctx) {
			for range g.amount(e.Amount, ctx) {
				g.draw(p)
			}
		}
	case EffectKindExile:
		id := ctx.Targets[e.Target].Object
		g.moveObject(id, zoneExile, g.owner(id))
	case EffectKindCounter:
		id := ctx.Targets[e.Target].Object
		g.moveObject(id, zoneGraveyard, g.owner(id))
	}
}

// amount returns the amount as the effect is applied (608.2h).
func (g *Game) amount(a Amount, ctx *ResolveCtx) int {
	switch a.kind {
	case amountFixed:
		return a.n
	case amountPowerOfTarget:
		return g.characteristics(ctx.Targets[a.target].Object).power
	default:
		return 0
	}
}

// affected returns the players the effect affects, in turn order.
func (g *Game) affected(e Effect, ctx *ResolveCtx) []PlayerID {
	switch e.Players {
	case PlayersYou:
		return []PlayerID{ctx.Controller}
	case PlayersEachOpponent:
		var opponents []PlayerID
		for p := range g.playerCount() {
			if p != ctx.Controller && !g.players[p].lost { // 102.3, 800.4a: a player who left is no longer an opponent
				opponents = append(opponents, p)
			}
		}
		return opponents
	case PlayersTargetController:
		return []PlayerID{g.controller(ctx.Targets[e.Target].Object)}
	default:
		return nil
	}
}

// proliferate has player p choose any number of permanents and players that have a counter, then gives each one more counter of each kind it has (701.34a).
// It skips a chosen object that isn't a permanent, and a chosen player who isn't in the game.
func (g *Game) proliferate(p PlayerID) {
	permanents, players := g.chooser.Proliferate(g, p)
	for _, id := range permanents {
		if !g.inZone(id, zoneBattlefield, p) {
			continue
		}
		for _, kind := range g.objects[id].counters.kinds() {
			g.addCounters(id, kind, 1)
		}
	}
	for _, q := range players {
		if !g.isPlayer(q) || g.players[q].lost {
			continue
		}
		for _, kind := range g.players[q].counters.kinds() {
			g.addPlayerCounters(q, kind, 1)
		}
	}
}
