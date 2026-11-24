package engine

import "mtg-engine/model"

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
	OrderTriggers(g *Game, p PlayerID, triggered []TriggeredAbility) []TriggeredAbility
	// Choose returns the options chosen, by index among those of the choice: the choices of a spell or ability resolving, and the modes and targets of a triggered ability.
	// The engine checks this choice: if it isn't legal, it takes [DefaultChooser]'s instead.
	// When now is false, the choice isn't made yet: the game waits for it, see [Game.Waiting].
	Choose(g *Game, c Choice) (chosen []int, now bool)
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
func (DefaultChooser) OrderTriggers(_ *Game, _ PlayerID, triggered []TriggeredAbility) []TriggeredAbility {
	return triggered
}

// Choose chooses, when proliferating, what gains the player; not the player themself, if it can, for a target, as what a player targets with an ability usually harms that player;
// every object to be ordered, in the order given; and otherwise the first options, one if it may, or else as few as it must.
func (d DefaultChooser) Choose(g *Game, c Choice) (chosen []int, now bool) {
	switch {
	case c.Purpose.Action == model.ActionProliferate:
		return d.proliferate(g, c), true
	case c.Purpose.Action == model.ActionTarget && c.Most == 1 && len(c.Options) > 1 && c.Options[0] == (Option{Kind: OptionKindPlayer, Player: c.Player}):
		return []int{1}, true
	}
	n := max(c.Least, min(c.Most, 1))
	for i := range n {
		chosen = append(chosen, min(i, len(c.Options)-1)) // the last one again, when it may be
	}
	return chosen, true
}

// proliferate chooses what gains the player from one more counter of each kind: the permanents they control that have a +1/+1 counter and no -1/-1 counter,
// the permanents other players control that have a -1/-1 counter and no +1/+1 counter, and the opponents who have a poison counter.
// It never chooses the player, whose only counters can be poison counters.
func (DefaultChooser) proliferate(g *Game, c Choice) []int {
	var chosen []int
	for i, o := range c.Options {
		if o.Kind == OptionKindPlayer {
			if o.Player != c.Player && g.players[o.Player].counters[CounterKindPoison] > 0 {
				chosen = append(chosen, i)
			}
			continue
		}
		counters := &g.objects[o.Object].counters
		plus, minus := counters[CounterKindPlusOnePlusOne] > 0, counters[CounterKindMinusOneMinusOne] > 0
		if mine := g.controller(o.Object) == c.Player; (mine && plus && !minus) || (!mine && minus && !plus) {
			chosen = append(chosen, i)
		}
	}
	return chosen
}
