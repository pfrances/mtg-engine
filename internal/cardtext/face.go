package cardtext

import (
	"slices"

	"mtg-engine/model"
)

// Face is a face of a card as the engine plays it: the copiable values printed on it (707.2), read as they are, and what the engine makes of them once, as the catalog is built.
// Nothing modifies a face afterward: every copy of the card shares it.
type Face struct {
	model.CopiableValues

	// Abilities are the abilities its values give it (113.1a): those of [model.CopiableValues].Abilities, in the order printed, as the engine plays them.
	// A basic land's intrinsic mana ability counts (305.6). It shadows the promoted [model.CopiableValues].Abilities, which reads through CopiableValues.
	Abilities []Ability
	// Keywords are the keyword abilities it has an instance of (702.1): those of [model.CopiableValues].Keywords, and those its abilities are ([KeywordsOf]),
	// which [model.CopiableValues].Keywords never holds ([model.Keyword.Listed]). It shadows the promoted [model.CopiableValues].Keywords, which reads through CopiableValues.
	Keywords model.KeywordSet
	// WatchesItself reports whether one of its static abilities has a replacement effect that watches for its own object's events ([model.Replacement].This), of any type:
	// what the zone change of an object that wasn't on the battlefield before the event reads its characteristics for (614.12).
	WatchesItself bool
	// LayeredIn are the zones in which one of its static abilities applies in a layer (113.6, 613.1): an object whose face has none in its zone, while no permanent, emblem or graveyard card has one
	// that reaches that zone, has its characteristics computed alone.
	LayeredIn model.ZoneSet
	// LayeredReach are the zones of the objects its static abilities that apply in a layer on the battlefield, in the command zone or, for other objects ([Face].ReachesFromGraveyard), in a graveyard may affect, the battlefield included,
	// and those the static abilities they grant may affect ([Parts.GrantsStatics]): which the game's summary counts.
	LayeredReach model.ZoneSet
	// ActivatedIn are the zones its activated abilities that aren't mana abilities function in (113.6).
	ActivatedIn model.ZoneSet
	// GrantsActivations are the zones in which an activated ability its static abilities grant functions ([Parts.GrantsActivations]).
	GrantsActivations model.ZoneSet
	// ReachesFromGraveyard reports whether one of its static abilities that apply in a layer functions in a graveyard and may affect other objects than its own (113.6b),
	// as Anger's does: the layers then read it from there.
	ReachesFromGraveyard bool
	// Controls reports whether one of its static abilities changes the controller of a permanent (613.1b), which the game's summary counts.
	Controls bool
	// GrantsTriggers are the kinds of events the triggered abilities its static abilities that function on the battlefield, in the command zone or, for other objects, in a graveyard grant can trigger on,
	// which the game's summary counts.
	GrantsTriggers model.EventKinds
	// Becomes are what each of its alternative costs makes the spell cast for it become ([model.AlternativeCost.Becomes]), in the order of [model.CopiableValues].AlternativeCosts;
	// nil for one that makes it nothing. Each is the same effect in every table of the layers.
	Becomes []*Parts
}

// NewFace returns the face with the copiable values, and the abilities they give: what the engine plays of them.
func NewFace(v model.CopiableValues) *Face {
	f := &Face{}
	f.build(v, v.UsualZones())
	return f
}

// AdditionalPaid returns the additional cost a spell with these characteristics is cast with (118.8), for the one its caster chose, by index, among those of the choice it has
// (601.2b): [model.CopiableValues.AdditionalCost] for a face without a choice, and none for an index that names no cost of the choice.
func (f *Face) AdditionalPaid(choice int) model.Cost {
	switch {
	case len(f.AdditionalCostChoice) == 0:
		return f.AdditionalCost
	case choice < 0 || choice >= len(f.AdditionalCostChoice):
		return model.Cost{}
	}
	return f.AdditionalCostChoice[choice]
}

// build makes the face the one with the copiable values, whose abilities usually function in the zones (113.6). The keys of its abilities name it where it is, which nothing moves afterward.
func (f *Face) build(v model.CopiableValues, usual model.ZoneSet) {
	f.CopiableValues = v
	f.Keywords = v.Keywords
	for _, a := range v.Abilities {
		ab := f.add(compileAbility(a, usual))
		f.Keywords |= KeywordsOf(ab.Def)
		if activated, ok := ab.Def.(*ActivatedDef); ok {
			f.ActivatedIn |= activated.Zones
		}
		s, ok := ab.Def.(*StaticDef)
		if !ok {
			continue
		}
		fromGraveyard := s.Zones.Has(model.ZoneGraveyard) && len(s.Effect.Parts.Mods) > 0 && s.Effect.reaches|s.Effect.Parts.GrantsStatics != 0
		f.ReachesFromGraveyard = f.ReachesFromGraveyard || fromGraveyard
		// Where the game's summary counts it from: the battlefield, the command zone for an emblem's (114.4), or a graveyard for one that affects other objects from there.
		counted := s.Zones.Has(model.ZoneBattlefield) || s.Zones.Has(model.ZoneCommand) || fromGraveyard
		if len(s.Effect.Parts.Mods) > 0 {
			f.LayeredIn |= s.Zones
			if counted {
				f.LayeredReach |= model.NewZoneSet(model.ZoneBattlefield) | s.Effect.reaches | s.Effect.Parts.GrantsStatics
			}
		}
		f.Controls = f.Controls || counted && s.Effect.Parts.In(LayerControl)
		if counted {
			f.GrantsTriggers |= s.Effect.Parts.GrantsTriggers
		}
		f.GrantsActivations |= s.Effect.Parts.GrantsActivations
		f.WatchesItself = f.WatchesItself || slices.ContainsFunc(s.Replacements, model.ReplacementEffect.WatchesItself)
	}
	f.Becomes = make([]*Parts, len(v.AlternativeCosts))
	for i, a := range v.AlternativeCosts {
		if mods := a.Becomes(); mods != nil {
			p := CompileMods(mods)
			f.Becomes[i] = &p
		}
	}
}

