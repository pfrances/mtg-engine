package engine

import (
	"errors"
	"fmt"
	"slices"
	"sync/atomic"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/targeting"
	"mtg-engine/model"
)

// A choice made while the game does something is made in the middle of code, that of the cards and the engine's own, that can't be stopped where it is and gone on with from there later, in a clone or not.
// What can be is doing it again: the game being deterministic, the acts of the players since some moment, with the choices made in them, come to the same choice from the game as it was then.
// So a game keeps itself as it was some acts ago, the acts since and those choices. An act is what a player does through a method of [Game] that changes it, and all that follows until the game waits for a player:
// nothing the engine does is outside one, so that there is no list to keep of what can ask for a choice.
// A game that waits for a choice stops the act where it is, by unwinding it, and stays as it is there to be looked at; making the choice does the acts again from the game kept.
// What was in progress as the act was unwound, such as a batch of events, is so never gone on with: closing a batch does nothing while the act is unwound.

// ErrNoChoice is returned when a player makes a choice the game doesn't wait for from them, or can't go on from: see [Config.Unreplayable].
var ErrNoChoice = errors.New("no choice to make")

// ErrIllegalChoice is returned when a choice is made with options that can't be chosen. For one a [Chooser] makes, it is the game's fault ([Game.Fault]), and [Checks.Report] is told of it, see [Checks.Choices].
var ErrIllegalChoice = errors.New("illegal choice")

// ErrUnseenOption is what [Checks.Report] is told of a choice that offers a player a card of a hidden zone they don't see (400.2), see [Checks.Choices].
var ErrUnseenOption = errors.New("an option the asked player doesn't see")

// ErrActUnderWay is returned when a player acts while an act is under way: the game waits on a choice in it, or a [Chooser] or an [Observer] is being called.
// Once the game is over, such an act returns [ErrGameOver] instead (104.1).
var ErrActUnderWay = errors.New("an act is under way")

// ErrNotDeterministic is returned when a choice is made and doing the acts again doesn't come to it: the effect of a card isn't deterministic, or keeps a state of its own.
var ErrNotDeterministic = errors.New("the game came to something else as it was done again")

// actsKept is how many acts are done before the game is kept again: the more, the less often it is copied, and the more there is to do again for a choice waited for.
const actsKept = 8

// made is a choice made, and the options chosen, by index, which are legal.
type made struct {
	choice choices.Choice
	chosen []int
}

// journal is what it takes to come to the choice being made again: the game as it was some acts ago, the acts since, the last of them the one being done, and the choices made in them.
type journal struct {
	kept *keptGame // nil if the game can't be done again
	acts []act
	made []made
	next int // the index of the next choice to make again, as the acts are done again
}

// keptGame is a game as it was, which nothing changes while a journal needs it.
type keptGame struct {
	game Game
	lent atomic.Bool // whether the journal of a clone may need it
}

// keep starts the journal again from the game as it is, in what it holds already unless a clone may need that.
func (j *journal) keep(g *Game) {
	if j.kept == nil || j.kept.lent.Load() {
		*j = journal{kept: &keptGame{}}
	}
	g.copyTo(&j.kept.game)
	j.acts, j.made, j.next = j.acts[:0], j.made[:0], 0
}

// lend returns the journal for a clone.
func (j *journal) lend() journal {
	if j.kept == nil {
		return journal{}
	}
	j.kept.lent.Store(true)
	return journal{kept: j.kept, acts: slices.Clip(j.acts), made: slices.Clip(j.made), next: j.next}
}

// driver runs the game's acts, unwinding one that stops for a choice, and holds who makes its choices and what doing them again takes: the journal, how the game keeps itself,
// the act being done, what its observer is to be told of it, and why doing them again came to something else; and the first fault of the play ([Game.Fault]).
// It is what the game is made of to be played, not what it has come to.
type driver struct {
	chooser     Chooser
	journal     journal
	observation observation
	// unreplayable reports whether the game keeps nothing to do its acts again from; see [Config.Unreplayable]. If it doesn't, it keeps itself every actsKept acts.
	unreplayable bool
	actsKept     int
	// acting reports whether an act is being done, and stopping whether it is being unwound; diverged is why doing the acts again didn't come to what they came to.
	acting, stopping bool
	diverged         error
	fault            error
}

