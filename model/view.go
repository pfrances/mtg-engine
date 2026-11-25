package model

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing.
type View interface {
	// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
	You() PlayerID
	// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
	Source() ObjectID
	// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
	Object(id ObjectID) Object
	// CopiableValues returns the copiable values of the object (707.2, 613.2c), which a copy of it has: none of its counters, nor what the effects that aren't copy effects make of it.
	// For an ability, and what isn't an object, they are the zero value, which no card has.
	CopiableValues(id ObjectID) CopiableValues
	// Opponents returns your opponents still in the game, in turn order (102.3).
	Opponents() []PlayerID
	// Life returns the life total of the player (119.1).
	Life(p PlayerID) int
	// Permanents returns the permanents that match (110.1), in the order they entered the battlefield: "creatures you control".
	Permanents(f ObjectFilter) []ObjectID
	// Hand returns the cards in the player's hand that match (402.1): "land cards".
	Hand(p PlayerID, f ObjectFilter) []ObjectID
	// AttackingCreatures returns the attacking creatures (508.1k), in the order they were declared: those that have left combat since aren't (506.4).
	AttackingCreatures() []AttackingCreature
	// PoisonCounters returns the number of poison counters the player has (122.1f).
	PoisonCounters(p PlayerID) int
}

// AttackingCreature is a creature attacking (508.1k).
type AttackingCreature struct {
	Creature ObjectID
	// Attacked is the player, planeswalker or battle it is attacking (508.1b); neither once that has left the game or combat.
	// The rules say so of a planeswalker or battle (506.4c), and nothing of a player.
	Attacked Recipient
}

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game.
// Every choice made during the resolution is made through it. Once the resolution is over, it acts on nothing.
type Ctx interface {
	View

	// X returns the value announced for X (107.3a); for an ability that triggered as its source entered, the one announced for the spell its source was (107.3m);
	// 0 for any other triggered ability.
	X() int
	// Target returns the target of the index, in the order of the target specs (115.1).
	Target(i int) Target
	// Legal reports whether the target of the index was still legal as the resolution began (608.2b); with a single target, it always was.
	Legal(i int) bool

	// Choose has the player, or another for one who has left the game (800.4g), choose one of the objects as the spell or ability resolves (608.2d); ok is false if there is none.
	Choose(p PlayerID, among []ObjectID) (chosen ObjectID, ok bool)
	// MayChoose has the player, or another for one who has left the game (800.4g), choose one of the objects or none as the spell or ability resolves (608.2d); ok is false if they choose none.
	MayChoose(p PlayerID, among []ObjectID) (chosen ObjectID, ok bool)

	// The actions, each on all the players or objects given at once (608.2f), as a single event: what triggers on it sees it done to all of them (603.10a).
	// One given twice, as a target chosen for two instances of the word "target" (115.3), is acted on twice.
	// A negative number is 0 instead (107.1b). A player who has left the game (800.4a), an object that has ceased to exist (400.7)
	// and an object the action can't be done to are left out.

	// Affect has a continuous effect make the changes to the objects for the duration (611.2): "those creatures get +1/+1 until end of turn". It affects those objects only, whatever
	// they become (611.2c), and any number the changes use is worked out now (611.2d). [Ctx.Restrict] is for what modifies no characteristic. Changes that aren't ones, which [CheckChanges] says, do nothing.
	Affect(d Duration, ids []ObjectID, changes ...Change)
	// Restrict has a continuous effect restrict the permanents that match for the duration (509.1b): "creatures can't block this turn". As it modifies the rules of the game,
	// not characteristics, it also affects those that match later only (611.2c); [These] is the filter of given ones. Restrictions that aren't ones do nothing.
	Restrict(d Duration, f ObjectFilter, restrictions ...Restriction)
	// CreateTokens has you create n tokens of the values (701.7a, 111.3), under your control. Values no permanent has create none.
	CreateTokens(n int, v CopiableValues)
	// Draw has the players draw n cards each, the active player all of theirs first, then the others in turn order (121.2c).
	Draw(n int, players ...PlayerID)
	// Exile exiles the objects (406.2); an ability isn't one that can be.
	Exile(ids ...ObjectID)
	// GainLife has the players gain n life each (119.3).
	GainLife(n int, players ...PlayerID)
	// GetCounters has the players get n counters of the kind each (122.1).
	GetCounters(kind CounterKind, n int, players ...PlayerID)
	// LoseLife has the players lose n life each (119.3).
	LoseLife(n int, players ...PlayerID)
	// Proliferate has you proliferate (701.34a).
	Proliferate()
	// PutCounters puts n counters of the kind on each of the permanents (122.6).
	PutCounters(kind CounterKind, n int, ids ...ObjectID)
	// PutOntoBattlefield puts the cards onto the battlefield under your control; a permanent isn't one that can be.
	PutOntoBattlefield(ids ...ObjectID)
	// ReturnToHand returns the objects to their owners' hands; an ability isn't one that can be.
	ReturnToHand(ids ...ObjectID)
	// SacrificeChosen has each of the players sacrifice n of the permanents they control that match, for you, or all of them if there are fewer (701.21a):
	// each chooses theirs in APNAP order (101.4), then all are sacrificed at once (608.2e).
	SacrificeChosen(n int, f ObjectFilter, players ...PlayerID)
}
