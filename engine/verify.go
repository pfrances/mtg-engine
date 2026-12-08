package engine

import (
	"bytes"
	"fmt"

	"mtg-engine/model"
)

// verify does the acts of the journal again, with the answers given, and has the function the game was configured with told if they come to another game, or to another choice waited for.
func (g *Game) verify() {
	j := &g.journal
	if g.check == nil || j.kept == nil {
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
	g.addRules(&in, ruleRef{}, nil, mods, everywhere)
	rules := in.castRules()
	if err := rules.Check(); err != nil {
		g.check(fmt.Errorf("a rule about casting %s creates: %w", g.Name(source), err))
		return false
	}
	return true
}

// checkGrants tells, if the game verifies, why the modifications the source creates as it resolves can't be applied, which no catalog could check,
// and reports whether they can: they can't grant a static ability that modifies characteristics, whose effect the layers don't generate for a resolution's grant yet.
// TODO(#121): PR 5's summary of each generation, which tells the fast path of [Game.characteristicsIn] that a resolution granted one.
func (g *Game) checkGrants(source ObjectID, p *parts) bool {
	if !p.grantsStatics {
		return true
	}
	if g.check != nil {
		g.check(fmt.Errorf("a modification %s creates: a grant of a static ability that modifies characteristics, which the engine doesn't generate yet", g.Name(source)))
	}
	return false
}

// unanswering has the game wait for every choice.
type unanswering struct{}

func (unanswering) Choose(*Game, Choice) (chosen []int, now bool) { return nil, false }
