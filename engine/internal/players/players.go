// Package players keeps a game's players: their seats in turn order, who is still in the game, their life, mana pools and counters, what else the rules keep about a player, and how the game ends (104.2a, 104.2b, 104.4a, 104.4c).
package players

import (
	"slices"

	"mtg-engine/model"
)

// lifeRules is what the players ask of the rules in force about a player's life (119.7, 119.8).
type lifeRules interface {
	CantGainLife(p model.PlayerID) bool
	CantLoseLife(p model.PlayerID) bool
}

// lifeChanges is how what reads a life total is told it changed.
type lifeChanges interface {
	LifeChanged()
}

// recording is how the players record the events of the game.
type recording interface {
	Record(e model.Event)
}

// losing is what the players ask as a player loses life: the rules in force and the events of the game.
// It also asks what the replacement effects make of the loss (614.1).
type losing interface {
	lifeRules
	lifeChanges
	recording
	ReplaceLifeLoss(e model.ProposedLifeLoss) model.ProposedLifeLoss
}

// gaining is what the players ask as a player gains life: the rules in force, the replacement effects (614.1) and the events of the game.
type gaining interface {
	lifeRules
	lifeChanges
	recording
	ReplaceLifeGain(e model.ProposedLifeGain) model.ProposedLifeGain
}

// fingerprintWriter is what the players write their state in, for the game's fingerprint.
type fingerprintWriter interface {
	Num(n int)
	Flag(v bool)
	Mana(m model.Mana)
	Counters(c model.Counters)
	// Open and Close bracket a list.
	Open()
	Close()
}

// Players are the game's players, by ID (102.1).
// Its methods that read or change a player's state panic for an ID no player has, unless they say otherwise.
type Players []player

type player struct {
	landsPlayed int  // lands played this turn
	cardsDrawn  int  // cards drawn this turn
	lifeGains   int  // times they have gained life this turn (119.9)
	lifeGained  int  // life they have gained this turn (119.9)
	lifeLost    int  // life they have lost this turn (119.3)
	drewInStep  bool // has drawn a card in the current step
	pool        pool
	life        int
	counters    model.Counters
	// commanderDamage is the combat damage dealt to the player over the course of the game by each commander that dealt them any (903.10a).
	commanderDamage []commanderDamage
	turnBegan       int // the turn number of their most recent turn; 0 before their first turn, and in a game begun at a start before their first turn after it (302.6)
	turnsTaken      int // the turns of theirs that have begun

	drewFromEmpty bool // attempted to draw from an empty library since the last state-based action check
	left          bool // has left the game (800.4), as a player does who loses it (104.3)
	passed        bool // has passed priority with no action taken since (117.3d, 117.4)
}

// commanderDamage is the combat damage a commander has dealt a player over the course of the game (903.10a).
type commanderDamage struct {
	commander model.CardID
	amount    int
}

// New returns the players of a game of n, who have nothing yet.
func New(n int) Players { return make(Players, n) }

// Count returns the number of players the game started with, as the PlayerID one past the last player's.
func (ps Players) Count() model.PlayerID { return model.PlayerID(len(ps)) }

// IsPlayer reports whether a player has the ID, which may be any.
func (ps Players) IsPlayer(p model.PlayerID) bool { return p >= 0 && p < ps.Count() }

// InGame reports whether player p, any ID, is one, still in the game: they haven't left it (800.4).
func (ps Players) InGame(p model.PlayerID) bool { return ps.IsPlayer(p) && !ps[p].left }

// HasLeft reports whether player p, any ID, is one who has left the game (800.4).
func (ps Players) HasLeft(p model.PlayerID) bool { return ps.IsPlayer(p) && ps[p].left }

// Leave marks the player as having left the game (800.4); what becomes of what they own and control is the game's to do (800.4a).
func (ps Players) Leave(p model.PlayerID) { ps[p].left = true }

// Pass notes that the player passes priority (117.3d).
func (ps Players) Pass(p model.PlayerID) { ps[p].passed = true }

// AllPassed reports whether every player still in the game has passed since the last action (117.4).
// One who passed and then left counts for nobody (800.4a).
func (ps Players) AllPassed() bool {
	for _, pl := range ps {
		if !pl.passed && !pl.left {
			return false
		}
	}
	return true
}

