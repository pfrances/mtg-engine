package model

// Replacement is a replacement effect (614.1) that watches for an event of type E, which it replaces in part or completely with another one:
// "If a card would be put into a graveyard from anywhere, exile it instead" (614.1a) and "[This permanent] enters tapped" (614.1c-d) watch for a zone change ([ProposedZoneChange]),
// Vorinclex's "put twice that many of each of those kinds of counters" for counters put ([ProposedCounters]), Tekuthal's "proliferate twice instead" for a player proliferating ([ProposedProliferate]),
// Eon Hub's "players skip their upkeep steps" for a step that would begin ([ProposedStep]),
// Alhammarret's Archive's "you gain twice that much life instead" for life that would be gained ([ProposedLifeGain]) and "draw two cards instead" for a draw ([ProposedDraw]), Bloodletter of Aclazotz's "they lose twice that much life instead" for life that would be lost ([ProposedLifeLoss]),
// Twinflame Tyrant's "it deals double that damage instead" and every prevention effect (615.1) for damage that would be dealt ([ProposedDamage]),
// Anointed Procession's "it creates twice that many of those tokens instead" for tokens that would be created ([ProposedTokens]).
// It applies to the event Applies reports, which Modify then changes; each applies once at most to a given event (614.5), and the replacements
// that apply to the same event are applied in the order of 616.1, which the Kind decides first, then the player who controls what the event affects ([Proposed]).
//
// Applies and Modify read the game from the source of the effect, for its controller (109.5): the card's own source is itself, a permanent's
// static ability's is the permanent, a permission's is what has the permission, a resolution's is the spell or ability that resolved. They are deterministic and keep no state, as a resolution's effect is.
// Modify may also have a player make a choice or a payment as it applies ([Replacing]); Applies chooses nothing.
type Replacement[E Proposed] struct {
	// Text is the text of the effect, which its controller, or the player who chooses the one to apply (616.1), is shown.
	Text    string
	Kind    ReplacementKind
	Applies func(v View, e E) bool
	Modify  func(r Replacing, e E) E
	// May is what its controller chooses whether to do as the effect would apply, for an optional one ("may ... instead"): one they decline leaves the event as it is.
	// The zero value is an effect that applies whenever it can.
	May Action
	// This reports whether it watches for the events of its own object only: a card's own, "If [this] would be put into a graveyard from anywhere",
	// "[This permanent] enters tapped" (113.6b, 113.6h), which functions as the object is entering the battlefield, read as it would exist there (614.12).
	// Applies doesn't test that the object is its source: the engine offers it no other object's.
	This bool
	// PreventsAll reports whether it is a prevention effect that prevents all of any damage it applies to (615.1), as [PreventDamage] builds it: what the engine reads
	// to tell, before the damage is dealt, that none of it would be. A shield's effect is one too, which prevents no more than what is left of it (615.7).
	PreventsAll bool
}

func (Replacement[E]) isReplacementEffect() {}

// WatchesItself reports whether it watches for the events of its own object only (This).
func (r Replacement[E]) WatchesItself() bool { return r.This }

// Replacing is the game as a replacement effect sees it as it modifies an event (614.6): from its source, for its controller, as a [View] does,
// with the choices and payments the effect has a player make as it applies. One that modifies how a permanent enters has them made before it enters (614.12a):
// "As this land enters, you may pay 3 life. If you don't, it enters tapped." The choices are about the object the event affects.
type Replacing interface {
	View
	// MayPayLife has the player pay n life if they choose to, and reports whether they do, as [Ctx.MayPayLife] does: they can't if they have less (119.4), or can't lose life (119.8).
	MayPayLife(p PlayerID, n int) bool
	// MayChooseObject has the player choose one of the objects among those the [Matching] is about, or none; ok is false if they choose none, or there is none.
	// It is about the permanents, the cards in graveyards or both, as its zones say. Its filter is read for the player who chooses, its "you": "a creature you control"
	// is one of theirs, whoever controls the effect. They are those that were there before the event: a choice made as a permanent enters is made before it enters
	// (614.12a), so not among those entering with it.
	MayChooseObject(p PlayerID, purpose Purpose, among Matching) (chosen ObjectID, ok bool)
	// MayReveal has the player reveal a card of their hand that matches, if they choose to (701.20a), and reports whether they do; they are asked nothing if none matches.
	MayReveal(p PlayerID, f ObjectFilter) bool
	// ChooseCreatureType has the player choose a creature type (205.3m), any of them, and returns it; "" if they make no choice.
	ChooseCreatureType(p PlayerID) string
	// ChooseColor has the player choose one of the five colors (105.4).
	ChooseColor(p PlayerID) Color
	// ChooseOption has the player choose one of the options, of which there is at least one, and returns its index, as [Ctx.ChooseOption] does.
	ChooseOption(p PlayerID, purpose Purpose, options ...string) int
}

