// Package rules is what a rule of the game in force is (613.11), as every mechanic that applies one reads it: who holds it, the objects it is about and what it says.
// It collects the continuous effects in force that affect the rules from the game's permanents, emblems, commanders and effects, and tells the rules of one kind among them.
// What several mechanics say alike is here too, as those can't import each other: the errors they return, how an error names an object and how much life a player can pay (119.4).
package rules

import (
	"errors"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ErrNoSuchPermanent is returned when an action names a permanent the player doesn't control: engine.ErrNoSuchPermanent, which combat, the paying of costs and activation alike return.
// Activation also returns it for any object the player neither controls nor, it having no controller, owns: a card in another player's hand (602.2).
var ErrNoSuchPermanent = errors.New("no such permanent or card of the player's")

// ErrNoPriority is returned when a player without priority acts (117.1): casts a spell, activates an ability, a mana ability included (605.3a), takes a special action (116.2)
// or passes (117.3d): engine.ErrNoPriority.
var ErrNoPriority = errors.New("player doesn't have priority")

// ErrCantActivate is returned when a player activates an ability, a mana ability included, that a rule in force prohibits (602.5, 605.3, 101.2): engine.ErrCantActivate.
var ErrCantActivate = errors.New("a rule in force prohibits activating the ability")

// ErrIllegalX is returned when a player announces a value for X that the cost can't have (107.1b, 107.3): engine.ErrIllegalX, which casting, activation and the payment of costs return.
var ErrIllegalX = errors.New("illegal value for X")

// ErrIllegalTimes is returned when a player announces a number of times to pay an optional cost that they can't (702.33c): engine.ErrIllegalTimes, which casting and activation return.
var ErrIllegalTimes = errors.New("illegal number of times to pay an optional cost")

// Origin is who holds a rule in force.
type Origin int

const (
	OriginRules       Origin = iota + 1 // the rules of the game: the hand (601.3), warp (702.185b), the command zone (903.8)
	OriginOwn                           // the card itself (113.6e-f)
	OriginStatic                        // a static ability of a permanent on the battlefield (611.3), of an emblem (114.4), or of a card in the command zone that says it functions there (113.6b)
	OriginKeyword                       // a keyword ability of a permanent on the battlefield, one instance of which counts (113.3d, 702.9c); its ref names the permanent only
	OriginEffect                        // a continuous effect a resolving spell or ability created (611.2)
	OriginInstruction                   // the instruction of a resolving spell or ability that has a player cast a card, for that one cast only (608.2g)
)

// Ref names a rule in force, of any kind: who holds it, and which of the rules of that kind its source has it is.
type Ref struct {
	Origin Origin
	Source model.ObjectID      // the card or the permanent it is on, or what created it; 0 for the rules
	Effect cardtext.EffectID   // the id of the continuous effect it is in
	Key    cardtext.AbilityKey // the static ability it is of, which its permanent or emblem has (113.2c): two of them that hold the same rule hold two
	Index  int                 // its place among the rules of its kind its source has, in the static ability for a permanent
	Form   model.Form          // for the card's own, the form it counts for: only the face cast counts (712.8c); the back face for one to cast it transformed (712.8d)
}

// OfOtherFace reports whether the rule is a card's own, of a face other than the form as the card is cast in (712.8c).
func (r Ref) OfOtherFace(form model.Form) bool { return r.Origin == OriginOwn && r.Form != form }

// Effect is a continuous effect in force that affects the rules of the game rather than objects (613.11): a resolution's (611.2), or one that a static ability in force
// of a permanent or an emblem generates (604.2, 611.3), granted or not (113.7), a keyword ability being one (113.3d). Its rules are read from its source, for its "you" (109.5), through a view that each question builds:
// none is kept, as a view kept past the question would tie a clone to this game (#127).
type Effect struct {
	Ref   Ref // who has it: the origin, the source, the effect or the static ability; casting adds the index and the form
	You   model.PlayerID
	Stamp layers.Stamp // its place in timestamp order (613.7), which orders the rules other than those of costs, which 601.2f orders (613.11)
	Mods  []model.ScopedRulesMod
}

// Rule is a modification of the rules in force (613.11) of one kind: who has it, the objects it is about (611.2c), and what it says, with the view its filters read:
// from its source, for its "you" (109.5). A rule is read within the call that collected it: its view would tie a clone of the game to this one if it were kept (#127).
// Ref.Index is its place among the rules of its kind its holder has, which only casting reads: the permission a spell was cast through is the same one later.
type Rule[T any] struct {
	Ref   Ref
	View  model.View
	Stamp layers.Stamp // its effect's place in timestamp order (613.7)
	Scope model.Scope
	Mod   T
}

// Plain returns the name of the rule as plain data: its ref without the key of its static ability, which holds the face a catalog compiled,
// and that ability by its id (113.2c), which a copy effect that gives it again changes (613.7a).
func (r *Rule[T]) Plain() (Ref, model.AbilityID) {
	ref := r.Ref
	ref.Key = cardtext.AbilityKey{}
	return ref, r.Ref.Key.ID(r.Stamp.GrantedAt())
}

// views is what reading the rules of one kind among the effects asks of the game.
type views interface {
	// View returns the game as the source sees it for the player.
	View(source model.ObjectID, you model.PlayerID) model.View
}

// Of returns the rules of the kind T among the effects, in their order: a question about several kinds lists the effects once ([EffectsInForce]) and reads each kind from them, where [InForce] lists them for one kind.
// The rules of an effect share its view. It allocates nothing when no rule of the kind is in force.
func Of[T model.RulesMod](g views, effects []Effect) []Rule[T] {
	var s []Rule[T]
	for i := range effects {
		e := &effects[i]
		var view model.View
		index := 0
		for _, r := range e.Mods {
			m, ok := r.Mod.(T)
			if !ok {
				continue
			}
			if view == nil {
				view = g.View(e.Ref.Source, e.You)
			}
			ref := e.Ref
			ref.Index, index = index, index+1
			s = append(s, Rule[T]{Ref: ref, View: view, Stamp: e.Stamp, Scope: r.Scope, Mod: m})
		}
	}
	return s
}
