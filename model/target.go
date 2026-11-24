package model

import (
	"errors"
	"fmt"
	"slices"
)

// Target is an object or a player a spell or ability targets (115.1).
type Target struct {
	// Object is the targeted object; 0 for a targeted player: no object has ID 0.
	Object ObjectID
	// Player is the targeted player, if no object is targeted.
	Player PlayerID
}

// TargetObject returns the target that is the object.
func TargetObject(id ObjectID) Target { return Target{Object: id} }

// TargetPlayer returns the target that is the player.
func TargetPlayer(p PlayerID) Target { return Target{Player: p} }

// TargetKind is what a target is (115.1-2).
type TargetKind int

const (
	// TargetKindPermanent is "target [permanent]": a permanent on the battlefield matching the spec's filter, which a target is unless the text says otherwise (115.2).
	TargetKindPermanent TargetKind = iota + 1
	// TargetKindSpell is "target [spell]": a spell on the stack matching the spec's filter, which isn't an ability (113.1c).
	TargetKindSpell
	// TargetKindPlayer is "target player", a player still in the game (800.4a); its filter's controller restricts who, such as "target opponent".
	TargetKindPlayer
	// TargetKindAbility is "target [activated or triggered ability]": an ability on the stack (113.1c).
	TargetKindAbility
	// TargetKindCard is "target [card] in [a zone]": a card matching the spec's filter in the spec's zone, a graveyard or exile.
	TargetKindCard
)

// TargetSpec describes a "target [something]" (115.1).
type TargetSpec struct {
	Kind TargetKind
	// Filter is what the target must be, such as a creature: "target creature".
	Filter ObjectFilter
	// Zone is the zone a target that is a card is in.
	Zone Zone
	// Player is what a target that is a player must be too; nil for anyone.
	Player func(v View, p PlayerID) bool
}

// TargetInstance is one instance of the word "target" in a text (115.1, 115.3): what its targets can be, any of the specs, and how many are chosen (601.2c).
type TargetInstance struct {
	AnyOf       []TargetSpec
	Least, Most int
}

// Targets is one instance of the word "target" for an effect that is given what it designates: one object ID, one player, or a list.
type Targets[R any] struct {
	instance TargetInstance
	// read returns what the legal targets among those chosen are to the effect; ok is false if there is none and it needs one.
	read func(legal []Target) (r R, ok bool)
}

// TargetPermanent is "target [permanent]".
func TargetPermanent(f ObjectFilter) Targets[ObjectID] {
	return targetAnObject(TargetSpec{Kind: TargetKindPermanent, Filter: f})
}

// TargetSpell is "target [spell]".
func TargetSpell(f ObjectFilter) Targets[ObjectID] {
	return targetAnObject(TargetSpec{Kind: TargetKindSpell, Filter: f})
}

// TargetAbility is "target activated or triggered ability".
func TargetAbility(f ObjectFilter) Targets[ObjectID] {
	return targetAnObject(TargetSpec{Kind: TargetKindAbility, Filter: f})
}

// TargetCardIn is "target [card] in [a zone]": a graveyard or exile.
func TargetCardIn(z Zone, f ObjectFilter) Targets[ObjectID] {
	return targetAnObject(TargetSpec{Kind: TargetKindCard, Zone: z, Filter: f})
}

// TargetAPlayer is "target player", who fulfills the condition if it isn't nil.
func TargetAPlayer(condition func(v View, p PlayerID) bool) Targets[PlayerID] {
	return targetThePlayer(TargetSpec{Kind: TargetKindPlayer, Player: condition})
}

// TargetOpponent is "target opponent".
func TargetOpponent() Targets[PlayerID] {
	return targetThePlayer(TargetSpec{Kind: TargetKindPlayer, Filter: ObjectFilter{Controller: ControllerOpponent}})
}

// Or is "target [spell] or [permanent]": one instance of the word "target", of either.
func Or(a, b Targets[ObjectID]) Targets[ObjectID] {
	a.instance.AnyOf = slices.Concat(a.instance.AnyOf, b.instance.AnyOf)
	return a
}

// PlayerOr is "target player or [permanent]", one instance of the word "target", which is a [Recipient] to the effect.
func PlayerOr(p Targets[PlayerID], o Targets[ObjectID]) Targets[Recipient] {
	return Targets[Recipient]{
		instance: TargetInstance{AnyOf: slices.Concat(p.instance.AnyOf, o.instance.AnyOf), Least: 1, Most: 1},
		read: func(legal []Target) (Recipient, bool) {
			switch {
			case len(legal) == 0:
				return Recipient{}, false
			case legal[0].Object == 0:
				return RecipientPlayer(legal[0].Player), true
			default:
				return RecipientObject(legal[0].Object), true
			}
		},
	}
}

// UpTo is "up to [a number of] target [something]" (115.6): the effect is given the legal ones, which may be none.
func UpTo[R any](n int, t Targets[R]) Targets[[]R] { return several(0, n, t) }

// Exactly is "[a number of] target [something]": the effect is given the legal ones, which may be none.
func Exactly[R any](n int, t Targets[R]) Targets[[]R] { return several(n, n, t) }

func several[R any](least, most int, t Targets[R]) Targets[[]R] {
	if t.instance.Least != 1 || t.instance.Most != 1 {
		return Targets[[]R]{} // a number of a number of targets, which the check of the effect rejects
	}
	instance := t.instance
	instance.Least, instance.Most = least, most
	return Targets[[]R]{instance: instance, read: func(legal []Target) ([]R, bool) {
		var all []R
		for i := range legal {
			if r, ok := t.read(legal[i : i+1]); ok {
				all = append(all, r)
			}
		}
		return all, true
	}}
}

func targetAnObject(s TargetSpec) Targets[ObjectID] {
	return Targets[ObjectID]{instance: TargetInstance{AnyOf: []TargetSpec{s}, Least: 1, Most: 1}, read: func(legal []Target) (ObjectID, bool) {
		if len(legal) == 0 {
			return 0, false
		}
		return legal[0].Object, true
	}}
}

func targetThePlayer(s TargetSpec) Targets[PlayerID] {
	return Targets[PlayerID]{instance: TargetInstance{AnyOf: []TargetSpec{s}, Least: 1, Most: 1}, read: func(legal []Target) (PlayerID, bool) {
		if len(legal) == 0 {
			return 0, false
		}
		return legal[0].Player, true
	}}
}

// check returns why it isn't an instance of the word "target", if it isn't.
func (t TargetInstance) check() error {
	if len(t.AnyOf) == 0 {
		return errors.New("nothing that can be targeted") // 115.1
	}
	if t.Least < 0 || t.Most < max(t.Least, 1) {
		return fmt.Errorf("%d to %d targets", t.Least, t.Most) // 601.2c
	}
	for _, s := range t.AnyOf {
		switch s.Kind {
		case TargetKindPermanent, TargetKindSpell, TargetKindPlayer, TargetKindAbility:
		case TargetKindCard:
			if s.Zone != ZoneGraveyard && s.Zone != ZoneExile {
				return fmt.Errorf("a target card in zone %d", s.Zone) // the others have no cards all players can see to target, or hold spells and permanents
			}
		default:
			return errors.New("no kind of target")
		}
	}
	return nil
}
