package model

// Layer is a layer in which continuous effects apply to an object's characteristics or control (613.1), in the order the layers apply.
// Layer 7, power and toughness, has sublayers of its own (613.4).
type Layer int

const (
	LayerCopy       Layer = iota + 1 // 1: copy effects (613.2)
	LayerControl                     // 2: control-changing effects (613.1b)
	LayerText                        // 3: text-changing effects (613.1c)
	LayerType                        // 4: type-changing effects (613.1d)
	LayerColor                       // 5: color-changing effects (613.1e)
	LayerAbility                     // 6: ability-adding and ability-removing effects (613.1f)
	LayerPTDefining                  // 7a: characteristic-defining abilities that define power and toughness (613.4a)
	LayerPTSet                       // 7b: effects that set power and toughness to a value (613.4b)
	LayerPTModify                    // 7c: effects and counters that modify power and toughness without setting it (613.4c)
	LayerPTSwitch                    // 7d: effects that switch power and toughness (613.4d)
)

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
// It reads no object off the battlefield and nothing of the players but who is still in the game and whose turn it is, as the effect it is a part of reads nothing else:
// see [LayeredEffect].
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
// "loses all abilities and becomes a Frog" is [LoseAll] in layer 6 and [SetTypes] in layer 4.
//
//sumtype:decl
type Mod interface {
	// Layer is the layer the modification applies in.
	Layer() Layer
	isMod()
}

// SetTypes is "becomes a [subtypes] [card types]": the card types and subtypes the object is, which replace those it had (613.1d). Its supertypes are kept (205.1a).
type SetTypes struct{ Types TypeLine }

// AddTypes is "is a [card type] in addition to its other types" (613.1d).
type AddTypes struct{ Types TypeSet }

// LoseAll is "loses all abilities" (613.1f): the abilities the object had and the keywords, until the modifications after this one in the layer give it some.
type LoseAll struct{}

// AddKeywords gives the object the keywords (613.1f): "Creature cards you own that aren't on the battlefield have flash".
type AddKeywords struct{ Keywords KeywordSet }

// AddToxic gives the object toxic N (702.164a), which adds to its total toxic value (702.164b).
type AddToxic struct{ N int }

// AddHexproofFrom gives the object "hexproof from [color]" for each of the colors (702.11d).
type AddHexproofFrom struct{ Colors Colors }

// AddManaAbility gives the object the "{T}: Add ..." mana ability (605.1a) besides its own (613.1f): "Lands you control have '{T}: Add one mana of any color.'".
type AddManaAbility struct{ Ability ManaAbility }

// AddEnchant gives the object the enchant ability (702.5a) that says what it can enchant (613.1f): "gains enchant creature".
type AddEnchant struct{ Enchants ObjectFilter }

// SetPT is "has base power and toughness [P/T]" (613.4b), or "has power and toughness equal to ...": the value is the power and toughness the object has, the ones it had replaced.
type SetPT struct{ PT Value[PT] }

// ModifyPT is "gets +N/+M" (613.4c): it adds to the object's power and toughness, whatever they are then.
type ModifyPT struct{ PT PT }

func (SetTypes) isMod()        {}
func (AddTypes) isMod()        {}
func (LoseAll) isMod()         {}
func (AddKeywords) isMod()     {}
func (AddToxic) isMod()        {}
func (AddHexproofFrom) isMod() {}
func (AddManaAbility) isMod()  {}
func (AddEnchant) isMod()      {}
func (SetPT) isMod()           {}
func (ModifyPT) isMod()        {}

func (SetTypes) Layer() Layer        { return LayerType }
func (AddTypes) Layer() Layer        { return LayerType }
func (LoseAll) Layer() Layer         { return LayerAbility }
func (AddKeywords) Layer() Layer     { return LayerAbility }
func (AddToxic) Layer() Layer        { return LayerAbility }
func (AddHexproofFrom) Layer() Layer { return LayerAbility }
func (AddManaAbility) Layer() Layer  { return LayerAbility }
func (AddEnchant) Layer() Layer      { return LayerAbility }
func (SetPT) Layer() Layer           { return LayerPTSet }
func (ModifyPT) Layer() Layer        { return LayerPTModify }
