package model

import (
	"errors"
	"fmt"
	"slices"
)

// Effect is what a spell or ability does as it resolves (608.2c, 609.1): the instructions of a spell ability (113.3a), or the effect of a triggered ability (113.3c),
// with the targets they are about (115.1) and, for a modal one, its modes (700.2). What of it is chosen as it is put on the stack is its [Announcement].
//
// [Do], [On], [OnTwo] and [OnDivided] build it, and [Choose], [ChooseOne] and [ChooseUpToOne] a modal one. Its zero value, which does nothing, isn't one.
// The functions it is built from keep no state of their own and are deterministic, as every game shares them and a resolution can be run again:
// the choices they have players make go through the [Ctx].
type Effect struct {
	announcement Announcement
	resolve      []resolveMode  // for each mode
	reflexive    []Effect       // the effects of the reflexive triggered abilities it can create, or what they are checked by
	once         *doneOnce      // for one that reads "Do this only once each turn" (603.2h); nil for another
	counting     func(Ctx, int) // for one that counts its resolutions, what it does last ([Effect.ThenCountingResolutions]); nil for another
	err          error          // why it isn't an effect, if it isn't
}

// resolveMode is what a mode does as it resolves, given the legal targets of each of its instances of the word "target" and, for one that divides,
// what each of them receives (608.2b).
type resolveMode func(ctx Ctx, legal [][]Target, division [][]int)

// Announcement is what the controller of a spell or ability chooses as they put it on the stack (601.2b-d, 602.2b, 603.3c-d).
// What isn't modal has one mode, which is chosen. Its slices are shared, so read-only.
type Announcement struct {
	Modal        bool // it is modal (700.2)
	MoreThanOnce bool // a mode can be chosen more than once (700.2d)
	// Limit is how often each mode of the ability of that object can be chosen, if the text limits it.
	Limit        ModeLimit
	Modes        []AnnouncedMode
	least, most  count
	randomUnless func(View) bool // [Effect.AtRandomUnless]
}

// NotModal returns what is chosen for what isn't modal and has the instances of the word "target".
func NotModal(targets ...TargetInstance) Announcement {
	return Announcement{least: count{fixed: 1}, most: count{fixed: 1}, Modes: []AnnouncedMode{{Targets: targets}}}
}

// ModesAtRandom reports whether the game chooses the mode at random, as the view sees it as the mode is chosen ([Effect.AtRandomUnless]).
func (a Announcement) ModesAtRandom(v View) bool { return a.randomUnless != nil && !a.randomUnless(v) }

// Number returns at least and at most how many modes are chosen, as the view sees it as they are; a mode counts each time it is chosen.
func (a Announcement) Number(v View) (least, most int) { return a.least.in(v), a.most.in(v) }

// choosesAsPut reports whether something is chosen for what is put on the stack: modes, or targets (603.3c-d).
func (a Announcement) choosesAsPut() bool {
	return a.Modal || slices.ContainsFunc(a.Modes, func(m AnnouncedMode) bool { return len(m.Targets) > 0 })
}

// TargetInstances returns the instances of the word "target" in the modes, by index into [Announcement.Modes], a mode chosen several times being as if it appeared as many times (700.2d).
// Those of a single mode are the announcement's own, which the caller doesn't modify.
func (a Announcement) TargetInstances(modes []int) []TargetInstance {
	if len(modes) == 1 {
		return a.Modes[modes[0]].Targets
	}
	var instances []TargetInstance
	for _, m := range modes {
		instances = append(instances, a.Modes[m].Targets...)
	}
	return instances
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
	return newEffect(func(ctx Ctx, _ [][]Target, _ [][]int) { instructions(ctx) })
}

// DoThat returns what [WheneverThat] is given for an effect that targets nothing.
func DoThat[T any](instructions func(ctx Ctx, determined T)) func(T) Effect {
	if instructions == nil {
		return nil
	}
	return func(determined T) Effect { return Do(func(ctx Ctx) { instructions(ctx, determined) }) }
}

// On returns the effect with one instance of the word "target", the instructions given what it targets that is legal as the effect resolves: all of it, some of it or none (608.2b).
// An action on none of it does nothing, and what is said of each, or needs information about it, is said of those only: that is the part that doesn't happen.
// The rest of the instructions is followed all the same, as the effect resolves if a target of another mode is legal.
func On[R any](t Targets[R], instructions func(ctx Ctx, legal []R)) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	return newEffect(func(ctx Ctx, legal [][]Target, _ [][]int) { instructions(ctx, t.of(legal[0])) }, t.instance)
}

// OnTwo is [On] for two instances of the word "target". The same object or player can be chosen for both (115.3).
func OnTwo[R, S any](first Targets[R], second Targets[S], instructions func(ctx Ctx, first []R, second []S)) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	return newEffect(func(ctx Ctx, legal [][]Target, _ [][]int) { instructions(ctx, first.of(legal[0]), second.of(legal[1])) }, first.instance, second.instance)
}