// ForgetPasses has the passes made so far count no longer, as an action does (117.4).
func (ps Players) ForgetPasses() {
	for p := range ps {
		ps[p].passed = false
	}
}

// InGameCount returns the number of players still in the game.
func (ps Players) InGameCount() int {
	n := 0
	for _, pl := range ps {
		if !pl.left {
			n++
		}
	}
	return n
}

// SeatAfter returns the player after p in turn order, whether or not they have left the game.
func (ps Players) SeatAfter(p model.PlayerID) model.PlayerID { return (p + 1) % ps.Count() }

// NextInGame returns the player after p in turn order who hasn't left the game.
func (ps Players) NextInGame(p model.PlayerID) model.PlayerID {
	for range ps {
		p = ps.SeatAfter(p)
		if ps.InGame(p) {
			return p
		}
	}
	return p
}

// InAPNAPOrder returns the players still in the game in APNAP order (101.4), from the active player.
func (ps Players) InAPNAPOrder(active model.PlayerID) []model.PlayerID {
	order := make([]model.PlayerID, 0, len(ps))
	for i := range ps.Count() {
		if p := (active + i) % ps.Count(); ps.InGame(p) {
			order = append(order, p)
		}
	}
	return order
}

// APNAP returns the players, those among them still in the game, in APNAP order (101.4): the active player first, then the others in turn order.
func (ps Players) APNAP(active model.PlayerID, among []model.PlayerID) []model.PlayerID {
	return slices.DeleteFunc(ps.InAPNAPOrder(active), func(p model.PlayerID) bool { return !slices.Contains(among, p) })
}

// APNAPRank returns the place of player p in APNAP order (101.4), the active player's 0: the earlier the player chooses.
func (ps Players) APNAPRank(active, p model.PlayerID) int {
	return int((p - active + ps.Count()) % ps.Count())
}

// Life returns the player's life total.
func (ps Players) Life(p model.PlayerID) int { return ps[p].life }

// LifeGained returns the life the player has gained this turn (119.9).
func (ps Players) LifeGained(p model.PlayerID) int { return ps[p].lifeGained }

// LifeLost returns the life the player has lost this turn, whatever they have gained: by effects, damage and payments (119.3, 119.4, 120.3a).
func (ps Players) LifeLost(p model.PlayerID) int { return ps[p].lifeLost }

// StartWithLife gives the player the life total they start the game with (103.4), which is neither gained nor lost.
func (ps Players) StartWithLife(p model.PlayerID, life int) { ps[p].life = life }

// GainLife has the player gain n life (119.3) as the replacement effects make it (614.1), and returns the life they gained: none if a rule in force says they can't gain life (119.7), which no replacement effect sees (614.17c). Every gain of life goes through it, and records it.
func (ps Players) GainLife(g gaining, p model.PlayerID, n int) int {
	if n <= 0 || g.CantGainLife(p) {
		return 0
	}
	n = g.ReplaceLifeGain(model.ProposedLifeGain{Player: p, Amount: n}).Amount
	if n <= 0 {
		return 0 // a gain replaced by none is no life gain event (119.9, 119.10)
	}
	ps[p].life += n
	ps[p].lifeGained += n
	g.LifeChanged()
	ps[p].lifeGains++
	g.Record(model.GainedLife{Player: p, Amount: n, Nth: ps[p].lifeGains}) // 119.9
	return n
}

// LoseLife has the player lose n life (119.3), and returns the life they lost: none if a rule in force says they can't lose life (119.8). Every loss of life goes through it, and records it.
// They lose what the replacement effects make of n (614.1), which see no loss that can't happen (614.17c).
func (ps Players) LoseLife(g losing, p model.PlayerID, n int) int {
	if n <= 0 || g.CantLoseLife(p) {
		return 0
	}
	n = g.ReplaceLifeLoss(model.ProposedLifeLoss{Player: p, Amount: n}).Amount
	if n <= 0 {
		return 0 // a loss replaced by none doesn't happen (614.7)
	}
	ps[p].life -= n
	ps[p].lifeLost += n
	g.LifeChanged()
	g.Record(model.LostLife{Player: p, Amount: n}) // 119.3
	return n
}

