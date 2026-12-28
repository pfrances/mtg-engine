package resolving

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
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

// stackObjectReading is what reading the spells and abilities on the stack asks (113.3, 601.2, 603.3).
type stackObjectReading interface {
	Stack() []model.ObjectID
	IsAbility(id model.ObjectID) bool
	Ability(id model.ObjectID) objects.OnStack // nil for a spell
	Triggering(id model.ObjectID) *model.Triggering
	Cast(id model.ObjectID) objects.CastRecord
	Characteristics(id model.ObjectID) layers.Characteristics
	Controller(id model.ObjectID) model.PlayerID
}

// targetsRechecking is what telling which targets of a spell or ability are still legal as it resolves asks (608.2b).
type targetsRechecking interface {
	Triggering(id model.ObjectID) *model.Triggering
	Cast(id model.ObjectID) objects.CastRecord
	IsLegalTarget(instance model.TargetInstance, t model.Target, v Sight, spell model.ObjectID) bool
}

// instructionsFollowing is what having a spell or ability follow its instructions asks (608.2a-c).
type instructionsFollowing interface {
	targetsRechecking
	SightOf(id model.ObjectID) Sight
	Resolution(id model.ObjectID) Resolution
}

// warping is what creating the delayed triggered ability of a permanent cast for its warp cost asks (702.185a).
type warping interface {
	Controller(id model.ObjectID) model.PlayerID
	WarpExile(permanent model.ObjectID) model.TriggeredAbility
	CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility)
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
func (r *Resolving) ResolveTop(g interface {
	stackObjectReading
	instructionsFollowing
	auraSpellResolving
	warping
	Exists(id model.ObjectID) bool
	RemoveObject(id model.ObjectID)
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
	DropUnstartedEffects()
	AfterResolving()
}) {
	stack := g.Stack()
	top := stack[len(stack)-1]
	ability := g.Ability(top)
	if ability == nil {
		ability = g.TargetingIn(g.Characteristics(top))
	}
	r.resolving = true
	switch {
	case g.IsAbility(top):
		r.resolve(g, top, ability)
		if g.Exists(top) { // one that ended the combat phase is gone already (725.2b)
			g.RemoveObject(top) // 608.2n: an ability ceases to exist
		}
	case layers.IsAura(g.Characteristics(top)):
		r.resolveAura(g, top) // 608.3b-c
	case g.Characteristics(top).Types.IsPermanent():
		permanent := g.Move(r.asPermanent(g, top)).Became // 608.3a
		if g.Cast(permanent).AlternativeCost == model.AlternativeCostKindWarp {
			g.CreateDelayed(permanent, g.Controller(permanent), g.WarpExile(permanent)) // 702.185a
		}
	default:
		resolved := r.resolve(g, top, ability)
		switch {
		case resolved && g.State(top).Form == model.FormAdventure: // 716.3
			card := g.Move(objects.ZoneChange{ID: top, Enters: layers.ObjectState{Zone: model.ZoneExile}}).Became
			that := model.TheseObjects{card}
			g.CreateEffect(top, g.Controller(top), model.UntilEndOfGame, model.Continuous{Rules: []model.ScopedRulesMod{ // 716.3d: "that player may play it"
				{Scope: that, Mod: model.CastPermission{From: model.ZoneExile, Spells: notAsAdventure}},
				{Scope: that, Mod: model.LandPermission{From: model.ZoneExile, Lands: model.AnyCard}}, // no filter against the Adventure: only faces that are lands are asked about, and an Adventure is an instant or sorcery (205.3k)
			}})
		default:
			g.Move(objects.ZoneChange{ID: top, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}}) // 608.2b, 608.2n
		}
	}
	r.resolving = false
	g.DropUnstartedEffects() // 611.2b
	g.AfterResolving()       // 117.3b
}

// resolve has the spell or ability on the stack, unless the condition of its intervening "if" clause no longer holds (608.2a), follow the instructions of the ability, in order (608.2c), for its controller (109.5).
// A spell or ability with targets, every one of them now illegal, doesn't resolve (608.2b);
// a target that has left the zone it was in is now another object, if any (400.7), so is illegal.
// It returns whether the spell or ability resolved: what happens as a spell resolves, the exile of an Adventure (716.3d), doesn't happen otherwise.
func (r *Resolving) resolve(g instructionsFollowing, id model.ObjectID, ability objects.OnStack) bool {
	v := g.SightOf(id)
	if t := g.Triggering(id); t != nil && !t.If(g.SightOf(id).Cards()) {
		return false // 608.2a, 603.4
	}
	legal, division, resolves := r.legalTargets(g, id, ability, v)
	if !resolves {
		return false
	}
	effect := ability.Effect()
	if t := g.Triggering(id); t != nil {
		effect = t.Effect()
	}
	if effect != nil {
		res := g.Resolution(id)
		defer res.End()
		effect.Resolve(res, g.Cast(id).Modes, legal, division)
	}
	return true
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// and division, what each of those receives of what is divided among them, nil if nothing is: the share of an illegal target goes to no other (608.2b).
// resolves is false if it has targets and none is.
func (*Resolving) legalTargets(g targetsRechecking, id model.ObjectID, ability objects.OnStack, v Sight) (legal [][]model.Target, division [][]int, resolves bool) {
	cast := g.Cast(id)
	instances := ability.Announcement(g.Triggering(id)).TargetInstances(cast.Modes)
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

// notAsAdventure covers a spell that isn't cast as its Adventure: a card exiled on an adventure can't be cast as the Adventure again (716.3d).
func notAsAdventure(_ model.View, c model.Casting) bool { return c.Spell.Form != model.FormAdventure }
