package model

// Value is the value of a modification: fixed, or worked out for each object it applies to, from the game as the layers have made it so far (613.8a).
// A static ability's modification may read the game, as the layers apply it; a resolution's is fixed as the effect begins (611.2d), so it applies only a [Fixed] one.
// Its zero value is the fixed zero value of T.
type Value[T any] struct {
	fixed T
	of    func(v View, o Object) T // nil if it is fixed
}

// Fixed returns the value that is t, whatever the game.
func Fixed[T any](t T) Value[T] { return Value[T]{fixed: t} }

// Dynamic returns the value that is what of returns for the object it applies to, which reads the objects as the layers have made them so far.
// A closure in a modification, a [Scope], an [ObjectFilter] or a condition captures nothing that varies between resolutions: what a resolution works out goes in a [Fixed] value
// or a [TheseObjects] scope, because the effects of two resolutions of the same ability are told apart by the data they hold, not by their code.
// Off the battlefield it reads only the cards in graveyards, and nothing of the players but who is still in the game and whose turn it is, as the effect it is a part of reads nothing else:
// see [Continuous].
func Dynamic[T any](of func(v View, o Object) T) Value[T] { return Value[T]{of: of} }

// Fixed returns the value, and whether it is fixed rather than [Dynamic].
func (v Value[T]) Fixed() (t T, ok bool) { return v.fixed, v.of == nil }

// At returns the value for the object, as the view sees the game.
func (v Value[T]) At(view View, o Object) T {
	if v.of == nil {
		return v.fixed
	}
	return v.of(view, o)
}

// Mod is a modification of the characteristics of an object, or of who controls it (613.1-613.4): what a continuous effect does to the objects it affects, in the one layer
// the modification is in. An effect has a list of them, which has a part in each layer some of them are in (613.6), applied there in the order of the list:
// "loses all abilities and becomes a Frog" is [LoseAll] in layer 6 and [SetCreatureTypes] in layer 4. The layer is the engine's to decide.
//
//sumtype:decl
type Mod interface {
	isMod()
}

// SetTypes is "becomes a [subtypes] [card types]": the card types and subtypes the object is, which replace those it had (613.1d). Its supertypes are kept (205.1a).
// "Becomes a Treasure artifact" is one; "becomes a Frog" is [SetCreatureTypes], which keeps its card types.
type SetTypes struct{ Types TypeLine }

func (SetTypes) isMod() {}

// SetCreatureTypes is "becomes a [creature type]": the creature types the object has, which replace those it had, and nothing else of its type line (613.1d, 205.1a):
// an artifact creature that becomes a Frog is still an artifact creature, and keeps its artifact types. Dynamic types are read for each object, as Duplicant's are.
type SetCreatureTypes struct{ Types Value[List[string]] }

func (SetCreatureTypes) isMod() {}

// AddTypes is "is a [card type] in addition to its other types" (613.1d).
type AddTypes struct{ Types TypeSet }

func (AddTypes) isMod() {}

// NotACreature is "isn't a creature" (613.1d): the creature card type leaves the object's type line, and with it the creature types, unless it is a kindred too (205.1a).
type NotACreature struct{}

func (NotACreature) isMod() {}

// AddSubtypes is "is a [subtype] in addition to its other types" (613.1d): Kudo's "are Bears in addition to their other types".
type AddSubtypes struct{ Subtypes List[string] }

func (AddSubtypes) isMod() {}

// AddChosenType is "is the chosen type in addition to its other types" (613.1d): the creature type the source of the static ability chose as it entered (607.2d), none if it chose none (607.5a).
type AddChosenType struct{}

func (AddChosenType) isMod() {}

// ProtectionFromChosenCardType is "have protection from the chosen card type" (702.16a, 613.1f): the card type the source of the static ability chose
// as it entered (607.2d), no protection if it chose none (607.5a). It isn't a granted [ProtectionFrom], whose quality can't be what another object chose.
type ProtectionFromChosenCardType struct{}

func (ProtectionFromChosenCardType) isMod() {}

// SetColors is "becomes [color]" or "is [color]": the colors the object is, which replace those it had (105.3, 613.1e); none for "becomes colorless".
// It changes neither the mana cost nor the color indicator.
type SetColors struct{ Colors Colors }

func (SetColors) isMod() {}

// AddColors is "is [color] in addition to its other colors" (105.3, 613.1e).
type AddColors struct{ Colors Colors }

func (AddColors) isMod() {}

// GainControl is "gain control of [objects]" (613.1b): the objects change to the controller of the effect, the player its text calls "you" (109.5).
type GainControl struct{}

func (GainControl) isMod() {}

// PlayerGainsControl is "[player] gains control of [objects]" (613.1b): the objects come under that player's control, whom a resolution's effect names,
// as a static ability, which names no player, can't. A player who has left the game gains control of nothing (800.4b).
type PlayerGainsControl struct{ Player PlayerID }

func (PlayerGainsControl) isMod() {}

// LoseAll is "loses all abilities" (613.1f): the abilities the object had and the keywords, until the modifications after this one in the layer give it some.
type LoseAll struct{}

func (LoseAll) isMod() {}

// AddKeywords gives the object the keywords (613.1f): "Creature cards you own that aren't on the battlefield have flash".
type AddKeywords struct{ Keywords KeywordSet }

func (AddKeywords) isMod() {}

// LoseKeywords is "loses [keywords]" (613.1f): the object loses every instance of each of the keyword abilities (113.10b), Colossus Hammer's "loses flying". Losing hexproof loses "hexproof from [quality]" too (702.11e).
type LoseKeywords struct{ Keywords KeywordSet }

func (LoseKeywords) isMod() {}

// AddEnchant gives the object the enchant ability (702.5a) that says what it can enchant (613.1f): "gains enchant creature".
type AddEnchant struct{ Enchants ObjectFilter }

func (AddEnchant) isMod() {}

// SetPT is "has base power and toughness [P/T]" (613.4b), or "has power and toughness equal to ...": the value is the power and toughness the object has, the ones it had replaced.
type SetPT struct{ PT Value[PT] }

func (SetPT) isMod() {}

// ModifyPT is "gets +N/+M" (613.4c): it adds to the object's power and toughness, whatever they are then.
// A [Dynamic] value is "gets +1/+1 for each ...", which only a static ability's reads.
type ModifyPT struct{ PT Value[PT] }

func (ModifyPT) isMod() {}