// PayableLife returns the most life the player can pay (119.4): their life total, or none if they can't lose life, as paying life is losing it (119.8);
// 0 life can always be paid (118.3b, 119.4b), also by a player below 0.
func (ps Players) PayableLife(g lifeRules, p model.PlayerID) int {
	if g.CantLoseLife(p) {
		return 0
	}
	return max(ps[p].life, 0)
}

// Counters returns the counters the player has (122.1).
func (ps Players) Counters(p model.PlayerID) model.Counters { return ps[p].counters }

// StartWithCounters gives the player the counters they have as a game begun at a start begins.
func (ps Players) StartWithCounters(p model.PlayerID, c model.Counters) { ps[p].counters = c }

// AddCounters gives the player n counters of the kind, the last step of giving them (122.6).
func (ps Players) AddCounters(p model.PlayerID, kind model.CounterKind, n int) {
	pl := &ps[p]
	pl.counters = pl.counters.With(kind, pl.counters.Of(kind)+n)
}

// Pool returns the mana in the player's mana pool (106.4).
func (ps Players) Pool(p model.PlayerID) model.Mana { return ps[p].pool.total() }

// AddMana puts the mana in the player's mana pool (106.4), with the terms it carries (106.6), added by an ability of the source.
func (ps Players) AddMana(p model.PlayerID, mana model.Mana, terms model.ManaTerms, source model.ObjectID) {
	ps[p].pool.add(mana, terms, source)
}

// SpendablePool returns the mana in the player's mana pool that they may spend on a cost: spends says whether mana with those terms may be (106.6).
func (ps Players) SpendablePool(p model.PlayerID, spends func(model.ManaTerms) bool) model.Mana {
	return ps[p].pool.spendable(spends)
}

// SpendMana takes the mana, which the player's mana pool holds and they may spend on the cost, out of it (118.3a), and fires the riders of that mana that trigger.
func (ps Players) SpendMana(p model.PlayerID, mana model.Mana, spending Spending) {
	ps[p].pool.spend(mana, spending)
}

// SavePool returns what returns the player's mana pool to what it is now, as the undoing of an illegal cast or activation does (734.1).
func (ps Players) SavePool(p model.PlayerID) (restore func()) {
	was := ps[p].pool.copyInto(pool{})
	return func() { ps[p].pool = was }
}

// EmptyPools empties every player's mana pool of the unspent mana, as a step ends (500.5); turnEnds is whether the effects that last until end of turn have ended (514.2).
func (ps Players) EmptyPools(turnEnds bool) {
	for p := range ps {
		ps[p].pool.empty(turnEnds)
	}
}

// LandsPlayed returns the number of lands the player has played this turn (305.2).
func (ps Players) LandsPlayed(p model.PlayerID) int { return ps[p].landsPlayed }

// PlayedLand counts a land the player plays this turn (305.2).
func (ps Players) PlayedLand(p model.PlayerID) { ps[p].landsPlayed++ }

// ResetLandsPlayed counts the player's lands played anew, as their turn begins (305.2).
func (ps Players) ResetLandsPlayed(p model.PlayerID) { ps[p].landsPlayed = 0 }

// DrewCard counts a card the player has drawn and returns which of the cards they have drawn this turn it is (121.2).
func (ps Players) DrewCard(p model.PlayerID) int {
	ps[p].drewInStep = true
	ps[p].cardsDrawn++
	return ps[p].cardsDrawn
}

// ResetTurnTallies counts the cards every player has drawn, the times they have gained life, and the life they have gained and lost anew, as a turn begins (603.2).
func (ps Players) ResetTurnTallies() {
	for i := range ps {
		ps[i].cardsDrawn = 0
		ps[i].lifeGains = 0
		ps[i].lifeGained, ps[i].lifeLost = 0, 0
	}
}

// DrewInStep reports whether the player has drawn a card in the current step.
func (ps Players) DrewInStep(p model.PlayerID) bool { return ps[p].drewInStep }

// ForgetStepDraws forgets the cards every player has drawn in the step, as another one begins.
func (ps Players) ForgetStepDraws() {
	for i := range ps {
		ps[i].drewInStep = false
	}
}

// TurnBegan notes that the turn of the number is the player's most recent one (302.6), one more they have taken.
func (ps Players) TurnBegan(p model.PlayerID, turn int) {
	ps[p].turnBegan = turn
	ps[p].turnsTaken++
}

