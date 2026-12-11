package engine

import (
	"bytes"
	"errors"
	"fmt"
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Checks are self-checks a game runs as it is played: each compares what the engine did by a cache, a fast path or once only with what it does the long way or again,
// and tells Report of a difference as it finds it. They observe the game: as long as the engine's caches and fast paths are right, which they are there to tell,
// a game comes to the same game, by its [Game.Fingerprint], with any checks as with none.
// The zero value checks nothing and costs nothing. A clone of the game has its checks, as the game it keeps to do its acts again from does.
type Checks struct {
	// Replay has each act, as it ends, done again from the game as it keeps itself to do its acts again from (see [Game.Answer]), with the answers given,
	// and a game it comes to with another fingerprint, or an act the game accepted that it refuses, reported, wrapping [ErrNotDeterministic]: the effect of a card
	// isn't deterministic, or keeps a state of its own.
	// It sees only what the fingerprint writes, and only the acts since the game last kept itself: a divergence that converges again before is not told.
	// It checks nothing while the game keeps nothing: [NewGame] and [NewGameAt] refuse it with [Config.Unreplayable], and [Game.SetUnreplayable] suspends it.
	// It costs a copy of the game and a few acts done again for each act.
	Replay bool
	// Cards has the game tell, as a card's ability creates them, of what a catalog can't check as it depends on the trigger event or the resolution:
	// the effect of a triggering that doesn't fit it, a delayed triggered ability that isn't one (603.7), a rule about casting that can't be applied (601.3).
	// The last two are left out, checked or not, the rest of what creates them created all the same. It moves to the catalog with #114.
	Cards bool
	// RecomputeEvery has one read in RecomputeEvery from each of the engine's caches and fast paths computed again the long way and compared,
	// a difference reported; less than 1 checks none, 1 each read. Each counts its reads from the game's start, in its clones too, so that a game
	// fails at the same read each time it is played.
	RecomputeEvery int
	// Report is told of each difference a check finds, as it finds it, and of each act that ends with the game unsettled, a change to what the layers read having closed
	// no batch, which costs a bool; the game goes on as it would unchecked. It is called in the middle of an act and must not call the game's methods:
	// the error says what it is about. Clones share it and may go on in goroutines of their own, so it must be safe for concurrent use.
	// [NewGame] and [NewGameAt] refuse a check without it.
	Report func(error)
}

// checking reports whether a flag of the checks is set, each of which needs a [Checks.Report].
func (c *Checks) checking() bool { return c.Replay || c.Cards || c.RecomputeEvery > 0 }

// errUnsettled is what [Checks.Report] is told if an act ends, not waiting for a choice, with the game unsettled: it changed what the layers read, and no batch closed after it ([Game.changingLayers]).
var errUnsettled = errors.New("the game is unsettled as the act ends: a change to what the layers read closed no batch")

// errRecomputed is what [Checks.Report] is told when a read from a cache or a fast path differs from what is computed again.
var errRecomputed = errors.New("a cache or fast path differs from what is computed again")

// checkAct has the game's report told, as an act ends, if the game is unsettled, then, if the game replays, does the acts of the journal again, with the answers given,
// and has it told if they come to another game, to another choice waited for, or to the last act refused.
func (g *Game) checkAct() {
	if g.checks.Report == nil {
		return
	}
	if g.unsettled && g.waiting == nil { // an act that waits for a choice stopped in the middle of its batch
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
	again.checks, again.chooser = Checks{}, unanswering{}
	again.driver.journal = journal{kept: j.kept, acts: j.acts, answers: j.answers}
	if err := again.redo(); err != nil {
		if !errors.Is(err, ErrNotDeterministic) { // the last act refused as it is done again, which the game accepted: it came to something else
			err = fmt.Errorf("doing the last act again: %w: %w", ErrNotDeterministic, err)
		}
		g.checks.Report(err)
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
			g.checks.Report(fmt.Errorf("%w: %s\nwas %s", ErrNotDeterministic, isLine, wasLine))
			return
		}
		was, is = wasRest, isRest
	}
}

// checkTriggering tells, if the game checks cards ([Checks.Cards]), why the effect of the triggered ability of the source isn't one that fits it, which no catalog could check.
func (g *Game) checkTriggering(source ObjectID, t *model.Triggering) {
	if !g.checks.Cards {
		return
	}
	if err := t.Check(); err != nil {
		g.checks.Report(fmt.Errorf("checking a triggered ability of %s: %w", g.Name(source), err))
	}
}

// checkDelayed reports whether the delayed triggered ability the source creates as it resolves is one, which no catalog could check, and the game creates it only if it is (603.7),
// checked or not; if the game checks cards ([Checks.Cards]), it tells why one isn't.
func (g *Game) checkDelayed(source ObjectID, a model.TriggeredAbility) bool {
	err := a.Check()
	if err != nil && g.checks.Cards {
		g.checks.Report(fmt.Errorf("creating a delayed triggered ability of %s: %w", g.Name(source), err))
	}
	return err == nil
}

// checkCasting reports whether the rule the source creates as it resolves can be applied, which no catalog could check: one about casting may not be (601.3),
// and the game leaves it out of the effect, checked or not, and creates the rest; if the game checks cards ([Checks.Cards]), it tells why it can't.
func (g *Game) checkCasting(source ObjectID, r model.ScopedRulesMod) bool {
	rules := g.castingRulesIn([]rulesEffect{{mods: []model.ScopedRulesMod{r}}}).castRules() // the rule alone, if it is one about casting; none if it isn't
	err := rules.Check()
	if err != nil && g.checks.Cards {
		g.checks.Report(fmt.Errorf("creating rules about casting of %s: %w", g.Name(source), err))
	}
	return err == nil
}

// unanswering has the game wait for every choice.
type unanswering struct{}

func (unanswering) Choose(*Game, Choice) (chosen []int, now bool) { return nil, false }

// reads counts, from the game's start, the reads of each cache and fast path [Checks.RecomputeEvery] samples:
//   - the table of the battlefield and the summary read from their caches ([Game.battlefieldLayers], [Game.summary]).
//   - the characteristics computed alone ([Game.characteristicsIn]) or read together with others leaving ([Game.knowTogether]).
//   - what is decided on the summary alone: a permanent's controller read without the layers ([Game.controller]), the control changes not looked for
//     ([Game.noteControlChanges]), and the permanents left out of the search for what triggers ([Game.possibleSources]).
type reads struct {
	tables, summaries, alone, together int

	controllers, controlChanges, sources int
}

// recomputes counts a read in n, one of the counts of [reads], and reports whether [Checks.RecomputeEvery] samples it.
func (g *Game) recomputes(n *int) bool {
	every := g.checks.RecomputeEvery
	if every < 1 {
		return false
	}
	*n++
	return *n%every == 0
}

// recomputeTable compares the table of the battlefield read from the cache with the table computed again: a change to the game that the cache
// isn't told of ([Game.layersChanged]), or a static ability's filter that reads what the cache doesn't follow, leaves them different.
func (g *Game) recomputeTable(cached []layeredRow) {
	fresh := g.table(nil, g.ownState)
	if len(fresh) != len(cached) {
		g.checks.Report(fmt.Errorf("%w: the cached battlefield has %d rows, want %d", errRecomputed, len(cached), len(fresh)))
		return
	}
	listed := listedKeywords()
	for i, r := range fresh {
		if c := cached[i]; c.id != r.id || c.st.controller != r.st.controller || !sameCharacteristics(*c.c, *r.c) {
			g.checks.Report(fmt.Errorf("%w: the cached characteristics of object %d (%s) are %+v, want %+v", errRecomputed, r.id, r.c.name, *c.c, *r.c))
			return
		}
		if listed, want := r.c.keywords&listed, abilitiesKeywords(r.c); listed != want {
			g.checks.Report(fmt.Errorf("%w: the keywords of object %d (%s) index %b of its abilities' keywords, want %b", errRecomputed, r.id, r.c.name, listed, want))
			return
		}
	}
}

// recomputeSummary compares the summary of the generation, read from its cache, with the summary deduced again: the same changes that would leave the table stale leave it stale too.
func (g *Game) recomputeSummary(cached summary) {
	if fresh := g.summarize(); cached != fresh {
		g.checks.Report(fmt.Errorf("%w: the summary is %+v, want %+v", errRecomputed, cached, fresh))
	}
}

// recomputeAlone compares the characteristics of the object computed alone in the state with its row of the table computed with the whole battlefield (613.1):
// a static ability of a permanent that reaches the object's zone, which the summary doesn't count ([cardtext.Face].LayeredReach), leaves them different.
func (g *Game) recomputeAlone(id ObjectID, st objectState, alone characteristics) {
	if r := rowOf(g.tableIn(id, st), id); !sameCharacteristics(alone, *r.c) {
		g.checks.Report(fmt.Errorf("%w: the characteristics of object %d (%s) computed alone in zone %v are %+v, want %+v", errRecomputed, id, r.c.name, st.zone, alone, *r.c))
	}
}

// recomputeTogether compares the characteristics of the object read from the table it shares with the others leaving together with its row of the table computed for it alone:
// a static ability that reads, in a zone other than the battlefield, the objects of that zone other than its own leaves them different.
func (g *Game) recomputeTogether(id ObjectID, together characteristics) {
	if r := rowOf(g.tableIn(id, g.ownState(id)), id); !sameCharacteristics(together, *r.c) {
		g.checks.Report(fmt.Errorf("%w: the characteristics of object %d (%s) read together are %+v, want %+v", errRecomputed, id, r.c.name, together, *r.c))
	}
}

// recomputeControl compares the controller of each permanent, while the summary says no continuous effect changes one ([summary].control), with the controller layer 2
// makes it (613.1b): a static ability that gives control the catalog doesn't count ([cardtext.Face].Controls) leaves them different. [Game.controller] reads the former,
// and [Game.noteControlChanges] doesn't look for what came under another's control (302.6, 506.4); what is said names which of the two is told.
func (g *Game) recomputeControl(what string) {
	for _, r := range g.table(nil, g.ownState) {
		if raw := g.objects.byID[r.id].controller; r.st.controller != raw {
			g.checks.Report(fmt.Errorf("%w: %s: object %d (%s) is controlled by player %d with no control effect counted, want player %d", errRecomputed, what, r.id, r.c.name, raw, r.st.controller))
			return
		}
	}
}

// recomputeSources compares the possible sources of a batch's triggered abilities, which [Game.possibleSources] looks for among the permanents only where the catalog or the summary
// counts an ability on the batch's kinds of events, with every permanent that has one functioning on the battlefield, as the layers give them (603.2, 613.1f): a static ability
// that grants a triggered ability the catalog doesn't count ([cardtext.Face].GrantsTriggers) leaves a permanent out.
func (g *Game) recomputeSources(b *batch, sources []possibleSource) {
	for _, r := range g.table(nil, g.ownState) {
		if slices.ContainsFunc(sources, func(s possibleSource) bool { return s.id == r.id }) {
			continue
		}
		for _, h := range r.c.abilities {
			if a, ok := h.Def.(*cardtext.TriggeredDef); ok && a.Zones.Has(zoneBattlefield) && a.Ability.Kinds()&b.kinds != 0 {
				g.checks.Report(fmt.Errorf("%w: possible sources: object %d (%s) has a triggered ability on the batch's events and isn't one", errRecomputed, r.id, r.c.name))
				return
			}
		}
	}
}

// listedKeywords returns the keywords each instance of which is an ability of its own ([model.Keyword.Listed]), rebuilt from Listed, as model's own set is unexported.
func listedKeywords() KeywordSet {
	var s KeywordSet
	for k := range Keyword(64) {
		if k.Listed() {
			s |= model.NewKeywordSet(k)
		}
	}
	return s
}

// abilitiesKeywords returns the keywords the object's abilities are: those its index of keywords holds a listed keyword for, and only those.
func abilitiesKeywords(c *characteristics) KeywordSet {
	var s KeywordSet
	for _, h := range c.abilities {
		s |= cardtext.KeywordsOf(h.Def)
	}
	return s
}

// sameCharacteristics reports whether two objects have the same characteristics: the same abilities, by what they do and which instance each is, which a layer that grants one
// gives the same in every table, and their enchant abilities the same filter, a [cardtext.Face]'s or a layered effect's, or none.
// Every field of them is compared, the copiable values too, those of a face or of a copy effect, and the rule of the mana value.
func sameCharacteristics(a, b characteristics) bool {
	return slices.Equal(a.abilities, b.abilities) && slices.Equal(slices.Collect(a.subtypes.All), slices.Collect(b.subtypes.All)) &&
		a.values == b.values && a.mv == b.mv &&
		a.name == b.name && a.cost == b.cost && a.supertypes == b.supertypes && a.types == b.types && a.keywords == b.keywords &&
		a.restrictions == b.restrictions && a.power == b.power && a.toughness == b.toughness && a.colorIndicator == b.colorIndicator &&
		a.enchant == b.enchant
}
