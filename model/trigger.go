package model

import (
	"errors"
	"fmt"
	"slices"
	"strings"
)

// TriggeredAbility is a triggered ability (113.3c): a trigger condition and an effect (603.1). [Whenever] and [WheneverThat] build it;
// its zero value, which has neither, isn't one.
type TriggeredAbility struct {
	text      string // its paragraph of the Oracle text of its face, once the face is built
	paragraph int    // which paragraph of that text it is, from 1 (113.2c); 0 if it isn't said
	kinds     EventKinds
	zones     ZoneSet
	triggers  func(v View, b Batch) []Triggering
	sample    Effect   // its effect, or the one it has for the zero value of what its trigger event determines: what is checked of it
	stated    ZoneSet  // the zones stated for the ability, which prevail over those of its trigger condition
	keyword   Keyword  // the keyword ability it is (702.1); 0 for none
	replicate ManaCost // the cost of the replicate it is (702.56a); zero for another ability
	chapter   int      // the number in its chapter symbol (715.2a); 0 for one that is no chapter ability
	// onceEachTurn is whether it reads "This ability triggers only once each turn".
	onceEachTurn bool
	err          error // why it isn't a triggered ability, if it isn't
}

// Whenever returns the triggered ability with the trigger condition and the effect (603.1), be it written "when", "whenever" or "at".
// It functions where its trigger condition does (113.6k), or else where abilities usually do (113.6).
func Whenever[T any](condition TriggerCondition[T], effect Effect) TriggeredAbility {
	return whenever(condition, effect, func(T) *Effect { return &effect })
}

// WheneverThat is [Whenever] for an effect that uses what the trigger event determined, for its targets too: "target creature that player controls" (603.3d).
// What the effect's modes and targets are doesn't depend on the value determined, only what can be chosen for them, and how many are, does:
// the effect for the zero value is what the card is checked by, and [Triggering.Check] checks the others.
func WheneverThat[T any](condition TriggerCondition[T], effect func(determined T) Effect) TriggeredAbility {
	if effect == nil {
		return TriggeredAbility{err: errNoInstructions}
	}
	var zero T
	return whenever(condition, effect(zero), func(determined T) *Effect {
		e := effect(determined)
		return &e
	})
}

func whenever[T any](condition TriggerCondition[T], sample Effect, effect func(determined T) *Effect) TriggeredAbility {
	switch {
	case condition.err != nil:
		return TriggeredAbility{err: condition.err}
	case condition.occurrences == nil:
		return TriggeredAbility{err: errors.New("a triggered ability without a trigger condition")}
	}
	return TriggeredAbility{
		kinds: condition.kinds, zones: condition.zones, sample: sample,
		triggers: func(v View, b Batch) []Triggering {
			occurrences := condition.occurrences(v, b)
			if len(occurrences) == 0 {
				return nil
			}
			triggerings := make([]Triggering, len(occurrences))
			for i, o := range occurrences {
				triggerings[i] = Triggering{first: o.first, causes: o.causes, effect: effect(o.determined), sample: &sample}
				if condition.onlyIf != nil {
					triggerings[i].onlyIf = func(v View) bool { return condition.onlyIf(v, o.determined) }
				}
			}
			return triggerings
		},
	}
}

// FunctioningIn returns the ability functioning in the zones instead: those its text states (113.6b), or the one its effect moves its source out of (113.6m).
func (a TriggeredAbility) FunctioningIn(zones ...Zone) TriggeredAbility {
	if err := checkZones(zones); err != nil {
		a = a.failing(err)
	} else if a.stated != 0 {
		a = a.failing(errors.New("a triggered ability with its zones stated twice"))
	}
	a.stated = NewZoneSet(zones...)
	return a
}

// TriggersOnceEachTurn returns the ability with "This ability triggers only once each turn": that ability of that object, whoever controls it, doesn't trigger again
// in a turn it has triggered in, not even an additional time (603.2d). A new object has not triggered it (400.7).
func (a TriggeredAbility) TriggersOnceEachTurn() TriggeredAbility {
	if a.onceEachTurn {
		a = a.failing(errors.New("a triggered ability limited to once each turn twice"))
	}
	a.onceEachTurn = true
	return a
}

// IsTriggeredOnceEachTurn reports whether it triggers only once each turn ([TriggeredAbility.TriggersOnceEachTurn]).
func (a TriggeredAbility) IsTriggeredOnceEachTurn() bool { return a.onceEachTurn }

// Paragraph returns the ability printed as the paragraph of its face's Oracle text, from 1 (113.2c), which is its text.
func (a TriggeredAbility) Paragraph(n int) TriggeredAbility {
	if n < 1 {
		a = a.failing(errors.New("a paragraph before the first"))
	}
	a.paragraph = n
	return a
}

// printedIn returns the ability with its text, the paragraph it is of the Oracle text.
func (a TriggeredAbility) printedIn(oracle string) TriggeredAbility {
	if a.paragraph == 0 {
		return a
	}
	var paragraphs []string
	for line := range strings.SplitSeq(oracle, "\n") {
		if strings.HasPrefix(line, "• ") && len(paragraphs) > 0 { // a mode, of the modal ability above it (700.2), or an anchored ability (614.12c)
			paragraphs[len(paragraphs)-1] += "\n" + line
			continue
		}
		paragraphs = append(paragraphs, line)
	}
	if a.paragraph > len(paragraphs) || oracle == "" {
		return a.failing(fmt.Errorf("paragraph %d of an Oracle text of %d", a.paragraph, len(paragraphs)))
	}
	a.text = paragraphs[a.paragraph-1]
	return a
}

