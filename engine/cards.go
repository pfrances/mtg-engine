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

	// abilities are the abilities its values give it (113.1), in the order a mana ability, the activated abilities, the triggered abilities, then the spell ability.
	// A basic land's intrinsic mana ability counts (305.6).
	abilities []Ability
	// additional is [model.CopiableValues.AdditionalCost] as the engine pays it (118.8), the spell's: its caster pays with its mana cost as part of its total cost (601.2f-h).
	additional Cost // the engine's own Cost, which the embedded AdditionalCost (a model.Cost) is read into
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
func (c *face) inLayers() bool { return len(c.Statics.Layered) > 0 || len(c.SelfGrants) > 0 }

// inColorIdentity reports whether the color is in the card's color identity: the colors of the mana symbols in its mana cost and the colors of its color indicator (903.4).
// TODO(#18): the mana symbols in its rules text, its characteristic-defining abilities and its back face count too.
func (c *face) inColorIdentity(color Color) bool {
	return c.ColorIndicator.Has(color) || c.ManaCost.Colors().Has(color) // 105.2c: colorless mana has no color; a Phyrexian mana symbol has its color (107.4f)
}

// Ability is an ability a card has (113.1).
type Ability struct {
	Mana model.ManaAbility // the "{T}: Add ..." mana ability (605.1a) the ability is; the zero value if it isn't a mana ability
	// Activated reports whether the ability is an activated ability (113.3b, 602.1), one with a cost and an effect, written "[Cost]: [Effect.]".
	// It is false for a "{T}: Add ..." mana ability whose cost Mana describes, though it is an activated ability too (605.1a).
	Activated bool
	// Cost is the activation cost of the activated ability the ability is (602.1a), which may be {0}, its zero value; the zero value if it isn't an activated ability.
	Cost Cost
	// SorcerySpeed reports whether the activated ability reads "Activate only as a sorcery" (602.5d).
	SorcerySpeed bool
	// Targets describe what an ability the engine makes targets, such as an Aura spell's enchant ability (303.4a): one spec for each instance of the word "target", in order (115.1).
	Targets []TargetSpec

	// triggered is the triggered ability of a card the ability is; nil if it is none.
	triggered *model.TriggeredAbility
	// zones are the zones the triggered ability of a card functions in (113.6).
	zones model.ZoneSet
	// effect is what the spell ability, or the activated ability, of a card does; nil if the ability isn't one. It stands instead of Targets.
	effect *model.Effect
}

// announcement returns what is chosen of the ability as it is put on the stack (601.2b-c, 603.3c-d), the triggering being the time it triggered, if it is a triggered ability of a card.
func (a *Ability) announcement(t *model.Triggering) model.Announcement {
	switch {
	case t != nil:
		return t.Effect().Announcement()
	case a.effect != nil:
		return a.effect.Announcement()
	}
	targets := make([]model.TargetInstance, len(a.Targets))
	for i := range a.Targets {
		targets[i] = model.OneTarget(a.Targets[i])
	}
	return model.NotModal(targets...)
}

// triggersIn returns the zones the ability functions in as a triggered ability (113.6), and the kinds of events it can trigger on; none if it isn't one.
func (a *Ability) triggersIn() (model.ZoneSet, model.EventKinds) {
	if a.triggered == nil {
		return 0, 0
	}
	return a.zones, a.triggered.Kinds()
}
