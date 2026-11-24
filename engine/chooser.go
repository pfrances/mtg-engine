package engine

// Chooser makes the choices players make while the game performs something, such as a spell's cost being paid or combat damage being assigned,
// as opposed to the decisions the game waits on, which players make through the methods of [Game] (priority actions, declarations of attackers and blockers).
// Each method receives the game to look at, and must not change it. What a method returns must be a legal choice: the engine doesn't check it, unless the method says so.
//
// [Game.Clone] gives the clone the same Chooser, so a Chooser shared by clones must hold no mutable state that affects its answers,
// or what is chosen in one game would depend on what was chosen in the other: a randomized policy should be stateless (drawing from nothing it owns), or be created per game.
type Chooser interface {
	// GenericMana returns the mana player p spends from the pool to pay generic mana of the amount (107.4b, 601.2h): as much in all, and of the types the pool holds.
	GenericMana(g *Game, p PlayerID, pool Mana, amount int) Mana
	// CombatDamage returns how the attacking creature, blocked by the creatures in the order given, divides its combat damage of the amount among them (510.1c):
	// the amount assigned to each, in the same order, and the amount assigned to the player it attacks, adding up to the amount.
	// Only an attacker with trample assigns any to the player, and only once it assigns lethal damage to every blocker (702.19b).
	// Lethal damage accounts for the damage already marked on the blocker, and 1 damage is lethal from an attacker with deathtouch (120.6, 702.2c, 702.19c).
	// The engine corrects part of this choice: it takes DefaultChooser's assignment if the amounts returned for the blockers don't number as many as the blockers,
	// and ignores toPlayer for an attacker without trample.
	CombatDamage(g *Game, attacker ObjectID, blockers []ObjectID, amount int) (toBlockers []int, toPlayer int)
	// ReturnCommander reports whether the owner of the commander, which is in a graveyard or in exile, puts it into the command zone (903.9a).
	ReturnCommander(g *Game, commander ObjectID) bool
	// OrderTriggers returns the triggered abilities player p controls, which triggered since a player last received priority, in the order p puts them on the stack (603.3b):
	// the first one goes on the stack first, so resolves last. It returns each of them once.
	OrderTriggers(g *Game, p PlayerID, triggered []WaitingTrigger) []WaitingTrigger
	// Proliferate returns the permanents and the players that player p chooses as they proliferate (701.34a), among those with a counter, each at most once.
	// Unlike most choices, the engine checks this one: it skips a returned object that doesn't exist or isn't on the battlefield,
	// and a returned player who doesn't exist or has left the game (800.4a).
	Proliferate(g *Game, p PlayerID) (permanents []ObjectID, players []PlayerID)
	// Search returns the card player p finds as they search their library (701.23a), among the cards found there that match what they search for, which it lists from the bottom up.
	// When mayFindNone is true, the search is for a card with a stated quality, and it may return 0 to find none (701.23b); otherwise it returns one of them (701.23d).
	Search(g *Game, p PlayerID, found []ObjectID, mayFindNone bool) ObjectID
	// Targets returns the targets player p chooses for the triggered ability as it is put on the stack (603.3d), one for each of its targets,
	// among the legal candidates the engine lists for each of them, which it never leaves empty.
	// Like Proliferate, the engine checks this choice: it removes from the stack an ability for which the targets returned aren't legal,
	// as it does one for which no legal choice exists.
	Targets(g *Game, p PlayerID, ability ObjectID, candidates [][]Target) []Target
	// Sacrifice returns the n permanents player p chooses to sacrifice (701.21a), among the candidates, which number more than n, in the order they entered the battlefield.
	// The engine checks this choice: it ignores what isn't a candidate, or returned twice, and makes up any shortfall with the first candidates not chosen,
	// since sacrificing them isn't optional.
	Sacrifice(g *Game, p PlayerID, candidates []ObjectID, n int) []ObjectID
	// Choose returns the index of the option player p chooses, among at least one, as the spell or ability resolves (608.2d), or -1 to choose none when mayChooseNone is true.
	// The engine checks this choice: anything else is none when it may be, or else the first option.
	Choose(g *Game, p PlayerID, resolving ObjectID, options []Option, mayChooseNone bool) int
}

// Option is an object or a player that a player can choose as a spell or ability resolves (608.2d), which doesn't make it a target (115.10).
type Option struct {
	Object ObjectID // 0 for a player
	Player PlayerID // the player, if it isn't an object
}