// NoteTurnsTakenBefore notes, for a game begun at a start, the turns taken before its turn of the number, the active player's:
// the players, the starting one first (103.8), took them in turn order.
func (ps Players) NoteTurnsTakenBefore(turn int, active model.PlayerID) {
	n := len(ps)
	for p := range ps {
		back := (int(active)-p+n-1)%n + 1 // how many turns before the start's their most recent one was
		ps[p].turnsTaken = (turn - 1 - back + n) / n
	}
}

// TurnsTaken returns how many turns of theirs have begun.
func (ps Players) TurnsTaken(p model.PlayerID) int { return ps[p].turnsTaken }

// ControlledSinceTurnBegan reports whether the player has controlled a permanent continuously since their most recent turn began (302.6):
// since is the turn since which they have controlled it. A permanent set up as there since before the game began, that a start says isn't summoning sick, or that the starting player began the game with (103.6a),
// is at turn 0, and counts as controlled since before any turn began.
func (ps Players) ControlledSinceTurnBegan(p model.PlayerID, since int) bool {
	return since == 0 || since < ps[p].turnBegan
}

// DrewFromEmpty reports whether the player has attempted to draw from an empty library since the last state-based action check (704.5b).
func (ps Players) DrewFromEmpty(p model.PlayerID) bool { return ps[p].drewFromEmpty }

// NoteDrawFromEmpty notes that the player attempted to draw from an empty library (704.5b).
func (ps Players) NoteDrawFromEmpty(p model.PlayerID) { ps[p].drewFromEmpty = true }

// ForgetDrawFromEmpty forgets the player's attempt to draw from an empty library, once a state-based action check has seen it (704.5b).
func (ps Players) ForgetDrawFromEmpty(p model.PlayerID) { ps[p].drewFromEmpty = false }

// CommanderDamageFrom returns the combat damage the commander has dealt the player over the course of the game (903.10a).
func (ps Players) CommanderDamageFrom(p model.PlayerID, commander model.CardID) int {
	for _, d := range ps[p].commanderDamage {
		if d.commander == commander {
			return d.amount
		}
	}
	return 0
}

// MostCommanderDamage returns the most combat damage any one commander has dealt the player over the course of the game (704.6c).
func (ps Players) MostCommanderDamage(p model.PlayerID) int {
	most := 0
	for _, d := range ps[p].commanderDamage {
		most = max(most, d.amount)
	}
	return most
}

// AddCommanderDamage records combat damage the commander dealt the player (903.10a).
func (ps Players) AddCommanderDamage(p model.PlayerID, commander model.CardID, amount int) {
	pl := &ps[p]
	for i := range pl.commanderDamage {
		if pl.commanderDamage[i].commander == commander {
			pl.commanderDamage[i].amount += amount
			return
		}
	}
	pl.commanderDamage = append(pl.commanderDamage, commanderDamage{commander: commander, amount: amount})
}

// CopyInto returns a copy of the players that shares with them no memory changed in place, made in what into holds where it is large enough.
func (ps Players) CopyInto(into Players) Players {
	c := slices.Grow(into[:0], len(ps))[:len(ps)]
	for p, pl := range ps {
		pl.commanderDamage = append(c[p].commanderDamage[:0], pl.commanderDamage...)
		pl.pool = pl.pool.copyInto(c[p].pool)
		c[p] = pl
	}
	return c
}

// Fingerprint writes all the player has come to.
func (ps Players) Fingerprint(w fingerprintWriter, p model.PlayerID) {
	pl := &ps[p]
	w.Num(pl.landsPlayed)
	w.Num(pl.cardsDrawn)
	w.Num(pl.lifeGains)
	w.Num(pl.lifeGained)
	w.Num(pl.lifeLost)
	w.Flag(pl.drewInStep)
	pl.pool.fingerprint(w)
	w.Num(pl.life)
	w.Counters(pl.counters)
	w.Open()
	for _, d := range pl.commanderDamage {
		w.Num(int(d.commander))
		w.Num(d.amount)
	}
	w.Close()
	w.Num(pl.turnBegan)
	w.Num(pl.turnsTaken)
	w.Flag(pl.drewFromEmpty)
	w.Flag(pl.left)
	w.Flag(pl.passed)
}