// Proposed is an event that would happen, as the replacement effects that watch for it see it (614.1): the type of event a [Replacement] replaces,
// each as the replacements that apply to it so far have made it (616.1f). A new kind of event is a type added here.
// TODO(#428): destroying (614.8) isn't an event a replacement can watch.
type Proposed interface {
	ProposedZoneChange | ProposedCounters | ProposedProliferate | ProposedDamage | ProposedStep | ProposedLifeGain | ProposedLifeLoss | ProposedDraw | ProposedTokens
	// Affected returns what the event affects (616.1): the object, whose controller, or owner if it has none, chooses the order of the replacements that apply to it,
	// or 0 and the player who does, for an event that affects a player.
	Affected() (ObjectID, PlayerID)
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
	// ReplacementKindPrevention is a prevention effect (615.1a: one that says "prevent"), which watches for damage that would be dealt ([ProposedDamage]) and is chosen
	// as any other is (616.1e). What its Modify takes off the amount is the damage it prevents, which the engine limits: none of damage that can't be prevented (615.12).
	// A shield's prevents no more than what is left of it ([PreventTheNext]), which the damage it prevents then reduces (615.7).
	ReplacementKindPrevention
)

// ProposedZoneChange is a zone change that would happen (400.7), as the replacements that apply to it so far have made it (616.1f):
// the object, the zone it is in and the zone it would be put into, and how it would enter there.
type ProposedZoneChange struct {
	Object ObjectID
	From   Zone
	To     Zone
	// Controller is the player who would control it on the battlefield or the stack (108.4, 110.2); in another zone, an object is its owner's (108.4a, 400.3).
	Controller PlayerID
	// Tapped reports whether it would enter the battlefield tapped (110.5b).
	Tapped bool
	// Position is where in its owner's library it would be put (401.4, 401.7); it means nothing for another zone.
	Position LibraryPosition
	// Counters are the counters it would enter the battlefield with besides those the rules give it (614.1c): "enters with N additional +1/+1 counters".
	// They are put on it as it enters, through the replacement effects of counters put (122.6), with the loyalty counters a planeswalker enters with (306.5b).
	Counters Counters
	// AsCopy is the copy effect it would enter the battlefield with (614.1c, 707.5): what it copies and how, chosen before it enters (614.12a). nil for none.
	AsCopy *EntersAsCopy
	// Discard is what has its owner discard it, if moving it from their hand is a discard (701.9a); 0 otherwise.
	Discard DiscardCause
	// Chosen is what it chooses as it enters (614.12a), which it has once on the battlefield.
	Chosen Chosen
	// ExiledThisWay marks a discard that the card's own replacement effect has exile it, for its linked ability (607.2b): madness's (702.35a).
	ExiledThisWay bool
	// Creates are the tokens the replacement effects applied to the move have their controllers create with it (614.6): "instead exile that card and create a 2/2 black
	// Zombie creature token". They are created once the moves of the event are made, and their creation is itself an event ([ProposedTokens], 614.16).
	Creates []TokenCreation
}

// TokenCreation is the creating of tokens of one definition by a player (111.2). It can't hold a token of a card's name (111.11), which only [Ctx.CreateTokensByName] creates.
type TokenCreation struct {
	Player PlayerID
	Token  Token
	Count  int
}

// Affected returns the object that would move (616.1).
func (c ProposedZoneChange) Affected() (ObjectID, PlayerID) { return c.Object, 0 }

// ProposedCounters is the putting of counters on a permanent or a player that would happen (122.6), as the replacements that apply to it so far have made it:
// "put twice that many of each of those kinds of counters on that permanent or player instead".
type ProposedCounters struct {
	// Putter is the player who puts the counters (122.6a): the controller of the spell or ability whose effect puts them, of the source of the damage that gives them (120.3b, 702.164c),
	// or the player who proliferates.
	Putter PlayerID
	// Object is the permanent that would get them, 0 if a player would.
	Object ObjectID
	// Player is the player who would get them; it means nothing if Object is set.
	Player PlayerID
	// Counters are how many of each kind, all put at once.
	Counters Counters
}

