package model

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
)

// Check returns why the card isn't one the rules know, if it isn't; the zero value isn't one. A catalog checks each of its cards once, as it is built,
// so that a game trusts them.
func (c *OracleCard) Check() error {
	if c == nil || len(c.faces) == 0 {
		return errors.New("a card without a face")
	}
	for i := range c.faces {
		if err := c.faces[i].check(); err != nil {
			return fmt.Errorf("card %q: %w", c.faces[i].Name, err)
		}
	}
	return nil
}

func (v *CopiableValues) check() error {
	if err := v.Characteristics.check(); err != nil {
		return err
	}
	if v.isSpell {
		if err := v.spell.check(); err != nil {
			return err
		}
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); isSpell != v.isSpell || isSpell == v.Types.IsPermanent() {
		return errors.New("the card types don't fit: an instant or sorcery can't be a permanent, and any other card is one") // 110.4, 308.1
	}
	for i, a := range v.Triggered {
		if a == nil {
			return fmt.Errorf("triggered ability %d: none", i)
		}
		if err := a.check(); err != nil {
			return fmt.Errorf("triggered ability %d: %w", i, err)
		}
	}
	return nil
}

func (c *Characteristics) check() error {
	if c.Name == "" {
		return errors.New("no name") // 201.1
	}
	for s := range c.Subtypes.All() {
		if s == "" {
			return errors.New("an empty subtype")
		}
	}
	for _, n := range append(c.ManaCost.Symbols[:], c.ManaCost.Generic, c.ManaCost.X, c.Toxic) {
		if n < 0 {
			return errors.New("a negative number in the mana cost or the toxic value") // 107.1b
		}
	}
	return nil
}

func (a SpellAbility) check() error {
	if a.instructions == nil {
		return errors.New("a spell ability without instructions") // 113.3a
	}
	return checkTargets(a.targets)
}

func (a Triggered[T]) check() error {
	if a.condition == nil {
		return errors.New("no trigger condition") // 603.1
	}
	if a.effect == nil {
		return errors.New("no effect") // 603.1
	}
	if t := reflect.TypeFor[T](); !isImmutable(t, false) {
		return fmt.Errorf("its trigger condition determines a %v, which could change while the ability is on the stack", t)
	}
	return checkTargets(a.targets)
}

func checkTargets(specs []TargetSpec) error {
	kinds := []TargetKind{TargetKindPermanent, TargetKindSpell, TargetKindPlayer}
	for i, s := range specs {
		if !slices.Contains(kinds, s.Kind) {
			return fmt.Errorf("target %d: no kind of target", i) // 115.1
		}
	}
	return nil
}

// isImmutable reports whether nothing can change a value of the type through a copy of it: it holds no reference, but to an event or in a [List].
// Within reports whether the type is that of an unexported field of this package, which nothing outside changes.
func isImmutable(t reflect.Type, within bool) bool {
	// The other kinds are plain values, which a copy shares nothing with.
	//exhaustive:ignore
	switch t.Kind() {
	case reflect.Pointer, reflect.UnsafePointer, reflect.Map, reflect.Chan, reflect.Func:
		return false
	case reflect.Interface:
		return t == reflect.TypeFor[Event]()
	case reflect.Slice:
		return within && isImmutable(t.Elem(), false)
	case reflect.Array:
		return isImmutable(t.Elem(), false)
	case reflect.Struct:
		ours := t.PkgPath() == reflect.TypeFor[Event]().PkgPath()
		for f := range t.Fields() {
			if !isImmutable(f.Type, ours && !f.IsExported()) {
				return false
			}
		}
		return true
	default:
		return true
	}
}
