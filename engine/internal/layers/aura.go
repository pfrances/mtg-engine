package layers

import "mtg-engine/model"

// IsAura reports whether an object with the characteristics is an Aura with an enchant ability (303.4, 702.5a).
func IsAura(c Characteristics) bool {
	return c.Subtypes.Has(model.SubtypeAura) && (c.Enchant != nil || c.EnchantPlayer != nil)
}
