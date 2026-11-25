package model

import (
	"errors"
	"fmt"
	"slices"
)

// StaticAbility is a static ability (113.3d, 604.1), which generates a continuous effect as long as its source has it and is where it functions (604.2, 611.3b).
// [Continuously] builds one whose effect modifies characteristics, and [Restrict] one whose effect modifies the rules of the game (613.11); its zero value, which does nothing, isn't one.
type StaticAbility struct {
	affected  ObjectFilter
	changes   []Change
	restricts RestrictionSet
	asLongAs  func(View) bool
	zones     ZoneSet
	err       error // why it isn't a static ability, if it isn't
}

// Continuously returns the static ability whose effect makes the changes to the permanents that match, and to them only, not to what is in other zones (109.2), at any given moment (611.3a): "[permanents] get +1/+1 and have haste".
// Which permanents match is worked out once, in the first layer one of the changes applies in, and the others apply to the same ones, or to none if none did (613.6).
// The filter reads the permanents as the layers applied before leave them, and those applied in the same layer by effects with earlier timestamps (613.7).
func Continuously(affected ObjectFilter, changes ...Change) StaticAbility {
	return StaticAbility{affected: affected, changes: slices.Clone(changes), err: CheckChanges(changes...)}
}

// Restrict returns the static ability whose effect restricts the permanents that match (509.1b, 613.11): "[permanents] can't block". It applies after all the effects that modify characteristics.
func Restrict(affected ObjectFilter, restrictions ...Restriction) StaticAbility {
	return StaticAbility{affected: affected, restricts: NewRestrictionSet(restrictions...), err: CheckRestrictions(restrictions...)}
}

// AsLongAs returns the ability applying only as long as the condition holds, which it reads as the filter reads the permanents.
func (a StaticAbility) AsLongAs(holds func(View) bool) StaticAbility {
	switch {
	case a.err != nil:
	case holds == nil:
		a.err = errors.New("\"as long as\" without a condition")
	case a.asLongAs != nil:
		a.err = errors.New("two \"as long as\" conditions")
	}
	a.asLongAs = holds
	return a
}

// FunctioningIn returns the ability functioning in the zones its text states (113.6b) rather than on the battlefield.
func (a StaticAbility) FunctioningIn(zones ...Zone) StaticAbility {
	switch {
	case a.err != nil:
	case a.zones != 0:
		a.err = errors.New("a static ability with its zones stated twice")
	default:
		a.err = checkZones(zones)
	}
	a.zones = NewZoneSet(zones...)
	return a
}

func (a StaticAbility) Category() AbilityCategory { return AbilityCategoryStatic }

// Affected returns what the permanents it affects are.
func (a StaticAbility) Affected() ObjectFilter { return a.affected }

// Changes returns what its effect does to them.
func (a StaticAbility) Changes() []Change { return slices.Clone(a.changes) }

// Restrictions returns how its effect restricts them.
func (a StaticAbility) Restrictions() RestrictionSet { return a.restricts }

// Holds reports whether the condition it applies as long as holds; true without one.
func (a StaticAbility) Holds(v View) bool { return a.asLongAs == nil || a.asLongAs(v) }

// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a StaticAbility) Zones() ZoneSet { return a.zones }

func (a StaticAbility) check() error {
	switch {
	case a.err != nil:
		return a.err
	case a.affected.This && a.zones != 0 && !a.zones.Has(ZoneBattlefield):
		return errors.New("a static ability that affects itself, as a permanent, and functions only where it isn't one")
	}
	if err := a.affected.checkOfPermanents(); err != nil || a.restricts != 0 {
		return err
	}
	for i, c := range a.changes {
		if changesNothing(c) { // a resolution can work out a number that is 0
			return fmt.Errorf("change %d: changes nothing", i)
		}
	}
	return CheckChanges(a.changes...)
}
