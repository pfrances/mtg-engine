package model

// ObjectFilter is what a text says of an object, as data: "another nontoken creature you control". Its zero value matches every object.
// It says nothing of where the object is, which the text says with "card", "spell" or neither (109.2): what it is a filter of does,
// be it a trigger event, a target, or the zone a choice is made among.
type ObjectFilter struct {
	// Types holds the card types an object must have at least one of, and ExcludedTypes those it must have none of: "nonland". The empty set allows any.
	Types, ExcludedTypes TypeSet
	// Supertypes holds the supertypes an object must have every one of, such as basic, and ExcludedSupertypes those it must have none of: "nonlegendary".
	Supertypes, ExcludedSupertypes SupertypeSet
	// Subtypes holds the subtypes an object must have at least one of, as "a Forest or Island card", and ExcludedSubtypes those it must have none of: "non-Human". The empty list allows any.
	Subtypes, ExcludedSubtypes List[string]
	// Colors holds the colors an object must have at least one of, as Types does: "red", "white or blue"; a multicolored object has each of its colors (105.2). The empty set allows any.
	Colors Colors
	// ExcludedColors holds the colors an object must have none of: "nonblack".
	ExcludedColors Colors
	// Keywords holds the keyword abilities an object must have every one of, "with flying", and ExcludedKeywords those it must have none of: "without flying". A variant of a keyword counts as that keyword: "with hexproof" finds "hexproof from [quality]", and "without hexproof" leaves it out (702.11d-e).
	Keywords, ExcludedKeywords KeywordSet
	// Token is "token", and Nontoken "nontoken" (111.1).
	Token, Nontoken bool
	// This is the source itself (201.5), "this", and Another any other object: "another". Another also leaves out the object the source became ([View.SourceBecame]).
	This, Another bool
	// AttachedToSource is the object the source is attached to (301.5a, 303.4m): "enchanted creature", "equipped creature".
	AttachedToSource bool
	// AttachedToPermanent is "attached to a permanent" (301.5a, 303.4b).
	AttachedToPermanent bool
	// Counter is the kind of counter an object must have one of, "with a slime counter on it" (122.1); 0 asks for none.
	Counter CounterKind
	// AnyCounter is "with a counter on it", of any kind, and NoCounters "with no counters on it".
	AnyCounter, NoCounters bool
	// ManaValue holds the mana values an object may have, "with mana value 3 or less" (202.3). The zero Numbers, which holds no number, asks nothing here.
	// A rule about whether a spell may be cast doesn't say its mana values here, as a filter matches an object and such a rule is about a [Casting].
	ManaValue Numbers
	// Attacking is "attacking": an attacking creature (508.1k). One removed from combat (506.4) is no longer one; one that left the battlefield is seen as it was
	// as it left, attacking or not (603.10a, 608.2h).
	Attacking bool
	// Goaded is "goaded" (701.15b). One that left the battlefield is seen as it was as it left, goaded or not (603.10a, 608.2h).
	// Which creatures are goaded is read from the rules in force, which are read after the layers (613.11): no static ability's effect in the layers, nor the scope of a goading,
	// can be about goaded creatures. [OracleCard.Check] rejects a filter that says so, and a card's function that reads it there is told no ([View.Goaded]).
	Goaded bool
	// Tapped is "tapped", and Untapped "untapped": a permanent's status. Only permanents have status (110.5d), so neither keeps anything else.
	Tapped, Untapped bool
	// Controller is who must control an object: "you control" is [You]. The zero value is any player.
	Controller PlayerFilter
	// Where is what the rest of the filter can't say, which an object must fulfill too; nil for nothing. It keeps no state of its own and is deterministic.
	Where func(v View, o Object) bool
}

// IsZero reports whether the filter is the zero value, which matches every object.
func (f ObjectFilter) IsZero() bool {
	return !f.Tapped && !f.Untapped &&
		!f.AttachedToPermanent &&
		f.Counter == 0 && !f.AnyCounter && !f.NoCounters &&
		f.ManaValue == (Numbers{}) &&
		f.Types == 0 && f.ExcludedTypes == 0 && f.Supertypes == 0 && f.ExcludedSupertypes == 0 && f.Subtypes.Len() == 0 && f.ExcludedSubtypes.Len() == 0 &&
		f.Colors == 0 && f.ExcludedColors == 0 && f.Keywords == 0 && f.ExcludedKeywords == 0 && !f.Token && !f.Nontoken && !f.This && !f.Another && !f.AttachedToSource && !f.Attacking && !f.Goaded && f.Controller == playerFilterAny && f.Where == nil
}

// TheMonarch is "the monarch" (726): nobody while there is none.
func TheMonarch() PlayerFilter { return playerFilterMonarch }

