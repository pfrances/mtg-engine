package model

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing. Its methods are those of [Seen].
type View struct{ seen }

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game. Its methods are those of [Seen] and [Resolving].
type Ctx struct {
	View
	resolving
}

type (
	seen      = Seen
	resolving = Resolving
)

// NewView returns the view of what the engine shows.
func NewView(s Seen) View { return View{s} }

// NewCtx returns the Ctx of what the engine shows and does.
func NewCtx(s Seen, r Resolving) Ctx { return Ctx{View{s}, r} }

// Choosable is what a player can be had choose among (608.2d).
type Choosable interface{ ObjectID | PlayerID }

// Choose has the player choose one of those given as the spell or ability resolves (608.2d).
func (c Ctx) Choose[T Choosable](p PlayerID, among []T) (chosen T, ok bool) {
	return c.choose(p, among, false)
}

// MayChoose has the player choose one of those given or none.
func (c Ctx) MayChoose[T Choosable](p PlayerID, among []T) (chosen T, ok bool) {
	return c.choose(p, among, true)
}

func (c Ctx) choose[T Choosable](p PlayerID, among []T, mayChooseNone bool) (chosen T, ok bool) {
	options := make([]Option, len(among))
	for i, o := range among {
		switch o := any(o).(type) {
		case ObjectID:
			options[i].Object = o
		case PlayerID:
			options[i].Player = o
		}
	}
	i, ok := c.ChooseIndex(p, options, mayChooseNone)
	if !ok {
		return chosen, false
	}
	return among[i], true
}

// Option is an object or a player that a player can choose as a spell or ability resolves (608.2d).
type Option struct {
	Object ObjectID // 0 for a player
	Player PlayerID
}

// Seen is what the engine shows a card.
type Seen interface {
	// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
	You() PlayerID
	// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
	Source() ObjectID
	// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
	Object(id ObjectID) Object
	// Opponents returns your opponents still in the game, in turn order (102.3).
	Opponents() []PlayerID
	// Life returns the life total of the player (119.1).
	Life(p PlayerID) int
	// Permanents returns the permanents that match (110.1), in the order they entered the battlefield: "creatures you control".
	Permanents(f ObjectFilter) []ObjectID
	// Hand returns the cards in the player's hand that match (402.1): "land cards".
	Hand(p PlayerID, f ObjectFilter) []ObjectID
	// PoisonCounters returns the number of poison counters the player has (122.1f).
	PoisonCounters(p PlayerID) int
}

// Resolving is what the engine does for a card.
type Resolving interface {
	// X returns the value announced for X (107.3a); for an ability that triggered as its source entered, the one announced for the spell its source was (107.3m);
	// 0 for any other triggered ability.
	X() int
	// Target returns the target of the index, in the order of the target specs (115.1).
	Target(i int) Target
	// Legal reports whether the target of the index was still legal as the resolution began (608.2b); with a single target, it always was.
	Legal(i int) bool

	// ChooseIndex has the player choose one of the options, or none if they may; see [Ctx.Choose].
	ChooseIndex(p PlayerID, options []Option, mayChooseNone bool) (i int, ok bool)

	// The actions, each on all the players or objects given at once (608.2f), as a single event: what triggers on it sees it done to all of them (603.10a).
	// One given twice, as a target chosen for two instances of the word "target" (115.3), is acted on twice.
	// A negative number is 0 instead (107.1b). A player who has left the game (800.4a), an object that has ceased to exist (400.7)
	// and an object the action can't be done to are left out.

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
