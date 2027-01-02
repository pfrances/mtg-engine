package engine

// The comparison of a mechanic's new code with the old code it replaces, on each state of the corpus ([mustCorpus], #277). Each move adds its own calls, and deletes them with the old code; this file stays.

import (
	"fmt"
	"reflect"
	"strings"
	"testing"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/resolving"
	"mtg-engine/model"

	"github.com/google/go-cmp/cmp"
)

// TestCorpusClonesPlayOnAlike checks #277: two clones of each state of the corpus come to the same game as they play on, one after the other, so that a comparison on them
// tells the two codes apart and nothing else (#104).
func TestCorpusClonesPlayOnAlike(t *testing.T) {
	t.Parallel()

	nothing := func(*Game) any { return nil }
	for _, s := range mustCorpus(t) {
		t.Run(s.name, func(t *testing.T) {
			t.Parallel()

			if diff := mustCompare(t, s, nothing, nothing); diff != "" {
				t.Errorf("%s: the two clones differ (-first +second):\n%s", s.name, diff)
			}
		})
	}
}

// mustCompare calls the old code on a clone of the state and the new on another, and returns where the two differ, empty if nowhere: in what they return, the choices they ask,
// the game they come to and what its objects are then; then once each game has played on to the next turn, which shows what they recorded in the batch.
//
// Playing on is most of the cost, and most calls on a state come to a game another call on it has come to. It is left out once both codes have come to that game,
// by its fingerprint, and played it on alike: a fingerprint leaves out of a clone only what the layers computed, which is checked at each read.
func mustCompare(t *testing.T, s state, oldCode, newCode func(g *Game) any) string {
	t.Helper()

	old, tip := mustClone(t, s), mustClone(t, s)
	var diffs strings.Builder
	differ := func(what string, was, is any) {
		if diff := cmp.Diff(was, is); diff != "" {
			fmt.Fprintf(&diffs, "%s:\n%s", what, diff)
		}
	}
	differ("results", oldCode(old.game), newCode(tip.game))
	differ("choices", old.choices, tip.choices)
	came := old.fingerprint()
	differ("game", came, tip.fingerprint())
	differ("objects", old.objects(), tip.objects())
	key := strings.Join(came, "\n")
	if diffs.Len() == 0 && s.playedOn[key] {
		return ""
	}
	old.mustPlayOn(t)
	tip.mustPlayOn(t)
	differ("choices played on", old.choices, tip.choices)
	differ("game played on", old.fingerprint(), tip.fingerprint())
	if diffs.Len() == 0 {
		s.playedOn[key] = true
	}
	return diffs.String()
}

// side is a clone of a state that one of the two codes compared is called on, and the choices asked of it.
type side struct {
	game    *Game
	choices []string
}

// mustClone returns a clone of the state that keeps nothing to do its acts again from, with every cache and fast path checked at each read.
func mustClone(t *testing.T, s state) *side {
	t.Helper()

	c := &side{game: s.game.Clone()}
	c.game.driver.unreplayable = true
	c.game.setChecks(Checks{RecomputeEvery: 1, Report: func(err error) { t.Errorf("%s: a check of the game: %v", s.name, err) }})
	c.game.driver.chooser = c
	return c
}

func (s *side) Choose(v PlayerView, c choices.Choice) (chosen []int, ok bool) {
	chosen, ok = DefaultChooser{}.Choose(v, c)
	s.choices = append(s.choices, fmt.Sprintf("%+v: %v", c, chosen))
	return chosen, ok
}

func (s *side) fingerprint() []string {
	return strings.Split(string(appendFingerprint(nil, s.game)), "\n")
}

// objects returns what each object of the game is, and who controls it.
func (s *side) objects() []string {
	var objects []string
	for id := range s.game.world.Objects.IDs() {
		if o, ok := s.game.Object(id); ok {
			controller, _ := s.game.Controller(id)
			objects = append(objects, fmt.Sprintf("%+v controlled by %d", o, controller))
		}
	}
	return objects
}

// mustPlayOn ends what the state is in the middle of, then plays to the first priority of the next turn, declaring no attacker or blocker.
func (s *side) mustPlayOn(t *testing.T) {
	t.Helper()

	g := s.game
	// Only the batch knows how many brackets the state is in, and no production code asks it.
	for range reflect.ValueOf(g.world.Batch).FieldByName("simultaneousDepth").Int() {
		g.world.End((*asks)(g))
	}
	g.stackResolving = resolving.Resolving{}
	turn := g.world.Turn.Number()
	for range 200 {
		if g.outcome.Over() {
			return
		}
		p, declaring := DeclaringPlayer(g)
		var err error
		switch {
		case declaring && g.world.Turn.Step() == model.StepDeclareAttackers:
			err = g.DeclareAttackers(p, nil)
		case declaring:
			err = g.DeclareBlockers(p, nil)
		case g.world.Turn.Number() != turn:
			return
		default:
			mustPass(t, g, g.WaitsOn().Player)
		}
		if err != nil {
			t.Fatalf("declaring nothing returned unexpected error: %v", err)
		}
	}
	t.Fatalf("turn %d doesn't end", turn)
}
