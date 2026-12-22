package model

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing.
type View interface {
	// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
	You() PlayerID
	// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
	Source() ObjectID
	// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
	Object(id ObjectID) Object
	// Opponents returns your opponents still in the game (102.3), in APNAP order: the order in which they make their choices, if each does (101.4).
	Opponents() []PlayerID
	// Players returns the players still in the game, in APNAP order (101.4).
	Players() []PlayerID
	// InGame reports whether the player is in the game: one of its people (102.1) who has not left it (800.4). It builds nothing, unlike [View.Players].
	InGame(p PlayerID) bool
	// Life returns the life total of the player (119.1).
	Life(p PlayerID) int
	// Permanents returns the permanents that match (110.1), in the order they entered the battlefield: "creatures you control".
	Permanents(f ObjectFilter) []ObjectID
	// CanBeAttached reports whether the Aura or Equipment, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows, read for its controller
	// as it is now (702.5a, 303.4j), an Equipment to a creature (301.5), neither to itself. It is what [Ctx.Attach] checks: "another permanent it can enchant".
	CanBeAttached(attachment, to ObjectID) bool
	// Hand returns the cards in the player's hand that match (402.1): "land cards".
	Hand(p PlayerID, f ObjectFilter) []ObjectID
	// Graveyard returns the cards in the player's graveyard that match (404.1), the top one last: "creature cards".
	Graveyard(p PlayerID, f ObjectFilter) []ObjectID
	// PoisonCounters returns the number of poison counters the player has (122.1f).
	PoisonCounters(p PlayerID) int
	// X returns the value announced for X (107.3a), from the time it is, so that what can be targeted may depend on it (601.2b-c);
	// for an ability that triggered as its source entered, the one announced for the spell its source was (107.3m); 0 for any other triggered ability.
	X() int
	// SpellsCast returns how many spells the player has cast this turn (601.2i); one being cast isn't counted until it is cast, so "another spell" is SpellsCast(you) > 0.
	SpellsCast(p PlayerID) int
	// Paid returns the objects its caster sacrificed or chose as an additional cost, or its controller tapped as the cost of an ability, in order, as they were (608.2h):
	// for a spell or an activated ability on the stack; none for anything else.
	Paid() []ObjectID
}

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game.
// Every choice made during the resolution is made through it. Once the resolution is over, it acts on nothing.
type Ctx interface {
	View

	// The choices, which the player makes as the spell or ability resolves (608.2d), or another player for one who has left the game (800.4g).
	// They are for the purpose, which is what the player is told of them. What isn't given isn't an option; nothing is chosen if there are fewer options than must be.

	// Choose has the player choose one of the objects; ok is false if there is none.
	Choose(p PlayerID, purpose Purpose, among []ObjectID) (chosen ObjectID, ok bool)
	// MayChoose has the player choose one of the objects or none; ok is false if they choose none.
	MayChoose(p PlayerID, purpose Purpose, among []ObjectID) (chosen ObjectID, ok bool)
	// ChooseSome has the player choose at least and at most so many of the objects, or as many as there are if there are fewer: "any number of".
	ChooseSome(p PlayerID, purpose Purpose, least, most int, among []ObjectID) []ObjectID
	// ChoosePlayer has the player choose one of the players; ok is false if there is none.
	ChoosePlayer(p PlayerID, purpose Purpose, among []PlayerID) (chosen PlayerID, ok bool)
	// ChooseNumber has the player choose a number, at least and at most those (107.1c).
	ChooseNumber(p PlayerID, purpose Purpose, least, most int) int
	// ChooseColor has the player choose one of the colors (105.4).
	ChooseColor(p PlayerID, purpose Purpose) Color
	// ChooseOption has the player choose one of the options the text lists other than as modes, such as those of a vote (701.38b), and returns its index.
	ChooseOption(p PlayerID, purpose Purpose, options ...string) int
	// Order has the player put the objects in an order.
	Order(p PlayerID, purpose Purpose, ids []ObjectID) []ObjectID
	// May reports whether the player chooses to do what they may: "you may [do something]". What they then do is the instructions'.
	// Whether they can do it must be asked first, as they can't choose what is impossible.
	May(p PlayerID, purpose Purpose) bool
	// MayPay is [Ctx.May] for what is a cost, as the text goes on with "if you do", or "if you don't" (118.12), or says "unless you do" (118.12a):
	// a clause about the choice, whatever happens then. A player who has left the game doesn't pay (800.4f).
	MayPay(p PlayerID, purpose Purpose) bool

	// The actions, each on all the players or objects given at once (608.2f), as a single event: what triggers on it sees it done to all of them (603.10a).
	// One given twice, as a target chosen for two instances of the word "target" (115.3), is acted on twice.
	// A negative number is 0 instead (107.1b). A player who has left the game (800.4a), an object that has ceased to exist (400.7)
	// and an object the action can't be done to are left out. What an action returns is what happened: what the text goes on calling "[done] this way".

	// Attach attaches the Aura or Equipment to the object (701.3a), and reports whether it moved: it doesn't if it can't be attached to it, or if it is attached to it already (701.3b),
	// nor if the attachment isn't an Aura or Equipment on the battlefield.
	Attach(attachment, to ObjectID) bool
	// Counter counters the spells and abilities (701.6a), but those that can't be.
	Counter(ids ...ObjectID) []LeftZone
	// Destroy destroys the permanents (701.8a), but those with indestructible (702.12b).
	Destroy(ids ...ObjectID) []LeftZone
	// Draw has the players draw n cards each, the active player all of theirs first, then the others in turn order (121.2c).
	Draw(n int, players ...PlayerID) []LeftZone
	// Exile exiles the objects (406.2); an ability isn't one that can be.
	Exile(ids ...ObjectID) []LeftZone
	// Mill puts the top n cards of the library of each of the players into their graveyard (701.17a), or all of them if there are fewer, and returns what happened.
	Mill(n int, players ...PlayerID) []LeftZone
	// ExileTop exiles the top n cards of the library of each of the players, or all of them if there are fewer.
	ExileTop(n int, players ...PlayerID) []LeftZone
	// GainLife has the players gain n life each (119.3), and returns the life gained in all: none by a player who can't gain life (119.7).
	GainLife(n int, players ...PlayerID) int
	// GetCounters has the players get n counters of the kind each (122.1).
	GetCounters(kind CounterKind, n int, players ...PlayerID)
	// Goad goads the creatures, until your next turn (701.15a).
	Goad(ids ...ObjectID)
	// PhaseOut has the permanents phase out (702.26b), with what is attached to them (702.26g): they are treated as though they don't exist until they phase in,
	// during the untap step of the player who controlled them (502.1).
	PhaseOut(ids ...ObjectID)
	// LoseLife has the players lose n life each (119.3), and returns the life lost in all: none by a player who can't lose life (119.8).
	LoseLife(n int, players ...PlayerID) int
	// MayPayLife has the player pay n life if they choose to, "you may pay [n] life", and reports whether they do (118.12), as [Ctx.MayPay] does; they can't if they have less (119.4), or can't lose life (119.8).
	MayPayLife(p PlayerID, n int) bool
	// MayPayMana has the player pay the mana cost if they choose to, "unless [that player] pays {3}" (118.12a), and reports whether they do, as [Ctx.MayPay] does.
	// They pay it with the mana in their pool and any mana ability they can activate (117.1d, 605.3a), and they can't choose to if those can't pay it (608.2d).
	// X in the cost is 0. Mana they add and don't spend stays in their pool (106.4).
	MayPayMana(p PlayerID, cost ManaCost) bool
	// MayCastWithoutPaying has you cast the card, which you may, without paying its mana cost, as the spell or ability resolving directs (608.2g, 118.9, 601.2):
	// the mana value of the resulting spell must be among the values, and its X is 0 (107.3b). No timing restriction applies and no player receives priority:
	// the spell goes on the stack above the resolving one, which goes on resolving. You choose its form, modes, targets, optional costs and additional cost,
	// and pay what the total cost is, with additional costs and cost increases (118.9d). It reports whether you cast it: you can't if you choose not to,
	// if a rule prohibits it, if a land is cast, or if you can't pay or choose legally.
	MayCastWithoutPaying(id ObjectID, values Numbers) bool
	// CopyCard creates a copy of the card in the zone it is in, which stays there, and returns it: "copy it" (707.12). It is a card of its own, to be cast (608.2g, [Ctx.MayCastWithoutPaying]):
	// a copy of a card that is in a zone other than the stack or the battlefield ceases to exist as state-based actions are next checked (707.10a, 704.5e),
	// and one that is a permanent spell becomes a token as it resolves (608.3f). It returns 0 for a card that isn't in a hand, library, graveyard, exile or the command zone.
	CopyCard(id ObjectID) ObjectID
	// PutOnBottom puts the cards on the bottom of their owners' libraries, each owner's in a random order (401.4).
	PutOnBottom(ids ...ObjectID) []LeftZone
	// LookAtTop returns the top n cards of the player's library, the top one first, or all of them if there are fewer: "look at the top three cards of your library".
	// Nothing reveals them: only the player, through the choices they make about them, sees them.
	LookAtTop(p PlayerID, n int) []ObjectID
	// RearrangeTop has the player look at the top n cards of their library and put them back in any order, which they choose (401.4), the cards staying where they are.
	RearrangeTop(p PlayerID, n int)
	// PutOnTopInAnyOrder puts the cards on top of their owners' libraries at once, each owner's in the order they choose (401.4), and returns what happened.
	PutOnTopInAnyOrder(ids ...ObjectID) []LeftZone
	// PutOnBottomInAnyOrder puts the cards on the bottom of their owners' libraries at once, each owner's in the order they choose (401.4), and returns what happened.
	PutOnBottomInAnyOrder(ids ...ObjectID) []LeftZone
	// PutIntoHand puts the cards into their owners' hands (402.1); an ability isn't one that can be.
	PutIntoHand(ids ...ObjectID) []LeftZone
	// Scry has the player scry n (701.22a): look at the top n cards of their library, or all of them if there are fewer, then put any number of them on the bottom
	// in any order and the rest on top in any order. Nothing happens for 0 (701.22b), and nothing triggers on it.
	Scry(p PlayerID, n int)
	// Surveil has the player surveil n (701.25a): look at the top n cards of their library, or all of them if there are fewer, then put any number of them into
	// their graveyard and the rest on top in any order. Nothing happens for 0 (701.25c), and nothing triggers on it.
	Surveil(p PlayerID, n int)
	// Proliferate has you proliferate (701.34a).
	Proliferate()
	// PutCounters puts n counters of the kind on each of the permanents (122.6).
	PutCounters(kind CounterKind, n int, ids ...ObjectID)
	// PutOntoBattlefield puts the cards onto the battlefield under your control; a permanent isn't one that can be. Here and in the other PutOntoBattlefield instructions,
	// the order of ids doesn't decide the timestamps of the permanents: they receive them in APNAP order of their controllers, each choosing the order of theirs (613.7m).
	PutOntoBattlefield(ids ...ObjectID) []LeftZone
	// PutOntoBattlefieldUnder is PutOntoBattlefield under the control of the player, as "its controller puts it onto the battlefield" says, tapped if asked.
	PutOntoBattlefieldUnder(p PlayerID, tapped bool, ids ...ObjectID) []LeftZone
	// PutOntoBattlefieldUnderOwners is PutOntoBattlefield under the control of each card's owner, as "under their owners' control" says.
	PutOntoBattlefieldUnderOwners(ids ...ObjectID) []LeftZone
	// PutOntoBattlefieldTapped is PutOntoBattlefield for the cards to enter tapped (110.5b): they are seen so as they enter.
	PutOntoBattlefieldTapped(ids ...ObjectID) []LeftZone
	// PutOntoBattlefieldThatIs is PutOntoBattlefield with the continuous effect that says the permanents put "[are] [characteristic]", "[have] [characteristic]" or don't have one (611.2e):
	// "That creature is a black Zombie in addition to its other colors and types." The effect applies simultaneously with their entering (611.2e), so what triggers
	// on their entering sees them with it (611.3c), and the effects of their own static abilities have an earlier timestamp (613.7n). Its modifications, with fixed values as [Ctx.Create]'s,
	// are about the permanents put, it lasts until the end of the game (611.2a), and its "you" is the controller of what resolves.
	// What "becomes [characteristic]" or "gains [an ability]" applies once the permanent is on the battlefield (611.2e): that is [Ctx.Create], after the permanent is put.
	PutOntoBattlefieldThatIs(mods []Mod, ids ...ObjectID) []LeftZone
	// Search has the player search their library for a card that matches (701.23a), and returns the one they find; ok is false if they find none.
	// A search for a card with a stated quality may find none even if the library holds one (701.23b), and one for any card finds one if there is any (701.23d).
	Search(p PlayerID, f ObjectFilter) (found ObjectID, ok bool)
	// Transform transforms the permanents (701.27a): each double-faced permanent turns over to its other face, and stays the same object (701.27c).
	// A permanent that isn't a double-faced one, or whose other face is an instant or sorcery face, is left as it is (701.27d, 701.27e).
	// An ability of a permanent that tries to transform it does so only if it hasn't transformed since the ability was put on the stack (701.27g).
	// The order of ids doesn't decide their new timestamps: they receive them in APNAP order of their controllers, each choosing the order of theirs (613.7m, 613.7g).
	// It returns the permanents that transformed.
	Transform(ids ...ObjectID) []ObjectID
	// Shuffle has the players shuffle their libraries (701.24a).
	Shuffle(players ...PlayerID)
	// RemoveUpTo removes up to n counters from the permanent, as you choose, and returns how many.
	RemoveUpTo(n int, id ObjectID) int
	// ReturnToHand returns the objects to their owners' hands; an ability isn't one that can be.
	ReturnToHand(ids ...ObjectID) []LeftZone
	// SacrificeChosen has each of the players sacrifice n of the permanents they control that match, for you, or all of them if there are fewer (701.21a):
	// each chooses theirs in APNAP order (101.4), then all are sacrificed at once (608.2e).
	SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) []LeftZone

	// CreateTokens has you create n tokens defined by the card (111.1, 111.3), all at once, and returns those that entered: each enters the battlefield under your control,
	// as a permanent that is owned by you (111.2), through every replacement effect that applies to its entering (614.16); one such an effect puts elsewhere is created there (614.6).
	CreateTokens(token *OracleCard, n int) []ObjectID

	// Damage has the source deal n damage to each of the recipients (120.1); the source is any object, which a spell may have another one deal.
	Damage(source ObjectID, n int, to ...Recipient)
	// Tap taps the permanents (701.26a), all at once (608.2f). An object that isn't a permanent, or is tapped already, is left as it is.
	Tap(ids ...ObjectID)
	// Untap untaps the permanents (701.26b), all at once (608.2f). An object that isn't a permanent, or is untapped already, is left as it is.
	Untap(ids ...ObjectID)
	// Create creates the continuous effect that lasts as long as until says (611.2a): the one verb for every effect of a resolution, from "creatures you control get +1/+1 until end of turn"
	// to "Your opponents can't cast spells this turn" and "Gain control of target creature". Its modifications are those of c, which the effect has a part in each layer some of them
	// are in (613.6), with the objects c.Objects says: [TheseObjects] are the permanents of the set that are still there, and [Matching] the objects that match as it begins (611.2c),
	// a set that doesn't change afterwards. Each of its rules modifications has the objects it is about.
	// Its replacement effects (614.1), c.Replacements, are those of a zone change ([Replacement] of [ProposedMove]), each watching the moves of the objects in its Affected, or of every object if it has none.
	// The values are fixed: the effect reads no game once it has begun (611.2d), so a card evaluates a value at resolution (608.2h) and passes it as [Fixed]. A [Dynamic] one is a mistake
	// in the card, and Create panics at it. The effect's "you" is the controller of what resolves.
	// A closure in c captures nothing that varies between resolutions: what the resolution works out goes in [Fixed] values and [TheseObjects] scopes, which the engine tells apart.
	// Nothing is created if nothing is left of the effect. Modifications need Objects, which Create panics without. Create panics at a replacement effect that is none, one that isn't a [Replacement] of a zone change (the engine collects no other kind yet),
	// and a [Replacement] whose This is set, which belongs to a static ability.
	Create(until Duration, c Continuous)

	// Trigger has the reflexive triggered ability trigger; what [Reflexive] gives the instructions does it.
	Trigger(r ReflexiveTriggering)

	// CreateDelayedTrigger creates the delayed triggered ability (603.7a), which triggers once, the next time its trigger condition is met after this resolution (603.7b).
	// Its source is the spell, or the source of the ability, that creates it, and its controller the player who controlled it as it resolved (603.7d-e).
	CreateDelayedTrigger(a TriggeredAbility)
}
