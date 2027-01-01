package resolving

import (
	"mtg-engine/engine/internal/eventbatch"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Sight is the game as the spell or ability resolving and its controller see it, as its targets are told legal (608.2b) and its cards are given it.
type Sight interface {
	Cards() model.View // the same, as the abilities and filters of cards are given it
	Matches(f *model.ObjectFilter, id model.ObjectID) bool
}

// Resolution is a spell or ability resolving, as its instructions are followed in it (608.2c).
type Resolution interface {
	model.Ctx
	// End ends it: what a card kept of it acts on nothing and sees nothing of the game from then on.
	End()
}

// targets is how the targets of a spell or ability are told legal as it resolves (608.2b).
type targets interface {
	ResolvingSight(id model.ObjectID) Sight
	IsLegalTarget(instance model.TargetInstance, t model.Target, v Sight, spell model.ObjectID) bool
	TargetingIn(c layers.Characteristics) objects.OnStack // what a spell with the characteristics targets (601.2c)
}

// zoneChanges is how what leaves the stack moves or ceases to exist (608.2n, 608.3, 701.6a).
type zoneChanges interface {
	Move(m objects.ZoneChange) model.LeftZone
	MoveOrCease(ids []model.ObjectID, to model.Zone, can func(model.ObjectID) bool) []model.LeftZone // of what is countered (701.6a)
	RemoveObject(id model.ObjectID)
}

// creating is how what a spell leaves behind as it resolves is created (603.7, 611.2).
type creating interface {
	CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility)
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
	WarpExile(permanent model.ObjectID) model.TriggeredAbility // what the delayed one of a permanent cast for its warp cost does (702.185a)
}

// Asks is what the resolution of the stack asks of the others: of the mechanics and of the cards' code.
type Asks interface {
	targets
	zoneChanges
	creating
	eventbatch.Closing // the batch what is countered leaves in closes on this, and its Observe is told what resolved
	Resolution(id model.ObjectID) Resolution
	Bestowed(id model.ObjectID) bool // 702.103b
	AfterResolving()                 // the active player receives priority (117.3b), unless the combat phase ended (725.2)
}

// writer is what writing whether a spell or ability is resolving in the fingerprint asks.
type writer interface {
	Flag(v bool)
}

// Resolving is the resolution of the spells and abilities on the stack (608); it keeps whether one is resolving.
type Resolving struct {
	// resolving reports whether a spell or ability is resolving.
	resolving bool
}

// InProgress reports whether a spell or ability is resolving.
func (r *Resolving) InProgress() bool { return r.resolving }

// Fingerprint writes whether a spell or ability is resolving.
func (r *Resolving) Fingerprint(w writer) { w.Flag(r.resolving) }

// ResolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b), unless it ended the combat phase (725.2).
func (r *Resolving) ResolveTop(w *world.State, g Asks) {
	stack := w.Objects.Stack()
	top := stack[len(stack)-1]
	ability := w.Objects.Object(top).Ability()
	if ability == nil {
		ability = g.TargetingIn(w.Characteristics(top))
	}
	r.resolving = true
	resolved := true
	switch {
	case w.Objects.IsAbility(top):
		resolved = r.resolve(w, g, top, ability)
		if w.Objects.Exists(top) { // one that ended the combat phase is gone already (725.2b)
			g.RemoveObject(top) // 608.2n: an ability ceases to exist
		}
	case layers.IsAura(w.Characteristics(top)):
		resolved = r.resolveAura(w, g, top) // 608.3b-c
	case w.Characteristics(top).Types.IsPermanent():
		permanent := g.Move(asPermanent(w, top)).Became // 608.3a
		if w.Objects.Object(permanent).Cast().AlternativeCost == model.AlternativeCostKindWarp {
			g.CreateDelayed(permanent, w.Controller(permanent), g.WarpExile(permanent)) // 702.185a
		}
	default:
		resolved = r.resolve(w, g, top, ability)
		r.leaveStack(w, g, top, resolved)
	}
	r.resolving = false
	w.Effects.DropUnstarted() // 611.2b
	if resolved {
		g.Observe([]model.Event{model.Resolved{Object: top}}) // 608.2n, 608.3
	}
	g.AfterResolving() // 117.3b
}

// resolve has the spell or ability on the stack, unless the condition of its intervening "if" clause no longer holds (608.2a), follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b);
// a target that has left the zone it was in is now another object, if any (400.7), so is illegal.
// It returns whether the spell or ability resolved: what happens as a spell resolves, the exile of an Adventure (716.3d), doesn't happen otherwise.
func (r *Resolving) resolve(w *world.State, g Asks, id model.ObjectID, ability objects.OnStack) bool {
	v := g.ResolvingSight(id)
	if t := w.Objects.Object(id).Triggering(); t != nil && !t.If(g.ResolvingSight(id).Cards()) {
		return false // 608.2a, 603.4
	}
	legal, division, resolves := r.legalTargets(w, g, id, ability, v)
	if !resolves {
		return false
	}
	effect := ability.Effect()
	if t := w.Objects.Object(id).Triggering(); t != nil {
		effect = t.Effect()
	}
	if effect != nil {
		res := g.Resolution(id)
		defer res.End()
		if paid := w.Objects.Object(id).Cast().OptionalPaid; paid.Gift != model.GiftNone { // only an instant or sorcery spell is here with one
			model.GiveGift(res, paid.Gift, paid.GiftTo) // 702.174j: before its other instructions
		}
		if purpose, can, ok := effect.DoneOnceEachTurn(); ok && !takesAction(w, res, id, purpose, can) {
			return true
		}
		followInstructions(w, res, id, *effect, legal, division)
	}
	return true
}

// followInstructions has the spell or ability on the stack follow its instructions (608.2c). An ability that counts its resolutions notes this one and does last
// what depends on their number.
func followInstructions(w *world.State, res model.Ctx, id model.ObjectID, effect model.Effect, legal [][]model.Target, division [][]int) {
	then, counts := effect.CountingResolutions()
	times := 0
	if counts {
		times = w.Objects.NoteResolution(w.Objects.SourceAbility(id), w.Turn.Number())
	}
	effect.Resolve(res, w.Objects.Object(id).Cast().Modes, legal, division)
	if counts {
		then(res, times)
	}
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// and division, what each of those receives of what is divided among them, nil if nothing is: the share of an illegal target goes to no other (608.2b).
// resolves is false if it has targets and none is.
func (*Resolving) legalTargets(w *world.State, g targets, id model.ObjectID, ability objects.OnStack, v Sight) (legal [][]model.Target, division [][]int, resolves bool) {
	cast := w.Objects.Object(id).Cast()
	instances := ability.Announcement(w.Objects.Object(id).Triggering()).TargetInstances(cast.Modes)
	legal = make([][]model.Target, len(cast.Targets))
	if cast.Division != nil {
		division = make([][]int, len(cast.Division))
	}
	chosen, left := 0, 0
	for i, targets := range cast.Targets {
		for j, t := range targets {
			if g.IsLegalTarget(instances[i], t, v, id) {
				legal[i] = append(legal[i], t)
				if division != nil && len(cast.Division[i]) > 0 {
					division[i] = append(division[i], cast.Division[i][j])
				}
			}
		}
		chosen += len(targets)
		left += len(legal[i])
	}
	return legal, division, chosen == 0 || left > 0
}