// Affected returns the permanent that would get the counters, or the player if no permanent would (616.1).
func (c ProposedCounters) Affected() (ObjectID, PlayerID) {
	if c.Object != 0 {
		return c.Object, 0
	}
	return 0, c.Player
}

// ProposedProliferate is a player proliferating (701.34) that would happen, as the replacements that apply to it so far have made it:
// "If you would proliferate, proliferate twice instead".
type ProposedProliferate struct {
	Player PlayerID
	// Times is how many times the player proliferates, each with its own choices.
	Times int
}

// Affected returns the player who would proliferate (616.1).
func (p ProposedProliferate) Affected() (ObjectID, PlayerID) { return 0, p.Player }

// ProposedStep is a step of a player's turn that would begin, as the replacements that apply to it so far have made it: "skip your draw step" (614.1b, 500.11).
type ProposedStep struct {
	Step Step
	// Player is the player whose turn it is.
	Player PlayerID
	// Skipped reports whether the step doesn't happen: nothing of it does (614.10).
	Skipped bool
}

// Affected returns the player whose step would begin (616.1).
func (s ProposedStep) Affected() (ObjectID, PlayerID) { return 0, s.Player }

// SkipStep returns the replacement effect "[Players] skip their [step] steps" (614.1b, 614.10), with its text.
func SkipStep(text string, whose PlayerFilter, step Step) Replacement[ProposedStep] {
	return Replacement[ProposedStep]{
		Text:    text,
		Applies: func(v View, s ProposedStep) bool { return s.Step == step && whose.Matches(v, s.Player) },
		Modify: func(_ Replacing, s ProposedStep) ProposedStep {
			s.Skipped = true
			return s
		},
	}
}

// ProposedDamage is damage that a source would deal to a player or a permanent (120.1), as the replacement and prevention effects that apply to it so far have made it (120.4b):
// "it deals double that damage instead", "prevent all damage that would be dealt to you". Damage that one action deals at once is one such event for each source and recipient (120.2, 510.2).
type ProposedDamage struct {
	// Source is the object that would deal it (120.1).
	Source ObjectID
	To     Recipient
	// Amount is how much would be dealt: damage left at 0, as by an effect that prevents all of it, isn't dealt (615.6, 120.8).
	Amount int
	// Combat reports whether it is combat damage (510.2).
	Combat bool
}

// Affected returns the permanent that would be dealt the damage, whose controller chooses the order of the effects that apply to it, or the player who would (616.1).
func (d ProposedDamage) Affected() (ObjectID, PlayerID) {
	if id, ok := d.To.Object(); ok {
		return id, 0
	}
	p, _ := d.To.Player()
	return 0, p
}

// PreventDamage returns the prevention effect "Prevent all damage that would be dealt [as applies says]" (615.1), with its text.
func PreventDamage(text string, applies func(v View, d ProposedDamage) bool) Replacement[ProposedDamage] {
	return Replacement[ProposedDamage]{Text: text, Kind: ReplacementKindPrevention, Applies: applies, Modify: preventAll, PreventsAll: true}
}

// PreventTheNext returns "Prevent the next n damage that would be dealt to [the recipient] this turn" (615.7), with its text: the continuous effect of a resolution that is
// a shield around the recipient, which prevents each 1 damage that would be dealt to it until it has prevented n, and then ends (615.3). The shield is the one replacement
// effect of the effect, as only this builds one, and the whole of it: a card that needs something else beside it creates that as an effect of its own.
// A shield of no damage prevents nothing: "the next X damage" with X = 0 is no effect, an empty [Continuous]. So is one around no recipient, the zero [Recipient],
// "no one", which only a bug in a card passes: it watches nothing rather than every object and player.
func PreventTheNext(text string, n int, to Recipient) Continuous {
	s := ScopedReplacement{Shield: n, Effect: PreventDamage(text, func(View, ProposedDamage) bool { return true })}
	id, isObject := to.Object()
	p, isPlayer := to.Player()
	switch {
	case n <= 0:
		return Continuous{}
	case isObject:
		s.Affected = TheseObjects{id}
	case isPlayer:
		s.Players = []PlayerID{p}
	default:
		return Continuous{}
	}
	return Continuous{Replacements: []ScopedReplacement{s}}
}

