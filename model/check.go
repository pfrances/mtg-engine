package model

import (
	"errors"
	"fmt"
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
	if err := v.Abilities.check(); err != nil {
		return err
	}
	_, hasSpell := v.Spell()
	if isSpell := v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery); isSpell != hasSpell || isSpell == v.Types.IsPermanent() {
		return errors.New("the card types don't fit: an instant or sorcery can't be a permanent, and any other card is one") // 110.4, 308.1
	}
	if v.Types.Has(CardTypeInstant) && v.Types.Has(CardTypeSorcery) {
		return errors.New("both an instant and a sorcery")
	}
	if v.Types&^allTypes != 0 || v.Supertypes&^allSupertypes != 0 {
		return errors.New("a card type or supertype that isn't one")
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
	for _, n := range append(c.ManaCost.Symbols[:], c.ManaCost.Generic, c.ManaCost.X) {
		if n < 0 {
			return errors.New("a negative number in the mana cost") // 107.1b
		}
	}
	return nil
}

// check returns why one of the abilities isn't one a card has (113.3), if one isn't.
func (a Abilities) check() error {
	spells := 0
	for i, b := range a.list {
		if err := checkAbility(b); err != nil {
			return fmt.Errorf("ability %d: %w", i, err)
		}
		if b.Category() == AbilityCategorySpell {
			spells++
		}
	}
	if spells > 1 {
		return errors.New("several spell abilities")
	}
	return nil
}

func checkAbility(a Ability) error {
	switch a := a.(type) {
	case SpellAbility:
		return a.check()
	case TriggeredAbility:
		return a.check()
	case StaticAbility:
		return a.check()
	case ActivatedAbility:
		if a.effect == nil {
			return errors.New("an activated ability without an effect") // 113.3b
		}
		return checkTargets(a.targets)
	case ManaAbility:
		return nil
	case Keyword:
		if a < KeywordInfect || a >= KeywordToxic {
			return fmt.Errorf("keyword %d, which isn't an ability", int(a))
		}
		return nil
	case Toxic:
		if a < 0 {
			return errors.New("a negative number in toxic") // 107.1b
		}
		return nil
	default:
		return fmt.Errorf("a %T, which isn't an ability of one of the four categories", a) // 113.3
	}
}

func (a SpellAbility) check() error {
	if a.instructions == nil {
		return errors.New("a spell ability without instructions") // 113.3a
	}
	return checkTargets(a.targets)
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
