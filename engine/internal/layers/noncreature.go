package layers

import (
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// ZonePhasedOut is the zone of a phased-out permanent as far as the game can tell, none: engine/internal/objects, which puts permanents there, says what that means (702.26b).
// It is here as the layers compute the characteristics of such a permanent, which is one still (702.26d).
const ZonePhasedOut model.Zone = model.ZoneCommand + 1

// noncreaturePermanent reports whether an object in the state, with the characteristics, is a noncreature permanent, which has no power or toughness (208.3),
// phased out or not (702.26d). The types are final once layer 4 has applied (613.1d).
func noncreaturePermanent(st ObjectState, c *Characteristics) bool {
	return (st.Zone == model.ZoneBattlefield || st.Zone == ZonePhasedOut) && !c.Types.Has(model.CardTypeCreature)
}

// removeNoncreaturePT takes their power and toughness from the noncreature permanents of the table, once layer 4 has applied (208.3): what they have printed, a Vehicle's,
// is that of the creature they aren't (301.7a). Every appliance of the layers ends layer 4 with it, and leaves their power and toughness alone after ([modifiesPT]).
func removeNoncreaturePT(table []Row) {
	for _, r := range table {
		if noncreaturePermanent(r.State, r.Characteristics) {
			r.Characteristics.Power, r.Characteristics.Toughness = 0, 0
		}
	}
}

// modifiesPT reports whether the modification is one of the power and toughness layer (613.4), whose effect does nothing to a noncreature permanent (208.3a).
func modifiesPT(m cardtext.Mod) bool { return m.Layer() >= cardtext.LayerPTDefining }