// preventAll prevents all the damage (615.1).
func preventAll(_ Replacing, d ProposedDamage) ProposedDamage {
	d.Amount = 0
	return d
}

// EntersAsCopy is the copy effect a permanent enters the battlefield with (614.1c, 707.5), as an "enters as a copy" replacement effect has made it:
// "You may have [this] enter as a copy of a creature you control, except ...".
type EntersAsCopy struct {
	// Of is the permanent, or the card in a graveyard, it copies.
	Of ObjectID
	// Except is the exception to the copying process (707.9), which modifies the copiable values the copy acquires (707.9b), as a name, or adds an ability to them (707.9a).
	// It changes the values it is given, a copy of those of what it copies: it must clone what it adds to. nil for none.
	Except func(v *CopiableValues)
	// Until is how long it is a copy, "until end of turn" (611.2a); the zero [Duration] for as long as it is that permanent.
	Until Duration
	// Lasting is, under a copy until a point, the copy effect with no duration that applied to the permanent's entering before it, as that of a card it copied, whose
	// values it has again once this one ends (611.2a); nil for none.
	Lasting *EntersAsCopy
}

// then returns the copy effect a permanent enters with once next applies after c, nil for none: next, with the lasting one that stays under it, if it ends.
func (c *EntersAsCopy) then(next EntersAsCopy) *EntersAsCopy {
	if c != nil && next.Until.Point != 0 {
		next.Lasting = c
		if c.Until.Point != 0 {
			next.Lasting = c.Lasting
		}
	}
	return &next
}

// MayEnterAsCopy returns "You may have [this permanent] enter as a copy of [something], except ..." (614.1c, 707.5), a card's own ability:
// as it applies, before it enters (614.12a), the player it would enter under the control of may choose a permanent on the battlefield that matches of,
// and it enters as a copy of it (616.1c), with the copy's own replacement effects that modify how it enters (707.5, 614.12), one that has it enter as a copy among them.
func MayEnterAsCopy(text string, of ObjectFilter, except func(v *CopiableValues)) Static {
	return mayEnterAsCopy(text, Matching{Filter: of}, Duration{}, except)
}

// MayEnterAsCopyUntil returns "As [this permanent] enters, you may have it become a copy of [something] until [end of turn], except ..." (614.1c, 707.5):
// [MayEnterAsCopy] for a copy that ends at the point, the permanent being from then on what it was without it (611.2a, 514.2): itself, or the copy it would enter as
// by the effects that applied before ([EntersAsCopy].Lasting).
func MayEnterAsCopyUntil(until Duration, text string, of ObjectFilter, except func(v *CopiableValues)) Static {
	return mayEnterAsCopy(text, Matching{Filter: of}, until, except)
}

// MayEnterAsCopyOfCard returns "You may have [this permanent] enter as a copy of [a card] in a graveyard, except ..." (614.1c, 707.5):
// [MayEnterAsCopy] for the cards of every graveyard that match of.
func MayEnterAsCopyOfCard(text string, of ObjectFilter, except func(v *CopiableValues)) Static {
	return mayEnterAsCopy(text, Matching{Zones: NewZoneSet(ZoneGraveyard), Filter: of}, Duration{}, except)
}

// mayEnterAsCopy returns "You may have [this permanent] enter as a copy of [one of among], except ...".
func mayEnterAsCopy(text string, among Matching, until Duration, except func(v *CopiableValues)) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Kind:    ReplacementKindCopy,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			if id, ok := r.MayChooseObject(m.Controller, Purpose{Action: ActionCopy}, among); ok {
				m.AsCopy = m.AsCopy.then(EntersAsCopy{Of: id, Except: except, Until: until})
			}
			return m
		},
	})
}

// ExileInsteadOfGraveyard returns "If [this] would be put into a graveyard from anywhere, exile it instead" (614.1a), the ability of the back face of a card with disturb (702.146):
// it functions everywhere (113.6b), so it applies however the face that has it is put into a graveyard, from the stack too, while it has the ability (613.1f).
func ExileInsteadOfGraveyard() Static {
	return itsOwn(EveryZone, Replacement[ProposedZoneChange]{
		Text:    "If this would be put into a graveyard from anywhere, exile it instead.",
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneGraveyard },
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.To = ZoneExile
			return m
		},
	})
}

// EntersTapped returns "[This permanent] enters tapped" (614.1c), a card's own ability, which functions as it enters the battlefield (113.6h).
func EntersTapped() Static { return itsOwn(0, entersTapped("This enters tapped.", nil)) }

