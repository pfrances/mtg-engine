package model

import (
	"errors"
	"fmt"
)

// Change is one part of a continuous effect that modifies characteristics: what it does, in one layer, to each object the effect affects (613.6).
// A static ability ([Continuously]) and a resolving spell or ability ([Ctx.Affect]) say it the same way. The functions below build the changes, each named after its wording.
//
// What a change is worked out from, be it a number or whether an object is affected, it reads as the layers applied so far leave the objects (613.1):
// power and toughness are still those printed until layer 7 (613.1g), and an object doesn't have yet the abilities layer 6 adds.
//
//sumtype:decl
type Change interface {
	// Layer returns the layer the change applies in.
	Layer() Layer
	check() error
}

// TypesChange sets or adds card types and subtypes (613.1d).
type TypesChange struct {
	Types    TypeSet
	Subtypes List[string]
	// InAddition has the object keep its other card types and subtypes (205.1b).
	InAddition bool
}

// AbilitiesAdded adds abilities (613.1f).
type AbilitiesAdded struct{ Abilities Abilities }

// KeywordLost removes every instance of a keyword ability (113.10b, 613.1f).
type KeywordLost struct{ Keyword Keyword }

// AbilitiesLost removes every ability (613.1f), but those its own effect adds, as in "has [ability] and loses all other abilities".
type AbilitiesLost struct{}

// PTSet sets base power and toughness (613.4b).
type PTSet struct{ Power, Toughness int }

// PTModified adds to power and toughness (613.4c), as many times as ForEach says of the object, if it isn't nil.
type PTModified struct {
	Power, Toughness int
	ForEach          func(v View, it ObjectID) int

	err error // why it isn't a change, if it isn't
}

func (TypesChange) Layer() Layer    { return LayerType }
func (AbilitiesAdded) Layer() Layer { return LayerAbility }
func (KeywordLost) Layer() Layer    { return LayerAbility }
func (AbilitiesLost) Layer() Layer  { return LayerAbility }
func (PTSet) Layer() Layer          { return LayerPTSetting }
func (PTModified) Layer() Layer     { return LayerPTModify }

// Becomes is "becomes a [types]", losing its other card types and the subtypes that go with them (205.1a).
func Becomes(types TypeSet, subtypes ...string) Change {
	return TypesChange{Types: types, Subtypes: ListOf(subtypes...)}
}

// IsAlso is "is a [types] in addition to its other types" (205.1b).
func IsAlso(types TypeSet, subtypes ...string) Change {
	return TypesChange{Types: types, Subtypes: ListOf(subtypes...), InAddition: true}
}

// Has is "has [abilities]" or "gains [abilities]" (113.10).
func Has(abilities ...Ability) Change { return AbilitiesAdded{AbilitiesOf(abilities...)} }

// Loses is "loses [keyword]" (113.10b).
func Loses(k Keyword) Change { return KeywordLost{k} }

// LosesAllAbilities is "loses all abilities", or "all other abilities" in an effect that adds some.
func LosesAllAbilities() Change { return AbilitiesLost{} }

// HasBasePT is "has base power and toughness [power]/[toughness]" (613.4b).
func HasBasePT(power, toughness int) Change { return PTSet{power, toughness} }

// Gets is "gets +[power]/+[toughness]" (613.4c).
func Gets(power, toughness int) Change { return PTModified{Power: power, Toughness: toughness} }

// GetsForEach is "gets +[power]/+[toughness] for each [...]" (613.4c), the function counting what it is for each of. It keeps no state of its own and is deterministic.
// What it reads of objects it reads through the view, be it of the one affected, so that the engine knows what the effect depends on (613.8a).
func GetsForEach(power, toughness int, count func(v View, it ObjectID) int) Change {
	if count == nil {
		return PTModified{err: errors.New("a change for each of nothing")}
	}
	return PTModified{Power: power, Toughness: toughness, ForEach: count}
}

func (c TypesChange) check() error {
	if c.Types&^allTypes != 0 || (c.Types == 0 && !c.InAddition) || c.Subtypes.Has("") {
		return errors.New("a change of types to what isn't one")
	}
	if c.Types.Has(CardTypeInstant) || c.Types.Has(CardTypeSorcery) {
		return errors.New("a change of types to one no permanent has") // 110.4
	}
	return nil
}

func (c AbilitiesAdded) check() error {
	for i, a := range c.Abilities.list {
		if _, ok := a.(SpellAbility); ok {
			return fmt.Errorf("ability %d added: a spell ability, which only an instant or sorcery has", i) // 113.3a
		}
		if err := checkAbility(a); err != nil {
			return fmt.Errorf("ability %d added: %w", i, err)
		}
	}
	return nil
}

func (c KeywordLost) check() error {
	if c.Keyword < KeywordInfect || c.Keyword > KeywordToxic {
		return fmt.Errorf("keyword %d lost, which isn't one", int(c.Keyword))
	}
	return nil
}

func (AbilitiesLost) check() error { return nil }
func (PTSet) check() error         { return nil }
func (c PTModified) check() error  { return c.err }

// CheckChanges returns why the changes aren't what a continuous effect does, if they aren't: there is none, or one isn't a change.
func CheckChanges(changes ...Change) error {
	if len(changes) == 0 {
		return errors.New("a continuous effect that changes nothing")
	}
	for i, c := range changes {
		if c == nil {
			return fmt.Errorf("change %d: none", i)
		}
		if err := c.check(); err != nil {
			return fmt.Errorf("change %d: %w", i, err)
		}
		for _, other := range changes[:i] {
			if conflict(c, other) || conflict(other, c) {
				return fmt.Errorf("change %d: undoes another", i)
			}
		}
	}
	return nil
}

// conflict reports whether two changes of one effect can't both be meant: it sets power and toughness twice, or adds a keyword ability it removes.
func conflict(a, b Change) bool {
	switch a := a.(type) {
	case PTSet:
		_, ok := b.(PTSet)
		return ok
	case KeywordLost:
		added, ok := b.(AbilitiesAdded)
		return ok && added.Abilities.keywords.Has(a.Keyword) && a.Keyword != KeywordToxic // "toxic 2" can replace another toxic
	case TypesChange, AbilitiesAdded, AbilitiesLost, PTModified:
	}
	return false
}

// changesNothing reports whether the change leaves what it is made to as it is, whatever that is.
func changesNothing(c Change) bool {
	switch c := c.(type) {
	case TypesChange:
		return c.InAddition && c.Types == 0 && c.Subtypes.Len() == 0
	case AbilitiesAdded:
		return c.Abilities.Len() == 0
	case PTModified:
		return c.err == nil && c.Power == 0 && c.Toughness == 0
	case KeywordLost, AbilitiesLost, PTSet:
	}
	return false
}

// Duration is how long a continuous effect generated by a spell or ability resolving lasts (611.2a).
type Duration int

const (
	// DurationEndOfTurn is "until end of turn" (514.2).
	DurationEndOfTurn Duration = iota + 1
	// DurationEndOfGame is the duration of an effect that states none (611.2a).
	DurationEndOfGame
)
