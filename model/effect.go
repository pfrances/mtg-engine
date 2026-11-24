package model

import (
	"errors"
	"fmt"
	"slices"
)

// Effect is what a spell or ability does as it resolves (608.2c, 609.1): the instructions of a spell ability (113.3a), or the effect of a triggered ability (113.3c),
// with the targets they are about (115.1) and, for a modal one, its modes (700.2). What of it is chosen as it is put on the stack is its [Announcement].
//
// [Do], [OnTarget] and [OnTwo] build it, and [Choose], [ChooseOne] and [ChooseUpToOne] a modal one. Its zero value, which does nothing, isn't one.
// The functions it is built from keep no state of their own and are deterministic, as every game shares them and a resolution can be run again:
// the choices they have players make go through the [Ctx].
type Effect struct {
	announcement Announcement
	resolve      []func(ctx Ctx, legal [][]Target) // for each mode, given the legal targets of each of its instances of the word "target"
	err          error                             // why it isn't an effect, if it isn't
}

// Announcement is what the controller of a spell or ability chooses as they put it on the stack (601.2b-c, 602.2b, 603.3c-d).
// What isn't modal has one mode, which is chosen. Its slices are shared, so read-only.
type Announcement struct {
	Modal bool // it is modal (700.2)
	// Least and Most are how many modes are chosen; a mode counts each time it is, if it can be chosen more than once (700.2d).
	Least, Most  int
	MoreThanOnce bool
	Modes        []AnnouncedMode
}

// AnnouncedMode is what is chosen for a mode, once it is.
type AnnouncedMode struct {
	Text    string           // as printed; empty for the only mode of what isn't modal
	Targets []TargetInstance // in the order of the text
}

// Do returns the effect that targets nothing.
func Do(instructions func(Ctx)) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	return newEffect(nil, func(ctx Ctx, _ [][]Target) { instructions(ctx) })
}

// DoThat returns what [WheneverThat] is given for an effect that targets nothing.
func DoThat[T any](instructions func(ctx Ctx, determined T)) func(T) Effect {
	if instructions == nil {
		return nil
	}
	return func(determined T) Effect { return Do(func(ctx Ctx) { instructions(ctx, determined) }) }
}

// OnTarget returns the effect with one instance of the word "target", the instructions given what it targets.
// They are followed only if that is legal as the effect resolves (608.2b): what they say of an illegal target, or that needs information about it, doesn't happen.
// What follows all the same, in a spell with another target that is legal, comes [Effect.Then].
func OnTarget[R any](t Targets[R], instructions func(ctx Ctx, target R)) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	return newEffect([]TargetInstance{t.instance}, func(ctx Ctx, legal [][]Target) {
		if target, ok := t.read(legal[0]); ok {
			instructions(ctx, target)
		}
	})
}

// OnTwo returns the effect with two instances of the word "target", the instructions of which are about both at once: "target creature you control fights target creature".
// The same object or player can be chosen for both (115.3). Instructions about one of them alone are two effects, one [Effect.Then] the other.
func OnTwo[R, S any](first Targets[R], second Targets[S], instructions func(ctx Ctx, first LegalTarget[R], second LegalTarget[S])) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	return newEffect([]TargetInstance{first.instance, second.instance}, func(ctx Ctx, legal [][]Target) {
		instructions(ctx, legalTarget(first, legal[0]), legalTarget(second, legal[1]))
	})
}

// LegalTarget is what an instance of the word "target" designates, if it is legal as the effect resolves; what it is otherwise can't be known (608.2b).
type LegalTarget[R any] struct {
	target R
	ok     bool
}

func legalTarget[R any](t Targets[R], legal []Target) LegalTarget[R] {
	target, ok := t.read(legal)
	return LegalTarget[R]{target, ok}
}

// Get returns the target; ok is false if it isn't legal.
func (l LegalTarget[R]) Get() (target R, ok bool) { return l.target, l.ok }

