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
	// Player is the targeted player, if no object is targeted. Of a permanent that is a target for each opponent ([TargetInstance.ForEachOpponent]),
	// it is the opponent it is the target for, who must still control it as the spell or ability resolves (608.2b).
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
	// TargetKindPlayer is "target player", a player still in the game (102.1, 800.4), whom the spec's Player says: "target opponent".
	TargetKindPlayer
	// TargetKindAbility is "target [activated or triggered ability]": an ability on the stack (113.1c).
	TargetKindAbility
	// TargetKindCard is "target [card] in [a zone]": a card matching the spec's filter in the spec's zone, a graveyard or exile.
	TargetKindCard
)

// TargetSpec describes a "target [something]" (115.1).
type TargetSpec struct {
	Kind TargetKind
	// Filter is what a target that is an object must be, such as a creature: "target creature".
	Filter ObjectFilter
	// Zone is the zone a target that is a card is in.
	Zone Zone
	// Player is who a target that is a player must be: "target opponent" is [AnOpponent]. The zero value is any player.
	Player PlayerFilter
}

// TargetInstance is one instance of the word "target" in a text (115.1, 115.3): what its targets can be, any of the specs, how many are chosen (601.2c),
// and what is divided among them, if something is (601.2d).
type TargetInstance struct {
	AnyOf []TargetSpec
	// ForEachOpponent reports whether each target is that of a different opponent (601.2c): a card that opponent owns, "from that player's graveyard" (400.3),
	// or a permanent "that player controls", whose target holds that player ([Target.Player]).
	ForEachOpponent bool
	least, most     count
	amount          *count // what is divided among them; nil if nothing is
	ifGiftPromised  bool   // [IfGiftPromised]
	other           bool   // [Other]
}

// OneTarget is one instance of the word "target" with one target, of the spec.
func OneTarget(s TargetSpec) TargetInstance {
	return TargetInstance{AnyOf: []TargetSpec{s}, least: count{fixed: 1}, most: count{fixed: 1}}
}

// Number returns at least and at most how many targets are chosen, as the view sees it as they are (601.2c): it doesn't change from then on.
// What is divided among them may allow fewer ([TargetInstance.Divided]).
func (t TargetInstance) Number(v View) (least, most int) { return t.least.in(v), t.most.in(v) }

// Divided returns the amount divided among the targets, as the view sees it as they are chosen (601.2d), 0 rather than a negative number (107.1b);
// ok is false if nothing is divided among them.
func (t TargetInstance) Divided(v View) (amount int, ok bool) {
	if t.amount == nil {
		return 0, false
	}
	return t.amount.in(v), true
}

// Share is what one target receives of what is divided among the targets (601.2d).
type Share[R any] struct {
	To     R
	Amount int
}

// Targets is one instance of the word "target" for an effect that is given what each of its targets is to it, an object ID or a player say.
type Targets[R any] struct {
	instance TargetInstance
	read     func(Target) R
}