// add adds the ability to those printed on the face, and returns its entry.
func (f *Face) add(def AbilityDef) Ability {
	ab := Ability{Def: def, Key: AbilityKey{Face: f, Part: len(f.Abilities)}}
	f.Abilities = append(f.Abilities, ab)
	return ab
}

// Entry is a card of a catalog or of the engine: its front face, the same for every copy of it (109.3), and the forms it may be cast in besides itself.
type Entry struct {
	Face

	// Forms are the forms it may have besides its own characteristics (601.3e, 712.6), and Layout is the kind of card it is, which says whether it may be cast as itself too,
	// which a split card may not (709.3).
	Forms  []FormFace
	Layout model.Layout
	// ColorIdentity is the card's color identity ([model.OracleCard.ColorIdentity]), which [Compile] gives a card; none for what is no card, such as a token (108.2b) or an emblem.
	ColorIdentity model.Colors
}

// Compile returns the entry of the card. It doesn't check the card: [model.OracleCard.Check] does, which the engine's catalog calls first.
func Compile(card *model.OracleCard) *Entry {
	e := compileCard(card)
	e.ColorIdentity = card.ColorIdentity()
	return e
}

// CompileByName returns the entry of a token created by the card's name, which has its characteristics (111.11) and, as it is no card, no color identity
// (108.2b, 903.4). It doesn't check the card either.
func CompileByName(card *model.OracleCard) *Entry { return compileCard(card) }

// compileCard returns the entry of the card's faces and forms, without its color identity.
func compileCard(card *model.OracleCard) *Entry {
	e := &Entry{Layout: card.Layout()}
	front := card.Front()
	e.Face.build(front, front.UsualZones()) // its abilities are keyed on the face in the entry
	for _, f := range card.Forms() {
		e.Forms = append(e.Forms, FormFace{Form: f.Form, Face: NewFace(f.Values)})
	}
	return e
}

// CompileToken returns the entry of a token an effect creates or a start states, as it is defined (111.3). It doesn't check the token: [model.Token.Check] does.
func CompileToken(token model.Token) *Entry {
	e := &Entry{Layout: model.LayoutNormal}
	front := token.Values()
	e.Face.build(front, front.UsualZones())
	if back, ok := token.BackFace(); ok {
		e.Layout = model.LayoutNonmodalDoubleFaced
		e.Forms = []FormFace{{Form: model.FormBackFace, Face: NewFace(back)}}
	}
	return e
}

// CompileCopy returns the entry of a token created as a copy, whose copiable values are those given (707.2, 111.3).
// TODO(#125, 707.8a): a copy of a transforming double-faced permanent or card is a token with both faces; it has the face copied only.
func CompileCopy(v model.CopiableValues) *Entry {
	e := &Entry{Layout: model.LayoutNormal}
	e.Face.build(v, v.UsualZones())
	return e
}

// CompileEmblem returns the entry of the emblem, whose abilities function in the command zone (114.4, 113.6p). It doesn't check the emblem: [model.Emblem.Check] does.
func CompileEmblem(emblem model.Emblem) *Entry {
	e := &Entry{Layout: model.LayoutNormal}
	e.Face.build(emblem.Values(), model.NewZoneSet(model.ZoneCommand))
	return e
}

// Faces returns the faces the card may have up, its own and those of its forms.
func (e *Entry) Faces() []*Face {
	faces := []*Face{&e.Face}
	for i := range e.Forms {
		faces = append(faces, e.Forms[i].Face)
	}
	return faces
}

// Form returns the face the card has in the form; ok is false for [model.FormNormal], the card's own, and a form it has none of.
func (e *Entry) Form(form model.Form) (f FormFace, ok bool) {
	for _, f := range e.Forms {
		if f.Form == form {
			return f, true
		}
	}
	return FormFace{}, false
}

// FormFace is a form a card may have besides its own characteristics, with the face it has in it: a half of a split card (709.3), alternative
// characteristics it may be cast with (601.3e, 716.2, 719.2), which the spell and the permanent it becomes then have (709.3b, 716.3b, 719.3b),
// or the back face of a double-faced card (712.1), which it has up (712.6), cast or not.
type FormFace struct {
	Form model.Form
	Face *Face
}
