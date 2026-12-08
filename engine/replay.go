package engine

import (
	"errors"
	"fmt"
	"slices"
	"sync/atomic"

	"mtg-engine/model"
)

// A choice made while the game does something is made in the middle of code, that of the cards and the engine's own, that can't be stopped where it is and gone on with from there later, in a clone or not.
// What can be is doing it again: the game being deterministic, the acts of the players since some moment, with the answers given to the choices made in them, come to the same choice from the game as it was then.
// So a game keeps itself as it was some acts ago, the acts since and the answers. An act is what a player does through a method of [Game] that changes it, and all that follows until the game waits for a player:
// nothing the engine does is outside one, so that there is no list to keep of what can ask for a choice.
// A game that waits for a choice stops the act where it is, by unwinding it, and stays as it is there to be looked at; answering it does the acts again from the game kept.
// What was in progress as the act was unwound, such as a batch of events, is so never gone on with.

// ErrNoChoice is returned when a choice is answered that the game doesn't wait for, or can't go on from: see [Game.SetUnreplayable].
var ErrNoChoice = errors.New("no choice to answer")

// ErrIllegalChoice is returned when a choice is answered with options that can't be chosen.
var ErrIllegalChoice = errors.New("illegal choice")

// ErrWaiting is returned when a player tries to act while the game waits for a choice (see [Game.Waiting]), or while a [Chooser] is making one.
var ErrWaiting = errors.New("the game waits for a choice")

// ErrNotDeterministic is returned when a choice is answered and doing the acts again doesn't come to it: the effect of a card isn't deterministic, or keeps a state of its own.
var ErrNotDeterministic = errors.New("the game came to something else as it was done again")

// actsKept is how many acts are done before the game is kept again: the more, the less often it is copied, and the more there is to do again for a choice waited for.
const actsKept = 8

// act is what a player does. It changes nothing but the game it is given, as it can be done again, and in the clones of the game too.
type act func(*Game) error

// answer is how a choice was made: the options chosen, by index, which are legal.
type answer struct {
	choice Choice
	chosen []int
}

// journal is what it takes to come to the choice being made again: the game as it was some acts ago, the acts since, the last of them the one being done, and the answers given in them.
type journal struct {
	kept    *keptGame // nil if the game can't be done again
	acts    []act
	answers []answer
	next    int // the index of the next answer to give again, as the acts are done again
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
	j.acts, j.answers, j.next = j.acts[:0], j.answers[:0], 0
}

// lend returns the journal for a clone.
func (j *journal) lend() journal {
	if j.kept == nil {
		return journal{}
	}
	j.kept.lent.Store(true)
	return journal{kept: j.kept, acts: slices.Clip(j.acts), answers: slices.Clip(j.answers), next: j.next}
}

// act does the act: every exported method that changes the game does what it does through it.
// An act that isn't possible, which returns an error, has changed nothing.
func (g *Game) act(do act) error {
	switch {
	case g.acting || g.waiting != nil:
		return ErrWaiting
	case g.unreplayable:
		g.journal = journal{}
		return g.run(do)
	}
	j := &g.journal
	if j.kept == nil || len(j.acts) >= g.actsKept {
		g.verifyAt(true)
		j.keep(g)
	}
	acts, answers := len(j.acts), len(j.answers)
	j.acts, j.next = append(j.acts, do), answers
	if err := g.run(do); err != nil {
		j.acts, j.answers = j.acts[:acts:acts], j.answers[:answers:answers]
		return err
	}
	g.verifyAt(false)
	return nil
}

// verifyAt verifies the game, if [Config.Verify] asks for it at that moment: after an act, or, for a game verified at the end of its test, just before the acts it has kept are forgotten.
func (g *Game) verifyAt(forgetting bool) {
	if g.verifiedAtEnd == forgetting {
		g.verify()
	}
}

// run does the act, or stops in the middle of it if the game waits for a choice, see [Game.stop].
func (g *Game) run(do act) error {
	g.acting = true
	defer func() {
		g.acting = false
		if g.stopping {
			g.stopping = false
			_ = recover() // from what stop panics with
		}
	}()
	return do(g)
}

// stop unwinds the act being done, which run ends.
func (g *Game) stop() {
	g.stopping = true
	panic("unwinding an act") //nolint:forbidigo // not a failure: run recovers it, and nothing else unwinds code of the cards that waits for a choice
}