// Mode is one of the options of a modal spell or ability (700.2): its text, as printed, and its effect.
type Mode struct {
	text   string
	effect Effect
}

// NewMode returns the mode with the text and the effect, which isn't modal.
func NewMode(text string, effect Effect) Mode { return Mode{text, effect} }

// ChooseOne is "choose one —" (700.2).
func ChooseOne(modes ...Mode) Effect { return Choose(1, 1, modes...) }

// ChooseUpToOne is "choose up to one —" (700.2).
func ChooseUpToOne(modes ...Mode) Effect { return Choose(0, 1, modes...) }

// Choose is "choose [a number] —", the number being at least least and at most most (700.2), each mode once unless [Effect.MoreThanOnce].
func Choose(least, most int, modes ...Mode) Effect {
	e := Effect{announcement: Announcement{Modal: true, Least: least, Most: most}}
	if least < 0 || most < max(least, 1) {
		return e.failing(fmt.Errorf("a choice of %d to %d modes", least, most))
	}
	for _, m := range modes {
		switch {
		case m.effect.err != nil:
			e = e.failing(fmt.Errorf("mode %q: %w", m.text, m.effect.err))
		case len(m.effect.resolve) != 1 || m.effect.announcement.Modal:
			e = e.failing(fmt.Errorf("mode %q: no effect, or a modal one", m.text))
		case m.text == "":
			e = e.failing(errors.New("a mode without text"))
		default:
			e.announcement.Modes = append(e.announcement.Modes, AnnouncedMode{m.text, m.effect.announcement.Modes[0].Targets})
			e.resolve = append(e.resolve, m.effect.resolve[0])
		}
	}
	return e
}

// MoreThanOnce returns the modal effect with "You may choose the same mode more than once" (700.2d).
func (e Effect) MoreThanOnce() Effect {
	if !e.announcement.Modal {
		return e.failing(errors.New("modes chosen more than once of an effect without modes"))
	}
	e.announcement.MoreThanOnce = true
	return e
}

// Then returns the effect followed by the next one, in the order written (608.2c): each with its own targets, so that it happens even if those of the other are illegal (608.2b).
// Neither is modal.
func (e Effect) Then(next Effect) Effect {
	switch {
	case e.err != nil:
		return e
	case next.err != nil:
		return next
	case len(e.resolve) != 1 || len(next.resolve) != 1 || e.announcement.Modal || next.announcement.Modal:
		return e.failing(errors.New("an effect followed by another, either of which is none or modal"))
	}
	first, second := e.resolve[0], next.resolve[0]
	targets := e.announcement.Modes[0].Targets
	return newEffect(slices.Concat(targets, next.announcement.Modes[0].Targets), func(ctx Ctx, legal [][]Target) {
		first(ctx, legal[:len(targets)])
		second(ctx, legal[len(targets):])
	})
}

// Announcement returns what is chosen as the spell or ability is put on the stack.
func (e Effect) Announcement() Announcement { return e.announcement }

// Resolve has the modes chosen, by index and in order, have their effect, given the legal targets of each of their instances of the word "target", in order (608.2b-c).
func (e Effect) Resolve(ctx Ctx, modes []int, legal [][]Target) {
	for _, m := range modes {
		n := len(e.announcement.Modes[m].Targets)
		e.resolve[m](ctx, legal[:n])
		legal = legal[n:]
	}
}

func newEffect(targets []TargetInstance, resolve func(ctx Ctx, legal [][]Target)) Effect {
	return Effect{
		announcement: Announcement{Least: 1, Most: 1, Modes: []AnnouncedMode{{Targets: targets}}},
		resolve:      []func(Ctx, [][]Target){resolve},
	}
}

// failing returns it with why it isn't one, unless a reason is already known.
func (e Effect) failing(err error) Effect {
	if e.err == nil {
		e.err = err
	}
	return e
}

var errNoInstructions = errors.New("an effect without instructions")
