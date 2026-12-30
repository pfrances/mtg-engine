package model

import (
	"cmp"
	"errors"
	"fmt"
	"iter"
	"slices"
)

// A choice of which of its card's characteristics a spell has, made as it is proposed (709.3, 712.8b, 716.3, 719.3), is a form the card may be cast in.
// Only the form is evaluated to see whether the card can be cast (601.3e), and the spell, and the permanent it becomes, have it.

// Form is which of its card's sets of characteristics a spell or permanent has (601.3e), identified by its place on the card, never by a printed name.
// The rules have no one word for these: they are its normal characteristics (716.2, 719.2), a half (709.3), both halves fused (709.4d), the alternative
// characteristics of an Adventure or a prototype (716.2, 719.2), or the back face (712.6). The zero value is the normal ones, which every object has unless
// something gives it another.
// The order of declaration is the order a player is offered forms in (Casting.chooseForm, in engine/internal/casting): reordering it changes seeded games.
type Form int

const (
	// FormNormal is its normal characteristics: its front face up (712.8), a split card's two halves combined (709.4), which is never cast (709.3).
	FormNormal     Form = iota
	FormLeftHalf        // a split card's left half (709.3)
	FormRightHalf       // a split card's right half (709.3)
	FormFused           // a fused split spell, both halves combined, cast from the hand (702.102a, 709.4d)
	FormAdventure       // the alternative characteristics of an Adventure (716.2, 716.3)
	FormPrototyped      // the alternative characteristics of a prototype, cast prototyped (719.2, 719.3, 702.160a)
	FormBackFace        // the back face of a double-faced card, up (712.6b, 712.6d-e, 712.8a-b)
)

// formLast is the last form: [otherForms] walks up to it.
const formLast = FormBackFace

// otherForms returns every form but the normal one, from the first to the last.
func otherForms() iter.Seq[Form] {
	return func(yield func(Form) bool) {
		for f := FormNormal + 1; f <= formLast; f++ {
			if !yield(f) {
				return
			}
		}
	}
}

// String returns the form as the rules word it.
func (f Form) String() string {
	switch f {
	case FormNormal:
		return "normal"
	case FormLeftHalf:
		return "left half"
	case FormRightHalf:
		return "right half"
	case FormFused:
		return "fused"
	case FormAdventure:
		return "Adventure"
	case FormPrototyped:
		return "prototyped"
	case FormBackFace:
		return "back face"
	}
	return fmt.Sprintf("Form(%d)", f)
}

// spellForm reports whether the form's characteristics are an instant's or a sorcery's, and the subtype they must have, if any. It is the one place the engine says it:
// [Form.fits] is what [Adventurer] and [Split] check of the values they are given, and [Form.sampleTypes] is what the catalog samples the form as.
// The halves are spells because [Split] makes them so: Rooms, whose halves are permanents (709.5), aren't modelled, and when they are (#117) the halves widen with Split.
func (f Form) spellForm() (spell bool, subtype string) {
	switch f {
	case FormAdventure:
		return true, SubtypeAdventure // 205.3k, 716.3b
	case FormLeftHalf, FormRightHalf, FormFused:
		return true, ""
	case FormNormal, FormPrototyped, FormBackFace:
	}
	return false, ""
}

// fits reports whether the values are what the form's characteristics must be ([Form.spellForm]).
func (f Form) fits(v CopiableValues) bool {
	spell, subtype := f.spellForm()
	return (!spell || v.isSpell) && (subtype == "" || v.Subtypes.Has(subtype))
}

// CastForm is a set of characteristics a card has besides its normal ones: a half of a split card, both halves fused (709.3, 702.102),
// an Adventure (716.3), prototyped (719.3), the back face of a double-faced card (712.8).
type CastForm struct {
	Form Form
	// Values are the characteristics the spell has, and the permanent it becomes (709.3b, 716.3b, 719.3b, 712.6).
	Values CopiableValues
}

// Forms returns the forms the card may have besides its own characteristics.
func (c *OracleCard) Forms() []CastForm { return slices.Clone(c.forms) }

// Adventurer returns the adventurer card (716.1): the card, and the Adventure, an instant or sorcery with the subtype Adventure,
// which it may be cast as (716.3).
func Adventurer(card, adventure *OracleCard) *OracleCard {
	a := adventure.faces[0]
	c := &OracleCard{faces: slices.Concat(card.faces, adventure.faces), forms: []CastForm{{Form: FormAdventure, Values: a}}, layout: LayoutAdventurer, err: cmp.Or(card.err, adventure.err), missing: slices.Concat(card.missing, adventure.missing)}
	if !FormAdventure.fits(a) {
		c.err = errors.New("an Adventure that isn't an instant or sorcery Adventure") // 205.3k, 716.3b
	}
	return c
}

// SubtypeAdventure is the spell type of the alternative characteristics of an adventurer card (716.2a).
const SubtypeAdventure = "Adventure"

