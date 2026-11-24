package engine

import (
	"errors"
	"fmt"
	"slices"

	"mtg-engine/model"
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
	if err := checkCharacteristics(&v.Characteristics); err != nil {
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
	if v.Types.Has(CardTypeInstant) && v.Types.Has(CardTypeSorcery) {
		return errors.New("both an instant and a sorcery")
	}
	if v.Types&^model.AllTypes != 0 || v.Supertypes&^model.AllSupertypes != 0 {
		return errors.New("a card type or supertype that isn't one")
	}
	for i := range v.Triggered {
		if err := v.Triggered[i].check(); err != nil {
			return fmt.Errorf("triggered ability %d: %w", i, err)
		}
	}
	return nil
}

func checkCharacteristics(c *model.Characteristics) error {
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
func checkZones(zones []model.Zone) error {
	if len(zones) == 0 {
		return errors.New("an ability that functions in no zone")
	}
	for _, z := range zones {
		if z < model.ZoneLibrary || z > model.ZoneCommand {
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
