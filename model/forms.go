package model

import (
	"cmp"
	"errors"
	"slices"
)

// PROTOTYPE (explore/cast-faces): a choice that changes what the spell is, made as it is proposed (601.2b), is a form the card may be cast in.
// Only the form is evaluated to see whether the card can be cast (601.3e), and the spell, and the permanent it becomes, have it.

// Form names the characteristics a spell or permanent has when they aren't its card's own (601.3e, 712.6): the alternative characteristics it was cast
// with, a half of a split card or [FormFused] (709.3), its Adventure (716.3), [FormPrototype] (719.3), or the face of a double-faced card it has up (712.6),
// by its name; "" for the card itself, its front face.
type Form string

const (
	// FormFused names the form of a split card with fuse cast with both halves (702.102a).
	FormFused Form = "fused"
	// FormPrototype names the form of a prototype card cast prototyped (719.3).
	FormPrototype Form = "prototype"
)

// FormKind is what alternative characteristics a form is (601.3e), which says when the card may be cast with them.
type FormKind int

const (
	FormKindHalf      FormKind = iota + 1 // a half of a split card (709.3)
	FormKindFused                         // both halves of a split card with fuse, cast so from the hand only (702.102a)
	FormKindAdventure                     // the Adventure of an adventurer card (716.3)
	FormKindPrototype                     // a prototype card prototyped (719.3)
	// FormKindModalBack is the back face of a modal double-faced card, which it may be cast or played with up (712.8b, 712.9),
	// and which a permanent turns over to when it transforms (701.27a).
	FormKindModalBack
	// FormKindTransformedBack is the back face of a nonmodal double-faced card, cast with it up only "transformed" (712.8a), which a permanent turns over to (701.27a).
	FormKindTransformedBack
)

// Back reports whether the form is the back face of a double-faced card, modal or not (712.1), which a permanent turns over to when it transforms (701.27a).
func (k FormKind) Back() bool { return k == FormKindModalBack || k == FormKindTransformedBack }

// CastForm is a form a card may have besides its own characteristics: a half of a split card, both halves fused (709.3, 702.102),
// an Adventure (716.3), prototyped (719.3), the back face of a double-faced card (712.8).
type CastForm struct {
	// Name is what the player names to cast the card so: the half's or the Adventure's name, [FormFused], [FormPrototype], the back face's name.
	Name Form
	// Values are the characteristics the spell has, and the permanent it becomes (709.3b, 716.3b, 719.3b, 712.6).
	Values CopiableValues
	Kind   FormKind
}

// Forms returns the forms the card may have besides its own characteristics.
func (c *OracleCard) Forms() []CastForm { return slices.Clone(c.forms) }

// CastAsItself reports whether the card may be cast with its own characteristics: a split card is cast as one half or both (709.3, 702.102a).
func (c *OracleCard) CastAsItself() bool { return !c.split }

// Adventurer returns the adventurer card (716.1): the card, and the Adventure, an instant or sorcery with the subtype Adventure,
// which it may be cast as (716.3).
func Adventurer(card, adventure *OracleCard) *OracleCard {
	a := adventure.faces[0]
	c := &OracleCard{faces: slices.Concat(card.faces, adventure.faces), forms: []CastForm{{Name: Form(a.Name), Values: a, Kind: FormKindAdventure}}}
	if !a.Subtypes.Has(SubtypeAdventure) || !a.isSpell {
		c.err = errors.New("an Adventure that isn't an instant or sorcery Adventure") // 716.2a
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
	c := &OracleCard{faces: []CopiableValues{both, l, r}, split: true, forms: []CastForm{{Name: Form(l.Name), Values: l, Kind: FormKindHalf}, {Name: Form(r.Name), Values: r, Kind: FormKindHalf}}}
	if fuse {
		c.forms = append(c.forms, CastForm{Name: FormFused, Values: both, Kind: FormKindFused})
	}
	if !l.isSpell || !r.isSpell {
		c.err = errors.New("a split card with a half that isn't an instant or sorcery")
	}
	return c
}

// ModalDFC returns the modal double-faced card (712.3) with the two faces. Off the battlefield and the stack it has only the front face's characteristics (712.6a),
// which are the card's own; the back face is a form named by the face (712.8b), which the player chooses to cast it as (712.8c), or to play it as, if it is a land (712.9, 305.9).
// On the stack and the battlefield it has only the characteristics of the face that's up (712.6e), which the form gives, until it leaves them (400.7).
// A face that is a land is a form that can't be cast, as the engine lists the forms (305.9); a front face that is a land can't be cast as the card itself either.
func ModalDFC(front, back *OracleCard) *OracleCard {
	b := back.faces[0]
	return &OracleCard{faces: []CopiableValues{front.faces[0], b}, forms: []CastForm{{Name: Form(b.Name), Values: b, Kind: FormKindModalBack}}, err: cmp.Or(front.err, back.err)}
}

// NonmodalDFC returns the nonmodal double-faced card (712.2) with the two faces. Off the battlefield and the stack it has only the front face's characteristics (712.6a),
// which are the card's own. It is cast with its front face up (712.8), and with its back face up only "transformed" (712.8a): the back face is a form named by the face,
// [FormKindTransformedBack], which only a permission that casts the card transformed reaches. Spell or permanent, it then has only the back face's characteristics,
// but its front face's mana value (712.6b, 712.6d, 202.3b).
func NonmodalDFC(front, back *OracleCard) *OracleCard {
	b := back.faces[0]
	return &OracleCard{faces: []CopiableValues{front.faces[0], b}, forms: []CastForm{{Name: Form(b.Name), Values: b, Kind: FormKindTransformedBack}}, err: cmp.Or(front.err, back.err)}
}

// DisturbCost names the alternative cost of disturb (702.146a).
const DisturbCost = "disturb"

// Disturb returns "Disturb [cost]" (702.146a): "You may cast this card transformed from your graveyard by paying [cost] rather than its mana cost",
// a permission of the front face of a nonmodal double-faced card. The spell, back face up, becomes a permanent with that face up (702.146b, 712.10).
func Disturb(cost Cost) CastPermission {
	return CastPermission{From: ZoneGraveyard, Spells: AnySpell, Instead: Alternative(DisturbCost, cost), Transformed: true}
}

// Prototype returns the prototype card (719.1): the card, which may be cast prototyped, with that mana cost, power and toughness,
// and the colors of that mana cost, its other characteristics the same (719.3b, 719.5).
func Prototype(card *OracleCard, cost ManaCost, power, toughness int) *OracleCard {
	v := card.faces[0]
	v.ManaCost, v.Power, v.Toughness = cost, power, toughness
	return &OracleCard{faces: card.faces, forms: []CastForm{{Name: FormPrototype, Values: v, Kind: FormKindPrototype}}, err: card.err}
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
	n := len(left.announcement.Modes[0].Targets)
	targets := slices.Concat(left.announcement.Modes[0].Targets, right.announcement.Modes[0].Targets)
	e := newEffect(func(ctx Ctx, legal [][]Target) {
		left.resolve[0](ctx, legal[:n])
		right.resolve[0](ctx, legal[n:])
	}, targets...)
	e.reflexive = slices.Concat(left.reflexive, right.reflexive)
	return e
}
