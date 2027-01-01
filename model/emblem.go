package model

import (
	"errors"
	"fmt"
	"slices"
)

// Emblem is what an effect gives a player an emblem with (114.1): its abilities, which function in the command zone (114.4, 113.6p). An emblem has no characteristics
// but those abilities (114.3), so it is no [OracleCard]. [NewEmblem] builds it; its zero value, without an ability, isn't one.
type Emblem struct {
	text      string
	abilities []Ability
}

// NewEmblem returns the emblem with the abilities, whose text, what the effect that creates it quotes (114.2), they are paragraphs of.
func NewEmblem(text string, abilities ...Ability) Emblem {
	abilities = slices.Clone(abilities)
	for i, a := range abilities {
		if t, ok := a.(TriggeredAbility); ok {
			abilities[i] = t.printedIn(text)
		}
	}
	return Emblem{text: text, abilities: abilities}
}

// Values returns the copiable values of the emblem: its text and abilities alone (114.3). The slice is the emblem's, not to be modified.
func (e Emblem) Values() CopiableValues {
	return CopiableValues{Oracle: e.text, Abilities: e.abilities}
}

// Check returns why the emblem isn't one the engine can play, if it isn't.
func (e Emblem) Check() error {
	if len(e.abilities) == 0 {
		return errors.New("an emblem without an ability") // 114.1
	}
	paragraph := 0
	for i, a := range e.abilities {
		if t, ok := a.(TriggeredAbility); ok {
			if err := t.checkParagraph(e.text, paragraph); err != nil {
				return fmt.Errorf("an emblem's ability %d: %v", i, err)
			}
			paragraph = t.paragraph
		}
		if err := checkEmblemAbility(a); err != nil {
			return fmt.Errorf("an emblem's ability %d: %v", i, err)
		}
	}
	return nil
}

// checkEmblemAbility returns why an emblem can't have the ability, if it can't.
func checkEmblemAbility(a Ability) error {
	switch a := a.(type) {
	case TriggeredAbility:
		if a.stated != 0 {
			return errors.New("an ability that states its zones, while an emblem's function in the command zone") // 114.4
		}
		return a.check()
	case Static:
		if a.Zones != 0 || a.CharacteristicDefining {
			return errors.New("a static ability that states its zones or defines a characteristic, while an emblem's functions in the command zone and it has none") // 114.3, 114.4
		}
		if err := a.Effect.checkStatic(); err != nil {
			return err
		}
		if err := a.checkCondition(); err != nil {
			return err
		}
		return a.checkCasting()
	case ActivatedAbility:
		if a.Loyalty || a.Zones() != 0 || a.Cost.actsOnItsPermanent() {
			return errors.New("an activated ability whose cost or keyword only a permanent or a card can use, while an emblem is neither") // 114.5
		}
		return checkAbility(a, NewZoneSet(ZoneCommand))
	case ManaAbility, TriggeredManaAbility, SpellAbility, ParameterizedKeyword, nil:
	}
	return fmt.Errorf("an ability of type %T, which the engine plays on no emblem", a)
}
