package model

import (
	"errors"
	"slices"
)

// StaticAbility is a static ability (113.3d, 604.1), which generates a continuous effect as long as its source has it and is where it functions (604.2, 611.3b).
// [Continuously] builds it; its zero value, which changes nothing, isn't one.
type StaticAbility struct {
	affected ObjectFilter
	changes  []Change
	asLongAs func(View) bool
	zones    ZoneSet
	err      error // why it isn't a static ability, if it isn't
}

// Continuously returns the static ability whose effect makes the changes to the permanents that match, at any given moment (611.3a): "[permanents] get +1/+1 and have haste".
// Which permanents match is worked out once, in the first layer one of the changes applies in, and the others apply to the same ones (613.6).
// The filter reads the permanents as the layers applied before leave them, and those applied in the same layer by effects with earlier timestamps (613.7).
func Continuously(affected ObjectFilter, changes ...Change) StaticAbility {
	return StaticAbility{affected: affected, changes: slices.Clone(changes), err: CheckChanges(changes...)}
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
	if a.err == nil {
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

// Holds reports whether the condition it applies as long as holds; true without one.
func (a StaticAbility) Holds(v View) bool { return a.asLongAs == nil || a.asLongAs(v) }

// Zones returns the zones it functions in; the empty set is where abilities usually do (113.6).
func (a StaticAbility) Zones() ZoneSet { return a.zones }

func (a StaticAbility) check() error {
	if a.err != nil {
		return a.err
	}
	return CheckChanges(a.changes...)
}

// Reads reports whether what it affects, or what its effect does, can depend on what the changes of the layer make (613.8a): its filter says which characteristics it reads,
// and a function, such as [ObjectFilter.Where], can read any.
func (a StaticAbility) Reads(l Layer) bool {
	f := &a.affected
	if f.Where != nil || a.asLongAs != nil {
		return true
	}
	switch l {
	case LayerType:
		return f.Types|f.ExcludedTypes != 0 || f.Supertypes|f.ExcludedSupertypes != 0 || f.Subtypes.Len()+f.ExcludedSubtypes.Len() > 0
	case LayerAbility:
		return f.Keywords|f.ExcludedKeywords != 0
	case LayerControl:
		return f.Controller != ControllerAny
	case LayerPTDefining, LayerPTSetting, LayerPTModify, LayerPTSwitch:
		return slices.ContainsFunc(a.changes, func(c Change) bool {
			pt, ok := c.(PTModified)
			return ok && pt.ForEach != nil
		})
	case LayerCopy, LayerText, LayerColor, LayerRules:
		return false // none of the characteristics a filter has
	}
	return false
}