// EntersTappedUnless returns "[This permanent] enters tapped unless you control [something]" (614.1c): [EntersTappedUnlessYouControl] of one.
func EntersTappedUnless(text string, controls ObjectFilter) Static {
	return EntersTappedUnlessYouControl(text, 1, controls)
}

// EntersTappedUnlessYouControl returns "[This permanent] enters tapped unless you control [n or more of something]" (614.1c), a card's own ability:
// it enters untapped if the player it enters under the control of controls n permanents that match controls, who isn't always the player the view is for.
// The permanent itself isn't one of them, as it isn't on the battlefield yet (614.12).
func EntersTappedUnlessYouControl(text string, n int, controls ObjectFilter) Static {
	return itsOwn(0, entersTapped(text, func(v View, m ProposedZoneChange) bool {
		return controlledBy(v, m.Controller, controls) >= n
	}))
}

// EntersTappedUnlessYouControlAtMost returns "[This permanent] enters tapped unless you control [n or fewer of something]" (614.1c), as [EntersTappedUnlessYouControl]
// does for "n or more".
func EntersTappedUnlessYouControlAtMost(text string, n int, controls ObjectFilter) Static {
	return itsOwn(0, entersTapped(text, func(v View, m ProposedZoneChange) bool {
		return controlledBy(v, m.Controller, controls) <= n
	}))
}

// controlledBy is the number of permanents player p controls that match f.
func controlledBy(v View, p PlayerID, f ObjectFilter) int {
	n := 0
	for _, id := range v.Permanents(f) {
		if v.Object(id).Controller == p {
			n++
		}
	}
	return n
}

// EntersTappedUnlessOpponents returns "[This permanent] enters tapped unless you have [n] or more opponents" (614.1c), a card's own ability, with its text:
// it enters untapped if the player it enters under the control of has n of them, every other player still in the game (102.3, 800.4a).
func EntersTappedUnlessOpponents(text string, n int) Static {
	return itsOwn(0, entersTapped(text, func(v View, m ProposedZoneChange) bool {
		opponents := 0
		for _, p := range v.Players() {
			if p != m.Controller {
				opponents++
			}
		}
		return opponents >= n
	}))
}

// entersTapped is the replacement effect of "[This permanent] enters tapped", unless it holds of the move; nil holds of none.
func entersTapped(text string, unless func(v View, m ProposedZoneChange) bool) Replacement[ProposedZoneChange] {
	return Replacement[ProposedZoneChange]{
		Text: text,
		Applies: func(v View, m ProposedZoneChange) bool {
			return m.To == ZoneBattlefield && !m.Tapped && (unless == nil || !unless(v, m))
		},
		Modify: func(_ Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Tapped = true
			return m
		},
	}
}

// EntersWithCounters returns "[This permanent] enters with [n counters of the kind] on it" (614.1c), a card's own ability:
// they are put on it as it enters ([ProposedZoneChange].Counters), through the replacement effects of counters put (122.6).
func EntersWithCounters(text string, kind CounterKind, n int) Static {
	return entersWithCounters(text, kind, func(Replacing) int { return n })
}

// EntersWithXCounters returns "[This permanent] enters with X counters of the kind on it" (614.1c), X being the value announced for the spell it was (107.3m).
func EntersWithXCounters(text string, kind CounterKind) Static {
	return entersWithCounters(text, kind, Replacing.X)
}

// EntersWithKickerCounters returns "[This permanent] enters with a counter of the kind on it for each time it was kicked" (614.1c, 702.33d).
func EntersWithKickerCounters(text string, kind CounterKind) Static {
	return entersWithCounters(text, kind, func(r Replacing) int { return r.Object(r.Source()).OptionalPaid.Kicked })
}

// entersWithCounters is the replacement effect of "[This permanent] enters with counters of the kind on it", as many as count tells as it applies.
func entersWithCounters(text string, kind CounterKind, count func(Replacing) int) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			m.Counters = m.Counters.With(kind, m.Counters.Of(kind)+count(r))
			return m
		},
	})
}

// EntersTappedUnlessYouPayLife returns "As [this permanent] enters, you may pay [n] life. If you don't, it enters tapped" (614.1c), a card's own ability, as a shock land's,
// with its text: the player it would enter under the control of chooses as it enters whether to pay, before it enters (614.12a). It applies to one entering tapped anyway too,
// as Farseek puts a land: the player may still pay.
func EntersTappedUnlessYouPayLife(text string, n int) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			if !r.MayPayLife(m.Controller, n) {
				m.Tapped = true
			}
			return m
		},
	})
}

