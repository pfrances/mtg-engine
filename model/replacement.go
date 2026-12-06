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
// static ability's is the permanent, a permission's is what has the permission. They are deterministic and keep no state, as a resolution's effect is.
type Replacement struct {
	// Text is the text of the effect, which its controller, or the player who chooses the one to apply (616.1), is shown.
	Text    string
	Kind    ReplacementKind
	Applies func(v View, m ProposedMove) bool
	Modify  func(v View, m ProposedMove) ProposedMove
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
}

// ExileInsteadOfGraveyard is "If [this] would be put into a graveyard from anywhere, exile it instead" (614.1a): the back face of a card with disturb (702.146),
// as one of its own Replacements, which applies however the face that has it is put into a graveyard, while it has the ability (613.1f).
func ExileInsteadOfGraveyard() Replacement {
	return Replacement{
		Text:    "If this would be put into a graveyard from anywhere, exile it instead.",
		Applies: func(_ View, m ProposedMove) bool { return m.To == ZoneGraveyard },
		Modify: func(_ View, m ProposedMove) ProposedMove {
			m.To = ZoneExile
			return m
		},
	}
}

// EntersTapped is "[This permanent] enters tapped" (614.1c), as one of a card's own Replacements, which applies as it enters the battlefield (113.6h).
func EntersTapped() Replacement {
	return Replacement{
		Text:    "This enters tapped.",
		Applies: func(_ View, m ProposedMove) bool { return m.To == ZoneBattlefield && !m.Tapped },
		Modify: func(_ View, m ProposedMove) ProposedMove {
			m.Tapped = true
			return m
		},
	}
}