// String returns its text: its paragraph of the Oracle text of its face, or "" if it isn't said.
func (a TriggeredAbility) String() string { return a.text }

// Keyword returns the keyword ability it is (702.1), the one its constructor is named after, as [KeywordWard] for [Ward] and [WardPayLife]; 0 for none.
func (a TriggeredAbility) Keyword() Keyword { return a.keyword }

// keywordTrigger returns the ability as an instance of the keyword.
func keywordTrigger(k Keyword, a TriggeredAbility) TriggeredAbility {
	a.keyword = k
	return a
}

// Kinds returns the kinds of events it can trigger on; [EventKindState] alone for a state trigger, which no event triggers (603.8).
func (a TriggeredAbility) Kinds() EventKinds { return a.kinds }

// IsStateTrigger reports whether it is a state trigger (603.8), one [State] is the trigger condition of.
func (a TriggeredAbility) IsStateTrigger() bool { return a.kinds == EventKindState }

// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a TriggeredAbility) Zones() ZoneSet {
	if a.stated != 0 {
		return a.stated
	}
	return a.zones
}

// Announcement returns what is chosen for its effect as it is put on the stack, for the zero value of what its trigger event determines (603.3c-d):
// its modes and instances of the word "target", which are those of each time it triggers, but for what can be chosen for them and how many are.
func (a TriggeredAbility) Announcement() Announcement { return a.sample.announcement }

// Triggers returns each time it triggers on the events of the batch (603.2c), or, for a state trigger, the one time its state holds (603.8), before its "if" clause is checked.
func (a TriggeredAbility) Triggers(v View, b Batch) []Triggering { return a.triggers(v, b) }

// failing returns it with why it isn't one, unless a reason is already known.
func (a TriggeredAbility) failing(err error) TriggeredAbility {
	if a.err == nil {
		a.err = err
	}
	return a
}

// Triggering is one time a triggered ability triggers, with what its trigger event determined: what the engine keeps on the stack until it resolves (603.3).
// Nothing changes it. The rules have no noun for it, saying "each time" (603.2c).
type Triggering struct {
	first  int
	causes []Event
	onlyIf func(View) bool
	effect *Effect
	sample *Effect // what its ability was checked by

	keepsSourceRevealed bool
}

// Check returns why its effect isn't one, or isn't one of the same modes, instances of the word "target", "once each turn", modes not chosen before and counting resolutions as the effect its ability was checked by, if it isn't:
// the effect of an ability built from what its trigger event determined may be. A game that trusts its cards doesn't check it; see the engine's Config.Checks.
func (t *Triggering) Check() error {
	if err := t.effect.checkTriggered(); err != nil {
		return err
	}
	if (t.effect.once == nil) != (t.sample.once == nil) {
		return errors.New("\"Do this only once each turn\" that depends on what the trigger event determined") // 603.2h: the sample limits the ability
	}
	if (t.effect.counting == nil) != (t.sample.counting == nil) {
		return errors.New("counting resolutions that depends on what the trigger event determined") // the sample tells the ability remembers
	}
	got, want := t.effect.announcement, t.sample.announcement
	if got.Limit != want.Limit {
		return errors.New("modes not chosen before that depend on what the trigger event determined") // the sample tells the ability remembers
	}
	if got.Modal != want.Modal || !slices.EqualFunc(got.Modes, want.Modes, func(a, b AnnouncedMode) bool { return len(a.Targets) == len(b.Targets) }) {
		return errors.New("modes or targets that depend on what the trigger event determined")
	}
	return nil
}

// First returns the index in the batch of the first event that caused it; 0 for a state trigger (603.8), which none does.
func (t *Triggering) First() int { return t.first }

// Causes returns the events that caused the ability to trigger (603.2d), at least one, or none for a state trigger (603.8).
func (t *Triggering) Causes() []Event { return slices.Clone(t.causes) }

// SourceLeftItsZone reports whether the source leaving its zone is among what caused the ability to trigger, as for "when this dies" (400.7e).
func (t *Triggering) SourceLeftItsZone(source ObjectID) bool {
	return slices.ContainsFunc(t.causes, func(e Event) bool {
		switch e := e.(type) { //nolint:gochecksumtype // only these say that an object left its zone
		case LeftZone:
			return e.Object == source
		case Sacrificed: // 701.21a: it follows the permanent's move
			return e.Object == source
		default:
			return false
		}
	})
}

// KeepsSourceRevealed reports whether the source, revealed as the ability triggered, stays revealed in its owner's hand until the ability leaves the stack (701.20a, 702.94b).
func (t *Triggering) KeepsSourceRevealed() bool { return t.keepsSourceRevealed }

// If reports whether the condition of the intervening "if" clause holds (603.4); true without one.
func (t *Triggering) If(v View) bool { return t.onlyIf == nil || t.onlyIf(v) }

// Effect returns what it does as it resolves, with what its controller chooses as they put it on the stack (603.3c-d).
func (t *Triggering) Effect() *Effect { return t.effect }