// Split returns the split card with the two halves (709.1), each an instant or sorcery, and with fuse if fuse is true (702.102).
// Everywhere but on the stack, it has the two halves' characteristics combined (709.4); it is cast as one half (709.3), or fused, from the hand (702.102a).
func Split(left, right *OracleCard, fuse bool) *OracleCard {
	l, r := left.faces[0], right.faces[0]
	var both CopiableValues
	both.Name = l.Name + " // " + r.Name // a name for each half (709.4a), which the catalog knows the card by
	both.ManaCost = l.ManaCost.Plus(r.ManaCost)
	both.Supertypes, both.Types = l.Supertypes|r.Supertypes, l.Types|r.Types
	both.Subtypes = ListOf(slices.Concat(l.Subtypes.elems, r.Subtypes.elems)...)
	both.Keywords = l.Keywords | r.Keywords
	both.isSpell = true
	if ls, ok := l.Spell(); ok {
		if rs, ok := r.Spell(); ok {
			both.Abilities = []Ability{SpellAbility{Effect: Fuse(ls, rs)}}
		}
	}
	c := &OracleCard{faces: []CopiableValues{both, l, r}, layout: LayoutSplit, forms: []CastForm{{Form: FormLeftHalf, Values: l}, {Form: FormRightHalf, Values: r}}, err: cmp.Or(left.err, right.err), missing: slices.Concat(left.missing, right.missing)}
	if fuse {
		c.forms = append(c.forms, CastForm{Form: FormFused, Values: both})
	}
	if !FormLeftHalf.fits(l) || !FormRightHalf.fits(r) {
		c.err = errors.New("a split card with a half that isn't an instant or sorcery")
	}
	return c
}

// ModalDoubleFaced returns the modal double-faced card (712.3) with the two faces. Off the battlefield and the stack it has only the front face's characteristics (712.6a),
// which are the card's own; the back face is [FormBackFace] (712.8b), which the player chooses to cast it as (712.8c), or to play it as, if it is a land (712.9, 305.9).
// On the stack and the battlefield it has only the characteristics of the face that's up (712.6e), which the form gives, until it leaves them (400.7).
// A face that is a land is a form that can't be cast, as the engine lists the forms (305.9); a front face that is a land can't be cast as the card itself either.
func ModalDoubleFaced(front, back *OracleCard) *OracleCard {
	b := back.faces[0]
	return &OracleCard{faces: []CopiableValues{front.faces[0], b}, forms: []CastForm{{Form: FormBackFace, Values: b}}, layout: LayoutModalDoubleFaced, err: cmp.Or(front.err, back.err), missing: slices.Concat(front.missing, back.missing)}
}

// NonmodalDoubleFaced returns the nonmodal double-faced card (712.2) with the two faces. Off the battlefield and the stack it has only the front face's characteristics (712.6a),
// which are the card's own. It is cast with its front face up (712.8), and with its back face up only "transformed" (712.8a): the back face is a form named by the face,
// [FormBackFace], which only a permission that casts the card transformed reaches. Spell or permanent, it then has only the back face's characteristics,
// but its front face's mana value (712.6b, 712.6d, 202.3b).
func NonmodalDoubleFaced(front, back *OracleCard) *OracleCard {
	b := back.faces[0]
	return &OracleCard{faces: []CopiableValues{front.faces[0], b}, forms: []CastForm{{Form: FormBackFace, Values: b}}, layout: LayoutNonmodalDoubleFaced, err: cmp.Or(front.err, back.err), missing: slices.Concat(front.missing, back.missing)}
}

// Disturb returns "Disturb [cost]" (702.146a): "You may cast this card transformed from your graveyard by paying [cost] rather than its mana cost",
// a permission of the front face of a nonmodal double-faced card. The spell, back face up, becomes a permanent with that face up (702.146b, 712.10).
func Disturb(cost Cost) CastPermission {
	return CastPermission{From: ZoneGraveyard, Spells: AnySpell, Instead: alternative(AlternativeCostKindDisturb, cost), Transformed: true}
}

// Prototype returns the prototype card (719.1): the card, which may be cast prototyped, with that mana cost, power and toughness,
// and the colors of that mana cost, its other characteristics the same (719.3b, 719.5).
func Prototype(card *OracleCard, cost ManaCost, power, toughness int) *OracleCard {
	v := card.faces[0]
	v.ManaCost, v.Power, v.Toughness = cost, power, toughness
	return &OracleCard{faces: card.faces, forms: []CastForm{{Form: FormPrototyped, Values: v}}, layout: LayoutPrototype, err: card.err, missing: card.missing}
}

// Fuse returns the effect of a fused split spell: the left half's instructions, then the right half's (702.102d), with the targets of both, in order.
// Neither may be modal.
func Fuse(left, right Effect) Effect {
	if err := cmp.Or(left.err, right.err); err != nil {
		return Effect{err: err}
	}
	if left.announcement.Modal || right.announcement.Modal || len(left.resolve) != 1 || len(right.resolve) != 1 {
		return Effect{err: errors.New("a fused effect with a half that is modal or does nothing")}
	}
	if left.once != nil || right.once != nil {
		return Effect{err: errors.New("a fused effect with a half done once each turn, which no spell is")} // 603.2h
	}
	n := len(left.announcement.Modes[0].Targets)
	targets := slices.Concat(left.announcement.Modes[0].Targets, right.announcement.Modes[0].Targets)
	e := newEffect(func(ctx Ctx, legal [][]Target, division [][]int) {
		var shares, others [][]int
		if division != nil {
			shares, others = division[:n], division[n:]
		}
		left.resolve[0](ctx, legal[:n], shares)
		right.resolve[0](ctx, legal[n:], others)
	}, targets...)
	e.reflexive = slices.Concat(left.reflexive, right.reflexive)
	return e
}
