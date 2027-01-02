package sim

import (
	"cmp"
	"errors"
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
	attackWalkerChance = 35 // for an attacker, when it may attack a planeswalker: to attack one of them rather than a player
	blockChance        = 50 // for each block the creature it would block with is still free for
	exertChance        = 50 // for an attacker that may be exerted: to exert it
)

// chooseTries is how many times the agent makes the choices of a spell before it gives it up, when it can't pay the total cost of what it chose (#222).
const chooseTries = 3

// agentStream is the stream of the agent's source of randomness: any fixed one will do, the seed alone picks the game.
const agentStream = 199

// agent plays every player's turns by a seeded policy, deciding from what that player may see ([engine.PlayerView]) and acting on the game, so that the game of a seed is the same each time: it plays a land, then, as likely as the policy says, casts a spell or activates an ability
// it can pay for, chosen at random, at sorcery or at instant speed, with modes, X and targets chosen at random, targeting what isn't the player's where it can, each ability at most once a turn;
// it attacks with most of its creatures that can attack ([engine.PlayerView.CanAttack]), at the opponent with the least life it may attack or at a planeswalker, and blocks with some of its creatures.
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

// playable is a card to play, cast or suspend, or a permanent to turn face up, whose ability is none, or an ability of an object to activate. Casting and suspending a card share their key,
// so a cast given up also leaves its suspension aside for the rest of the step.
type playable struct {
	object  model.ObjectID
	ability model.AbilityID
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

// beginTurn clears what the agent noted of the turn before, if the turn of that number has just begun, and reports whether it has.
func (a *agent) beginTurn(turn int) bool {
	if turn == a.turn {
		return false
	}
	a.turn, a.failed, a.activated = turn, map[playable]bool{}, map[playable]bool{}
	return true
}

// refused counts in n what the game refused of the agent's choices, and keeps the error of the first refusal of all.
func (a *agent) refused(n *int, err error) {
	*n++
	if a.stats.FirstRefusal == nil {
		a.stats.FirstRefusal = err
	}
}

// act does what the question asks of its player, a choice left to the simulation, and reports whether it did.
func (a *agent) act(g table, q engine.Question) bool {
	switch q.Kind {
	case engine.QuestionKindPriority:
		return a.actOrPass(g, q.Player)
	case engine.QuestionKindAttackers:
		return a.declareAttackers(g, q.Player)
	case engine.QuestionKindBlockers:
		return a.declareBlockers(g, q.Player)
	case engine.QuestionKindChoice:
	}
	return false
}

// actOrPass has the player, who has priority, act as likely as the policy says, or else pass. It reports whether the game can go on from there: a refused act can leave
// its irreversible mana abilities activated (734.1), which can end the game or have the player leave it (104.3b), and the game then refuses their pass, having moved on.
func (a *agent) actOrPass(g table, p model.PlayerID) bool {
	v := g.ViewOf(p)
	if a.step != v.Step() {
		a.step, a.failed = v.Step(), map[playable]bool{}
	}
	if a.rng.IntN(100) < a.eagerness(v, p) && a.playOrCastOrActivate(g, p) {
		return true
	}
	err := g.PassPriority(p)
	return err == nil || errors.Is(err, engine.ErrGameOver) || errors.Is(err, engine.ErrLeftGame)
}

// declareAttackers declares attacks with most creatures the player controls that can attack and have power, and with each creature that must attack, as [engine.PlayerView.MustAttack] says.
// Each attack is one of the creature's options, as [engine.PlayerView.AttackOptions] lists them: at the opponent with the least life among them, or at a planeswalker among them,
// and at any of them for a creature that must attack. The agent exerts a creature that may be exerted half the time ([engine.PlayerView.CanExert]).
// It reports whether a declaration was made.
// A creature that must attack does so by one of its free options, as [engine.PlayerView.AttackCost] tells them: no requirement has it pay (508.1d).
// A declaration the game refuses, or one the player can't pay for, is made again without each of the attackers in turn, then with those that must attack alone,
// which is free.
func (a *agent) declareAttackers(g table, p model.PlayerID) bool {
	v := g.ViewOf(p)
	var attacks, musts []model.Attack
	for options := v.AttackOptions(); len(options) > 0; { // those of one creature follow each other
		id := options[0].Attacker
		n := 1
		for n < len(options) && options[n].Attacker == id {
			n++
		}
		own := options[:n]
		options = options[n:]
		if v.MustAttack(id) {
			free := slices.DeleteFunc(slices.Clone(own), func(at model.Attack) bool { return v.AttackCost([]model.Attack{at}) != model.ManaCost{} })
			attack := a.mayExert(v, free[a.rng.IntN(len(free))])
			attacks, musts = append(attacks, attack), append(musts, attack)
			continue
		}
		if creature, _ := v.Object(id); creature.Power <= 0 || a.rng.IntN(100) >= attackChance {
			continue
		}
		// The player comes before their planeswalkers in the options, so is the one attacked among equals.
		attack := slices.MinFunc(own, func(x, y model.Attack) int { return life(v, x.Defender) - life(v, y.Defender) })
		walkers := slices.DeleteFunc(slices.Clone(own), func(at model.Attack) bool { return at.Planeswalker == 0 })
		if len(walkers) > 0 && a.rng.IntN(100) < attackWalkerChance {
			attack = walkers[a.rng.IntN(len(walkers))]
		}
		attacks = append(attacks, a.mayExert(v, attack))
	}
	err := g.DeclareAttackers(p, attacks)
	if err == nil {
		a.attacked(attacks)
		return true
	}
	if errors.Is(err, engine.ErrNotEnoughMana) {
		a.stats.UnpaidAttacks++ // no fault: nothing tells the agent what it can pay before it declares
	} else {
		a.refused(&a.stats.RefusedAttacks, err)
		a.stats.FirstRefusedAttack = cmp.Or(a.stats.FirstRefusedAttack, err)
	}
	for i := range attacks {
		without := slices.Delete(slices.Clone(attacks), i, i+1)
		if g.DeclareAttackers(p, without) == nil {
			a.attacked(without)
			return true
		}
	}
	if g.DeclareAttackers(p, musts) != nil {
		return false
	}
	a.attacked(musts)
	return true
}

// mayExert returns the attack, exerting its creature half the times it may be.
func (a *agent) mayExert(v engine.PlayerView, attack model.Attack) model.Attack {
	attack.Exert = v.CanExert(attack.Attacker) && a.rng.IntN(100) < exertChance
	return attack
}

// life returns the life total of player p, 0 for none.
func life(v engine.PlayerView, p model.PlayerID) int {
	player, _ := v.Player(p)
	return player.Life
}

// attacked counts the attackers declared, and those of them that attack a planeswalker.
func (a *agent) attacked(attacks []model.Attack) {
	a.stats.Attackers += len(attacks)
	a.stats.AttackersOnWalkers += len(slices.DeleteFunc(slices.Clone(attacks), func(at model.Attack) bool { return at.Planeswalker == 0 }))
}

// declareBlockers declares some of the blocks the player may, each creature blocking once at most, and reports whether a declaration was made.
// An attacker given fewer creatures than it needs ([engine.PlayerView.MinimumBlockers]), as one with menace given one, is left unblocked; one is given no more than it
// allows ([engine.PlayerView.MaximumBlockers]).
// A declaration the game refuses, or one the player can't pay for, is made again with no block, which is free.
func (a *agent) declareBlockers(g table, p model.PlayerID) bool {
	v := g.ViewOf(p)
	possible := v.BlockOptions()
	var blocks []model.Block
	given := map[model.ObjectID]int{}
	for _, i := range a.rng.Perm(len(possible)) {
		b := possible[i]
		if a.rng.IntN(100) < blockChance && !slices.ContainsFunc(blocks, func(o model.Block) bool { return o.Blocker == b.Blocker }) && given[b.Attacker] < v.MaximumBlockers(b.Attacker) {
			blocks = append(blocks, b)
			given[b.Attacker]++
		}
	}
	blocks = slices.DeleteFunc(blocks, func(b model.Block) bool { return given[b.Attacker] < v.MinimumBlockers(b.Attacker) })
	if err := g.DeclareBlockers(p, blocks); err != nil {
		if errors.Is(err, engine.ErrNotEnoughMana) {
			a.stats.UnpaidBlocks++ // no fault, as for attacks
		} else {
			a.refused(&a.stats.RefusedBlocks, err)
			a.stats.FirstRefusedBlock = cmp.Or(a.stats.FirstRefusedBlock, err)
		}
		return g.DeclareBlockers(p, nil) == nil
	}
	a.stats.Blockers += len(blocks)
	return true
}

// eagerness returns how likely player p is to act now, in percent.
func (a *agent) eagerness(v engine.PlayerView, p model.PlayerID) int {
	stack := v.Stack()
	main := v.Step() == model.StepPrecombatMain || v.Step() == model.StepPostcombatMain
	switch {
	case main && v.ActivePlayer() == p && len(stack) == 0:
		return actAtSorcerySpeed
	case len(stack) > 0:
		if top, ok := v.Object(stack[len(stack)-1]); ok && top.Controller != p {
			return actInResponse
		}
	}
	return actAtInstantSpeed
}

// playOrCastOrActivate has the player play a land, or else cast a spell, suspend a card, turn a permanent face up or activate an ability they can pay for, chosen at random,
// and reports whether one was.
func (a *agent) playOrCastOrActivate(g table, p model.PlayerID) bool {
	v := g.ViewOf(p)
	actions := v.Actions()
	for _, act := range actions {
		if key := (playable{object: act.Object}); act.Kind == engine.ActionKindPlayLand && !a.failed[key] {
			if err := g.Perform(p, act); err == nil {
				return true
			}
			a.failed[key] = true
		}
	}
	actions = slices.DeleteFunc(actions, func(act engine.Action) bool {
		key := playable{object: act.Object}
		if act.Kind == engine.ActionKindActivate {
			key.ability = act.Ability
		}
		return act.Kind == engine.ActionKindPass || act.Kind == engine.ActionKindPlayLand || act.Kind == engine.ActionKindMana || !act.Payable || a.failed[key] || a.activated[key]
	})
	responding := len(v.Stack()) > 0
	for _, i := range a.rng.Perm(len(actions)) {
		act := actions[i]
		var done bool
		switch act.Kind {
		case engine.ActionKindActivate:
			done = a.activate(g, p, act)
		case engine.ActionKindSuspend:
			done = a.special(g, p, act, &a.stats.Suspends, &a.stats.RefusedSuspends)
		case engine.ActionKindTurnFaceUp:
			done = a.special(g, p, act, &a.stats.TurnedFaceUp, &a.stats.RefusedTurnsFaceUp)
		case engine.ActionKindCast:
			done = a.cast(g, p, act)
		case engine.ActionKindPass, engine.ActionKindPlayLand, engine.ActionKindMana: // not among those left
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
func (a *agent) activate(g table, p model.PlayerID, act engine.Action) bool {
	v := g.ViewOf(p)
	n, ok := a.newAnnouncement(v, p, act, v.ActivationOptions(act.Object, act.Ability, engine.CastChoices{}))
	if !ok {
		a.failed[playable{act.Object, act.Ability}] = true
		return false
	}
	if err := n.perform(g, p); err != nil { // no activation cost reads the targets (#222), so the choices aren't made again
		a.failed[playable{act.Object, act.Ability}] = true
		a.refused(&a.stats.RefusedActivations, err)
		return false
	}
	n.count()
	a.activated[playable{act.Object, act.Ability}] = true
	a.stats.Activations++
	return true
}

// special has the player take the special action as the action says, counted in done, or in refused if the game refuses it, and reports whether it was taken.
func (a *agent) special(g table, p model.PlayerID, act engine.Action, done, refused *int) bool {
	if err := g.Perform(p, act); err != nil {
		a.failed[playable{object: act.Object}] = true
		a.refused(refused, err)
		return false
	}
	*done++
	return true
}

// cast has the player cast the card as the action says, and reports whether it was cast. Choices whose total cost the player can't pay, which the game refuses (601.2h),
// are made again, chooseTries times in all, after which the player gives the spell up (#222). Any other refusal is counted, one for the mana of choices
// [engine.PlayerView.CastCost] says they can pay for included (#134).
func (a *agent) cast(g table, p model.PlayerID, act engine.Action) bool {
	v := g.ViewOf(p)
	n, ok := a.newAnnouncement(v, p, act, v.CastOptions(act.Object, engine.CastChoices{Proposal: act.Proposal}))
	for tries := 1; ok; tries++ {
		err := n.perform(g, p)
		if err == nil {
			n.count()
			a.stats.Casts++
			return true
		}
		if !errors.Is(err, engine.ErrNotEnoughMana) || n.payable(v) {
			a.refused(&a.stats.RefusedCasts, err)
			break
		}
		a.stats.UnpayableChoices++
		if tries == chooseTries {
			break
		}
		n.again()
	}
	a.failed[playable{object: act.Object}] = true
	return false
}
