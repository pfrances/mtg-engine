package model

// Layer is a layer, or a sublayer of layer 7, in which continuous effects apply to characteristics (613.1, 613.4), in the order the layers apply.
// The layer of a [Change] follows from what it does, so that no card has to name one.
type Layer int

const (
	LayerCopy       Layer = iota + 1 // 1: copy effects (613.1a)
	LayerControl                     // 2: control-changing effects (613.1b)
	LayerText                        // 3: text-changing effects (613.1c)
	LayerType                        // 4: type-changing effects (613.1d)
	LayerColor                       // 5: color-changing effects (613.1e)
	LayerAbility                     // 6: ability-adding and ability-removing effects (613.1f)
	LayerPTDefining                  // 7a: characteristic-defining abilities that define power and toughness (613.4a)
	LayerPTSetting                   // 7b: effects that set power and toughness (613.4b)
	LayerPTModify                    // 7c: effects and counters that modify power and toughness (613.4c)
	LayerPTSwitch                    // 7d: effects that switch power and toughness (613.4d)
	// LayerRules is where effects that affect the rules of the game rather than characteristics apply, after all the layers (613.11).
	LayerRules
)

// LayerSet is a set of layers; its zero value is the empty set.
type LayerSet uint16

// Has reports whether the set holds the layer.
func (s LayerSet) Has(l Layer) bool { return s&(1<<l) != 0 }
