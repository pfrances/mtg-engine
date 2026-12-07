package model

import "errors"

// EventReplacement is a replacement effect (614.1) of a static ability that watches for an event other than a zone change, which E proposes as it would happen:
// counters put on a permanent or player ([ProposedCounters]), a player proliferating ([ProposedProliferate]).
// It is a [Replacement] for another event: Applies reports whether it applies to the event as the replacements applied so far have made it (616.1f),
// and Modify returns it as the effect has it happen instead; each applies once at most to a given event (614.5), the affected player or the controller of the affected permanent
// choosing the order among those that apply (616.1). Both read the game as [Replacement]'s do, from the source of the effect for its controller, and keep no state.
type EventReplacement[E any] struct {
	// Text is the text of the effect, which the player who chooses the order of the replacements to apply is shown (616.1).
	Text    string
	Applies func(v View, e E) bool
	Modify  func(v View, e E) E
}

// ProposedCounters is the putting of counters on a permanent or a player that would happen (122.6), as the replacements that apply to it so far have made it:
// "put twice that many of each of those kinds of counters on that permanent or player instead".
type ProposedCounters struct {
	// Putter is the player who puts the counters (122.6a): the controller of the spell or ability whose effect puts them, of the source of the damage that gives them (120.3b, 702.164c),
	// or the player who proliferates.
	Putter PlayerID
	// Object is the permanent that would get them, 0 if a player would.
	Object ObjectID
	// Player is the player who would get them; it means nothing if Object is set.
	Player PlayerID
	// Counters are how many of each kind, all put at once.
	Counters Counters
}

// ProposedProliferate is a player proliferating (701.34) that would happen, as the replacements that apply to it so far have made it:
// "If you would proliferate, proliferate twice instead".
type ProposedProliferate struct {
	Player PlayerID
	// Times is how many times the player proliferates, each with its own choices.
	Times int
}

// checkEventReplacements returns why a replacement effect of a static ability that watches for an event other than a zone change can't be applied, if one can't:
// it lacks its text, what it applies to or what it does.
func checkEventReplacements[E any](rs []EventReplacement[E]) error {
	for _, r := range rs {
		if r.Text == "" || r.Applies == nil || r.Modify == nil {
			return errors.New("a replacement effect without its text, what it applies to or what it does") // 614.1
		}
	}
	return nil
}
