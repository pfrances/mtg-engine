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
)

// Effect is an instruction a spell or ability follows as it resolves (608.2c). Which fields mean something depends on its kind.
type Effect struct {
	Kind EffectKind
	// Amount is how much the effect does: the life lost or gained, the cards drawn.
	Amount Amount
	// Players are the players the effect affects, for an effect that affects players.
	Players PlayerRef
}

// PlayerRef designates the players an effect affects, relative to the spell or ability that has the effect.
type PlayerRef int

const (
	// PlayersYou is the controller of the spell or ability (109.5), whom its text calls "you"; it is the zero value, so an effect affects them unless it says otherwise.
	PlayersYou PlayerRef = iota
	// PlayersEachOpponent is each opponent of the controller still in the game (102.3, 800.4a).
	PlayersEachOpponent
)

// Amount is a number an effect uses (107.1), worked out as the effect is applied (608.2h); its zero value is the number 0.
type Amount struct {
	n int
}

// Fixed returns the amount n, the same each time.
func Fixed(n int) Amount { return Amount{n: n} }

// value returns the amount as the effect is applied.
func (a Amount) value() int { return a.n }

// resolve has the spell or ability on the stack follow the instructions of the ability, in order (608.2c), for its controller (109.5).
func (g *Game) resolve(id ObjectID, ability *Ability) {
	controller := g.controller(id)
	for _, e := range ability.Effects {
		switch e.Kind {
		case EffectKindLoseLife:
			for _, p := range g.affected(e.Players, controller) {
				g.loseLife(p, e.Amount.value())
			}
		case EffectKindGainLife:
			for _, p := range g.affected(e.Players, controller) {
				g.gainLife(p, e.Amount.value())
			}
		case EffectKindProliferate:
			g.proliferate(controller)
		case EffectKindDraw:
			for _, p := range g.affected(e.Players, controller) {
				for range e.Amount.value() {
					g.draw(p)
				}
			}
		}
	}
}

// affected returns the players the reference designates for an effect of a spell or ability the controller controls, in turn order.
func (g *Game) affected(ref PlayerRef, controller PlayerID) []PlayerID {
	switch ref {
	case PlayersYou:
		return []PlayerID{controller}
	case PlayersEachOpponent:
		var opponents []PlayerID
		for p := range g.playerCount() {
			if p != controller && !g.players[p].lost { // 102.3, 800.4a: a player who left is no longer an opponent
				opponents = append(opponents, p)
			}
		}
		return opponents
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