// OnDivided is what a spell or ability does to the targets of one instance of the word "target" among which it divides an amount, "deals X damage divided
// as you choose among up to two target creatures": the player announces the division as they announce the targets, at least 1 for each (601.2d),
// and the instructions are given the share of each legal one, the others' going to none (608.2b).
func OnDivided[R any, N Number](amount N, t Targets[R], instructions func(ctx Ctx, shares []Share[R])) Effect {
	if instructions == nil {
		return Effect{err: errNoInstructions}
	}
	divided := countOf(amount)
	t.instance.amount = &divided
	return newEffect(func(ctx Ctx, legal [][]Target, division [][]int) {
		targets := t.of(legal[0])
		shares := make([]Share[R], len(targets))
		for i, to := range targets {
			shares[i] = Share[R]{To: to, Amount: division[0][i]}
		}
		instructions(ctx, shares)
	}, t.instance)
}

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
// A number that isn't fixed is determined as the modes are chosen: "if you control a commander as you cast this spell, you may choose both".
func Choose[L, M Number](least L, most M, modes ...Mode) Effect {
	e := Effect{announcement: Announcement{Modal: true, least: countOf(least), most: countOf(most)}}
	if a := e.announcement; a.least.isLess(count{}) || a.most.isLess(a.least) || a.most.isLess(count{fixed: 1}) {
		return e.failing(fmt.Errorf("a choice of %d to %d modes", a.least.fixed, a.most.fixed))
	}
	for _, m := range modes {
		switch {
		case m.effect.err != nil:
			e = e.failing(fmt.Errorf("mode %q: %w", m.text, m.effect.err))
		case len(m.effect.resolve) != 1 || m.effect.announcement.Modal:
			e = e.failing(fmt.Errorf("mode %q: no effect, or a modal one", m.text))
		case m.effect.once != nil:
			e = e.failing(fmt.Errorf("mode %q: done once each turn, which the whole effect is", m.text))
		case m.effect.counting != nil:
			e = e.failing(fmt.Errorf("mode %q: counting resolutions, which the whole effect does", m.text))
		case m.text == "":
			e = e.failing(errors.New("a mode without text"))
		default:
			e.announcement.Modes = append(e.announcement.Modes, AnnouncedMode{m.text, m.effect.announcement.Modes[0].Targets})
			e.resolve = append(e.resolve, m.effect.resolve[0])
			e.reflexive = append(e.reflexive, m.effect.reflexive...)
		}
	}
	return e
}

// MoreThanOnce returns the modal effect with "You may choose the same mode more than once" (700.2d).
func (e Effect) MoreThanOnce() Effect {
	if !e.announcement.Modal || e.announcement.Limit != ModeLimitNone {
		return e.failing(errors.New("modes chosen more than once of an effect without modes, or whose modes are chosen once"))
	}
	e.announcement.MoreThanOnce = true
	return e
}

// NotChosenThisTurn returns the modal effect of a triggered ability with "choose one that hasn't been chosen this turn".
func (e Effect) NotChosenThisTurn() Effect { return e.limitingModes(ModeLimitOncePerTurn) }

// NotChosen returns the modal effect of a triggered ability with "choose one that hasn't been chosen".
func (e Effect) NotChosen() Effect { return e.limitingModes(ModeLimitOnce) }

func (e Effect) limitingModes(l ModeLimit) Effect {
	if !e.announcement.Modal || e.announcement.MoreThanOnce {
		return e.failing(errors.New("modes not chosen before of an effect without modes, or whose modes can be chosen more than once"))
	}
	e.announcement.Limit = l
	return e
}

// AtRandomUnless returns the modal effect of a triggered ability with "choose one at random. If [something], you choose one instead": the game chooses the mode with its
// random source as the ability is put on the stack (603.3c), unless youChoose holds then.
func (e Effect) AtRandomUnless(youChoose func(View) bool) Effect {
	if !e.announcement.Modal || youChoose == nil {
		return e.failing(errors.New("a mode chosen at random of an effect without modes, or with no time at which you choose it"))
	}
	e.announcement.randomUnless = youChoose
	return e
}

// Announcement returns what is chosen as the spell or ability is put on the stack.
func (e Effect) Announcement() Announcement { return e.announcement }

// Resolve has the modes chosen, by index and in order, have their effect, given the legal targets of each of their instances of the word "target", in order (608.2b-c),
// and division, what each legal target of an instance receives of what is divided among them (601.2d); division is nil if nothing is divided.
func (e Effect) Resolve(ctx Ctx, modes []int, legal [][]Target, division [][]int) {
	for _, m := range modes {
		n := len(e.announcement.Modes[m].Targets)
		var shares [][]int
		if division != nil {
			shares, division = division[:n], division[n:]
		}
		e.resolve[m](ctx, legal[:n], shares)
		legal = legal[n:]
	}
}

func newEffect(resolve resolveMode, targets ...TargetInstance) Effect {
	return Effect{
		announcement: NotModal(targets...),
		resolve:      []resolveMode{resolve},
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
