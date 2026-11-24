package engine

import (
	"errors"
	"slices"
)

// A choice made in the middle of an action, a resolution say, is made by code of the cards that can't be stopped and copied where it is.
// So that the game can be, the engine keeps the game as the action began and the answers given since: the action being deterministic,
// doing it again from there with the same answers comes to the same choice. That is how a clone made inside a choice goes on, and a game that waits for one.
// The actions are a spell or ability resolving (608) and triggered abilities being put on the stack (603.3), each with all that follows, in the engine, until a player receives priority.

// ErrNoChoice is returned when a choice is answered that the game doesn't wait for.
var ErrNoChoice = errors.New("no choice to answer")

// ErrIllegalChoice is returned when a choice is answered with options that can't be chosen.
var ErrIllegalChoice = errors.New("illegal choice")

// replay is an action being done, as it can be done again.
type replay struct {
	start *Game // the game as it began, which nothing changes but the next action; nil if the action can't be done again
	do    func(*Game)
	// answers are those given since it began, and next the index of the next one to give again, as it is done again.
	answers []answer
	next    int
}

// answer is the answer to what a [Chooser] was asked; the method called decides which field holds it.
type answer struct {
	chosen  []int
	returns bool
	ordered []TriggeredAbility
}

// perform does the action, which ends what the game does until it waits for a player: nothing comes after it.
// It takes the action as one that can be done again from here, in place of the one it is the end of.
func (g *Game) perform(do func(*Game)) {
	switch {
	case g.vain:
		do(g)
		return
	case g.unreplayable:
	default:
		start := g.spare
		if start == nil {
			start = &Game{}
		}
		g.spare = start
		g.copyTo(start)
		g.replay = replay{start: start, do: do}
	}
	g.run(do)
}

// run does the action, unless the game waits for a choice in it: then the game stays as it is at that choice.
func (g *Game) run(do func(*Game)) {
	g.performing++
	do(g)
	g.performing--
	if g.performing > 0 {
		return
	}
	if g.waitsAt != nil {
		*g = *g.waitsAt
		return
	}
	g.replay = replay{}
}

// ask returns the answer to what the chooser is asked, or the one given already if the action is done again.
func (g *Game) ask(chooser func(Chooser) answer) answer {
	if g.vain {
		return chooser(DefaultChooser{})
	}
	if r := &g.replay; r.next < len(r.answers) {
		r.next++
		return r.answers[r.next-1]
	}
	a := chooser(g.chooser)
	if g.replay.start != nil {
		g.replay.answers = append(g.replay.answers, a)
		g.replay.next++
	}
	return a
}

// askChoice returns the indexes of the options the chooser chooses, which are legal. If it doesn't choose now, and the action can be done again, the game waits:
// as it is now is kept, to be restored once the action is done. The action goes on meanwhile, in vain, with the answers of [DefaultChooser].
func (g *Game) askChoice(c Choice) []int {
	if r := &g.replay; g.vain || r.next < len(r.answers) {
		return g.ask(func(d Chooser) answer {
			chosen, _ := d.Choose(g, c)
			return answer{chosen: chosen}
		}).chosen
	}
	g.waiting = &c
	asked := c
	asked.Options = slices.Clone(c.Options)
	chosen, now := g.chooser.Choose(g, asked)
	if !now && g.replay.start != nil {
		w := &Game{}
		g.copyTo(w)
		w.waiting, w.replay = g.waiting, g.replay
		g.waitsAt, g.vain = w, true
	}
	g.waiting = nil
	if g.vain || !now {
		chosen, _ = DefaultChooser{}.Choose(g, c)
	}
	return g.ask(func(Chooser) answer { return answer{chosen: slices.Clone(chosen)} }).chosen
}

// Waiting returns the choice the game waits for: one its [Chooser] didn't make at once, or, in a clone made while a choice was being made, that choice.
// Until [Game.Answer] answers it, no player has priority and the game doesn't go on. ok is false if the game waits for none.
func (g *Game) Waiting() (c Choice, ok bool) {
	if g.waiting == nil {
		return Choice{}, false
	}
	c = *g.waiting
	c.Options = slices.Clone(c.Options)
	return c, true
}

// Answer makes the choice the game waits for, choosing the options of the indexes, and has the game go on.
func (g *Game) Answer(chosen []int) error {
	if g.waiting == nil || g.performing > 0 || g.replay.start == nil {
		return ErrNoChoice
	}
	if !g.waiting.legal(chosen) {
		return ErrIllegalChoice
	}
	r := g.replay
	r.start.copyTo(g) // what it holds is its own: a game that waits is a copy
	g.spare = r.start
	g.replay = replay{start: r.start, do: r.do, answers: append(slices.Clip(r.answers), answer{chosen: slices.Clone(chosen)})}
	g.run(r.do)
	return nil
}

// canAsk reports whether the spell or ability can have a player choose something as it resolves; one whose effect is code can.
func (a *Ability) canAsk(o *object) bool {
	if a.effect != nil || o.triggering != nil {
		return true
	}
	return slices.ContainsFunc(a.Effects, func(e Effect) bool {
		return e.Kind == EffectKindProliferate || e.Kind == EffectKindSearchToBattlefield || e.Kind == EffectKindSearchToHand || e.Kind == EffectKindSacrifice || e.Kind == EffectKindCustom
	})
}

// asks reports whether its controller chooses modes or targets for the triggered ability as they put it on the stack.
func (t *pendingTrigger) asks() bool {
	a := t.ability.announcement(t.triggering)
	return len(a.Modes) != 1 || a.Least != 1 || len(a.Modes[0].Targets) > 0
}
