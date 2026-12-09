package model

// PROTOTYPE (explore/replacements): a minimal framework of replacement effects (614), scoped to zone changes, including how a permanent enters (614.1c-d).
// What it leaves for later, each where it would go:
//   - 614.12: which replacements apply to a permanent entering, and how, depends on the permanent as it would exist on the battlefield, with the
//     replacements applied so far, its own static abilities and the continuous effects that would apply to it. The engine reads only the face it enters as,
//     not that object in layers: it would need a layer table of the battlefield with the object added as the permanent it would be, which it can't compute yet.
//   - 614.12a: a replacement that modifies how a permanent enters and requires a choice ("As this enters, you may pay 3 life. If you don't, it enters tapped"):
//     Modify reads a [View], which asks no player anything; it would take a [Ctx]-like argument that can choose and pay.
//   - 614.16: a token enters the battlefield through a zone change from no zone; creating it is not an event of its own, which a replacement could watch for.
//   - Destroying (701.8, regeneration 614.8), dealing damage (614.2, 615) and drawing (614.11) are events other replacements watch for: each would get
//     its proposed event, as a zone change has [ProposedMove].

// Replacement is a replacement effect (614.1) that watches for a zone change, which it replaces in part or completely with another one: "If a card would
// be put into a graveyard from anywhere, exile it instead" (614.1a), "[This permanent] enters tapped" (614.1c-d).
// It applies to the move Applies reports, which Modify then changes; each applies once at most to a given event (614.5), and the replacements
// that apply to the same event are applied in the order of 616.1, which the Kind decides first.
//
// Applies and Modify read the game from the source of the effect, for its controller (109.5): the card's own source is itself, a permanent's
// static ability's is the permanent, a permission's is what has the permission, a resolution's is the spell or ability that resolved. They are deterministic and keep no state, as a resolution's effect is.
type Replacement struct {
	// Text is the text of the effect, which its controller, or the player who chooses the one to apply (616.1), is shown.
	Text    string
	Kind    ReplacementKind
	Applies func(v View, m ProposedMove) bool
	Modify  func(v View, m ProposedMove) ProposedMove
	// May is what its controller chooses whether to do as the effect would apply, for an optional one ("may ... instead"): one they decline leaves the event as it is.
	// The zero value is an effect that applies whenever it can.
	May Action
	// This reports whether it watches for its own object's zone changes only: a card's own, "If [this] would be put into a graveyard from anywhere",
	// "[This permanent] enters tapped" (113.6b, 113.6h), which functions as the object is entering the battlefield, read as it would exist there (614.12).
	// Applies doesn't test that the object is its source: the engine offers it no other object's.
	This bool
}

// ReplacementKind is what a replacement does that sets its place in the order of 616.1: the zero value is any other, which the affected
// object's controller orders as they choose (616.1e).
type ReplacementKind int

const (
	// ReplacementKindOther is a replacement that none of the other kinds is (616.1e).
	ReplacementKindOther ReplacementKind = iota
	// ReplacementKindSelf is a self-replacement effect (614.15): part of a resolving spell's or ability's own effect, which replaces part of that effect.
	// It isn't a continuous effect, so no card's static ability has one; the engine applies those first (616.1a).
	ReplacementKindSelf
	// ReplacementKindControl modifies under whose control an object enters the battlefield (616.1b).
	ReplacementKindControl
	// ReplacementKindCopy has an object enter the battlefield as a copy of another (616.1c).
	ReplacementKindCopy
	// ReplacementKindBackFaceUp has a card enter the battlefield with its back face up (616.1d).
	ReplacementKindBackFaceUp
)

// ProposedMove is a zone change that would happen (400.7), as the replacements that apply to it so far have made it (616.1f):
// the object, the zone it is in and the zone it would be put into, and how it would enter there.
type ProposedMove struct {
	Object ObjectID
	From   Zone
	To     Zone
	// Controller is the player who would control it on the battlefield or the stack (108.4, 110.2); in another zone, an object is its owner's (108.4a, 400.3).
	Controller PlayerID
	// Tapped reports whether it would enter the battlefield tapped (110.5b).
	Tapped bool
	// Bottom reports whether it would be put on the bottom of its owner's library rather than on top (401.4); it means nothing for another zone.
	Bottom bool
	// AsCopy is the copy effect it would enter the battlefield with (614.1c, 707.5): what it may copy and how, whose choices its controller still makes as it enters (614.12a).
	// nil for none.
	AsCopy *EntersAsCopy
}

