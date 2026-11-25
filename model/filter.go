package model

import (
	"errors"
	"slices"
)

// ObjectFilter is what a text says of an object, as data: "another nontoken creature you control". Its zero value matches every object.
// It says nothing of where the object is, which the text says with "card", "spell" or neither (109.2): what it is a filter of does,
// be it a trigger event, a target, or the zone a choice is made among.
type ObjectFilter struct {
	// Types holds the card types an object must have at least one of, and ExcludedTypes those it must have none of: "nonland". The empty set allows any.
	Types, ExcludedTypes TypeSet
	// Supertypes holds the supertypes an object must have every one of, such as basic, and ExcludedSupertypes those it must have none of: "nonlegendary".
	Supertypes, ExcludedSupertypes SupertypeSet
	// Subtypes holds the subtypes an object must have at least one of, as "a Forest or Island card", and ExcludedSubtypes those it must have none of: "non-Human". The empty list allows any.
	Subtypes, ExcludedSubtypes List[string]
	// Keywords holds the keyword abilities an object must have every one of, "with flying", and ExcludedKeywords those it must have none of: "without flying".
	Keywords, ExcludedKeywords KeywordSet
	// Token is "token", and Nontoken "nontoken" (111.1).
	Token, Nontoken bool
	// This is the source itself (201.5), "this", and Another any other object: "another".
	This, Another bool
	// Controller is whom an object must be controlled by, relative to the controller of the spell or ability; the zero value allows anyone.
	Controller ControllerFilter
	// Where is what the rest of the filter can't say, which an object must fulfill too; nil for nothing. It keeps no state of its own and is deterministic.
	Where func(v View, o Object) bool
}

// These returns the filter of the objects: "that creature", "those creatures".
func These(ids ...ObjectID) ObjectFilter {
	ids = slices.Clone(ids)
	return ObjectFilter{Where: func(_ View, o Object) bool { return slices.Contains(ids, o.ID) }}
}

// IsZero reports whether the filter is the zero value, which matches every object.
func (f ObjectFilter) IsZero() bool {
	return f.Types == 0 && f.ExcludedTypes == 0 && f.Supertypes == 0 && f.ExcludedSupertypes == 0 && f.Subtypes.Len() == 0 && f.ExcludedSubtypes.Len() == 0 &&
		f.Keywords == 0 && f.ExcludedKeywords == 0 && !f.Token && !f.Nontoken && !f.This && !f.Another && f.Controller == ControllerAny && f.Where == nil
}

// checkOfPermanents returns why no permanent can match, for what can be told without running [ObjectFilter.Where].
func (f ObjectFilter) checkOfPermanents() error {
	switch {
	case f.This && f.Another, f.Token && f.Nontoken, f.Types != 0 && f.Types&^f.ExcludedTypes == 0, f.Supertypes&f.ExcludedSupertypes != 0, f.Keywords&f.ExcludedKeywords != 0:
		return errors.New("a filter of what is and isn't something")
	case f.Types != 0 && f.Types&^NewTypeSet(CardTypeInstant, CardTypeSorcery) == 0:
		return errors.New("a filter of permanents that are instants or sorceries") // 110.4
	}
	return nil
}

// Matches reports whether the object matches the filter, for the source and the player the view sees the game from. What isn't an object doesn't.
// It reads of the object only what the filter says something of, as an effect depends on others by what it reads (613.8a).
func (f ObjectFilter) Matches(v View, o Object) bool {
	switch {
	case o.Kind == 0,
		f.Types != 0 && o.Types()&f.Types == 0, f.ExcludedTypes != 0 && o.Types()&f.ExcludedTypes != 0,
		f.Supertypes != 0 && o.Supertypes()&f.Supertypes != f.Supertypes, f.ExcludedSupertypes != 0 && o.Supertypes()&f.ExcludedSupertypes != 0,
		f.Subtypes.Len() > 0 && !o.Subtypes().hasAny(f.Subtypes), f.ExcludedSubtypes.Len() > 0 && o.Subtypes().hasAny(f.ExcludedSubtypes),
		f.Keywords != 0 && o.Abilities().keywords&f.Keywords != f.Keywords, f.ExcludedKeywords != 0 && o.Abilities().keywords&f.ExcludedKeywords != 0,
		f.Token && !o.Token, f.Nontoken && o.Token,
		f.This && o.ID != v.Source(), f.Another && o.ID == v.Source(),
		f.Controller != ControllerAny && !f.Controller.Allows(o.Controller(), v.You()):
		return false
	default:
		return f.Where == nil || f.Where(v, o)
	}
}

// ControllerFilter restricts the player controlling an object, relative to the player the spell or ability's text calls "you" (109.5).
type ControllerFilter int

const (
	// ControllerAny allows any controller; it is the zero value, so a filter allows any controller unless it says otherwise.
	ControllerAny ControllerFilter = iota
	// ControllerYou is "you control".
	ControllerYou
	// ControllerOpponent is "an opponent controls", the same as "you don't control" in a game where every other player is an opponent (102.3).
	ControllerOpponent
)

// Allows reports whether the filter allows player p, for a spell or ability player you controls.
func (f ControllerFilter) Allows(p, you PlayerID) bool {
	switch f {
	case ControllerAny:
		return true
	case ControllerYou:
		return p == you
	case ControllerOpponent:
		return p != you
	default:
		return false
	}
}
