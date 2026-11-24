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
		if err := checkSpell(v.spell); err != nil {
			return err
		}
	}
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); isSpell != v.isSpell || isSpell == v.Types.IsPermanent() {
		return errors.New("the card types don't fit: an instant or sorcery can't be a permanent, and any other card is one") // 110.4, 308.1
	}
	if v.Types.Has(CardTypeInstant) && v.Types.Has(CardTypeSorcery) {
		return errors.New("both an instant and a sorcery")
	}
	if v.Types&^allTypes != 0 || v.Supertypes&^allSupertypes != 0 {
		return errors.New("a card type or supertype that isn't one")
	}
	for i := range v.Triggered {
		if err := v.Triggered[i].check(); err != nil {
			return fmt.Errorf("triggered ability %d: %w", i, err)
		}
	}
	return nil
}

func (c *Characteristics) check() error {
	if c.Name == "" {
		return errors.New("no name") // 201.1
	}
	for s := range c.Subtypes.All {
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

func checkSpell(a SpellAbility) error {
	if a == nil {
		return errors.New("no spell ability") // 113.3a
	}
	if err := checkParts(a, reflect.TypeFor[SpellAbility]()); err != nil {
		return err
	}
	return checkTargets(a.Targets())
}

func (a TriggeredAbility) check() error {
	if a.err != nil {
		return a.err
	}
	if a.triggers == nil {
		return errors.New("none")
	}
	return checkTargets(a.targets)
}

// checkParts returns why the value doesn't describe an ability with the parts, the methods of the interface, if it doesn't: what the compiler can't refuse.
func checkParts(a any, parts reflect.Type) error {
	t := reflect.TypeOf(a)
	switch {
	case t == nil:
		return errors.New("a nil ability")
	case t.Kind() != reflect.Struct:
		return fmt.Errorf("%s: not a struct: an ability is a type that embeds its common parts", t)
	}
	for m := range t.Methods() {
		if _, ok := parts.MethodByName(m.Name); !ok {
			return fmt.Errorf("%s: method %s is no part of an ability", t, m.Name)
		}
	}
	return checkEmbedded(t)
}

// checkEmbedded returns why the types the struct embeds don't each have parts of their own, if they don't: where two have the same one, Go takes the shallower, silently.
func checkEmbedded(t reflect.Type) error {
	from := map[string]reflect.Type{}
	for f := range t.Fields() {
		if !f.Anonymous || f.Type.Kind() != reflect.Struct {
			continue
		}
		for m := range f.Type.Methods() {
			if other, ok := from[m.Name]; ok {
				return fmt.Errorf("%s: %s of both %s and %s", t, m.Name, other, f.Type)
			}
			from[m.Name] = f.Type
		}
		if err := checkEmbedded(f.Type); err != nil {
			return err
		}
	}
	return nil
}

// checkZones returns why an ability can't function in the zones (113.6), if it can't.
func checkZones(zones []Zone) error {
	if len(zones) == 0 {
		return errors.New("an ability that functions in no zone")
	}
	for _, z := range zones {
		if z < ZoneLibrary || z > ZoneCommand {
			return fmt.Errorf("an ability that functions in zone %d, which isn't one", z)
		}
	}
	return nil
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
