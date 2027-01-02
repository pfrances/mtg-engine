package layers

import (
	"iter"
	"slices"

	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ObjectState is what the layers read of an object besides its card (613.1): the zone it is in, the face it has up or the form it was cast in
// (712.6, 601.3e), who controls it, whom its text calls "you" (109.5), and what the way it was cast makes it (601.2a), as bestow does (702.103b).
// Every object has one. The spell a player would cast, or a permanent as it would exist on the battlefield (601.3d-e, 614.12), is a state too,
// which the layers compute the same way ([Layers.CharacteristicsIn]). It is comparable, so that it keys what was computed for it.
type ObjectState struct {
	Zone model.Zone // the zone it is in, or was last in once gone; the engine's zone of its own for a phased-out permanent (702.26b)
	// Form is, for a spell or a permanent, the form it has the characteristics of: the alternative characteristics it was cast with (601.3e),
	// or the face that is up (712.6); [model.FormNormal] for the card's own.
	Form model.Form
	// Controller is the player who controls it (108.4); for a permanent, the player whose permanent it is (110.2).
	Controller model.PlayerID
	// Becomes is what the alternative cost the spell was cast for makes it ([model.AlternativeCost.Becomes]), from the time it is put on the stack,
	// which the permanent it becomes keeps (400.7a), until the effect ends (702.103e-f); nil for none.
	Becomes *cardtext.Parts
	// CopiedFace is the copiable values the permanent got from the copy effect it entered with (613.2a, 707.5), which are the face it has up as far as its abilities go;
	// nil for a permanent that didn't enter as a copy, or entered as one for a duration, which a continuous effect makes it (611.2a). The rule that made it is not an effect that is stored: the layers apply it in layer 1 to the characteristics of the object like any other,
	// before any a resolution creates. A permanent that becomes a copy while it stays on the battlefield has it from a resolution's effect instead (707.4).
	CopiedFace *cardtext.Face
	// Chosen is what the permanent chose as it entered (607.2d). It is no copiable value: a copy of it makes its own choices (707.6).
	Chosen model.Chosen
	// Facing is whether it is face up or face down, and then what turned it face down, which says what characteristics it has (110.5, 708.2).
	Facing Facing
	// Entering are the counters a permanent that would enter the battlefield would have (614.12), in place of the object's own, which cease to exist as it
	// changes zones (122.2); nil for the state an object is in. It is a pointer as the counters aren't comparable: read them with [Object.CountersIn].
	Entering *model.Counters
}

// Object is what the layers read of an object besides its card and what an ability on the stack is (613.1), which they read in place.
type Object struct {
	ObjectState

	// Entry is the entry of the object's card, an empty one for an ability on the stack, which has no card (405.1), and IsAbility reports whether it is such an ability (113.1c):
	// what the engine's object says with its card and ability, kept here so that the layers read them in place. The engine's object table sets both as it adds the object.
	Entry     *cardtext.Entry
	IsAbility bool
	// Source is the object an ability on the stack comes from (113.7); 0 for a card.
	Source model.ObjectID
	// CeasedToExist reports whether the object has ceased to exist: its card moved to another zone, becoming a new object (400.7), or left the game (800.4a).
	CeasedToExist bool
	// LastKnown is what the object was as it left its zone, its last known information (608.2h, 113.7a); nil for an object that hasn't left it, and for an ability on the stack,
	// which has no characteristics of its own.
	// Nothing changes it once it is taken, so a clone of the game shares it.
	LastKnown *Characteristics
	// LastKnownController is who controlled it then, the rest of its last known information; meaningful once LastKnown is set. It is apart from
	// [ObjectState.Controller], which the layers go on reading while the object is still there, as what leaves with it is known (608.2h, 613.1b).
	LastKnownController model.PlayerID
	// LastKnownGoaded is whether it was goaded then (701.15b), the rest of its last known information: a designation, which is none of its characteristics (109.3);
	// meaningful once LastKnown is set.
	LastKnownGoaded bool
	// Timestamp is the object's timestamp: the time it entered its zone (613.7d), or, on the battlefield, last became attached, transformed or was turned face up (613.7e-g).
	// The effects of its static abilities have it too, or the grant's if that is later (613.7a).
	Timestamp cardtext.Timestamp
	// KeywordStamps are the timestamps of its keyword counters (613.7c), a kind each, by increasing kind: only layer 6 reads them (613.1f),
	// as the order of the counters that modify power and toughness changes nothing (613.4c).
	KeywordStamps []CounterStamp
	Counters      model.Counters
	// AttachedTo is the object the permanent is attached to (303.4b); 0 for none.
	AttachedTo model.ObjectID
	// AttachedPlayer is the player the Aura is attached to (303.4b); the zero recipient for none. It is attached to an object or a player, never both (303.4d).
	AttachedPlayer model.Recipient
}

// Characteristics holds what an object is (109.3): the characteristics printed on its card, as modified by what applies to it.
// Its abilities are the slice of the card's [cardtext.Face], which every copy of the card shares: it is read-only, so copy it before modifying it.
// They are every ability it has (113.1a), static ones included: one that removes them all leaves none (613.1f), and the effects of its static abilities exist only while it has them (604.2).
type Characteristics struct {
	// Values are the copiable values the object starts from: those of the face that is up (613.1, 712.6), then copy effects (613.2a) replace them, and the face-down values those of a face-down one (708.2, 613.2b).
	// The layers don't touch them: what an object lost to layer 6 (613.1f) it still has copiable (707.2).
	Values *cardtext.Face
	// MV is how its mana value is calculated (202.3).
	MV         MVRule
	Name       string
	Cost       model.ManaCost
	Supertypes model.SupertypeSet
	Types      model.TypeSet
	Subtypes   model.List[string]
	// Keywords are the keyword abilities it has an instance of (702.1): a bit of the set itself, or one of its abilities ([cardtext.KeywordsOf]).
	Keywords     model.KeywordSet
	Restrictions model.RestrictionSet
	Abilities    []cardtext.Ability
	// LostAll is whether it has lost all its abilities (613.1f), those the rules give it included, as a Saga's lore counter (715.3a).
	LostAll   bool
	Power     int
	Toughness int
	// Colors are its colors (105.2): those its values give (202.2, 204.2) until layer 5 (613.1e).
	Colors model.Colors
	// ColorIndicator is the colors of its color indicator (204.2).
	ColorIndicator model.Colors
	// Enchant is its enchant ability (702.5a), which an Aura has; nil for none.
	Enchant *model.ObjectFilter
	// EnchantPlayer is its enchant ability of players (702.5d); nil for none.
	EnchantPlayer *model.PlayerFilter
}

// MVRule is how an object's mana value is calculated (202.3).
type MVRule int

const (
	// MVOwn is from its own mana cost (202.3), the usual rule: a modal double-faced card's back face (712.6e), a split half on the stack (202.3d).
	MVOwn MVRule = iota
	// MVFront is from the mana cost of its card's front face: the back face of a nonmodal double-faced permanent or spell (202.3b, 712.6b, 712.6d).
	MVFront
	// MVZero is 0: a copy of the back face of a nonmodal double-faced object (202.3b, 712.6d).
	// A copy has the mana cost of the face it copies, which that back face has none of, so the copy is MVOwn and 0 (707.2); nothing gives MVZero yet.
	MVZero
)

// ValuesAs returns the characteristics that are the copiable values of the face (707.2), with the mana value calculated as mv says.
func ValuesAs(def *cardtext.Face, mv MVRule) Characteristics {
	c := Characteristics{
		Values:        def,
		MV:            mv,
		Name:          def.Name,
		Cost:          def.ManaCost,
		Supertypes:    def.Supertypes,
		Types:         def.Types,
		Subtypes:      def.Subtypes,
		Keywords:      def.Keywords,
		Restrictions:  def.Restrictions,
		Abilities:     def.Abilities,
		Colors:        def.Colors(),
		Power:         def.Power,
		Toughness:     def.Toughness,
		Enchant:       def.Enchant,
		EnchantPlayer: def.EnchantPlayer,
	}
	c.ColorIndicator = def.ColorIndicator
	return c
}

// TotalToxic returns the total toxic value of an object with the characteristics: the sum of the N of its toxic abilities (702.164b).
func (c *Characteristics) TotalToxic() int {
	if !c.Keywords.Has(model.KeywordToxic) {
		return 0
	}
	total := 0
	for _, ab := range c.Abilities {
		if k, ok := ab.Def.(*cardtext.ParameterizedDef); ok && k.Keyword == model.KeywordToxic {
			total += k.N
		}
	}
	return total
}

// HexproofFrom reports whether an object with the characteristics has "hexproof from" a color among the colors (702.11d); its instances are redundant (702.11h).
func (c *Characteristics) HexproofFrom(colors model.Colors) bool {
	if !c.Keywords.Has(model.KeywordHexproofFrom) {
		return false
	}
	return slices.ContainsFunc(c.Abilities, func(ab cardtext.Ability) bool {
		k, ok := ab.Def.(*cardtext.ParameterizedDef)
		return ok && k.Keyword == model.KeywordHexproofFrom && k.From&colors != 0
	})
}

// ParameterizedKeywords returns the static keyword abilities with a parameter an object with the characteristics has (702.1), each instance, those a [cardtext.StaticDef] is included.
func (c *Characteristics) ParameterizedKeywords() []model.ParameterizedKeyword {
	var ks []model.ParameterizedKeyword
	for _, ab := range c.Abilities {
		switch d := ab.Def.(type) {
		case *cardtext.ParameterizedDef:
			ks = append(ks, d.ParameterizedKeyword)
		case *cardtext.StaticDef:
			switch {
			case d.Protection != nil:
				ks = append(ks, model.ProtectionFrom(*d.Protection))
			case d.Landwalk != nil:
				ks = append(ks, model.Landwalk(*d.Landwalk))
			}
		case *cardtext.ActivatedDef, *cardtext.ManaDef, *cardtext.SpellDef, *cardtext.TriggeredDef, *cardtext.TriggeredManaDef:
		}
	}
	return ks
}

// Matcher is the game as something sees it, which says which objects a filter matches.
type Matcher interface {
	Matches(f *model.ObjectFilter, id model.ObjectID) bool
}

// ProtectedFrom reports whether an object with the characteristics has protection from the source (702.16a), as v matches the source against the quality of
// each of its protection abilities: the one decision that targeting and attaching rest on. Its instances are redundant (702.16m).
func (c *Characteristics) ProtectedFrom(source model.ObjectID, v Matcher) bool {
	return slices.ContainsFunc(c.Abilities, func(ab cardtext.Ability) bool {
		s, ok := ab.Def.(*cardtext.StaticDef)
		return ok && s.Protection != nil && v.Matches(s.Protection, source)
	})
}

// Row is an object's row of the table [Layers.applyLayers] computes characteristics in.
type Row struct {
	ID              model.ObjectID
	State           ObjectState      // the state it is computed in: its own, or one it would be in
	Characteristics *Characteristics // the object's characteristics, which the layers modify in place
}

// RowOf returns the object's row of the table, which has one.
func RowOf(table []Row, id model.ObjectID) Row {
	return table[slices.IndexFunc(table, func(r Row) bool { return r.ID == id })]
}

// AbilityIndex returns the place among its abilities of the one the id names (113.2c), or -1 if it has it no longer.
func (c *Characteristics) AbilityIndex(id model.AbilityID) int {
	return slices.IndexFunc(c.Abilities, func(ab cardtext.Ability) bool { return ab.ID() == id })
}

// StaticsIn returns the static abilities an object with the characteristics has that function in the zone (113.6, 604.2).
func StaticsIn(c *Characteristics, z model.Zone) iter.Seq2[*cardtext.Ability, *cardtext.StaticDef] {
	return func(yield func(*cardtext.Ability, *cardtext.StaticDef) bool) {
		for i := range c.Abilities {
			ab := &c.Abilities[i]
			if s, ok := ab.Def.(*cardtext.StaticDef); ok && s.Zones.Has(z) && !yield(ab, s) {
				return
			}
		}
	}
}

// CounterStamp is the timestamp of the counters of a kind on an object: the time the last one was put on it (613.7c).
type CounterStamp struct {
	Kind model.CounterKind
	At   cardtext.Timestamp
}
