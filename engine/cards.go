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

	// abilities are the abilities its values give it (113.1a): those of [model.CopiableValues].Abilities, in the order printed.
	// A basic land's intrinsic mana ability counts (305.6).
	abilities []held
	// keywords are the keyword abilities it has an instance of (702.1): those of [model.CopiableValues].Keywords, and those its abilities are ([keywordsOf]),
	// which [model.CopiableValues].Keywords never holds ([model.Keyword.Listed]).
	keywords model.KeywordSet
	// watchesItself reports whether one of its static abilities has a replacement effect that watches for its own object's events ([model.Replacement].This), of any type:
	// what an event of an object that wasn't on the battlefield before the event reads its characteristics for (614.12), its zone change ([Game.replacements])
	// or the counters it enters with ([replacementsOf]).
	watchesItself bool
	// additional is [model.CopiableValues.AdditionalCost] as the engine pays it (118.8), the spell's: its caster pays with its mana cost as part of its total cost (601.2f-h).
	additional Cost // the engine's own Cost, which the embedded AdditionalCost (a model.Cost) is read into
	// layeredIn are the zones in which one of its static abilities applies in a layer (113.6, 613.1): an object whose face has none in its zone, while no permanent has one
	// that reaches that zone ([summary].layered), has its characteristics computed alone ([Game.characteristicsIn]).
	layeredIn model.ZoneSet
	// layeredReach are the zones of the objects its static abilities that apply in a layer on the battlefield may affect ([staticEffect].reaches), the battlefield included,
	// or every zone if one of them grants a static ability, which may affect any: which the [summary] counts.
	layeredReach model.ZoneSet
	// controls reports whether one of its static abilities changes the controller of a permanent on the battlefield (613.1b), which the [summary] counts.
	controls bool
	// grantsTriggers are the kinds of events the triggered abilities its static abilities that function on the battlefield grant can trigger on, which the [summary] counts.
	grantsTriggers model.EventKinds
	// becomes are what each of its alternative costs makes the spell cast for it become ([model.AlternativeCost.Becomes]), in the order of [model.CopiableValues].AlternativeCosts;
	// nil for one that makes it nothing. Each is the same effect in every table of the layers.
	becomes []*parts
}

// entry is a card of a [Catalog] or of the engine: its front face, the same for every copy of it (109.3), and the forms it may be cast in besides itself.
type entry struct {
	face

	// forms are the forms it may have besides its own characteristics (601.3e, 712.6), and layout is the kind of card it is, which says whether it may be cast as itself too,
	// which a split card may not (709.3).
	forms  []formFace
	layout model.Layout
}

// faces returns the faces the card may have up, its own and those of its forms.
func (e *entry) faces() []*face {
	faces := []*face{&e.face}
	for i := range e.forms {
		faces = append(faces, e.forms[i].face)
	}
	return faces
}

// form returns the face the card has in the form; ok is false for [model.FormNormal], the card's own, and a form it has none of.
func (e *entry) form(form model.Form) (f formFace, ok bool) {
	for _, f := range e.forms {
		if f.form == form {
			return f, true
		}
	}
	return formFace{}, false
}

// formFace is a form a card may have besides its own characteristics, with the face it has in it: a half of a split card (709.3), alternative
// characteristics it may be cast with (601.3e, 716.2, 719.2), which the spell and the permanent it becomes then have (709.3b, 716.3b, 719.3b),
// or the back face of a double-faced card (712.1), which it has up (712.6), cast or not.
type formFace struct {
	form model.Form
	face *face
}