// EntersTappedUnlessYouReveal returns "As [this permanent] enters, you may reveal a [card] from your hand. If you don't, it enters tapped" (614.1c), a card's own ability,
// with its text: the player it would enter under the control of chooses as it enters whether to reveal one of the cards, before it enters (614.12a).
// It applies to one entering tapped anyway too, as [EntersTappedUnlessYouPayLife] does: the player may still reveal.
func EntersTappedUnlessYouReveal(text string, cards ObjectFilter) Static {
	return itsOwn(0, Replacement[ProposedZoneChange]{
		Text:    text,
		Applies: func(_ View, m ProposedZoneChange) bool { return m.To == ZoneBattlefield },
		Modify: func(r Replacing, m ProposedZoneChange) ProposedZoneChange {
			if !r.MayReveal(m.Controller, cards) {
				m.Tapped = true
			}
			return m
		},
	})
}

// itsOwn returns the static ability of an object that generates the replacement effect, which watches for that object's zone changes only (113.6b, 113.6h),
// functioning in the zones, or the usual ones for none (113.6).
func itsOwn(zones ZoneSet, r Replacement[ProposedZoneChange]) Static {
	r.This = true
	return Static{Zones: zones, Effect: Continuous{Replacements: []ScopedReplacement{{Effect: r}}}}
}

// ProposedLifeGain is a player gaining life (119.3) that would happen, as the replacements that apply to it so far have made it.
// A player who can't gain life has none (119.7, 614.17c).
type ProposedLifeGain struct {
	Player PlayerID
	Amount int
}

// Affected returns the player who would gain the life (616.1).
func (g ProposedLifeGain) Affected() (ObjectID, PlayerID) { return 0, g.Player }

// ProposedLifeLoss is a player losing life (119.3) that would happen, by damage (120.4c), by paying it (119.4) or by an effect, as the replacements that apply to it
// so far have made it. A player who can't lose life loses none (119.8, 614.17c).
type ProposedLifeLoss struct {
	Player PlayerID
	Amount int
}

// Affected returns the player who would lose the life (616.1).
func (l ProposedLifeLoss) Affected() (ObjectID, PlayerID) { return 0, l.Player }

// ProposedDraw is a player drawing that would happen (121.1), as the replacements that apply to it so far have made it (614.11):
// each card an instruction has a player draw is a draw of its own (121.2).
type ProposedDraw struct {
	Player PlayerID
	// Cards is how many cards the player draws, one at a time (121.2): 1 until a replacement has them draw more instead, each of which is then a draw of its own.
	Cards int
	// Instead is what the player does instead of drawing (614.6), nil while they draw.
	Instead *RevealUntil
	// FirstOfDrawStep reports whether the card would be the first the player draws in a draw step of theirs (504.1).
	FirstOfDrawStep bool
}

// RevealUntil is revealing cards from the top of your library until you reveal one the filter matches, putting that card into your hand and the other cards
// revealed this way on the bottom of your library in a random order (701.20a). The card isn't drawn (121.5).
type RevealUntil struct{ Card ObjectFilter }

// Affected returns the player who would draw (616.1).
func (d ProposedDraw) Affected() (ObjectID, PlayerID) { return 0, d.Player }

// ProposedTokens is a player creating tokens that would happen (111.2, 701.7a), as the replacements that apply to it so far have made it: "If an effect would create
// one or more tokens under your control, it creates twice that many of those tokens instead". They apply to the tokens an effect of a spell or ability creates,
// and to those a replacement effect does (614.16); a copy of a permanent spell isn't created (111.13).
type ProposedTokens struct {
	Player PlayerID
	// Counts is how many tokens of each set the player would create, all at once. Each set is of tokens that are alike and enter alike: copies of one object
	// attacking one player and copies of it attacking another are two sets.
	Counts []int
}

// Affected returns the player who would create the tokens (616.1).
func (t ProposedTokens) Affected() (ObjectID, PlayerID) { return 0, t.Player }

// Times returns the creation of n times as many tokens of each set, leaving this one as it is.
func (t ProposedTokens) Times(n int) ProposedTokens {
	counts := make([]int, len(t.Counts))
	for i, c := range t.Counts {
		counts[i] = c * n
	}
	t.Counts = counts
	return t
}