// forCopy returns the driver for a copy of the game: how it is played and its fault, without a journal, an act being done, a divergence, or an observer.
func (d *driver) forCopy() driver {
	return driver{chooser: d.chooser, unreplayable: d.unreplayable, actsKept: d.actsKept, fault: d.fault}
}

// run does the act to the game, or stops in the middle of it if the game waits for a choice, see [driver.stop]. d is the game's own driver, &g.driver.
func (d *driver) run(g *Game, a act) error {
	d.acting = true
	d.observation.begin()
	defer func() {
		d.acting = false
		if d.stopping {
			d.stopping = false
			if r := recover(); r != unwinding { // only what stop panics with: anything else is a failure
				panic(r) //nolint:forbidigo // raises again what isn't stop's
			}
		}
	}()
	return a.do(g)
}

// unwinding is what stop panics with, and run recovers alone.
const unwinding = "unwinding an act"

// stop unwinds the act being done, which run ends.
func (d *driver) stop() {
	d.stopping = true
	panic(unwinding) //nolint:forbidigo // not a failure: run recovers it, and nothing else unwinds code of the cards that waits for a choice
}

// act does the act: every exported method that changes the game does what it does through it, but [Game.Choose], which goes on with the act under way.
// An act that isn't possible, which returns an error, has changed nothing, unless the error is [ErrNotReversed]: then it has changed what that says, and is an act of the journal as any other.
func (g *Game) act(a act) error {
	underWay := g.driver.acting || g.waiting != nil
	switch {
	case underWay && g.outcome.Over():
		return ErrGameOver // 104.1: a Chooser or an Observer called once the game has ended is told so
	case underWay:
		return ErrActUnderWay
	case g.driver.unreplayable:
		err := g.driver.run(g, a)
		if !refused(err) {
			g.done()
		}
		return err
	}
	j := &g.driver.journal
	if j.kept == nil || len(j.acts) >= g.driver.actsKept {
		j.keep(g)
	}
	acts, choicesMade := len(j.acts), len(j.made)
	j.acts, j.next = append(j.acts, a), choicesMade
	err := g.driver.run(g, a)
	if refused(err) {
		j.acts, j.made = j.acts[:acts:acts], j.made[:choicesMade:choicesMade]
		return err
	}
	g.done()
	return err
}

// done is what follows an act that was not refused: its check, then the observer is told of it.
func (g *Game) done() {
	g.checkAct()
	g.driver.observation.tell(g)
}

// refused reports whether the error of an act has it have changed nothing: any but [ErrNotReversed].
func refused(err error) bool { return err != nil && !errors.Is(err, ErrNotReversed) }

// ask returns the options the player chooses, by index, which are legal, or the ones chosen already if the acts are done again.
// If the chooser defers the choice, the game waits, if it can, unless it is over, as a game ends at once (104.1): the choice is then made as [DefaultChooser] would.
func (g *Game) ask(c choices.Choice) []int {
	j := &g.driver.journal
	if j.next < len(j.made) {
		m := &j.made[j.next]
		if !choosing.Same(&m.choice, &c) {
			g.driver.diverged = fmt.Errorf("choice %+v instead of %+v: %w", c, m.choice, ErrNotDeterministic)
			g.driver.stop()
		}
		j.next++
		return m.chosen
	}
	g.checkSeen(&c)
	g.waiting = &c
	chosen, ok := g.driver.chooser.Choose(g.ViewOf(c.Player), copyOfChoice(c))
	if !ok && g.driver.acting && j.kept != nil && !g.outcome.Over() {
		g.driver.stop()
	}
	g.waiting = nil
	legal := ok && g.legalChoice(&c, chosen)
	if ok && !legal {
		err := fmt.Errorf("%w: a Chooser chose %v of %+v", ErrIllegalChoice, chosen, c)
		g.driver.keepFault(err)
		if g.checks.Choices {
			g.checks.Report(err)
		}
	}
	if legal {
		chosen = slices.Clone(chosen)
	} else {
		chosen, _ = DefaultChooser{}.Choose(g.ViewOf(c.Player), c)
	}
	if g.driver.acting && j.kept != nil {
		j.made = append(j.made, made{c, chosen})
		j.next++
	}
	return chosen
}