// DefaultChooser makes every choice by a fixed policy, the same whatever the game.
type DefaultChooser struct{}

var _ Chooser = DefaultChooser{}

// GenericMana spends colorless mana first, then colors in WUBRG order.
// TODO(#6): let the player choose which mana pays the generic part.
func (DefaultChooser) GenericMana(_ *Game, _ PlayerID, pool Mana, amount int) Mana {
	var spent Mana
	for _, c := range []Color{ColorColorless, ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen} {
		n := min(amount, pool[c])
		spent[c] = n
		amount -= n
	}
	return spent
}

// CombatDamage assigns lethal damage to each blocker in turn, and the rest to the player for an attacker with trample (702.19b), or else to the last blocker;
// from an attacker with deathtouch, 1 damage is lethal (702.2c, 702.19c).
// TODO(#9): let the attacking player divide the damage.
func (DefaultChooser) CombatDamage(g *Game, attacker ObjectID, blockers []ObjectID, amount int) (toBlockers []int, toPlayer int) {
	deathtouch := g.hasKeyword(attacker, KeywordDeathtouch)
	trample := g.hasKeyword(attacker, KeywordTrample)
	toBlockers = make([]int, len(blockers))
	for i, id := range blockers {
		n := amount
		if trample || i < len(blockers)-1 {
			lethal := max(g.characteristics(id).toughness-g.objects[id].damage, 0) // lethal damage (120.6)
			if deathtouch && lethal > 0 {
				lethal = 1 // 702.2c
			}
			n = min(amount, lethal)
		}
		toBlockers[i] = n
		amount -= n
	}
	return toBlockers, amount
}

// ReturnCommander always puts the commander into the command zone.
// TODO(#16): let the owner leave it there.
func (DefaultChooser) ReturnCommander(*Game, ObjectID) bool { return true }

// OrderTriggers keeps the order the engine gives them in: by trigger event, in the order the events happened, then by source, in the order the sources became objects.
func (DefaultChooser) OrderTriggers(_ *Game, _ PlayerID, triggered []WaitingTrigger) []WaitingTrigger {
	return triggered
}

// Proliferate chooses what gains p from one more counter of each kind: the permanents p controls that have a +1/+1 counter and no -1/-1 counter,
// the permanents other players control that have a -1/-1 counter and no +1/+1 counter, and the opponents still in the game who have a poison counter.
// It never chooses p, whose only counters can be poison counters.
func (DefaultChooser) Proliferate(g *Game, p PlayerID) (permanents []ObjectID, players []PlayerID) {
	for _, id := range g.battlefield {
		c := &g.objects[id].counters
		plus, minus := c[CounterKindPlusOnePlusOne] > 0, c[CounterKindMinusOneMinusOne] > 0
		if mine := g.controller(id) == p; (mine && plus && !minus) || (!mine && minus && !plus) {
			permanents = append(permanents, id)
		}
	}
	for q := range g.playerCount() {
		if q != p && !g.players[q].lost && g.players[q].counters[CounterKindPoison] > 0 {
			players = append(players, q)
		}
	}
	return permanents, players
}

// Search finds the first card it is given.
func (DefaultChooser) Search(_ *Game, _ PlayerID, found []ObjectID, _ bool) ObjectID { return found[0] }

// Targets chooses the first candidate for each target, except that it chooses p only if no other candidate is legal:
// among the players, it prefers the first of p's opponents, all still in the game since they are legal targets (800.4a),
// as what a player targets with an ability usually harms that player.
func (DefaultChooser) Targets(_ *Game, p PlayerID, _ ObjectID, candidates [][]Target) []Target {
	chosen := make([]Target, len(candidates))
	for i, legal := range candidates {
		chosen[i] = legal[0]
		if chosen[i] == TargetPlayer(p) && len(legal) > 1 {
			chosen[i] = legal[1]
		}
	}
	return chosen
}

// Sacrifice chooses the first n candidates, those that have been on the battlefield the longest.
func (DefaultChooser) Sacrifice(_ *Game, _ PlayerID, candidates []ObjectID, n int) []ObjectID {
	return candidates[:n]
}

// Choose chooses the first option.
func (DefaultChooser) Choose(*Game, PlayerID, ObjectID, []Option, bool) int { return 0 }