// Matches reports whether the object matches the filter, for the source and the player the view sees the game from. What isn't an object doesn't.
func (f ObjectFilter) Matches(v View, o Object) bool {
	switch {
	case o.Kind == 0,
		f.Types != 0 && o.Types&f.Types == 0, o.Types&f.ExcludedTypes != 0,
		o.Supertypes&f.Supertypes != f.Supertypes, o.Supertypes&f.ExcludedSupertypes != 0,
		f.Subtypes.Len() > 0 && !o.Subtypes.HasAny(f.Subtypes), o.Subtypes.HasAny(f.ExcludedSubtypes),
		f.Colors != 0 && o.Colors&f.Colors == 0, o.Colors&f.ExcludedColors != 0,
		withBases(o.Keywords)&f.Keywords != f.Keywords, withBases(o.Keywords)&f.ExcludedKeywords != 0, // 702.1d, 702.11e
		f.Token && !o.Token, f.Nontoken && o.Token,
		f.This && o.ID != v.Source(), f.Another && (o.ID == v.Source() || o.ID == v.SourceBecame()),
		f.AttachedToSource && o.ID != v.Object(v.Source()).AttachedTo,
		f.AttachedToPermanent && o.AttachedTo == 0,
		f.Counter != 0 && o.Counters.Of(f.Counter) == 0, f.AnyCounter && o.Counters.IsZero(), f.NoCounters && !o.Counters.IsZero(),
		f.ManaValue != (Numbers{}) && !f.ManaValue.Has(o.ManaValue()),
		f.Attacking && !v.Attacking(o.ID),
		f.Goaded && !v.Goaded(o.ID),
		f.Tapped && (o.Zone != ZoneBattlefield || !o.Tapped), f.Untapped && (o.Zone != ZoneBattlefield || o.Tapped), // 110.5d
		!f.Controller.Matches(v, o.Controller):
		return false
	default:
		return f.Where == nil || f.Where(v, o)
	}
}

// withBases returns the set with the keyword each of its variants is a variant of, hexproof from → hexproof: an effect that looks for hexproof finds "hexproof from [quality]" (702.11d-e).
// [KeywordSet.WithVariants] goes the other way.
func withBases(s KeywordSet) KeywordSet {
	if s.Has(KeywordHexproofFrom) {
		s |= 1 << KeywordHexproof
	}
	return s
}

// PlayerFilter is what a text says of a player, relative to the player the spell or ability's text calls "you" (109.5): [You], [AnOpponent], [APlayer], [TheMonarch] or [ThatPlayer],
// and what a target says of its player besides ([TargetOpponentWhoseTurnItIs]).
// It says whose an object is, "you control" ([ObjectFilter.Controller]), who a player target is, "target opponent" ([TargetOpponent]),
// and, in a trigger event, for which players the ability triggers, each one it matches (603.2c). Its zero value is "a player", which matches every player.
type PlayerFilter int

const (
	playerFilterAny PlayerFilter = iota // "a player", the zero value: a filter matches any player unless it says otherwise
	playerFilterYou
	playerFilterOpponent
	playerFilterActiveOpponent // an opponent whose turn it is
	playerFilterMonarch
	// playerFilterThat is the first of the filters that name one player, player 0's; the filter for player p is playerFilterThat+p. It comes last.
	playerFilterThat
)

// You is "you": the controller of the spell or ability (109.5).
func You() PlayerFilter { return playerFilterYou }

// AnOpponent is "an opponent" (102.2, 102.3): a player in the game other than you, as every other player is an opponent.
func AnOpponent() PlayerFilter { return playerFilterOpponent }

// APlayer is "a player", any of them.
func APlayer() PlayerFilter { return playerFilterAny }

// ThatPlayer is "that player", the given one, which a resolving spell or ability has determined: what the rules of its effect are about, "their life total can't change".
func ThatPlayer(p PlayerID) PlayerFilter { return playerFilterThat + PlayerFilter(p) }

// Matches reports whether the player is one the filter says, for the player the view sees the game from.
// "A player", "you" and "that player" match whoever they say, in the game or not; "an opponent" is a player in the game (102.1) other than you (102.2, 102.3), so not one who has left it (800.4g).
func (f PlayerFilter) Matches(v View, p PlayerID) bool {
	if f >= playerFilterThat {
		return p == PlayerID(f-playerFilterThat)
	}
	switch f {
	case playerFilterAny:
		return true
	case playerFilterYou:
		return p == v.You()
	case playerFilterMonarch:
		monarch, ok := v.Monarch()
		return ok && p == monarch
	case playerFilterActiveOpponent:
		if p != v.ActivePlayer() {
			return false
		}
	case playerFilterOpponent, playerFilterThat: // the return below; playerFilterThat returned above
	}
	return p != v.You() && v.InGame(p)
}

func (f PlayerFilter) player(v View, p PlayerID) (Recipient, bool) {
	return RecipientPlayer(p), f.Matches(v, p)
}

func (PlayerFilter) check() error { return nil }

func (f PlayerFilter) recipient(v View, r Recipient) (Recipient, bool) {
	return playerRecipient(f, v, r)
}
