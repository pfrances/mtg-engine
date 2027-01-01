package model

import "errors"

// PlayerRule is a kind of rule in force about players (613.10, 613.11), which says itself which players it is about.
type PlayerRule interface {
	RulesMod
	// About reports whether the rule is about the player, as the view sees it: for the rule's "you" (109.5).
	About(v View, p PlayerID) bool
}

// HandSize is a player's maximum hand size (402.2): a number of cards, or no maximum.
type HandSize struct {
	Cards     int
	NoMaximum bool
}

// HandSizeRule is a rule in force about the maximum hand size of players (402.2, 613.11): [NoMaximumHandSize], [SetMaximumHandSize] or [ModifyMaximumHandSize].
// A player's maximum hand size is seven, changed by each rule about them in timestamp order (613.11), each applying to what the earlier ones made it:
// Reliquary Tower then Null Profusion give a maximum of two cards, Null Profusion then Reliquary Tower no maximum (Null Profusion's ruling of 2009-10-01).
type HandSizeRule interface {
	PlayerRule
	// Apply returns the maximum hand size the rule makes of the one the earlier rules made.
	Apply(s HandSize) HandSize
}

// NoMaximumHandSize is "[Players] have no maximum hand size" (402.2): Reliquary Tower's "You have no maximum hand size" is [You].
// A later rule that increases or reduces the maximum gives none back, and one that says what it is does (Praetor's Counsel's ruling of 2011-06-01).
type NoMaximumHandSize struct{ Players PlayerFilter }

func (NoMaximumHandSize) isRulesMod() {} // 402.2, 613.11

// About reports whether the rule is about the player.
func (r NoMaximumHandSize) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// Apply returns no maximum.
func (NoMaximumHandSize) Apply(HandSize) HandSize { return HandSize{NoMaximum: true} }

// SetMaximumHandSize is "[Players'] maximum hand size is N" (402.2): Null Profusion's "Your maximum hand size is two" is [You] with N 2.
type SetMaximumHandSize struct {
	Players PlayerFilter
	N       int
}

func (SetMaximumHandSize) isRulesMod() {} // 402.2, 613.11

// About reports whether the rule is about the player.
func (r SetMaximumHandSize) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// Apply returns a maximum of N cards.
func (r SetMaximumHandSize) Apply(HandSize) HandSize { return HandSize{Cards: r.N} }

// ModifyMaximumHandSize is "[Players'] maximum hand size is increased by By", or reduced by -By (402.2):
// Gnat Miser's "Each opponent's maximum hand size is reduced by one" is [AnOpponent] with By -1.
type ModifyMaximumHandSize struct {
	Players PlayerFilter
	By      int
}

func (ModifyMaximumHandSize) isRulesMod() {} // 402.2, 613.11

// About reports whether the rule is about the player.
func (r ModifyMaximumHandSize) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// Apply returns the maximum increased by By cards, or no maximum if there is none.
func (r ModifyMaximumHandSize) Apply(s HandSize) HandSize {
	if !s.NoMaximum {
		s.Cards += r.By
	}
	return s
}

// AdditionalLandPlays is "[Players] may play N additional lands" (305.2): Exploration's "You may play an additional land on each of your turns" is [You] with N 1.
// The number of lands a player can play in a turn is one, plus the N of every such rule about them (305.2a); which lands, and from where, is [LandPermission]'s to say.
type AdditionalLandPlays struct {
	Players PlayerFilter
	N       int
}

func (AdditionalLandPlays) isRulesMod() {} // 305.2, 613.11

// About reports whether the rule is about the player.
func (r AdditionalLandPlays) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

func (r AdditionalLandPlays) check() error {
	if r.N < 1 {
		return errors.New("a rule that lets players play no additional land") // 305.2
	}
	return nil
}

// CantGainLife is "[Players] can't gain life" (119.7): a gain of life they would have doesn't happen, so a replacement effect that would replace it does nothing,
// and a cost that has them gain life can't be paid.
type CantGainLife struct{ Players PlayerFilter }

func (CantGainLife) isRulesMod() {} // 119.7, 613.11

// About reports whether the rule is about the player.
func (r CantGainLife) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// CantLoseLife is "[Players] can't lose life" (119.8): a loss of life they would have doesn't happen, and a cost that has them pay life can't be paid,
// paying life being losing it (119.4), but for 0 life, which can always be paid (118.3b).
type CantLoseLife struct{ Players PlayerFilter }

func (CantLoseLife) isRulesMod() {} // 119.8, 613.11

// About reports whether the rule is about the player.
func (r CantLoseLife) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// LifeTotalCantChange returns "[Players'] life total can't change": they can't gain or lose life, as Platinum Emperion's reminder text says.
func LifeTotalCantChange(players PlayerFilter) []ScopedRulesMod {
	return []ScopedRulesMod{{Mod: CantGainLife{Players: players}}, {Mod: CantLoseLife{Players: players}}}
}

// CantLoseGame is "[Players] can't lose the game" (101.2): Platinum Angel's "You can't lose the game" is [You]. Neither the state-based actions (704.5a-c, 704.6c)
// nor an effect (104.3e) makes such a player lose; they can still concede (104.3a).
type CantLoseGame struct{ Players PlayerFilter }

