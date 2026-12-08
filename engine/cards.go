package engine

import (
	"errors"

	"mtg-engine/model"
)

// ErrUnknownCard is returned when a card the game's catalog doesn't hold enters the game, so whose characteristics it doesn't know (109.3).
var ErrUnknownCard = errors.New("card not in the catalog")

// face is a face of a card as the engine plays it: the copiable values printed on it (707.2), read as they are, and what the engine makes of them once, as the catalog is built.
// Nothing modifies a face afterward: every copy of the card shares it.
type face struct {
	model.CopiableValues

	// abilities are the abilities its values give it (113.1a): those of the fields that held them before [model.CopiableValues].Abilities did, in the order a mana ability,
	// the activated abilities, the triggered abilities, the spell ability, then the static abilities; those of Abilities, in the order printed; then a grant to itself
	// and its own replacement effects. A basic land's intrinsic mana ability counts (305.6).
	// TODO(#108): only Abilities, in the order printed, once the cards are written with it.
	abilities []held
	// additional is [model.CopiableValues.AdditionalCost] as the engine pays it (118.8), the spell's: its caster pays with its mana cost as part of its total cost (601.2f-h).
	additional Cost // the engine's own Cost, which the embedded AdditionalCost (a model.Cost) is read into
	// layered are its static abilities that modify characteristics, which apply on the battlefield, and granted its grants to itself ([model.SelfGrant]),
	// which apply on the stack too (113.6e): entries of abilities, which the layers read here.
	// TODO(#121): the layers read the abilities of each object, in the zones they function in.
	layered, granted []layeredStatic
	// becomes are what each of its alternative costs makes the spell cast for it become ([model.AlternativeCost].Becomes), in the order of [model.CopiableValues].AlternativeCosts;
	// nil for one that makes it nothing. Each is the same effect in every table of the layers.
	becomes []*parts
}

// layeredStatic is a static ability of a face that modifies characteristics: its entry of the face's abilities, by its key, and what it does.
type layeredStatic struct {
	key abilityKey
	s   *staticDef
}

// entry is a card of a [Catalog] or of the engine: its front face, the same for every copy of it (109.3), and the forms it may be cast in besides itself.
type entry struct {
	face

	// forms are the forms it may have besides its own characteristics (601.3e, 712.6), and castAsItself reports whether it may be cast as itself too,
	// which a split card may not (709.3).
	forms        []formFace
	castAsItself bool
}

// faces returns the faces the card may have up, its own and those of its forms.
func (e *entry) faces() []*face {
	faces := []*face{&e.face}
	for i := range e.forms {
		faces = append(faces, e.forms[i].face)
	}
	return faces
}

// form returns the form of that name the card may have; ok is false for "", the card itself, and a name it has none of.
func (e *entry) form(name model.Form) (f formFace, ok bool) {
	for _, f := range e.forms {
		if f.name == name {
			return f, true
		}
	}
	return formFace{}, false
}

// backFace returns the back face of the double-faced card (712.1), the form a permanent turns over to when it transforms (701.27a); ok is false for another card.
func (e *entry) backFace() (f formFace, ok bool) {
	for _, f := range e.forms {
		if f.kind.Back() {
			return f, true
		}
	}
	return formFace{}, false
}

// formFace is a form a card may have besides its own characteristics, with the face it has in it: a half of a split card (709.3), alternative
// characteristics it may be cast with (601.3e, 716.2, 719.2), which the spell and the permanent it becomes then have (709.3b, 716.3b, 719.3b),
// or the back face of a double-faced card (712.1), which it has up (712.6), cast or not.
type formFace struct {
	name model.Form
	face *face
	kind model.FormKind
}

// inLayers reports whether the card has a static ability that applies in a layer (613.1), which a grant to itself is on the battlefield.
func (f *face) inLayers() bool { return len(f.layered) > 0 || len(f.granted) > 0 }
