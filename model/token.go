package model

import (
	"errors"
	"fmt"
	"reflect"
	"slices"
	"strings"
)

// Token is what the spell or ability that creates a token says it is (111.3): its characteristics, which are as good as those printed on a card.
// A token is no card (108.2b, 111.1), so it is no [OracleCard]: it has no mana cost, no way to be cast and no color identity. A token created by a card's
// name alone (111.11) or as a copy (707.2) has that object's characteristics, mana cost included, and is no Token. [NewToken] and [CreatureToken] build it,
// each method returns another, and its zero value is no token ([Token.IsZero]). Its colors are written, in its copiable values, where a printed color that no mana cost gives
// is kept, the color indicator (204). Only the Incubator token has a back face ([IncubatorToken]), and the methods change the front one.
//
// No constructor gives it yet a supertype (205.4), power and toughness unless it is a creature (208.3), a loyalty (306.5a) or an enchant ability (702.5a).
type Token struct {
	values CopiableValues
	back   *CopiableValues // nil for a token with one face
}

// NewToken returns the token of the types, colors and subtypes, 0 colors for a colorless one, named after its subtypes (111.4). One with no subtype takes
// [Token.Named]: its effect names it, and without a name [Token.Check] refuses it.
func NewToken(types TypeSet, colors Colors, subtypes ...string) Token {
	var name string
	if len(subtypes) > 0 {
		name = strings.Join(subtypes, " ") + " Token"
	}
	return Token{values: CopiableValues{Name: name, Types: types, Subtypes: ListOf(subtypes...), ColorIndicator: colors}}
}

// CreatureToken returns the creature token of that power and toughness, colors and creature types ([NewToken]).
func CreatureToken(power, toughness int, colors Colors, subtypes ...string) Token {
	t := NewToken(NewTypeSet(CardTypeCreature), colors, subtypes...)
	t.values.Power, t.values.Toughness = power, toughness
	return t
}

// Named returns the token with the name its effect gives it rather than its subtypes' (111.4).
func (t Token) Named(name string) Token {
	t.values.Name = name
	return t
}

// Also returns the token with the card types too: an artifact creature token.
func (t Token) Also(types ...CardType) Token {
	t.values.Types |= NewTypeSet(types...)
	return t
}

// With returns the token with the keywords too, those an object has or hasn't ([Keyword.Listed] tells the others, which [Token.WithAbilities] takes).
func (t Token) With(keywords ...Keyword) Token {
	t.values.Keywords |= NewKeywordSet(keywords...)
	return t
}

// WithAbilities returns the token with the abilities too, after those it has (111.10), and with their text, "" for one not written down, as new paragraphs
// of its Oracle text: an ability's paragraph counts in the whole text.
func (t Token) WithAbilities(text string, abilities ...Ability) Token {
	if text != "" && t.values.Oracle != "" {
		t.values.Oracle += "\n" + text
	} else if text != "" {
		t.values.Oracle = text
	}
	added := slices.Clone(abilities)
	printAbilities(t.values.Oracle, added)
	t.values.Abilities = slices.Concat(t.values.Abilities, added)
	return t
}

// IsZero reports whether it is the zero value, which is no token: nothing is said of either face, by a constructor or by a method.
func (t Token) IsZero() bool { return reflect.ValueOf(t).IsZero() }

// Values returns the copiable values of the token (111.3). Its slice is the token's, not to be modified.
func (t Token) Values() CopiableValues { return t.values }

// BackFace returns the copiable values of its back face (712.1), which the token can transform into; ok is false for one with a single face. Its slice is the token's,
// not to be modified.
func (t Token) BackFace() (back CopiableValues, ok bool) {
	if t.back == nil {
		return CopiableValues{}, false
	}
	return *t.back, true
}

// Check returns why the token isn't one the engine can play, if it isn't; the zero value isn't one. The game checks each token as an effect creates it or a start states it.
func (t Token) Check() error {
	if err := t.values.checkToken(); err != nil {
		return fmt.Errorf("token %q: %w", t.values.Name, err)
	}
	if back, ok := t.BackFace(); ok {
		if err := back.checkToken(); err != nil {
			return fmt.Errorf("token %q: %w", back.Name, err)
		}
	}
	return nil
}

// checkToken returns why no token can have the face, or the engine creates none with it, if so.
func (v *CopiableValues) checkToken() error {
	if err := checkCharacteristics(&v.Characteristics); err != nil {
		return err // without a name or a subtype it has no name (111.4, 201.1)
	}
	if v.Types&^allTypes != 0 {
		return errors.New("a card type that isn't one")
	}
	if !v.Types.IsPermanent() {
		return errors.New("no permanent type") // 110.4, 111.5
	}
	if v.Types.Has(CardTypeInstant) || v.Types.Has(CardTypeSorcery) {
		return errors.New("an instant or sorcery, which can't enter the battlefield") // 110.4, 111.5
	}
	if v.Subtypes.Has(SubtypeAura) {
		return errors.New("an Aura, which the engine creates no token of yet (#206)") // 303.4, 111.10j-r
	}
	return v.checkAbilities()
}
