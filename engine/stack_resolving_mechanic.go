package engine

import (
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/objects"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/model"
)

// The object on top of the stack resolves once every player passes in succession (405.5, 608.1): a spell or ability follows its instructions (608.2),
// a permanent spell becomes a permanent (608.3), and each is countered on resolution if all its targets are now illegal (608.2b).
// The mechanic keeps whether one is resolving, and asks the game for each thing that is another's, through the interfaces below.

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
	IsLegalTarget(instance model.TargetInstance, t model.Target, v *view, spell model.ObjectID) bool
}

// instructionsFollowing is what having a spell or ability follow its instructions asks (608.2a-c).
type instructionsFollowing interface {
	targetsRechecking
	ViewOf(id model.ObjectID) *view
	Resolution(id model.ObjectID) *resolution
}

// permanentSpellMoving is what putting a permanent spell onto the battlefield asks (608.3a, 400.7).
type permanentSpellMoving interface {
	State(id model.ObjectID) layers.ObjectState
	Cast(id model.ObjectID) objects.CastRecord
	Move(m objects.ZoneChange) model.LeftZone
}

// auraSpellResolving is what resolving an Aura spell asks (608.3b-c, 702.103e).
type auraSpellResolving interface {
	permanentSpellMoving
	targetsRechecking
	Characteristics(id model.ObjectID) layers.Characteristics
	ViewOf(id model.ObjectID) *view
	Bestowed(id model.ObjectID) bool
}

// counteringChecking is what telling whether a spell or ability can be countered asks (701.6a, 113.6g, 101.2).
type counteringChecking interface {
	Zone(id model.ObjectID) model.Zone
	Characteristics(id model.ObjectID) layers.Characteristics
	IsAbility(id model.ObjectID) bool
	View(source model.ObjectID, you model.PlayerID) model.View
	RulesEffects() []rules.Effect
	Lazy(id model.ObjectID) rules.LazyObject
}

// resolvingFingerprinting is what writing whether a spell or ability is resolving in the fingerprint asks.
type resolvingFingerprinting interface {
	Flag(v bool)
}

// stackResolving is the resolution of the spells and abilities on the stack (608), which keeps whether one is resolving.
type stackResolving struct {
	// resolving reports whether a spell or ability is resolving.
	resolving bool
}

// fingerprint writes whether a spell or ability is resolving.
func (r *stackResolving) fingerprint(w resolvingFingerprinting) { w.Flag(r.resolving) }

// resolveTop resolves the object on top of the stack (405.5, 608.1), then the active player receives priority (117.3b).
func (r *stackResolving) resolveTop(g interface {
	stackObjectReading
	instructionsFollowing
	auraSpellResolving
	RemoveObject(id model.ObjectID)
	CreateDelayed(source model.ObjectID, controller model.PlayerID, a model.TriggeredAbility)
	CreateEffect(source model.ObjectID, you model.PlayerID, until model.Duration, c model.Continuous)
	DropUnstartedEffects()
	AfterResolving()
}) {
	stack := g.Stack()
	top := stack[len(stack)-1]
	ability := g.Ability(top)
	if ability == nil {
		ability = targetingIn(g.Characteristics(top))
	}
	r.resolving = true
	switch {
	case g.IsAbility(top):
		r.resolve(g, top, ability)
		g.RemoveObject(top) // 608.2n: an ability ceases to exist
	case layers.IsAura(g.Characteristics(top)):
		r.resolveAura(g, top) // 608.3b-c
	case g.Characteristics(top).Types.IsPermanent():
		permanent := g.Move(r.asPermanent(g, top)).Became // 608.3a
		if g.Cast(permanent).AlternativeCost == model.AlternativeCostKindWarp {
			g.CreateDelayed(permanent, g.Controller(permanent), warpExile(permanent)) // 702.185a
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
func (r *stackResolving) resolve(g instructionsFollowing, id model.ObjectID, ability objects.OnStack) bool {
	v := g.ViewOf(id)
	if t := g.Triggering(id); t != nil && !t.If(g.ViewOf(id)) {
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
		defer res.end()
		effect.Resolve(res, g.Cast(id).Modes, legal, division)
	}
	return true
}

// resolveAura resolves the Aura spell (608.3b-c): with its target still legal (608.2b), it becomes a permanent attached to it (attaching.Attach), bestowed if the spell was,
// as it enters the battlefield, so that what triggers on it entering sees it so. Otherwise it doesn't resolve and is put into its owner's graveyard;
// but a bestowed spell ceases to be bestowed, and resolves as the creature spell it is then, unattached (702.103e).
func (r *stackResolving) resolveAura(g auraSpellResolving, id model.ObjectID) {
	if _, _, legal := r.legalTargets(g, id, targetingIn(g.Characteristics(id)), g.ViewOf(id)); !legal {
		if g.Bestowed(id) {
			m := r.asPermanent(g, id)
			m.Enters.Becomes = nil // 702.103e: it ceases to be bestowed, and resolves as a creature spell
			g.Move(m)
			return
		}
		g.Move(objects.ZoneChange{ID: id, Enters: layers.ObjectState{Zone: model.ZoneGraveyard}})
		return
	}
	m := r.asPermanent(g, id)
	m.AttachTo = g.Cast(id).Targets[0][0].Object
	g.Move(m)
}

// legalTargets returns the targets of the spell or ability on the stack that are still legal, for each instance of the word "target", as it begins to resolve (608.2b);
// and division, what each of those receives of what is divided among them, nil if nothing is: the share of an illegal target goes to no other (608.2b).
// resolves is false if it has targets and none is.
func (*stackResolving) legalTargets(g targetsRechecking, id model.ObjectID, ability objects.OnStack, v *view) (legal [][]model.Target, division [][]int, resolves bool) {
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

// asPermanent returns the move of the permanent spell resolving onto the battlefield (608.3a): it enters in the state it has on the stack, under its
// controller's control, in the form it was cast in (719.3b) and still what its cast made it (400.7a), with the costs paid to cast it (400.7d), the life paid for its Phyrexian mana symbols included.
// The rest of its cast isn't the permanent's: its X is 0 (107.3m), and it has no modes, targets, or replacement effects of the permission it was cast through.
func (*stackResolving) asPermanent(g permanentSpellMoving, id model.ObjectID) objects.ZoneChange {
	st, cast := g.State(id), g.Cast(id)
	st.Zone = model.ZoneBattlefield
	return objects.ZoneChange{ID: id, Enters: st, Cast: objects.CastRecord{AlternativeCost: cast.AlternativeCost, Paid: cast.Paid, LifeSymbols: cast.LifeSymbols}}
}

// canBeCountered reports whether the object is a spell or ability (701.6a) that can be countered: it doesn't have "This spell can't be countered" (113.6g),
// and, for a spell, no rule in force has it in its scope, Destiny Spinner's "Creature and enchantment spells you control can't be countered" (101.2: the "can't" wins).
// Such a rule is about spells (701.6a), which an ability on the stack isn't, whatever its scope's filter matches, so it reads the rules in force only for a spell without the restriction.
func (*stackResolving) canBeCountered(g counteringChecking, id model.ObjectID) bool {
	if g.Zone(id) != model.ZoneStack || g.Characteristics(id).Restrictions.Has(model.RestrictionCantBeCountered) {
		return false
	}
	if g.IsAbility(id) {
		return true
	}
	cant := rules.Of[model.CantBeCountered](g, g.RulesEffects())
	obj := g.Lazy(id)
	for i := range cant {
		if r := &cant[i]; obj.CoveredBy(r.View, r.Scope) {
			return false
		}
	}
	return true
}
