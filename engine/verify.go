package engine

import (
	"bytes"
	"errors"
	"fmt"

	"mtg-engine/model"
)

// errUnsettled is what the function the game was configured with is told if an act ends, not waiting for a choice, with the game unsettled: it changed what the layers read, and no batch closed after it ([Game.changingLayers]).
var errUnsettled = errors.New("the game is unsettled as the act ends: a change to what the layers read closed no batch")

// verify has the function the game was configured with told if the game is unsettled as the act ends, then does the acts of the journal again, with the answers given,
// and has it told if they come to another game, or to another choice waited for.
func (g *Game) verify() {
	j := &g.journal
	if g.check == nil {
		return
	}
	if g.unsettled && g.waiting == nil { // an act that waits for a choice stopped in the middle of its batch
		g.check(errUnsettled)
	}
	if j.kept == nil {
		return
	}
	again := &Game{}
	j.kept.game.copyTo(again)
	again.check, again.chooser = nil, unanswering{}
	again.journal = journal{kept: j.kept, acts: j.acts, answers: j.answers}
	if err := again.redo(); err != nil {
		g.check(err)
		return
	}
	was := g.fingerprint(nil)
	is := again.fingerprint(make([]byte, 0, len(was))) // as long as the other, as it should be
	if bytes.Equal(was, is) {
		return
	}
	for len(was) > 0 || len(is) > 0 { // two fingerprints that differ differ in a line, as each ends its last
		wasLine, wasRest, _ := bytes.Cut(was, []byte{'\n'})
		isLine, isRest, _ := bytes.Cut(is, []byte{'\n'})
		if !bytes.Equal(wasLine, isLine) {
			g.check(fmt.Errorf("%w: %s\nwas %s", ErrNotDeterministic, isLine, wasLine))
			return
		}
		was, is = wasRest, isRest
	}
}

// checkTriggering tells, if the game verifies, why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (g *Game) checkTriggering(source ObjectID, t *model.Triggering) {
	if g.check == nil {
		return
	}
	if err := t.Check(); err != nil {
		g.check(fmt.Errorf("a triggered ability of %s: %w", g.Name(source), err))
	}
}

// checkDelayed tells, if the game verifies, why the delayed triggered ability the source creates as it resolves isn't one, which no catalog could check, and reports whether it is (603.7).
func (g *Game) checkDelayed(source ObjectID, a model.TriggeredAbility) bool {
	if g.check == nil {
		return true
	}
	if err := a.Check(); err != nil {
		g.check(fmt.Errorf("a delayed triggered ability of %s: %w", g.Name(source), err))
		return false
	}
	return true
}

// checkCasting tells, if the game verifies, why the rules about casting that the source creates as it resolves can't be applied, which no catalog could check,
// and reports whether they can (601.3).
func (g *Game) checkCasting(source ObjectID, mods []model.ScopedRulesMod) bool {
	if g.check == nil {
		return true
	}
	var in inForce
	g.addRules(&in, rulesEffect{mods: mods}, everywhere)
	rules := in.castRules()
	if err := rules.Check(); err != nil {
		g.check(fmt.Errorf("a rule about casting %s creates: %w", g.Name(source), err))
		return false
	}
	return true
}

// unanswering has the game wait for every choice.
type unanswering struct{}

func (unanswering) Choose(*Game, Choice) (chosen []int, now bool) { return nil, false }