// EntersAsCopy is what an "enters as a copy" replacement effect says (614.1c, 707.5): "You may have [this] enter as a copy of a creature you control, except ...".
type EntersAsCopy struct {
	// Of is what the permanent may copy, among the permanents on the battlefield. Its controller chooses one, or none: the effect is optional.
	Of ObjectFilter
	// Except is the exception to the copying process (707.9), which modifies the copiable values the copy acquires (707.9b), as a name, or adds an ability to them (707.9a).
	// It changes the values it is given, a copy of the copied permanent's: it must clone what it adds to. nil for none.
	Except func(v *CopiableValues)
}

// MayEnterAsCopy returns "You may have [this permanent] enter as a copy of [something], except ..." (614.1c, 707.5), a card's own ability:
// as it enters, its controller may choose a permanent on the battlefield that matches of, and it becomes a copy of it (616.1c).
// TODO(614.12, 707.5): the copy's own replacement effects that modify how it enters ("enters with", "as this enters") don't take effect yet:
// they would apply once the choice is made, to the permanent as the copy.
func MayEnterAsCopy(text string, of ObjectFilter, except func(v *CopiableValues)) Static {
	as := &EntersAsCopy{Of: of, Except: except}
	return itsOwn(0, Replacement{
		Text:    text,
		Kind:    ReplacementKindCopy,
		Applies: func(_ View, m ProposedMove) bool { return m.To == ZoneBattlefield && m.AsCopy == nil },
		Modify: func(_ View, m ProposedMove) ProposedMove {
			m.AsCopy = as
			return m
		},
	})
}

// ExileInsteadOfGraveyard returns "If [this] would be put into a graveyard from anywhere, exile it instead" (614.1a), the ability of the back face of a card with disturb (702.146):
// it functions everywhere (113.6b), so it applies however the face that has it is put into a graveyard, from the stack too, while it has the ability (613.1f).
func ExileInsteadOfGraveyard() Static {
	return itsOwn(EveryZone, Replacement{
		Text:    "If this would be put into a graveyard from anywhere, exile it instead.",
		Applies: func(_ View, m ProposedMove) bool { return m.To == ZoneGraveyard },
		Modify: func(_ View, m ProposedMove) ProposedMove {
			m.To = ZoneExile
			return m
		},
	})
}

// EntersTapped returns "[This permanent] enters tapped" (614.1c), a card's own ability, which functions as it enters the battlefield (113.6h).
func EntersTapped() Static { return itsOwn(0, entersTapped("This enters tapped.", nil)) }

// EntersTappedUnless returns "[This permanent] enters tapped unless you control [something]" (614.1c), a card's own ability:
// it enters untapped if the player it enters under the control of controls a permanent that matches controls, who isn't always the player the view is for.
func EntersTappedUnless(text string, controls ObjectFilter) Static {
	return itsOwn(0, entersTapped(text, func(v View, m ProposedMove) bool {
		for _, id := range v.Permanents(controls) {
			if v.Object(id).Controller == m.Controller {
				return true
			}
		}
		return false
	}))
}

// entersTapped is the replacement effect of "[This permanent] enters tapped", unless it holds of the move; nil holds of none.
func entersTapped(text string, unless func(v View, m ProposedMove) bool) Replacement {
	return Replacement{
		Text: text,
		Applies: func(v View, m ProposedMove) bool {
			return m.To == ZoneBattlefield && !m.Tapped && (unless == nil || !unless(v, m))
		},
		Modify: func(_ View, m ProposedMove) ProposedMove {
			m.Tapped = true
			return m
		},
	}
}

// itsOwn returns the static ability of an object that generates the replacement effect, which watches for that object's zone changes only (113.6b, 113.6h),
// functioning in the zones, or the usual ones for none (113.6).
func itsOwn(zones ZoneSet, r Replacement) Static {
	r.This = true
	return Static{Zones: zones, Effect: Continuous{Replacements: []ScopedReplacement{{Effect: r}}}}
}
