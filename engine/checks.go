package engine

import (
	"bytes"
	"errors"
	"fmt"

	"mtg-engine/engine/choices"
)

// Checks are checks a game runs as it is played: each tells Report of what it finds as it finds it. Those of the engine itself compare what it did by a cache, a fast path or once only
// with what it does the long way or again; [Checks.Choices] checks what the game's [Chooser] is asked and answers. They observe the game: as long as the engine's caches and fast paths are right, which they are there to tell,
// a game comes to the same game, by its [Game.Fingerprint], with any checks as with none.
// The zero value checks nothing and costs nothing. A clone of the game has its checks, as the game it keeps to do its acts again from does.
type Checks struct {
	// Replay has each act, as it ends, done again from the game as it keeps itself to do its acts again from (see [Game.Answer]), with the answers given,
	// and a game it comes to with another fingerprint, or an act the game accepted that it refuses, reported, wrapping [ErrNotDeterministic]: the effect of a card
	// isn't deterministic, or keeps a state of its own.
	// It sees only what the fingerprint writes, and only the acts since the game last kept itself: a divergence that converges again before is not told.
	// It needs the game to keep that: [NewGame] and [NewGameAt] refuse it with [Config.Unreplayable].
	// It costs a copy of the game and a few acts done again for each act.
	Replay bool
	// Cards has the game tell, as a card's ability creates them, of what a catalog can't check as it depends on the trigger event or the resolution:
	// the effect of a triggering that doesn't fit it, a delayed triggered ability that isn't one (603.7) or is one the engine can't play, a state trigger (603.8), a rule about casting that can't be applied (601.3).
	// The last two are left out, checked or not, the rest of what creates them created all the same. It moves to the catalog with #114.
	Cards bool
	// Choices has the game tell of a choice that offers a player a card they don't see, wrapping [ErrUnseenOption] with the choice, as whoever chooses for them must be able to from
	// what they see alone ([PlayerView]), and of an answer of its [Chooser] that isn't legal, wrapping [ErrIllegalChoice] with the answer and the choice.
	// For such an answer, the game plays [DefaultChooser]'s answer in its place and keeps it as its fault ([Game.Fault]), checked or not, as an act can't always be undone.
	// A choice the Chooser leaves for later is no answer,
	// and [Game.Answer] returns the error itself.
	Choices bool
	// RecomputeEvery has one read in RecomputeEvery from each of the engine's caches and fast paths computed again the long way and compared,
	// a difference reported; less than 1 checks none, 1 each read. Each counts its reads from the game's start, in its clones too, so that a game
	// fails at the same read each time it is played.
	RecomputeEvery int
	// Report is told of what a check finds, as it finds it, and of each act that ends with the game unsettled, a change to what the layers read having closed
	// no batch, which costs a comparison; the game goes on as it would unchecked. It is called in the middle of an act and must not call the game's methods:
	// the error says what it is about. Clones share it and may go on in goroutines of their own, so it must be safe for concurrent use.
	// [NewGame] and [NewGameAt] refuse a check without it.
	Report func(error)
}

// checking reports whether a flag of the checks is set, each of which needs a [Checks.Report].
func (c *Checks) checking() bool { return c.Replay || c.Cards || c.Choices || c.RecomputeEvery > 0 }

// errUnsettled is what [Checks.Report] is told if an act ends, not waiting for a choice, with the game unsettled: it changed what the layers read, and no batch closed after it (layers.Layers.Changed).
var errUnsettled = errors.New("the game is unsettled as the act ends: a change to what the layers read closed no batch")

// checkAct has the game's report told, as an act ends, if the game is unsettled, then, if the game replays, does the acts of the journal again, with the answers given,
// and has it told if they come to another game, to another choice waited for, or to the last act refused.
func (g *Game) checkAct() {
	if g.checks.Report == nil {
		return
	}
	if g.batch.Unsettled(g.layers.Changes()) && g.waiting == nil { // an act that waits for a choice stopped in the middle of its batch
		g.checks.Report(errUnsettled)
	}
	if g.checks.Replay {
		g.replay()
	}
}

// replay does the acts of the journal again, with the answers given, in a copy of the game kept, and has the game's report told if they come to another game,
// to another choice waited for, or to the last act refused. The copy runs no checks: done as they were, the acts make the reads the game checked as it made them, and a read only the copy makes
// is one of acts that came to something else, which is told.
func (g *Game) replay() {
	j := &g.driver.journal
	if j.kept == nil {
		return
	}
	again := &Game{}
	j.kept.game.copyTo(again)
	again.checks, again.driver.chooser = Checks{}, unanswering{}
	again.driver.journal = journal{kept: j.kept, acts: j.acts, answers: j.answers}
	if err := again.redo(); refused(err) {
		if !errors.Is(err, ErrNotDeterministic) { // the last act refused as it is done again, which the game accepted: it came to something else
			err = fmt.Errorf("doing the last act again: %w: %w", ErrNotDeterministic, err)
		}
		g.checks.Report(err)
		return
	}
	was := appendFingerprint(nil, g)
	is := appendFingerprint(make([]byte, 0, len(was)), again) // as long as the other, as it should be
	if bytes.Equal(was, is) {
		return
	}
	for len(was) > 0 || len(is) > 0 { // two fingerprints that differ differ in a line, as each ends its last
		wasLine, wasRest, _ := bytes.Cut(was, []byte{'\n'})
		isLine, isRest, _ := bytes.Cut(is, []byte{'\n'})
		if !bytes.Equal(wasLine, isLine) {
			g.checks.Report(fmt.Errorf("%w: %s\nwas %s", ErrNotDeterministic, isLine, wasLine))
			return
		}
		was, is = wasRest, isRest
	}
}

// unanswering has the game wait for every choice.
type unanswering struct{}

func (unanswering) Choose(PlayerView, choices.Choice) (chosen []int, now bool) { return nil, false }

// sampleCounts counts, from the game's start, the reads of each fast path of the game [Checks.RecomputeEvery] samples, those of the layers aside, which they count themselves:
//   - the characteristics read together with others leaving (zonechange.KnowTogether);
//   - the control changes not looked for (permanents.Permanents.NoteControlChanges), and the permanents left out of the search for what triggers (triggering's possibleSources);
//   - what tapping for mana leaves a cost naming, not asked or asked once of sources alike (paying's namedLimit);
//   - what a cost that taps could name and be paid with, searched for with the payment of its mana (paying's payableNaming), compared with each naming tried in turn.
//
// A clone copies it, so that it checks the reads its original would.
type sampleCounts struct {
	together, controlChanges, sources, tapping int
}

// checkSeen has the game's report told, if the game checks its choices, of the first option of the choice that is a card the player asked doesn't see (400.2).
func (g *Game) checkSeen(c *choices.Choice) {
	if !g.checks.Choices {
		return
	}
	v := g.ViewOf(c.Player)
	for _, o := range c.Options {
		if o.Kind == choices.OptionKindObject && !v.sees(o.Object) {
			g.checks.Report(fmt.Errorf("%w: object %d for player %d in %+v", ErrUnseenOption, o.Object, c.Player, *c))
			return
		}
	}
}

// recomputes counts a read in n, one of the counts of [sampleCounts], and reports whether [Checks.RecomputeEvery] samples it.
func (g *Game) recomputes(n *int) bool {
	every := g.checks.RecomputeEvery
	if every < 1 {
		return false
	}
	*n++
	return *n%every == 0
}
