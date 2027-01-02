package model

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing.
type View interface {
	// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
	You() PlayerID
	// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
	Source() ObjectID
	// SourceBecame returns the object the source became, for an ability that triggered as its source left its zone, if it went to a public zone (400.7e): "another"
	// leaves it out as it does the source (201.5). 0 otherwise.
	SourceBecame() ObjectID
	// Became returns the object that id became as it left its zone (400.7), if it went to a public zone: what "that card" finds of a permanent its cost moved (400.7j).
	// ok is false while id is where it was, and if it went to a hand or a library, and as the layers apply.
	Became(id ObjectID) (became ObjectID, ok bool)
	// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
	Object(id ObjectID) Object
	// Opponents returns your opponents still in the game (102.3), in APNAP order: the order in which they make their choices, if each does (101.4).
	Opponents() []PlayerID
	// OpponentsIncludingLeft returns your opponents, those who have left the game among them, in the order of their IDs: whom a question about
	// what was done this turn or during their last is about, as "an opponent was dealt damage" (800.4i).
	OpponentsIncludingLeft() []PlayerID
	// Players returns the players still in the game, in APNAP order (101.4): the first is not the active player once that one has left (800.4j).
	Players() []PlayerID
	// InGame reports whether the player is in the game: one of its people (102.1) who has not left it (800.4). It builds nothing, unlike [View.Players].
	InGame(p PlayerID) bool
	// Life returns the life total of the player (119.1).
	Life(p PlayerID) int
	// UnspentMana returns how many mana are in the player's mana pool (106.4), whatever they may be spent on: "for each unspent mana you have".
	UnspentMana(p PlayerID) int
	// LifeGained returns the life the player has gained this turn (119.9).
	LifeGained(p PlayerID) int
	// LifeLost returns the life the player has lost this turn, by effects, damage and payments (119.3, 119.4, 120.3a), whatever they have gained.
	LifeLost(p PlayerID) int
	// CardsDiscarded returns how many cards the player has discarded this turn (701.9a), wherever a replacement effect had them put.
	CardsDiscarded(p PlayerID) int
	// DamageDealtTo returns the damage dealt to the player this turn, combat or not, whether it made them lose life or gave them poison counters (120.3a-b).
	// It answers for a player who has left the game too (800.4i).
	DamageDealtTo(p PlayerID) int
	// StartingLife returns the life total each player started the game with (103.4): "your starting life total".
	StartingLife() int
	// Permanents returns the permanents that match (110.1), in the order they entered the battlefield: "creatures you control".
	Permanents(f ObjectFilter) []ObjectID
	// CanBeAttached reports whether the Aura or Equipment, as it is, can be attached to the permanent (701.3a): an Aura to what its enchant ability allows, read for its controller
	// as it is now (702.5a, 303.4j), an Equipment to a creature (301.5), neither to itself. It is what [Ctx.Attach] checks: "another permanent it can enchant".
	CanBeAttached(attachment, to ObjectID) bool
	// Hand returns the cards in the player's hand that match (402.1): "land cards".
	Hand(p PlayerID, f ObjectFilter) []ObjectID
	// Graveyard returns the cards in the player's graveyard that match (404.1), the top one last: "creature cards".
	Graveyard(p PlayerID, f ObjectFilter) []ObjectID
	// Commanders returns the objects that are the player's commanders' cards now, wherever they are (903.3); none in a game without commanders.
	Commanders(p PlayerID) []ObjectID
	// PoisonCounters returns the number of poison counters the player has (122.1f).
	PoisonCounters(p PlayerID) int
	// X returns the value announced for X (107.3a), from the time it is, so that what can be targeted may depend on it (601.2b-c);
	// for an ability that triggered as its source entered, the one announced for the spell its source was (107.3m); 0 for any other triggered ability.
	X() int
	// SpellsCast returns how many of the spells cast this turn match, each as it became cast, its controller the player who cast it (601.2a, 601.2i);
	// one being cast isn't counted until it is cast, so "another spell" you cast is SpellsCast(ObjectFilter{Controller: You()}) > 0.
	// A zero Controller or [You] counts a player who has since left the game too (800.4i); [AnOpponent] matches only opponents still in it ([PlayerFilter.Matches]).
	SpellsCast(spells ObjectFilter) int
	// PermanentsEntered returns how many of the permanents that entered the battlefield this turn match, each as it was as it entered, its controller
	// the player under whose control it did (608.2i, 611.3c), whether or not it is still there.
	PermanentsEntered(permanents ObjectFilter) int
	// PermanentsLeft returns how many of the permanents that left the battlefield this turn match, each as it last existed there, its controller
	// the player who controlled it then (608.2h, 608.2i).
	PermanentsLeft(permanents ObjectFilter) int
	// Step returns the step the turn is in (500.1).
	Step() Step
	// DeclareAttackersStepBegan reports whether a declare attackers step of this turn has begun, in which its attackers were declared, even none of them (508.1).
	DeclareAttackersStepBegan() bool
	// ActivePlayer returns the player whose turn it is (102.1): "during your main phase" is Step().IsMain() and ActivePlayer() == You().
	// Once that player has left the game, the turn continues without an active player (800.4j), and it still returns them: no player in the game.
	ActivePlayer() PlayerID
	// TurnsTaken returns how many turns of the game player p has begun, the one under way counted: in their first turn it is 1.
	TurnsTaken(p PlayerID) int
	// PlayersAttackedThisTurn returns how many players p attacked this turn: those p declared a creature attacking, not a planeswalker of theirs (508.6).
	PlayersAttackedThisTurn(p PlayerID) int
	// PlayersAttackedThisCombat is [View.PlayersAttackedThisTurn] for the current combat phase alone: "each opponent you attacked this combat".
	PlayersAttackedThisCombat(p PlayerID) int
	// AttackedThisTurn reports whether the creature was declared as an attacker this turn (508.1k): one put onto the battlefield attacking never attacked (508.4).
	AttackedThisTurn(creature ObjectID) bool
	// AttackersThisCombat returns the creatures the player declared as attackers in the current combat phase, each as it was as it was declared (508.6, 608.2i),
	// whether or not it is still there. None where the game can't tell them: as the layers apply.
	AttackersThisCombat(p PlayerID) []Object
	// CombatDamagedBy reports whether the object dealt player p combat damage this turn (510.2), whether or not it is still there. False where the game
	// can't tell: as the layers apply.
	CombatDamagedBy(p PlayerID, source ObjectID) bool
	// EnteredThisTurn reports whether the object entered its zone during the current turn (400.7), which no change of control resets, nor phasing in (702.26d):
	// the permanent that entered this turn.
	EnteredThisTurn(id ObjectID) bool
	// AttackedDuringLastTurn reports whether the player declared one or more creatures as attackers attacking the other (508.6) during the last turn they took that
	// is over, never the turn under way. A player who has left the game keeps theirs until their next turn would have begun (800.4i).
	// What the layers compute can't read it.
	AttackedDuringLastTurn(attacker, attacked PlayerID) bool
	// DealtDamageThisTurn reports whether the source has dealt damage to the permanent during the current turn (608.2i): the objects they were then (400.7).
	// What the layers compute can't read it.
	DealtDamageThisTurn(source, permanent ObjectID) bool
	// DiedThisTurn reports whether the card in a graveyard was put there from the battlefield this turn (700.4, 400.7).
	DiedThisTurn(card ObjectID) bool
	// Attacking reports whether the creature is attacking: declared as an attacker or put onto the battlefield attacking, and not removed from combat
	// since, before the combat phase ends (508.1k, 508.4, 506.4, 511.3). For a creature that left the battlefield, it reports whether it was attacking as it left,
	// its last known information (603.10a, 608.2h), until the combat phase ends.
	Attacking(creature ObjectID) bool
	// PlayerAttackedBy returns the player the creature is attacking, as a reselection has left it (508.1b, 508.7): ok is false if it isn't attacking, as [View.Attacking]
	// tells, or is attacking a planeswalker or a battle, whose player it isn't attacking.
	PlayerAttackedBy(creature ObjectID) (p PlayerID, ok bool)
	// DefendingPlayer returns the defending player for the creature: the player it attacks, or whose planeswalker it attacks, as a reselection has left it, or those it
	// was attacking before it was removed from combat (508.5, 508.7). ok is false if it hasn't attacked this combat.
	DefendingPlayer(creature ObjectID) (p PlayerID, ok bool)
	// Attacked returns the player or planeswalker the creature is attacking (508.1b), or, for one that left the battlefield, was attacking as it left, its last known
	// information (608.2h). ok is false if it attacks nothing: it isn't attacking, or the planeswalker it attacked was removed from combat (506.4c).
	Attacked(creature ObjectID) (attacked Recipient, ok bool)
	// Goaded reports whether the creature is goaded (701.15b): a permanent that a goading in force covers, or, for one that left the battlefield, whether one did as it left (608.2h).
	// It is false where the game can't tell it: as the layers apply, and as a goading says which creatures it goads (613.11).
	Goaded(creature ObjectID) bool
	// Monarch returns the player who is the monarch (726.1); ok is false while there is none.
	Monarch() (p PlayerID, ok bool)
	// Paid returns the objects its caster sacrificed, returned, discarded or chose as an additional or alternative cost, or its controller named for the cost of an ability, in order, as they were (608.2h):
	// for a spell or an activated ability on the stack; none for anything else.
	Paid() []ObjectID
	// Linked returns the objects the source was linked to ([Ctx.Link]), in exile first, in the order exiled, then on the battlefield (607.2a).
	// One that has changed zones since is a new object, which isn't linked (400.7).
	Linked() []ObjectID
}

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game.
// Every choice made during the resolution is made through it.
// Once the resolution is over, a Ctx a card kept acts on nothing and sees nothing of the game: it answers only what is the resolution's own, You, Source, SourceBecame, X, Paid and Convoked.
type Ctx interface {
	View

	// Blockers returns the creatures still blocking the attacking creature, in the order they were declared (509.1a, 506.4): none for a creature that isn't attacking.
	// It is not on [View], which what the layers make of the objects is read through: combat changes without them.
	Blockers(attacker ObjectID) []ObjectID

	// Convoked returns the creatures tapped to pay mana of the spell with convoke that resolves (702.51c), in the order its caster chose them: those of the original for a copy of it
	// (707.10), and none for an ability.
	Convoked() []ObjectID

	// ParameterizedKeywords returns the static keyword abilities with a parameter the object has (702.1), each instance, for "the same is true for landwalk, protection".
	ParameterizedKeywords(id ObjectID) []ParameterizedKeyword

	// The choices, which the player makes as the spell or ability resolves (608.2d), or, for a player who has left the game, another opponent that the controller
	// of the spell or ability chooses (800.4g), so a choice asked of any player of the game has somebody to make it.
	// They are for the purpose, which is what the player is told of them. What isn't given isn't an option; nothing is chosen if there are fewer options than must be.

	// Choose has the player choose one of the objects; ok is false if there is none.
	Choose(p PlayerID, purpose Purpose, among []ObjectID) (chosen ObjectID, ok bool)
	// MayChoose has the player choose one of the objects or none; ok is false if they choose none.
	MayChoose(p PlayerID, purpose Purpose, among []ObjectID) (chosen ObjectID, ok bool)
	// ChooseSome has the player choose at least and at most so many of the objects, or as many as there are if there are fewer: "any number of".
	ChooseSome(p PlayerID, purpose Purpose, least, most int, among []ObjectID) []ObjectID
	// ChoosePlayer has the player choose one of the players; ok is false if there is none.
	ChoosePlayer(p PlayerID, purpose Purpose, among []PlayerID) (chosen PlayerID, ok bool)
	// ChooseSomePlayers is [Ctx.ChooseSome] for players.
	ChooseSomePlayers(p PlayerID, purpose Purpose, least, most int, among []PlayerID) []PlayerID
	// ChooseNumber has the player choose a number, at least and at most those (107.1c).
	ChooseNumber(p PlayerID, purpose Purpose, least, most int) int
	// AddMana puts the mana in the player's mana pool (106.3, 106.4), as an effect of a spell or ability that isn't a mana ability does: one that targets, or triggers
	// (605.5). A player who has left the game adds none (800.4a).
	AddMana(p PlayerID, m Mana, terms ManaTerms)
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
	// AttachToPlayer is [Ctx.Attach] to a player (303.4b), which only an Aura that can enchant them can be (702.5d).
	AttachToPlayer(attachment ObjectID, p PlayerID) bool
	// Counter counters the spells and abilities (701.6a), but those that can't be.
	Counter(ids ...ObjectID) []LeftZone
	// Destroy destroys the permanents (701.8a), but those with indestructible (702.12b).
	Destroy(ids ...ObjectID) []LeftZone
	// Discard has each of the players discard cards from their hand (701.9a), as how says: the hands are taken in APNAP order of their players, the order of the choices of those
	// who choose their own (101.4), then all the cards are discarded at once (608.2f). It returns what was discarded, which "the card discarded this way" reads (608.2c).
	Discard(how Discarding, players ...PlayerID) []LeftZone
	// Draw has the players draw n cards each, the active player all of theirs first, then the others in turn order (121.2c), and returns what happened to each card drawn.
	// That includes the cards a replacement effect has them draw instead, which an effect acting on "the card drawn" must not act on (121.6c, 614.11b).
	Draw(n int, players ...PlayerID) []LeftZone
	// Exile exiles the objects (406.2); an ability isn't one that can be.
	Exile(ids ...ObjectID) []LeftZone
	// Manifest has the player manifest the top card of their library (701.40a): it is put onto the battlefield face down, a 2/2 creature under their control
	// (708.2a). Nothing happens if their library is empty.
	Manifest(p PlayerID)
	// ExileFaceDown exiles the objects face down (406.3): each has no characteristics there (406.3a), and only a player who may look at it can play it (406.3b).
	// A player who looked at one goes on looking at it there (406.3).
	ExileFaceDown(ids ...ObjectID) []LeftZone
	// ExileUntilSourceLeaves exiles the objects until the source leaves the battlefield (610.3): each then returns to the zone it left, under its owner's control.
	// Once the source has left, nothing is exiled (610.3a).
	ExileUntilSourceLeaves(ids ...ObjectID) []LeftZone
	// ExileUntilOpponentBecomesMonarch exiles the objects until an opponent of you becomes the monarch (610.3): each then returns to the zone it left, under its owner's control.
	// Once an opponent has become the monarch after the spell or ability was put onto the stack, nothing is exiled (610.3a, 610.3b).
	ExileUntilOpponentBecomesMonarch(ids ...ObjectID) []LeftZone
	// Link has the source's linked ability refer to the objects (607.2a, 701.72c): "the cards exiled with this", which the ability that exiled them names.
	Link(ids ...ObjectID)
	// LetControllerLook has whoever controls the source, while it is on the battlefield, look at those of the objects that are exiled face down (702.75a),
	// and whoever has looked goes on looking at them there (406.3).
	LetControllerLook(ids ...ObjectID)
	// Mill puts the top n cards of the library of each of the players into their graveyard (701.17a), or all of them if there are fewer, and returns what happened.
	Mill(n int, players ...PlayerID) []LeftZone
	// ExileTop exiles the top n cards of the library of each of the players, or all of them if there are fewer.
	ExileTop(n int, players ...PlayerID) []LeftZone
	// GainLife has the players gain n life each (119.3), and returns the life gained in all: none by a player who can't gain life (119.7).
	GainLife(n int, players ...PlayerID) int
	// GetEmblem has the player get an emblem with the abilities: "[player] gets an emblem with [ability]" (114.2). One who has left the game gets none (800.4a).
	// An emblem [Emblem.Check] refuses isn't created, and a game that checks cards tells why (engine's Checks.Cards).
	GetEmblem(p PlayerID, emblem Emblem)
	// GetCounters has the players get n counters of the kind each (122.1).
	GetCounters(kind CounterKind, n int, players ...PlayerID)
	// Goad goads the creatures, until your next turn (701.15a).
	Goad(ids ...ObjectID)
	// PhaseOut has the permanents phase out (702.26b), with what is attached to them (702.26g): they are treated as though they don't exist until they phase in,
	// during the untap step of the player who controlled them (502.1).
	PhaseOut(ids ...ObjectID)
	// LoseLife has the players lose n life each (119.3), and returns the life lost in all: none by a player who can't lose life (119.8).
	LoseLife(n int, players ...PlayerID) int
	// WinGame has the player win the game, which ends it at once (104.1, 104.2b), unless they have left it (800.4a)
	// or a rule in force says they can't (101.2).
	WinGame(p PlayerID)
	// LoseGame has the players lose the game, all at once, so that each leaves it (104.3e, 104.5); the others play on while two or more are left.
	// One a rule in force says can't lose stays (101.2).
	LoseGame(players ...PlayerID)
	// DrawGame makes the game a draw, which ends it at once (104.1, 104.4c).
	DrawGame()
	// TakeExtraTurn gives the player an extra turn, added directly after the current turn, so that of two, the one given last is taken first (500.7).
	TakeExtraTurn(p PlayerID)
	// AddPhases gives the turn under way the phases, in their order, directly after the current one, so that of two such additions the one made last happens first (500.8).
	// An added main phase is a postcombat main phase, given as [PhasePostcombatMain]: only a turn's first main phase is a precombat one (505.1a).
	AddPhases(phases ...Phase)
	// AddPhasesAfterMain is [Ctx.AddPhases] for phases added directly after the nth main phase of the turn, counting those that began (505.1b),
	// and returns the first of them, to be told apart; it adds nothing and returns 0 once that main phase is over.
	AddPhasesAfterMain(n int, phases ...Phase) AddedPhase
	// AddStep gives the player the step in the turn under way, "you get an additional [step] step", directly after the current one, so that of two such additions
	// the one made last happens first (500.9). On another player's turn, it adds nothing (500.10a).
	AddStep(p PlayerID, s Step)
	// EndCombatPhase ends the combat phase, "end the combat phase" (725.2): the triggered abilities waiting to be put on the stack cease to exist, every object on the stack
	// is exiled, the spell or ability resolving included, state-based actions are performed, and the game skips to the next phase once the resolution is over.
	// Outside a combat phase, it does nothing (725.2g). Creatures leave combat as the phase ends, once the resolution is over (725.2d): an instruction after this one
	// still sees them attacking.
	EndCombatPhase()
	// MayPayLife has the player pay n life if they choose to, "you may pay [n] life", and reports whether they do (118.12), as [Ctx.MayPay] does; they can't if they have less (119.4), or can't lose life (119.8).
	MayPayLife(p PlayerID, n int) bool
	// MayPayMana has the player pay the mana cost if they choose to, "unless [that player] pays {3}" (118.12a), and reports whether they do, as [Ctx.MayPay] does.
	// They pay it with the mana in their pool and any mana ability they can activate (117.1d, 605.3a), and they can't choose to if those can't pay it (608.2d).
	// X in the cost is 0. Mana they add and don't spend stays in their pool (106.4).
	MayPayMana(p PlayerID, cost ManaCost) bool
	// MayPayAnyAmount has the player pay an amount of mana of the color they choose, if they choose to, "you may pay any amount of {R}", and reports the amount and
	// whether they pay it (118.12): 0 is an amount. They pay it as [Ctx.MayPayMana] does, and choose among the amounts they can pay.
	MayPayAnyAmount(p PlayerID, color Color) (n int, paid bool)
	// MayCast has you choose whether to cast the card from the zone it is in, paying its cost, if you can begin to (601.3), then cast it as part of this resolution,
	// without timing restrictions and with nobody receiving priority (608.2g): "you may cast that card". It reports whether the spell was cast.
	MayCast(id ObjectID) bool
	// MayCastExilingInstead is [Ctx.MayCast] for a spell that, if it would be put into your graveyard, is exiled instead.
	MayCastExilingInstead(id ObjectID) bool
	// MayCastWithoutPayingExilingInstead is [Ctx.MayCastWithoutPaying] for a card of any mana value, for a spell that is exiled instead if it would be put into your graveyard.
	MayCastWithoutPayingExilingInstead(id ObjectID) bool
	// MayCastWithoutPaying has you cast the card, which you may, without paying its mana cost, as the spell or ability resolving directs (608.2g, 118.9, 601.2):
	// the mana value of the resulting spell must be among the values, and the X of its mana cost is 0 (107.3b). No timing restriction applies and no player receives priority:
	// the spell goes on the stack above the resolving one, which goes on resolving. You choose its form, modes, targets, the division among them, optional costs, additional cost and the X of that cost (107.3a),
	// and pay what the total cost is, with additional costs and cost increases (118.9d). It reports whether you cast it: you can't if you choose not to,
	// if a rule prohibits it, if a land is cast, or if you can't pay or choose legally.
	MayCastWithoutPaying(id ObjectID, values Numbers) bool
	// MayCastFor is [Ctx.MayCastWithoutPaying] for a card the instruction has you cast for an alternative cost instead (118.9), of any mana value: madness (702.35a), miracle (702.94a).
	MayCastFor(id ObjectID, instead AlternativeCost) bool
	// MayCastOneWithoutPaying has you choose one of the cards, or none, among those you can begin to cast as spells the filter covers, of a mana value among the values,
	// without paying their mana costs, then cast it as [Ctx.MayCastWithoutPaying] does: "You may cast an instant or sorcery spell from among them without paying its mana cost".
	// It reports whether you cast one.
	MayCastOneWithoutPaying(among []ObjectID, spells CastFilter, values Numbers) bool
	// LetCastOneWithoutPaying is [Ctx.MayCastOneWithoutPaying] for another player: "Target opponent may cast a spell from their hand without paying its mana cost".
	// It returns the spell they cast, 0 if they cast none.
	LetCastOneWithoutPaying(p PlayerID, among []ObjectID, spells CastFilter, values Numbers) ObjectID
	// MayPlayWithoutPaying has you play the card, which you may, without paying its mana cost, as the spell or ability resolving directs (608.2g): one face down in exile only if you may
	// look at it (406.3b). A spell is cast as [Ctx.MayCastWithoutPaying] has it. A land is played only on your turn (305.3)
	// and if you have a land play left (305.2b). It reports whether you played it.
	MayPlayWithoutPaying(id ObjectID) bool
	// CopyCard creates a copy of the card in the zone it is in, which stays there, and returns it: "copy it" (707.12). It is a card of its own, to be cast (608.2g, [Ctx.MayCastWithoutPaying]):
	// a copy of a card that is in a zone other than the stack or the battlefield ceases to exist as state-based actions are next checked (707.10a, 704.5e),
	// and one that is a permanent spell becomes a token as it resolves (608.3f). It returns 0 for a card that isn't in a hand, library, graveyard, exile or the command zone.
	CopyCard(id ObjectID) ObjectID
	// CopySpell puts a copy of the spell on the stack, above it, under your control, and returns it: "copy it" (707.10). The copy has the spell's characteristics
	// and the choices made as it was cast, its targets included, and isn't cast. A spell that has left the stack is copied as it last existed there (608.2h).
	// A copy of a permanent spell becomes a token as it resolves (608.3f). It returns 0 for what isn't a spell, such as an ability.
	CopySpell(id ObjectID) ObjectID
	// CopySpellWithNewTargets is [Ctx.CopySpell] for "You may choose new targets for the copy" (707.10c): you may change any of the copy's targets into another legal one.
	CopySpellWithNewTargets(id ObjectID) ObjectID
	// CopyAbilityWithNewTargets puts a copy of the ability on the stack, above it, under your control, and returns it (707.10): you may choose new targets for it
	// (707.10c). The copy has the ability's source and the choices made for it, and for a triggered ability its triggering; it isn't activated or triggered.
	// An ability that has left the stack, or a spell, isn't copied: it returns 0.
	CopyAbilityWithNewTargets(id ObjectID) ObjectID
	// LookAtTop has the player look at the top n cards of their own library, and returns them, the top one first, or all of them if there are fewer: "look at the top three cards of your library".
	// The player alone sees them (701.20e), and knows them for as long as they can follow them. Of several, the other players forget those they knew, as they don't see
	// what the player does with each.
	LookAtTop(p PlayerID, n int) []ObjectID
	// Look has you look at the cards where they are (701.20e), which you alone see, and know for as long as you can follow them: "look at the top card of
	// each player's library". Of several, the other players forget those they knew, so cards of different libraries are looked at one library at a time.
	// [Ctx.LookAtTop] is it for a library of the player who looks.
	Look(ids ...ObjectID)
	// UnseenTopCards returns the top n cards of the player's library as [Ctx.LookAtTop] does, without showing them to anyone. It is for a text that reveals cards from the top of a library,
	// which then reveals them ([Ctx.Reveal]) before it moves them, as revealing a card that has left does nothing, and for one that asks what is still on top.
	// A text that has a player look at the cards calls [Ctx.LookAtTop].
	UnseenTopCards(p PlayerID, n int) []ObjectID
	// Reveal shows the cards to every player (701.20a), and leaves them where they are (701.20b): "reveal it". A card is revealed before it is put anywhere, which the players then follow:
	// they know the card put into its owner's hand from their library.
	Reveal(ids ...ObjectID)
	// PutBackInAnyOrder has the player look at the top n cards of their library and put them back in any order, which they choose (401.4), the cards staying where they are.
	PutBackInAnyOrder(p PlayerID, n int)
	// ChooseLibraryPosition has the player choose where in a library a card is put, among the positions the text offers (608.2d): "their choice of the top or bottom of their library".
	ChooseLibraryPosition(p PlayerID, among ...LibraryPosition) LibraryPosition
	// PutIntoLibrary puts the cards into their owners' libraries at once, as how says (401.4, 401.7, 608.2f), and returns what happened; an ability isn't one that can be.
	// A card already in its library is moved within it and stays the same object, returned as having become itself (400.7).
	PutIntoLibrary(how LibraryPlacement, ids ...ObjectID) []LeftZone
	// PutIntoHand puts the cards into their owners' hands (402.1); an ability isn't one that can be.
	PutIntoHand(ids ...ObjectID) []LeftZone
	// PutIntoGraveyard puts the cards into their owners' graveyards (404.1); an ability isn't one that can be.
	PutIntoGraveyard(ids ...ObjectID) []LeftZone
	// Scry has the player scry n (701.22a): look at the top n cards of their library, or all of them if there are fewer, then put any number of them on the bottom
	// in any order and the rest on top in any order. Nothing happens for 0 (701.22b), and nothing triggers on it.
	Scry(p PlayerID, n int)
	// Surveil has the player surveil n (701.25a): look at the top n cards of their library, or all of them if there are fewer, then put any number of them into
	// their graveyard and the rest on top in any order. Nothing happens for 0 (701.25c), and nothing triggers on it.
	Surveil(p PlayerID, n int)
	// Explore has the permanent explore (701.44a): its controller reveals the top card of their library and puts it into their hand if it is a land, else puts
	// a +1/+1 counter on the permanent and may put the card into their graveyard. A permanent that has left the battlefield explores as it last existed (701.44c).
	Explore(id ObjectID)
	// Monstrosity is "monstrosity n" of the permanent (701.37a): if it isn't monstrous, n +1/+1 counters are put on it, by you, and it becomes monstrous
	// ([Object.Monstrous]). Nothing happens for one that is monstrous or has left the battlefield.
	Monstrosity(n int, id ObjectID)
	// Connive has each of the permanents connive n (701.50a, 701.50d): its controller draws n cards, discards n cards, then puts a +1/+1 counter on it for each nonland card
	// discarded this way; 1 for "connives". Several connive one at a time, the first player in APNAP order who controls some choosing which next (701.50c).
	// A permanent that has left the battlefield connives as it last existed (701.50b). Nothing happens for 0 (701.50e).
	Connive(n int, ids ...ObjectID)
	// Proliferate has you proliferate (701.34a).
	Proliferate()
	// PutCounters puts n counters of the kind on each of the permanents and cards in exile (122.1, 122.6).
	PutCounters(kind CounterKind, n int, ids ...ObjectID)
	// ControllersPutCounters has the controller of each of the permanents put n counters of the kind on it, all of them at once (101.4, 122.6a).
	ControllersPutCounters(kind CounterKind, n int, ids ...ObjectID)
	// PutOntoBattlefield puts the cards onto the battlefield, as how says of them; a permanent isn't one that can be. The order of ids doesn't decide
	// the timestamps of the permanents: they receive them in APNAP order of their controllers, each choosing the order of theirs (613.7m).
	PutOntoBattlefield(how Entering, ids ...ObjectID) []LeftZone
	// Search has the player search their library for n cards that match (701.23a), and returns those they find, none for a player who has left the game (800.4a):
	// "a card" is 1, "up to two basic land cards" 2. A search for cards with a stated quality may find fewer than n, or none, even if the library holds more (701.23b),
	// and one for any cards finds n, or as many as there are (701.23d), so "up to n cards" of no stated quality isn't a search it makes.
	// The player looks at the whole library, and no other player learns what they find: a text that says "reveal it" has [Ctx.Reveal] show it (701.23e).
	Search(p PlayerID, n int, f ObjectFilter) []ObjectID
	// Transform transforms the permanents (701.27a): each double-faced permanent turns over to its other face, and stays the same object (701.27c).
	// A permanent that isn't a double-faced one, or whose other face is an instant or sorcery face, is left as it is (701.27d, 701.27e).
	// An ability of a permanent that tries to transform it does so only if it hasn't transformed since the ability was put on the stack (701.27g).
	// The order of ids doesn't decide their new timestamps: they receive them in APNAP order of their controllers, each choosing the order of theirs (613.7m, 613.7g).
	// It returns the permanents that transformed.
	Transform(ids ...ObjectID) []ObjectID
	// Shuffle has the players shuffle their libraries (701.24a).
	Shuffle(players ...PlayerID)
	// RemoveCounters removes n counters of the kind from the permanent or card in exile, or as many as it has (122.1).
	RemoveCounters(kind CounterKind, n int, id ObjectID)
	// RemoveUpTo removes up to n counters from the permanent, as you choose, and returns how many.
	RemoveUpTo(n int, id ObjectID) int
	// ReturnToHand returns the objects to their owners' hands; an ability isn't one that can be.
	ReturnToHand(ids ...ObjectID) []LeftZone
	// Sacrificeable returns the permanents you control that match and can be sacrificed (701.21a, 101.2): what "you may sacrifice" and "sacrifice any number" offer.
	Sacrificeable(f ObjectFilter) []ObjectID
	// SacrificeChosen has each of the players sacrifice n of the permanents they control that match, for you, or all of them if there are fewer (701.21a):
	// each chooses theirs in APNAP order (101.4), then all are sacrificed at once (608.2e).
	SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) []LeftZone

	// CreateTokens has you create n tokens as the token defines them (111.1, 111.3), all at once, and returns those that entered. The replacement effects of the creation
	// apply first (614.16), so more than n may be created and returned. Each enters the battlefield under your control, as a permanent that is owned by you (111.2),
	// through every replacement effect that applies to its entering (701.7b); one such an effect puts elsewhere is created there (614.6).
	// A token the engine can't play ([Token.Check]), an instant or sorcery among them (111.5), isn't created, which the game keeps as its fault.
	CreateTokens(token Token, n int) []ObjectID
	// CreateTokensFor is [Ctx.CreateTokens] for the player in your place: "its controller creates a token". One who has left the game creates none (800.4b).
	CreateTokensFor(p PlayerID, token Token, n int) []ObjectID
	// CreateTokensForEach has each of the players create n tokens under their control, all at once (608.2e): "each player creates two tokens".
	// A player who has left the game creates none (800.4b).
	CreateTokensForEach(token Token, n int, players ...PlayerID) []ObjectID
	// CreateTokensAs is [Ctx.CreateTokens] for tokens that enter as how says of them: "create two tapped Treasure tokens". The player who creates them is
	// the one [ControlOf] names, you otherwise (111.2).
	CreateTokensAs(how Entering, token Token, n int) []ObjectID
	// CreateTokensByName has you create n tokens by name, with no other characteristic defined: "create a Gingerbrute token". Each has the characteristics
	// of the card with that name in the Oracle card reference, which card is (111.11), and no color identity, as a token is no card (108.2b).
	// They are created as [Ctx.CreateTokens] creates its own. Of an instant or sorcery card none is (111.5), which the game keeps as its fault.
	CreateTokensByName(card *OracleCard, n int) []ObjectID
	// CreateTokenCopies has each of the players, or you if none is named, create a token that's a copy of the object (707.2, 111.3), all at once, and returns those
	// that entered, each as [Ctx.CreateTokens] enters its tokens. The copiable values are those the object has, or last had if it has left (608.2h),
	// with the exception the effect makes (707.9), nil for none, which [EntersAsCopy.Except] describes. A player who has left the game creates none (800.4b).
	CreateTokenCopies(of ObjectID, except func(v *CopiableValues), players ...PlayerID) []ObjectID
	// CreateTokenCopiesAs has you create n tokens that are copies of the object, as [Ctx.CreateTokenCopies] would, that enter as how says of them:
	// "create a tapped and attacking token that's a copy of [it], except it isn't legendary". The player who creates them is the one [ControlOf] names, you
	// otherwise (111.2). You choose what each one that enters attacking attacks (508.4).
	CreateTokenCopiesAs(how Entering, of ObjectID, except func(v *CopiableValues), n int) []ObjectID
	// CreateTokenCopiesAttacking has you create, for each of the players, a token that's a copy of the object, or as many as the replacement effects of its creation
	// have you create, as [Ctx.CreateTokenCopies] would, tapped and attacking
	// that player or a planeswalker they control, which you choose as it enters (508.4): all at once, and returns those that entered.
	// One for a player who has left the game never attacks (508.4a).
	CreateTokenCopiesAttacking(of ObjectID, defending ...PlayerID) []ObjectID
	// BecomeCopy has the permanent become a copy of the object until the point (707.4, 613.2a), with the copiable values [Ctx.CreateTokenCopies] would give a token
	// copy of it, fixed now (707.2b). It stays the same permanent: nothing enters or leaves, and what else applies to it still does. One that isn't on the battlefield
	// becomes nothing.
	BecomeCopy(until Duration, permanent, of ObjectID, except func(v *CopiableValues))
	// ReselectAttack has you reselect which player or planeswalker each of the attacking creatures attacks, among the opponents of its controller and their
	// planeswalkers, or leave it as it is (508.7, 508.7c), all at once (608.2f). None is removed from combat or attacks a second time (508.7a).
	ReselectAttack(creatures ...ObjectID)

	// Damage has the source deal n damage to each of the recipients (120.1); the source is any object, which a spell may have another one deal.
	Damage(source ObjectID, n int, to ...Recipient)
	// DamageWithExcess has the source deal n damage to the permanent, what is beyond lethal damage being dealt to excessTo instead (120.4a).
	DamageWithExcess(source ObjectID, n int, permanent ObjectID, excessTo Recipient)
	// DealDivided has the source deal each recipient its share of the damage divided among them (601.2d), all at once (608.2f).
	DealDivided(source ObjectID, shares ...Share[Recipient])
	// Fight has the two creatures fight (701.14a), and reports whether they did: neither does if either is no longer a creature on the battlefield (701.14b).
	Fight(one, other ObjectID) bool
	// FightEach has the two creatures of each pair fight, every fight at once (608.2f); a pair of which either is no longer a creature on the battlefield doesn't
	// (701.14b).
	FightEach(pairs ...Fighters)
	// Tap taps the permanents (701.26a), all at once (608.2f). An object that isn't a permanent, or is tapped already, is left as it is.
	Tap(ids ...ObjectID)
	// Untap untaps the permanents (701.26b), all at once (608.2f); one with a stun counter has one removed instead (122.1d). An object that isn't a permanent, or is untapped already, is left as it is.
	Untap(ids ...ObjectID)
	// Create creates the continuous effect that lasts as long as until says (611.2a): the one verb for every effect of a resolution, from "creatures you control get +1/+1 until end of turn"
	// to "Your opponents can't cast spells this turn" and "Gain control of target creature". Its modifications are those of c, which the effect has a part in each layer some of them
	// are in (613.6), with the objects c.Objects says: [TheseObjects] are the permanents, the spells and the cards in exile of the set that are still there, the permanent a permanent spell becomes staying in it (400.7a, 400.7b), and [Matching] the objects that match as it begins (611.2c),
	// a set that doesn't change afterwards. Each of its rules modifications has the objects it is about.
	// Its replacement effects (614.1), c.Replacements, are those of a zone change ([Replacement] of [ProposedZoneChange]), each watching the moves of the objects in its Affected, or of every object if it has none.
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

	// CreateDelayedTriggerThisTurn creates the delayed triggered ability with the stated duration "this turn" (603.7b): it triggers each time its trigger condition is met
	// after this resolution, until the cleanup step ends it (514.2).
	CreateDelayedTriggerThisTurn(a TriggeredAbility)
	// CreateDelayedTriggerThisCombat is [Ctx.CreateDelayedTriggerThisTurn] for the stated duration "this combat": until the combat phase ends (511.3).
	CreateDelayedTriggerThisCombat(a TriggeredAbility)
	// CreateDelayedTriggerUntilYourNextTurn is [Ctx.CreateDelayedTriggerThisTurn] for the stated duration "until your next turn": until the next turn of its controller
	// begins (611.2a).
	CreateDelayedTriggerUntilYourNextTurn(a TriggeredAbility)

	// BecomeMonarch makes the player the monarch, so the player who was is no longer (726.3).
	BecomeMonarch(p PlayerID)

	// RandomOpponent returns one of your opponents still in the game, chosen at random with the game's random source; false if there is none.
	RandomOpponent() (PlayerID, bool)
	// FlipCoin has you flip a coin and call heads or tails, and reports whether you won the flip, your call matching how it came up (705.2). The game's random source
	// decides it (705.1).
	FlipCoin() bool
	// AtRandom returns one of the objects, chosen at random with the game's random source; false if there is none.
	AtRandom(ids ...ObjectID) (ObjectID, bool)
}