func (CantLoseGame) isRulesMod() {} // 101.2, 613.11

// About reports whether the rule is about the player.
func (r CantLoseGame) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// CantWinGame is "[Players] can't win the game" (101.2): Platinum Angel's "your opponents can't win the game" is [AnOpponent].
// An effect that says such a player wins does nothing (104.2b); they still win once their opponents have all left the game, which overrides it (104.2a).
type CantWinGame struct{ Players PlayerFilter }

func (CantWinGame) isRulesMod() {} // 101.2, 613.11

// About reports whether the rule is about the player.
func (r CantWinGame) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// CantGetCounters is "[Players] can't get [kind] counters" (122.1): Melira, Sylvok Outcast's "You can't get poison counters" is [You] with [CounterKindPoison].
// The counters aren't put, and no replacement effect of counters put sees them (614.17c); those the player already has stay (Melira's ruling of 2011-06-01).
type CantGetCounters struct {
	Players PlayerFilter
	Kind    CounterKind
}

func (CantGetCounters) isRulesMod() {} // 122.1, 613.11

// About reports whether the rule is about the player.
func (r CantGetCounters) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

func (r CantGetCounters) check() error {
	if r.Kind == 0 {
		return errors.New("a rule about counters a player can't get without their kind (#713)") // 122.1
	}
	return nil
}

// PlayerKeywords is "[Players] have [keywords]" (613.10): Leyline of Sanctity's "You have hexproof" (702.11c), True Believer's "You have shroud" (702.18a).
// A player has the keyword abilities every such rule about them gives, which only targeting reads: hexproof and shroud are those a player can have here ([checkStaticRule]).
type PlayerKeywords struct {
	Players  PlayerFilter
	Keywords KeywordSet
}

func (PlayerKeywords) isRulesMod() {} // 613.10

// About reports whether the rule is about the player.
func (r PlayerKeywords) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

func (r PlayerKeywords) check() error {
	if r.Keywords == 0 || r.Keywords&^keywordsAPlayerCanHave != 0 {
		return errors.New("a rule that gives players no keyword, or one other than hexproof and shroud, which targeting is the one thing to read for a player") // 702.11c, 702.18a
	}
	return nil
}

// SpendMana is "[Players] may spend mana as though it were mana of [any color or type]" (609.4b): Chromatic Orrery's "You may spend mana as though it were mana of any color"
// is [You] with [SpendAsThoughAnyColor]. It is about every cost they pay with mana: a spell's, an activated ability's, one a resolution asks for.
// A rule that says it only of some costs, "to cast creature spells", isn't one: a permission to cast says it of the spells it allows ([CastPermission].Spend).
type SpendMana struct {
	Players  PlayerFilter
	AsThough SpendAsThough
}

func (SpendMana) isRulesMod() {} // 609.4b, 613.11

// About reports whether the rule is about the player.
func (r SpendMana) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

func (r SpendMana) check() error {
	if r.AsThough != SpendAsThoughAnyColor && r.AsThough != SpendAsThoughAnyType {
		return errors.New("a rule about spending mana that says neither any color nor any type") // 609.4b
	}
	return nil
}

// KeepUnspentMana is "[Players] don't lose unspent [color] mana as steps and phases end" (106.4, 500.5): Leyline Tyrant's "You don't lose unspent red mana" is [You]
// with [ColorRed]. It is about the mana in their pool, restricted or not, the cleanup step included.
type KeepUnspentMana struct {
	Players PlayerFilter
	Color   Color
}

func (KeepUnspentMana) isRulesMod() {} // 500.5, 613.11

// About reports whether the rule is about the player.
func (r KeepUnspentMana) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

func (r KeepUnspentMana) check() error {
	if r.Color < ColorWhite || r.Color > ColorColorless {
		return errors.New("a rule about keeping unspent mana that says no type of mana") // 106.1b
	}
	return nil
}

// UnspentManaBecomesColorless is "If [players] would lose unspent mana, that mana becomes colorless instead" (500.5, 614.1a): Omnath, Locus of the Void's is [You].
// It replaces the loss alone: mana they don't lose ([KeepUnspentMana]) keeps its type.
type UnspentManaBecomesColorless struct{ Players PlayerFilter }

func (UnspentManaBecomesColorless) isRulesMod() {} // 500.5, 613.11

// About reports whether the rule is about the player.
func (r UnspentManaBecomesColorless) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// MayLookAtTopCard is "[Players] may look at the top card of their library any time" (401.5): Bolas's Citadel's "You may look at the top card of your library any time" is [You].
// It shows each of those players the top card of their own library, and nobody else.
type MayLookAtTopCard struct{ Players PlayerFilter }

func (MayLookAtTopCard) isRulesMod() {} // 401.5, 613.11

// About reports whether the rule is about the player.
func (r MayLookAtTopCard) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }

// TopCardRevealed is "[Players] play with the top card of their library revealed" (401.5): Garruk's Horde's "Play with the top card of your library revealed" is [You].
// It shows the top card of each of those players' libraries to every player.
type TopCardRevealed struct{ Players PlayerFilter }

func (TopCardRevealed) isRulesMod() {} // 401.5, 613.11

// About reports whether the rule is about the player.
func (r TopCardRevealed) About(v View, p PlayerID) bool { return r.Players.Matches(v, p) }
