package sim

import (
	"maps"
	"math/rand/v2"
	"slices"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// The agent's policy, in percent: how likely it is to act when it may, and to send a creature to combat (#199).
const (
	actAtSorcerySpeed  = 85 // in its main phase with the stack empty; it passes otherwise, keeping its mana for the other players' turns
	actInResponse      = 50 // when the top of the stack is another player's spell or ability
	actAtInstantSpeed  = 15 // at any other time it has priority
	attackChance       = 80 // for each creature that can attack; one that doesn't stays back to block
	attackWalkerChance = 35 // for an attacker, when an opponent controls a planeswalker: to attack one of them rather than a player
	blockChance        = 50 // for each block the creature it would block with is still free for
)

// chooseTries is how many times the agent makes the choices of a spell before it gives it up, when it can't pay the total cost of what it chose (#222).
const chooseTries = 3

// agentStream is the stream of the agent's source of randomness: any fixed one will do, the seed alone picks the game.
const agentStream = 199

// agent plays every player's turns by a seeded policy, so that the game of a seed is the same each time: it plays a land, then, as likely as the policy says, casts a spell or activates an ability
// it can pay for, chosen at random, at sorcery or at instant speed, with modes, X and targets chosen at random, targeting what isn't the player's where it can, each ability at most once a turn;
// it attacks with most of its creatures that can attack ([engine.Game.CanAttack]), at the opponent with the least life or at a planeswalker, and blocks with some of its creatures.
// It keeps what it saw of the turn and its source of randomness, so a clone of the game needs a copy of it.
type agent struct {
	turn      int
	failed    map[playable]bool // what the game refused since the step began, or that had no legal choice
	activated map[playable]bool // the abilities activated this turn, each once at most, so that the turn comes to its end
	step      model.Step
	src       rand.PCG
	rng       *rand.Rand // reads src
	stats     *Stats
}

// playable is a card to play or cast, whose ability is -1, or an ability of a permanent or card to activate.
type playable struct {
	object  model.ObjectID
	ability int
}

// newAgent returns an agent whose choices are those of the seed, which counts what it does in stats.
func newAgent(seed uint64, stats *Stats) *agent {
	a := &agent{src: *rand.NewPCG(seed, agentStream), stats: stats}
	a.rng = rand.New(&a.src) //nolint:gosec // the agent's choices are its seed's, so that a game is played again the same; nothing secret depends on them
	return a
}

// copyFrom has the agent be as the other is, for the clone of the game the other plays.
func (a *agent) copyFrom(o *agent) {
	a.turn, a.failed, a.activated, a.step = o.turn, maps.Clone(o.failed), maps.Clone(o.activated), o.step
	a.src = o.src
}

// beginTurn clears what the agent noted of the turn before, as a turn has just begun, and reports whether one has.
func (a *agent) beginTurn(g *engine.Game) bool {
	if g.Turn() == a.turn {
		return false
	}
	a.turn, a.failed, a.activated = g.Turn(), map[playable]bool{}, map[playable]bool{}
	return true
}

// refused counts in n what the game refused of the agent's choices, and keeps the error of the first refusal of all.
func (a *agent) refused(n *int, err error) {
	*n++
	if a.stats.FirstRefusal == nil {
		a.stats.FirstRefusal = err
	}
}

// act does what the player the game waits for does next, and reports whether there was one.
func (a *agent) act(g *engine.Game) bool {
	if p, ok := g.DeclaringPlayer(); ok {
		if g.Step() == model.StepDeclareAttackers {
			return a.declareAttackers(g, p)
		}
		return a.declareBlockers(g, p)
	}
	p, ok := g.PriorityPlayer()
	if !ok {
		return false
	}
	if a.step != g.Step() {
		a.step, a.failed = g.Step(), map[playable]bool{}
	}
	if a.rng.IntN(100) < a.eagerness(g, p) && a.playOrCastOrActivate(g, p) {
		return true
	}
	g.PassPriority()
	return true
}

// declareAttackers declares attacks with most creatures the player controls that can attack, as [engine.Game.AttackOptions] lists them, and have power,
// each at the opponent with the least life or at one of their opponents' planeswalkers, and with each creature that must attack, as [engine.Game.MustAttack] says,
// at one of its options, and reports whether a declaration was made. There is an opponent: the game is over otherwise.
// A declaration the game refuses is made again without each of the attackers in turn, then with none, which is refused too while a creature must attack (508.1d):
// no rule the engine knows refuses the attacks built here.
func (a *agent) declareAttackers(g *engine.Game, p model.PlayerID) bool {
	var opponents []model.PlayerID
	var walkers []engine.Attack // the opponents' planeswalkers, as attacks on them
	for q := range model.PlayerID(g.PlayerCount()) {
		if q == p || g.HasLost(q) {
			continue
		}
		opponents = append(opponents, q)
		for _, id := range g.Permanents(q) {
			if o, _ := g.Object(id); o.Types.Has(model.CardTypePlaneswalker) {
				walkers = append(walkers, engine.Attack{Defender: q, Planeswalker: id})
			}
		}
	}
	target := slices.MinFunc(opponents, func(x, y model.PlayerID) int { return g.Life(x) - g.Life(y) })
	var attacks []engine.Attack
	for options := g.AttackOptions(p); len(options) > 0; { // those of one creature follow each other
		id := options[0].Attacker
		n := 1
		for n < len(options) && options[n].Attacker == id {
			n++
		}
		own := options[:n]
		options = options[n:]
		if g.MustAttack(id) {
			attacks = append(attacks, own[a.rng.IntN(len(own))])
			continue
		}
		if g.Power(id) <= 0 || a.rng.IntN(100) >= attackChance {
			continue
		}
		attack := engine.Attack{Defender: target}
		if len(walkers) > 0 && a.rng.IntN(100) < attackWalkerChance {
			attack = walkers[a.rng.IntN(len(walkers))]
		}
		attack.Attacker = id
		attacks = append(attacks, attack)
	}
	err := g.DeclareAttackers(p, attacks)
	if err == nil {
		a.attacked(attacks)
		return true
	}
	a.refused(&a.stats.RefusedAttacks, err)
	for i := range attacks {
		without := slices.Delete(slices.Clone(attacks), i, i+1)
		if g.DeclareAttackers(p, without) == nil {
			a.attacked(without)
			return true
		}
	}
	return g.DeclareAttackers(p, nil) == nil
}

// attacked counts the attackers declared, and those of them that attack a planeswalker.
func (a *agent) attacked(attacks []engine.Attack) {
	a.stats.Attackers += len(attacks)
	a.stats.AttackersOnWalkers += len(slices.DeleteFunc(slices.Clone(attacks), func(at engine.Attack) bool { return at.Planeswalker == 0 }))
}

// declareBlockers declares some of the blocks the player may, each creature blocking once at most, and reports whether a declaration was made.
// A declaration that gives an attacker too few blockers, as one with menace, is refused, and the player blocks nothing.
func (a *agent) declareBlockers(g *engine.Game, p model.PlayerID) bool {
	possible := g.BlockOptions(p)
	var blocks []engine.Block
	for _, i := range a.rng.Perm(len(possible)) {
		b := possible[i]
		if a.rng.IntN(100) < blockChance && !slices.ContainsFunc(blocks, func(o engine.Block) bool { return o.Blocker == b.Blocker }) {
			blocks = append(blocks, b)
		}
	}
	if err := g.DeclareBlockers(p, blocks); err != nil {
		a.refused(&a.stats.RefusedBlocks, err)
		return g.DeclareBlockers(p, nil) == nil
	}
	a.stats.Blockers += len(blocks)
	return true
}

// eagerness returns how likely player p is to act now, in percent.
func (a *agent) eagerness(g *engine.Game, p model.PlayerID) int {
	stack := g.Stack()
	main := g.Step() == model.StepPrecombatMain || g.Step() == model.StepPostcombatMain
	switch {
	case main && g.ActivePlayer() == p && len(stack) == 0:
		return actAtSorcerySpeed
	case len(stack) > 0:
		if c, ok := g.Controller(stack[len(stack)-1]); ok && c != p {
			return actInResponse
		}
	}
	return actAtInstantSpeed
}

// playOrCastOrActivate has the player play a land, or else cast a spell or activate an ability they can pay for, chosen at random, and reports whether one was.
func (a *agent) playOrCastOrActivate(g *engine.Game, p model.PlayerID) bool {
	actions := g.Actions(p)
	for _, act := range actions {
		if key := (playable{act.Object, -1}); act.Kind == engine.ActionKindPlayLand && !a.failed[key] {
			if _, err := g.PlayLandAs(p, act.Object, act.Way.Form); err == nil {
				return true
			}
			a.failed[key] = true
		}
	}
	actions = slices.DeleteFunc(actions, func(act engine.Action) bool {
		key := playable{act.Object, -1}
		if act.Kind == engine.ActionKindActivate {
			key.ability = act.Ability
		}
		return act.Kind == engine.ActionKindPass || act.Kind == engine.ActionKindPlayLand || act.Kind == engine.ActionKindMana || !act.Payable || a.failed[key] || a.activated[key]
	})
	responding := len(g.Stack()) > 0
	for _, i := range a.rng.Perm(len(actions)) {
		act := actions[i]
		var done bool
		if act.Kind == engine.ActionKindActivate {
			done = a.activate(g, p, act)
		} else {
			done = a.cast(g, p, act)
		}
		if done {
			if responding {
				a.stats.Responses++
			}
			return true
		}
	}
	return false
}

// activate has the player activate the ability as the action says, at most once a turn, and reports whether it was activated.
func (a *agent) activate(g *engine.Game, p model.PlayerID, act engine.Action) bool {
	options := func(choices engine.CastChoices) engine.Options {
		return g.ActivationOptions(p, act.Object, act.Ability, choices)
	}
	activate := func(choices engine.CastChoices) error { return g.ActivateAbility(p, act.Object, act.Ability, choices) }
	done, err := a.put(g, p, act, options, func(engine.CastChoices) bool { return true }, activate) // no activation cost reads the targets (#222), and the options list only what can pay it
	if done {
		a.activated[playable{act.Object, act.Ability}] = true
		a.stats.Activations++
	}
	if err != nil {
		a.refused(&a.stats.RefusedActivations, err)
	}
	return done
}

// cast has the player cast the card as the action says, and reports whether it was cast.
func (a *agent) cast(g *engine.Game, p model.PlayerID, act engine.Action) bool {
	options := func(choices engine.CastChoices) engine.Options { return g.CastOptions(p, act.Object, choices) }
	payable := func(choices engine.CastChoices) bool {
		total, err := g.CastCost(p, act.Object, choices)
		return err != nil || total.Payable // a refusal is the cast's to return, and is counted
	}
	done, err := a.put(g, p, act, options, payable, func(choices engine.CastChoices) error { return g.CastSpell(p, act.Object, choices) })
	if done {
		a.stats.Casts++
	}
	if err != nil {
		a.refused(&a.stats.RefusedCasts, err)
	}
	return done
}

// put has the player put the spell or ability of the action on the stack by do, with the choices made among its options, and reports whether it was put there,
// or else the error of the game's refusal, rather than there being no legal choice. Its X, if its cost has one, is chosen at random among the values the options say the player can pay,
// up to half the permanents they control above the least one ([engine.Options].X); the least is taken where the one drawn isn't among them.
// Choices whose total cost the player can't pay, as payable tells before do, are made again: at the least X, then avoiding their targets where there are others, chooseTries times in all,
// after which the player gives the action up, which the game didn't refuse (#222).
func (a *agent) put(g *engine.Game, p model.PlayerID, act engine.Action, options func(engine.CastChoices) engine.Options, payable func(engine.CastChoices) bool, do func(engine.CastChoices) error) (done bool, refusal error) {
	key := playable{act.Object, -1}
	paid := 1 // the object of a spell's additional cost, if it has one
	if act.Kind == engine.ActionKindActivate {
		key.ability, paid = act.Ability, act.Cost.SacrificeN.N+act.Cost.Discard.N // a cost has one such part at most
		if act.Cost.TapUntapped != nil {
			paid = 1
		}
	}
	start := engine.CastChoices{}
	if act.Kind == engine.ActionKindCast {
		start.Proposal = act.Proposal
	}
	least, x := 0, 0
	if xs := options(start).X; len(xs) > 0 { // the values don't depend on the X of the choices
		least, x = xs[0], xs[0]
		if larger := least + a.rng.IntN(len(g.Permanents(p))/2+1); slices.Contains(xs, larger) {
			x = larger
		}
	}
	avoid := map[model.Target]bool{} // the targets of choices the player couldn't pay for
	for tries := 0; ; {
		choices := start
		choices.X = x
		o := options(choices)
		if act.Kind == engine.ActionKindCast {
			paid = min(len(o.Paid), paid)
		}
		other, ok := a.choose(g, p, o, paid, avoid, &choices)
		if !ok {
			a.failed[key] = true
			return false, nil
		}
		if !payable(choices) {
			a.stats.UnpayableChoices++
			if tries++; tries == chooseTries {
				a.failed[key] = true
				return false, nil
			}
			if x != least {
				x = least
				continue
			}
			for _, ts := range choices.Targets {
				for _, t := range ts {
					avoid[t] = true
				}
			}
			continue
		}
		if err := do(choices); err != nil {
			a.failed[key] = true
			return false, err
		}
		a.stats.OtherModes += other
		if x != least {
			a.stats.LargerX++
		}
		return true, nil
	}
}

// choose chooses among the options of a spell or ability: as many modes as it needs or more, at random, for each target candidates at random, those that aren't the player's where there are any,
// of those the ones not to avoid where there are any, for an instance that divides an amount a number of targets at random, each with 1 and the rest at random,
// and paid of what its cost names, at random. It reports whether there is a legal choice, and how many of the modes chosen are past the first ones it needs.
func (a *agent) choose(g *engine.Game, p model.PlayerID, options engine.Options, paid int, avoid map[model.Target]bool, choices *engine.CastChoices) (other int, ok bool) {
	need := max(options.Least, 1)
	if len(options.Modes) < need || len(options.Paid) < paid {
		return 0, false
	}
	modes := options.Modes[:1]
	if len(options.Modes) > 1 || options.Modes[0].Text != "" {
		most := min(max(options.Most, need), len(options.Modes))
		picked := a.rng.Perm(len(options.Modes))[:need+a.rng.IntN(most-need+1)]
		slices.Sort(picked) // in the order printed
		modes = make([]engine.ModeOption, len(picked))
		for i, j := range picked {
			modes[i] = options.Modes[j]
			choices.Modes = append(choices.Modes, options.Modes[j].Mode)
			if j >= need {
				other++
			}
		}
	}
	var division [][]int // what each target of an instance receives, for those that divide an amount
	divides := false
	for _, m := range modes {
		for _, t := range m.Targets {
			candidates := slices.Clone(t.Candidates)
			a.rng.Shuffle(len(candidates), func(i, j int) { candidates[i], candidates[j] = candidates[j], candidates[i] })
			slices.SortStableFunc(candidates, func(x, y model.Target) int { // the ones to avoid last
				switch {
				case avoid[x] == avoid[y]:
					return 0
				case avoid[x]:
					return 1
				}
				return -1
			})
			var targets []model.Target
			wanted := min(max(t.Least, 1), t.Most)
			if n := min(t.Most, len(candidates)); t.Divide > 0 && n > 0 { // "up to" may have nothing to target (115.6)
				wanted = 1 + a.rng.IntN(n)
			}
			for _, c := range candidates {
				if len(targets) < wanted && !a.mine(g, p, c) {
					targets = append(targets, c)
				}
			}
			for _, c := range candidates {
				if len(targets) < t.Least && !slices.Contains(targets, c) {
					targets = append(targets, c)
				}
			}
			choices.Targets = append(choices.Targets, targets)
			var shares []int
			if t.Divide > 0 {
				shares, divides = a.divide(t.Divide, len(targets)), true
			}
			division = append(division, shares)
		}
	}
	if divides {
		choices.Division = division
	}
	for _, i := range a.rng.Perm(len(options.Paid))[:paid] {
		choices.Paid = append(choices.Paid, options.Paid[i])
	}
	return other, true
}

// divide divides the amount among n targets, 1 to each and the rest at random; no share for no target.
func (a *agent) divide(amount, n int) []int {
	if n == 0 {
		return nil
	}
	shares := slices.Repeat([]int{1}, n)
	for range amount - n {
		shares[a.rng.IntN(n)]++
	}
	return shares
}

// mine reports whether the target is the player or what they control.
func (a *agent) mine(g *engine.Game, p model.PlayerID, t model.Target) bool {
	if t.Object == 0 {
		return t.Player == p
	}
	c, ok := g.Controller(t.Object)
	return ok && c == p
}
