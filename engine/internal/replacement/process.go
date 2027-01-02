package replacement

import (
	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ShieldReading is what a prevention effect reads of the shield it uses up as it applies (615.7). It and [ShieldReducing] are exported, as a [Prevention] written outside
// this package names them.
type ShieldReading interface {
	ShieldLeft(from cardtext.EffectID) int // 0 for an effect that is no shield
}

// ShieldReducing is what a prevention effect asks of the shield the damage it prevents uses up (615.7).
type ShieldReducing interface {
	ReduceShield(from cardtext.EffectID, n int)
}

// seats is what tells which player makes a choice (800.4h) and orders the choices of the players (101.4).
type seats interface {
	Active() model.PlayerID
	InGame(p model.PlayerID) bool
	NextInGame(p model.PlayerID) model.PlayerID // the next player in turn order after p who is still in the game
	APNAPRank(active, p model.PlayerID) int
}

// viewing is how the replacement effects see the game.
type viewing interface {
	// ViewEntering returns the game as the source sees it for the player, reading entering, if not nil, as the permanent would exist on the battlefield (614.12).
	ViewEntering(source model.ObjectID, you model.PlayerID, entering *layers.Row) model.View
	// Replacing returns the game as a replacement effect of the source sees it, as [viewing.ViewEntering] does, as it modifies an event about the affected object,
	// 0 for one that affects a player.
	Replacing(source model.ObjectID, you model.PlayerID, affected model.ObjectID, entering *layers.Row) model.Replacing
}

// forbidding is what tells which counters a permanent that would enter could have.
type forbidding interface {
	// PuttableEntering returns c but the kinds a rule keeps from being put on the permanent that would enter, as it would exist (614.17d).
	PuttableEntering(as *layers.Row, c model.Counters) model.Counters
}

// Asks is what the replacement of an event asks upward: the cards for their views, a player for a choice, and the effect of a shield to be used up.
type Asks interface {
	viewing
	forbidding
	asking
	ShieldReducing
}

// replacingReading is what replacing an event reads of the game.
type replacingReading interface {
	seats
	ShieldReading
	Controller(id model.ObjectID) model.PlayerID
	HasEffect(id cardtext.EffectID) bool // whether the resolution's effect hasn't ended
}

// Process is the replacement of one event under way, in the order of 616.1: of the effects that apply, a self-replacement effect first (616.1a), then one that changes
// under whose control the object enters (616.1b), one that has it enter as a copy (616.1c), one that has it enter with its back face up (616.1d), then any other (616.1e).
// The affected object's controller, or its owner if it has no controller, or the affected player ([model.Proposed]) chooses among those of the first step that has some (616.1);
// the controller of a card that is neither a spell nor a permanent is its owner (108.4a). An optional one's controller then chooses whether it applies; one they decline
// leaves the event as it is. Once one is applied, the process repeats with those that apply to the event as it is now (616.1f, 616.2), each one applied once at most (614.5).
//
// It goes on by itself until a player has a choice to make, or a shield is to apply ([Process.next]), which [Process.choose] sees to: [ReplaceAll] interleaves those of several events.
type Process[E model.Proposed] struct {
	Event   E       // the event as the effects applied so far have modified it
	Effects []Of[E] // the replacement effects that may apply to it
	applied []bool  // the effects that have had their opportunity to apply (614.5)
	// among are the effects, by index, the chooser chooses one of to apply next; or, if optional, the one optional effect whose controller chooses whether it applies.
	among    []int
	optional bool
	// shield is the effect of the shield the event waits to have applied to it, the one effect of among, as which damage it prevents may then be chosen (615.7); 0 for none.
	shield  cardtext.EffectID
	chooser model.PlayerID
	waits   bool // a choice is to be made, or a shield to apply, for the chooser
	// Happens reports whether the event still happens as the effects applied so far have made it; nil for an event that always does. Once it doesn't, no effect is left
	// to apply to it: damage all of which is prevented never happens (615.6), and nothing is left for a doubling to double (120.8).
	Happens func(e E) bool
	// Prevent returns the event as the prevention effect x has modified it (615.1), after, given the event as it was before, with only what the rules let the effect prevent
	// taken off; nil while the rules let a prevention effect prevent what its Modify says. Damage that can't be prevented has a limit that takes nothing off (615.12).
	// Other damage has one that prevents no more than what is left of a shield (615.7), nor than the most chosen for the event.
	Prevent Prevention[E]
	// Damage returns the source and the amount of the damage the event would deal, which a shield's choice is made among (615.7); nil for an event no shield takes damage off.
	Damage func(e E) (source model.ObjectID, amount int)
	// Recollect returns the affected object's own effects as it would exist once a copy effect has applied to the event (616.1c), those of the copy (614.12, 707.5),
	// and false if none has made it a copy; nil for an event none of whose effects is a copy effect.
	Recollect func(e E) ([]Of[E], bool)
	// Entering returns the permanent the event is about as it would exist on the battlefield (614.12), which the effects read it as, as it isn't there yet;
	// nil for an event about no such permanent.
	Entering func(e E) *layers.Row
	// redirects is what the effects are collected from again once one has changed what the event affects ([Process.Redirectable]); nil for an event none can.
	redirects eventReading
	// Prevented are the prevention effects with an additional effect (615.5) that have applied to the event, in the order they did.
	Prevented []Prevented[E]
	// entersUnder is the player who would control the affected object, a permanent that isn't on the battlefield yet, if isEntering ([Process.EntersUnder]).
	entersUnder model.PlayerID
	isEntering  bool
}

// Prevented is a prevention effect with an additional effect (615.5) as it applied to an event: the event as it was before, and as the effect left it.
type Prevented[E model.Proposed] struct {
	By            Of[E]
	Before, After E
}

// EntersUnder says the affected object is a permanent that would enter the battlefield under the player's control, who chooses for the event (616.1),
// rather than the controller it has as it is: for the counters it enters with.
func (r *Process[E]) EntersUnder(p model.PlayerID) { r.entersUnder, r.isEntering = p, true }

// entering returns the permanent the event is about as it would exist on the battlefield ([Process.Entering]), nil for none.
func (r *Process[E]) entering() *layers.Row {
	if r.Entering == nil {
		return nil
	}
	return r.Entering(r.Event)
}

// Prevention is [Process.Prevent]. most is the most the player chose for the effect to prevent of the event, [unlimited] if they had no choice to make (615.7).
type Prevention[E model.Proposed] func(w ShieldReading, g ShieldReducing, x *Of[E], before, after E, most int) E

// NewProcess starts the replacement of the event by the effects that may apply to it.
func NewProcess[E model.Proposed](e E, rs []Of[E]) Process[E] {
	return Process[E]{Event: e, Effects: rs, applied: make([]bool, len(rs))}
}

// Replace applies the replacement effects to the event that would happen (614.6), and returns it as it now would, in the order of 616.1 ([Process]).
// [Process] is the one replacement process, whatever the event: [ReplaceAll] steps it for the events that happen at once, and so for a lone one.
func Replace[E model.Proposed](w replacingReading, g Asks, r Process[E]) E {
	if len(r.Effects) == 0 {
		return r.Event
	}
	one := [1]Process[E]{r}
	ReplaceAll(w, g, one[:])
	return one[0].Event
}

// ReplaceAll applies the replacement effects to the events that happen at once, each event to its own (614.6): one per object or player an action affects at once,
// as a spell that returns every creature to its owner's hand moves each, or a proliferating puts counters on each. The choices of which effect applies next, and of whether
// an optional one does, that players make for them at the same time are made in APNAP order (616.1, 101.4): the next such choice is always one of the earliest player in that
// order who has one to make, so that a choice that has an earlier player make one gives them the next (101.4d). A player who has choices for several events makes them
// in the order of the events: 101.4c lets the player choose that order, which the engine fixes, as one player's choices for separate events don't depend on each other.
//
// The choices an effect's Modify makes as it applies (614.12a: paying life as a land enters, what a permanent enters as a copy of) are made as it applies, in the order of the events.
// No batch reaches it with those of several players: no caller of zonechange.MoveAll puts permanents onto the battlefield, the actions that put those of several players
// replace their moves one at a time in APNAP order (zonechange.MoveInTurn), and no replacement of counters put chooses in Modify.
// A shield applies once no choice of which effect applies, or whether one does, is left to its player, so that the damage it may apply to is as their orders
// make it when they choose which of it the shield prevents (615.7); 101.4c lets them make those choices first.
//
// TODO(#279, 101.4): a batch that puts permanents of several players onto the battlefield at once, or whose replacements choose in Modify, schedules those choices in APNAP order.
func ReplaceAll[E model.Proposed](w replacingReading, g Asks, rs []Process[E]) {
	for i := range rs {
		rs[i].next(w, g)
	}
	for {
		k := -1
		for i := range rs {
			if rs[i].waits && (k < 0 || comesBefore(w, &rs[i], &rs[k])) {
				k = i
			}
		}
		if k < 0 {
			return
		}
		rs[k].choose(w, g, rs)
		rs[k].next(w, g)
	}
}

// comesBefore reports whether what the event a waits for is seen to before what b waits for: that of the earlier player in APNAP order (101.4) and, of one player,
// a choice before a shield's application.
func comesBefore[E model.Proposed](w seats, a, b *Process[E]) bool {
	p, q := w.APNAPRank(w.Active(), a.chooser), w.APNAPRank(w.Active(), b.chooser)
	return p < q || p == q && a.shield == 0 && b.shield != 0
}

// next applies the effects that apply without a choice until the event waits for one, or for a shield, which sets waits and the chooser, or none is left to apply.
func (r *Process[E]) next(w replacingReading, g Asks) {
	for !r.optional && r.shield == 0 {
		r.among = r.applicable(w, g, r.among[:0])
		switch len(r.among) {
		case 0:
			r.waits = false
			return
		case 1:
			r.offer(w, g, r.among[0])
		default:
			r.chooser, r.waits = r.affectedChooser(w), true
			return
		}
	}
	r.waits = true
	if r.shield != 0 {
		r.chooser = r.affectedChooser(w)
		return
	}
	r.chooser = r.Effects[r.among[0]].You
}

// affectedChooser returns who chooses for the event (616.1, 615.7): the affected object's controller, or the affected player, and for a player who has left the game,
// as one whose turn goes on may have a step of it skipped, the next one in turn order (800.4h, 800.4j).
func (r *Process[E]) affectedChooser(w replacingReading) model.PlayerID {
	affected, player := r.Event.Affected()
	switch {
	case r.isEntering:
		return r.entersUnder
	case affected != 0:
		return w.Controller(affected)
	case !w.InGame(player):
		return w.NextInGame(player)
	}
	return player
}

// happens reports whether the event still happens ([Process.Happens]).
func (r *Process[E]) happens() bool { return r.Happens == nil || r.Happens(r.Event) }

// applicable appends to among, by index, the effects that haven't had their opportunity and apply to the event as it is now, of the first step of 616.1 that has some,
// none once the event no longer happens.
// One whose effect has ended since the batch began, as a shield another event of it has used up (615.3, 615.7), doesn't apply.
func (r *Process[E]) applicable(w replacingReading, g viewing, among []int) []int {
	if !r.happens() {
		return among[:0]
	}
	step, entering := 0, r.entering()
	for i := range r.Effects {
		if r.applied[i] || r.ended(w, i) || !r.Effects[i].Replacement.Applies(g.ViewEntering(r.Effects[i].Source, r.Effects[i].You, entering), r.Event) {
			continue
		}
		switch s := orderStep(r.Effects[i].Replacement.Kind); {
		case len(among) == 0 || s < step:
			among, step = append(among[:0], i), s
		case s == step:
			among = append(among, i)
		}
	}
	return among
}

// choose sees to what the event waits for: the chooser chooses which effect applies next, or whether the optional one does; or the shield applies, preventing of this
// damage, and of the others that wait for it, as much as the chooser chooses among the damage of the batch it is still to apply to (615.7).
// The effects to choose among are those that apply as the choice is made: another event of the batch may have ended the effect of one since this one began to wait,
// as by using up a shield (615.3, 615.7), which leaves one effect, applied with no choice, or none.
func (r *Process[E]) choose(w replacingReading, g Asks, batch []Process[E]) {
	affected, _ := r.Event.Affected()
	if r.shield != 0 {
		i := r.among[0]
		r.shield = 0
		if !r.ended(w, i) {
			r.applyShield(w, g, batch, i)
		}
		return
	}
	if r.optional {
		i := r.among[0]
		r.optional = false
		if !r.ended(w, i) && MayApply(g, affected, r.Effects[i].You, r.Effects[i].Replacement.May) {
			r.apply(w, g, i)
		}
		return
	}
	if r.among = r.applicable(w, g, r.among[:0]); len(r.among) < 2 {
		if len(r.among) == 1 {
			r.offer(w, g, r.among[0])
		}
		return
	}
	r.offer(w, g, chooseEffect(g, r.chooser, affected, r.Effects, r.among))
}

// ended reports whether the effect, by index, is of a resolution's effect that has ended since the event's replacement began.
func (r *Process[E]) ended(w replacingReading, i int) bool {
	return r.Effects[i].From != 0 && !w.HasEffect(r.Effects[i].From)
}

// chooseEffect has the player who chooses for the event (616.1) choose which of the replacement effects, by index, to apply next, and returns the index chosen.
// Each option is the text of an effect, with its source; the choice is about the affected object, 0 for none.
func chooseEffect[E model.Proposed](g asking, chooser model.PlayerID, affected model.ObjectID, rs []Of[E], among []int) int {
	options := make([]choices.Option, len(among))
	for k, i := range among {
		options[k] = choices.Option{Kind: choices.OptionKindText, Object: rs[i].Source, Number: k, Text: rs[i].Replacement.Text}
	}
	c := choices.Choice{Player: chooser, Object: affected, Purpose: model.Purpose{Action: model.ActionApplyReplacement}, Options: options, Least: 1, Most: 1}
	return among[g.Chosen(c)[0]]
}

// offer gives the effect its one opportunity to apply to the event (614.5): it applies, unless it is optional, whose controller is then to choose whether it does.
func (r *Process[E]) offer(w replacingReading, g Asks, i int) {
	r.applied[i] = true
	if r.Effects[i].Replacement.May != 0 {
		r.among, r.optional = append(r.among[:0], i), true
		return
	}
	r.apply(w, g, i)
}

// apply applies the effect to the event; a shield of which the damage it prevents may be chosen has the event wait for it instead ([Process.choose]).
func (r *Process[E]) apply(w replacingReading, g Asks, i int) {
	if r.Damage != nil && w.ShieldLeft(r.Effects[i].From) > 0 {
		r.among, r.shield = append(r.among[:0], i), r.Effects[i].From
		return
	}
	r.modify(w, g, i, unlimited)
}

// modify applies the effect to the event (614.6), the choices it has players make being made as it does (614.12a); a prevention effect prevents only what the rules let it (615.12), and no more than most.
// Once a copy effect has made the object a copy, the effects of its own abilities are the copy's (614.12, 707.5): those of what it was that haven't applied no longer do,
// and the copy's "enters with" and "as [this] enters" may now (616.1f, 616.2).
func (r *Process[E]) modify(w replacingReading, g Asks, i, most int) {
	affected, _ := r.Event.Affected()
	before := r.Event
	r.Event = r.Effects[i].Replacement.Modify(g.Replacing(r.Effects[i].Source, r.Effects[i].You, affected, r.entering()), r.Event)
	if r.Prevent != nil && r.Effects[i].Replacement.Kind == model.ReplacementKindPrevention {
		r.Event = r.Prevent(w, g, &r.Effects[i], before, r.Event, most)
		if r.Effects[i].Replacement.Additional() != nil {
			r.Prevented = append(r.Prevented, Prevented[E]{By: r.Effects[i], Before: before, After: r.Event})
		}
	}
	if r.Effects[i].Replacement.Kind != model.ReplacementKindCopy {
		r.redirected(before) // only an effect that is no copy effect changes what the event affects
		return
	}
	if own, ok := r.Recollect(r.Event); ok {
		r.reown(affected, own)
	}
}

// reown has the affected object's own effects ([model.Replacement].This) be those given, those of the copy it now is, in place of those it had. Those that have
// had their opportunity are kept, applying no more, and so has one of the copy's with the text of one of them: it is the same ability, which the copy brought back,
// as a card that copies a card of its name has (614.5).
func (r *Process[E]) reown(affected model.ObjectID, own []Of[E]) {
	rs, applied := own, make([]bool, len(own), len(own)+len(r.Effects))
	for i, x := range r.Effects {
		if x.Replacement.This && x.Source == affected {
			if !r.applied[i] {
				continue // lost with what it was
			}
			for k := range own {
				applied[k] = applied[k] || own[k].Replacement.Text == x.Replacement.Text
			}
		}
		rs, applied = append(rs, x), append(applied, r.applied[i])
	}
	r.Effects, r.applied = rs, applied
}

// orderStep returns the step of 616.1 at which a replacement of the kind may be chosen, the lower first.
func orderStep(k model.ReplacementKind) int {
	switch k {
	case model.ReplacementKindSelf:
		return 0 // 616.1a
	case model.ReplacementKindControl:
		return 1 // 616.1b
	case model.ReplacementKindCopy:
		return 2 // 616.1c
	case model.ReplacementKindBackFaceUp:
		return 3 // 616.1d
	case model.ReplacementKindOther, model.ReplacementKindPrevention:
		return 4 // 616.1e
	default:
		return 4
	}
}