// Choose makes the choice the game waits for, as p, the player it waits on, choosing the options of the indexes, and has the game go on.
// It returns [ErrNoChoice] if the game waits on no choice of p's, as when it is over (104.1), while its Chooser is making it, or if the game can't go on from it ([Config.Unreplayable]), and [ErrIllegalChoice] for options that can't be chosen: either leaves the game as it was.
// It returns [ErrNotDeterministic] if that can't be done because of a card; the game then can't go on.
// It also returns the refusal of the act under way, whose player may not be p, if the choices made in it make it one, as the act would have returned it had they been made at once: the act changed nothing,
// but for what [ErrNotReversed] says, and the game doesn't wait.
func (g *Game) Choose(p model.PlayerID, chosen []int) error {
	j := g.driver.journal
	if g.waiting == nil || g.waiting.Player != p || g.driver.acting || j.kept == nil || g.outcome.Over() {
		return ErrNoChoice
	}
	if !g.legalChoice(g.waiting, chosen) {
		return ErrIllegalChoice
	}
	waited, played, observer := g.waiting, g.driver.forCopy(), g.driver.observation // how the game is played, its own and not the game kept's
	j.kept.game.copyTo(g)
	g.driver, g.driver.observation = played, observer
	g.driver.journal = journal{kept: j.kept, acts: j.acts, made: append(slices.Clip(j.made), made{*waited, slices.Clone(chosen)})}
	err := g.redo()
	switch {
	case errors.Is(err, ErrNotDeterministic):
		g.driver.journal, g.waiting = j, waited
	case !refused(err):
		g.done()
	}
	return err // of the act under way, as it would have been had the choices been made at once
}

// legalChoice reports whether the options of the indexes can be chosen: [choosing.Legal], and the rule of what is chosen for, if it has one:
// the division of combat damage (702.19b), the division among targets (601.2d), and the damage a shield prevents, no more of one than its amount (615.7).
func (g *Game) legalChoice(c *choices.Choice, chosen []int) bool {
	if !choosing.Legal(c, chosen) {
		return false
	}
	if c.Purpose.Action == model.ActionPreventDamage {
		return legalPrevention(c, chosen)
	}
	if c.Purpose.Action == model.ActionDivide {
		return targeting.LegalDivision(c, chosen)
	}
	return c.Purpose.Action != model.ActionAssignDamage || g.combat.LegalDivision(&g.world, (*asks)(g), c, chosen)
}

// legalPrevention reports whether the options of the indexes, the damage a shield prevents, prevent no more of a damage than its amount (615.7).
func legalPrevention(c *choices.Choice, chosen []int) bool {
	for i, o := range c.Options {
		if choosing.TimesChosen(chosen, i) > o.Number {
			return false
		}
	}
	return true
}

// redo does the acts of the journal again, with the choices made, in the game kept.
// The last act is the one under way: its error is returned as it is, not as [ErrNotDeterministic], and if it is refused ([refused]) it is dropped from the journal with its choices.
// The limit: a card whose act, done again, diverges only by being refused as the last act is, is reported as that refusal, not as not deterministic.
func (g *Game) redo() error {
	j := &g.driver.journal
	var last error // of the last act
	for i, a := range j.acts {
		before, first := len(j.made), j.next
		err := g.driver.run(g, a)
		last = err
		switch {
		case g.driver.diverged != nil:
			return g.driver.diverged
		case refused(err) && i == len(j.acts)-1:
			j.acts, j.made, j.next = j.acts[:i:i], j.made[:first:first], first // the act under way is refused after the choices made in it: it is out of the journal, with its choices, as [Game.act] has it for one refused at once
			return err
		case refused(err):
			return fmt.Errorf("doing an act again: %w: %w", ErrNotDeterministic, err)
		case i < len(j.acts)-1 && (g.waiting != nil || len(j.made) > before):
			return fmt.Errorf("an act with more choices than it had: %w", ErrNotDeterministic)
		}
	}
	if j.next < len(j.made) {
		return fmt.Errorf("an act with fewer choices than it had: %w", ErrNotDeterministic)
	}
	return last
}