// of returns what the targets are to the effect.
func (t Targets[R]) of(targets []Target) []R {
	all := make([]R, len(targets))
	for i := range targets {
		all[i] = t.read(targets[i])
	}
	return all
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

// TargetAPlayer is "target player".
func TargetAPlayer() Targets[PlayerID] { return targetThePlayer(TargetSpec{Kind: TargetKindPlayer}) }

// TargetOpponent is "target opponent".
func TargetOpponent() Targets[PlayerID] {
	return targetThePlayer(TargetSpec{Kind: TargetKindPlayer, Player: AnOpponent()})
}

// TargetOpponentWhoseTurnItIs is "target opponent whose turn it is".
func TargetOpponentWhoseTurnItIs() Targets[PlayerID] {
	return targetThePlayer(TargetSpec{Kind: TargetKindPlayer, Player: playerFilterActiveOpponent})
}

// Or is "target [spell] or [permanent]": one instance of the word "target", of either.
func Or(a, b Targets[ObjectID]) Targets[ObjectID] {
	if a.instance.ForEachOpponent || b.instance.ForEachOpponent {
		return Targets[ObjectID]{} // a target for each opponent of one of the two only, which the check of the effect rejects
	}
	a.instance.AnyOf = slices.Concat(a.instance.AnyOf, b.instance.AnyOf)
	return a
}

// PlayerOr is "target player or [permanent]", one instance of the word "target", which is a [Recipient] to the effect.
func PlayerOr(p Targets[PlayerID], o Targets[ObjectID]) Targets[Recipient] {
	if o.instance.ForEachOpponent {
		return Targets[Recipient]{} // as with [Or]
	}
	return Targets[Recipient]{
		instance: TargetInstance{AnyOf: slices.Concat(p.instance.AnyOf, o.instance.AnyOf), least: count{fixed: 1}, most: count{fixed: 1}},
		read: func(t Target) Recipient {
			if t.Object == 0 {
				return RecipientPlayer(t.Player)
			}
			return RecipientObject(t.Object)
		},
	}
}

// AsRecipient is "target [permanent]" for an effect that deals it damage, which takes it as a [Recipient] (120.1).
func AsRecipient(t Targets[ObjectID]) Targets[Recipient] {
	return Targets[Recipient]{instance: t.instance, read: func(x Target) Recipient { return RecipientObject(t.read(x)) }}
}

// UpTo is "up to [a number of] target [something]" (115.6).
func UpTo[R any, N Number](n N, t Targets[R]) Targets[R] { return several(count{}, countOf(n), t) }

// Exactly is "[a number of] target [something]": "X target creatures" is Exactly(View.X, ...).
func Exactly[R any, N Number](n N, t Targets[R]) Targets[R] {
	return several(countOf(n), countOf(n), t)
}

// OneOrTwo is "one or two target [something]" (601.2c).
func OneOrTwo[R any](t Targets[R]) Targets[R] { return several(countOf(1), countOf(2), t) }

// AndUpToOther is "[target something] and up to [a number of] other target [something]": one instance of the word "target",
// as the targets are all different (601.2c).
func AndUpToOther[R any](others func(v View) int, t Targets[R]) Targets[R] {
	return several(countOf(1), countOf(func(v View) int { return 1 + others(v) }), t)
}

// UpToOneForEachOpponent is "for each opponent, ... up to one target [card] from that player's [zone]", or "up to one target [permanent] that player controls":
// one instance of the word "target", whose targets are each that of a different opponent.
func UpToOneForEachOpponent[R any](t Targets[R]) Targets[R] {
	t = several(count{}, countOf(func(v View) int { return len(v.Opponents()) }), t)
	t.instance.ForEachOpponent = true
	return t
}

// Other returns the targets of an instance of the word "target" that are other than those of the instances before it, "up to two other targets":
// the same object or player can't be chosen for both, as it otherwise can (601.2c). Only optional targets may be said so, as others could leave no legal choice.
func Other[R any](t Targets[R]) Targets[R] {
	t.instance.other = true
	return t
}

// Other reports whether its targets are other than those of the instances before it ([Other]).
func (t TargetInstance) Other() bool { return t.other }

func several[R any](least, most count, t Targets[R]) Targets[R] {
	if !t.instance.least.isFixed(1) || !t.instance.most.isFixed(1) {
		return Targets[R]{} // a number of a number of targets, which the check of the effect rejects
	}
	t.instance.least, t.instance.most = least, most
	return t
}

func targetAnObject(s TargetSpec) Targets[ObjectID] {
	return Targets[ObjectID]{instance: OneTarget(s), read: func(t Target) ObjectID { return t.Object }}
}

func targetThePlayer(s TargetSpec) Targets[PlayerID] {
	return Targets[PlayerID]{instance: OneTarget(s), read: func(t Target) PlayerID { return t.Player }}
}

// check returns why it isn't an instance of the word "target", if it isn't.
func (t TargetInstance) check() error {
	if len(t.AnyOf) == 0 {
		return errors.New("nothing that can be targeted") // 115.1
	}
	if t.least.isLess(count{}) || t.most.isLess(count{}) {
		return fmt.Errorf("%d to %d targets", t.least.fixed, t.most.fixed) // 107.1b; there may be 0, as X may be
	}
	// A number of targets that the amount divided may not reach would leave no legal choice (601.2d), which no printed card needs.
	if t.amount != nil && !t.least.isFixed(0) && (t.amount.of != nil || t.least.of != nil || t.amount.isLess(t.least)) {
		return errors.New("an amount divided that may be less than the number of targets")
	}
	if t.other && (!t.least.isFixed(0) || t.ForEachOpponent) {
		// Required "other" targets would need the earlier choices to leave some (601.2c), which the engine doesn't see to yet; no card says them of each opponent.
		return errors.New("other targets that are required, or for each opponent")
	}
	for _, s := range t.AnyOf {
		if t.ForEachOpponent && (s.Kind != TargetKindCard && s.Kind != TargetKindPermanent || s.Kind != t.AnyOf[0].Kind) {
			return errors.New("a target for each opponent that isn't one of cards or one of permanents") // the opponent of the others isn't told apart
		}
		switch s.Kind {
		case TargetKindPermanent, TargetKindSpell, TargetKindAbility:
		case TargetKindPlayer:
			if !s.Filter.IsZero() {
				return errors.New("a target player with a filter of objects") // the player is said by Player
			}
		case TargetKindCard:
			if s.Zone != ZoneGraveyard && s.Zone != ZoneExile {
				return fmt.Errorf("a target card in zone %d", s.Zone) // the others have no cards all players can see to target, or hold spells and permanents
			}
		default:
			return errors.New("no kind of target")
		}
		if s.Kind != TargetKindPlayer && s.Player != APlayer() {
			return errors.New("a target that isn't a player, of whom the spec says") // 115.1; only a target player is said by Player
		}
	}
	return nil
}

// AnyTarget is "any target": a creature, a player, a planeswalker or a battle (115.4).
func AnyTarget() Targets[Recipient] {
	return PlayerOr(TargetAPlayer(), TargetPermanent(ObjectFilter{Types: NewTypeSet(CardTypeCreature, CardTypePlaneswalker, CardTypeBattle)}))
}