// ask returns the options the player chooses, by index, which are legal, or the ones chosen already if the acts are done again.
// If the chooser doesn't choose now, the game waits, if it can.
func (g *Game) ask(c Choice) []int {
	j := &g.journal
	if j.next < len(j.answers) {
		a := &j.answers[j.next]
		if !a.choice.is(&c) {
			g.diverged = fmt.Errorf("choice %+v instead of %+v: %w", c, a.choice, ErrNotDeterministic)
			g.stop()
		}
		j.next++
		return a.chosen
	}
	g.waiting = &c
	asked := c
	asked.Options = slices.Clone(c.Options)
	chosen, now := g.chooser.Choose(g, asked)
	if !now && g.acting && j.kept != nil && !g.unreplayable {
		g.stop()
	}
	g.waiting = nil
	if now && g.legalAnswer(&c, chosen) {
		chosen = slices.Clone(chosen)
	} else {
		chosen, _ = DefaultChooser{}.Choose(g, c)
	}
	if g.acting && j.kept != nil {
		j.answers = append(j.answers, answer{c, chosen})
		j.next++
	}
	return chosen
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
// It returns [ErrNotDeterministic] if that can't be done because of a card; the game then can't go on.
// It also returns the refusal of the act answered, if the choices made in it make it one, as the act would have returned it had they been made at once: the act changed nothing, and the game doesn't wait.
func (g *Game) Answer(chosen []int) error {
	j := g.journal
	if g.waiting == nil || g.acting || j.kept == nil {
		return ErrNoChoice
	}
	if !g.legalAnswer(g.waiting, chosen) {
		return ErrIllegalChoice
	}
	waited, unreplayable, atEnd := g.waiting, g.unreplayable, g.verifiedAtEnd
	j.kept.game.copyTo(g)
	g.unreplayable, g.verifiedAtEnd = unreplayable, atEnd
	g.journal = journal{kept: j.kept, acts: j.acts, answers: append(slices.Clip(j.answers), answer{*waited, slices.Clone(chosen)})}
	if err := g.redo(); err != nil {
		if !errors.Is(err, ErrNotDeterministic) {
			return err // the act answered is refused, as it would have been had the choices been made at once: it changed nothing, and the game doesn't wait
		}
		g.journal, g.waiting = j, waited
		return err
	}
	g.verifyAt(false)
	return nil
}

// legalAnswer reports whether the options of the indexes can be chosen: [Choice.legal], and for a rule that depends on the game, which a choice alone can't tell,
// the division of combat damage (702.19b).
func (g *Game) legalAnswer(c *Choice, chosen []int) bool {
	if !c.legal(chosen) {
		return false
	}
	return c.Purpose.Action != model.ActionAssignDamage || g.legalDivision(c, chosen)
}

// redo does the acts of the journal again, with the answers given, in the game kept.
// The last act is the one answered: if it is refused, it is dropped from the journal with its answers, and its refusal is returned as it is, not as [ErrNotDeterministic].
// The limit: a card whose act, done again, diverges only by being refused as the last act is, is reported as that refusal, not as not deterministic.
func (g *Game) redo() error {
	j := &g.journal
	for i, do := range j.acts {
		answered, first := len(j.answers), j.next
		err := g.run(do)
		switch {
		case g.diverged != nil:
			return g.diverged
		case err != nil && i == len(j.acts)-1:
			j.acts, j.answers, j.next = j.acts[:i:i], j.answers[:first:first], first // the act answered is refused after the choices made in it: it is out of the journal, with its answers, as [Game.act] has it for one refused at once
			return err
		case err != nil:
			return fmt.Errorf("doing an act again: %w: %w", ErrNotDeterministic, err)
		case i < len(j.acts)-1 && (g.waiting != nil || len(j.answers) > answered):
			return fmt.Errorf("an act with more choices than it had: %w", ErrNotDeterministic)
		}
	}
	if j.next < len(j.answers) {
		return fmt.Errorf("an act with fewer choices than it had: %w", ErrNotDeterministic)
	}
	return nil
}

// SetUnreplayable has the game, from then on, keep nothing to do its acts again from or not, as [Config.Unreplayable] does as it starts: a clone played out needs nothing kept.
// A choice the game waits for can still be answered, but the choices after it are all made at once.
func (g *Game) SetUnreplayable(unreplayable bool) {
	g.unreplayable = unreplayable
	if unreplayable && g.waiting == nil {
		g.journal = journal{}
	}
}
