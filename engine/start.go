package engine

import (
	"errors"
	"fmt"

	"mtg-engine/model"
)

// Start is a game as one of its steps begins (500), which [NewGameAt] begins a game at: whose turn and which step it is, and what each player has.
// It holds no history, which is reached by playing from it: no spell or ability on the stack, no continuous effect a resolution created and no link one made (611.2, 607.2a),
// no designation (701.15), no combat, nothing done earlier in the turn (lands played 305.2, spells cast, loyalty abilities activated 606.3), no mana in a pool (500.5),
// no player who has left the game (800.4a), no object as it was before it last changed zones (400.7), and no card in exile that an effect keeps a permission or a link for,
// such as a warped card (702.185b).
// A start can't state what a timestamp it doesn't hold would make: a keyword counter put on a permanent after a later one entered, or a host that transformed after an Aura became attached to it.
type Start struct {
	// Turn is the turn's number, from 1. The active player of turn 1 is the starting player, who skips the draw step of a two-player game (103.8a).
	Turn int
	// Active is the active player, whose turn it is (102.1).
	Active PlayerID
	// Step is the step the game begins. It can be any step but the declare blockers and combat damage steps, which a turn without attacking creatures skips (508.8), and a start has no combat.
	Step Step
	// Players are the players in the game, in turn order (101.4): Players[i] is player i; at least two.
	// Their cards are the game's objects by player in turn order: each player's library, hand, graveyard and exile, in the order they list them.
	Players []PlayerStart
	// Battlefield lists the permanents in their timestamp order (613.7): each entered the battlefield, or last became attached or transformed, after the ones before it
	// (613.7d, 613.7e, 613.7g). The permanents are the game's first objects: Battlefield[i] is object i+1. A phased-out permanent is listed too (702.26d).
	Battlefield []Permanent
}

// PlayerStart is what a player of a [Start] has.
type PlayerStart struct {
	// Life is the player's life total (119.1), with no default: a format's starting life total is for a game's beginning (103.4), not a start's.
	// It may be 0 or less: the game performs state-based actions before the step begins ([NewGameAt]).
	Life int
	// Counters are the counters the player has (122.1), poison counters included (122.1f).
	Counters model.Counters
	// Library names the cards of the player's library from the bottom up, the last one on top, which they draw next (121.1), as [Game.Library] lists them. It isn't shuffled.
	Library []string
	// Hand names the cards in the player's hand.
	Hand []string
	// Graveyard names the cards of the player's graveyard from the bottom up, the last one on top (404.1).
	Graveyard []string
	// Exile names the cards the player owns in exile, face up (406.3), in the order they were exiled. [Game.Exile] lists each player's in turn.
	Exile []string
}

// Permanent is a permanent of a [Start] (110.1): a card or a token on the battlefield, with its status (110.5) and what is marked on it.
type Permanent struct {
	// Card names the card it is or, for a token, the card it is a copy of (111.1, 707.2).
	// TODO(#262): a token a card creates, such as a Treasure, can't be stated until the catalog names its tokens.
	Card string
	// Owner is the player who owns it (108.3). A token is owned by the player it entered the battlefield under (111.2).
	Owner PlayerID
	// EnteredUnder is the player it entered the battlefield under. That player controls it, unless a control-changing effect of a static ability in the start,
	// such as Control Magic's, gives it to another (110.2, 613.1b). A permanent an effect gave a player for the rest of the game, such as Aura Graft's, is stated as entered under that player.
	// Layer 2 then gives the same result, except for that effect's timestamp against a static one. A token can't be: it entered under its owner (111.2).
	EnteredUnder PlayerID
	// Token reports whether it is a token (111.1).
	Token bool
	// BackFaceUp reports whether it is a double-faced permanent with its back face up (712.6d, 712.6e): transformed, or put onto the battlefield that way, with the timestamp it took
	// as it turned that face up (613.7g). The face up can't be an instant or sorcery face (110.4).
	BackFaceUp bool
	// Tapped reports whether it is tapped (110.5). The untap step untaps the active player's permanents as it begins (502.3): a tapped permanent of theirs at their upkeep
	// is one their untap step left so, as an effect kept it tapped or the step was skipped.
	Tapped bool
	// SummoningSick reports that its controller hasn't controlled it continuously since their most recent turn began (302.6).
	// It is true for every permanent of a player who has had no turn, which at turn 1 is every player but the active one.
	// It is false for every permanent of the active player at the untap or upkeep step: their turn begins with the untap step, and nothing comes under their control before the upkeep's priority (502.4).
	SummoningSick bool
	// Counters are the counters on it (122.1). A planeswalker's loyalty is its loyalty counters (306.5b), so a start states them.
	// Its keyword counters take their timestamps just after its own (613.7c).
	Counters model.Counters
	// Damage is the damage marked on it (120.6), 0 or more. It is 0 at the untap and upkeep steps: the cleanup step before them removed all damage (514.2), and nothing deals damage in the untap step (502.4).
	Damage int
	// AttachedTo is the object it is attached to (301.5a, 303.4b), as [Game.AttachedTo] returns it, 0 for nothing: a permanent listed before it, as it became attached
	// after that one's timestamp (613.7e).
	// The start doesn't check that it can be attached there: the game performs state-based actions before the step begins (704.5m, 704.5n).
	AttachedTo ObjectID
	// PhasedOut reports whether it is phased out (702.26b). It phased out under the player who controls it as the start is otherwise, during whose untap step it phases in (502.1, 702.26d):
	// a phased-out permanent of the active player at their upkeep is one their untap step left so, as it has phasing (502.1) or the step was skipped.
	// What is attached to a phased-out permanent is phased out with it, indirectly (702.26g). An Aura that phased out directly before its host phased out can't be stated (702.26i).
	PhasedOut bool
}

// NewGameAt starts a game at the start, as configured.
// In one act it first performs state-based actions until none applies, as the last priority before the step would have (704.3); the abilities they trigger wait for the first priority (603.3),
// which comes after the step's turn-based actions: at a declare attackers step, after the attackers are declared.
// Then it begins the step as a game does: the step's turn-based actions (703.4), the abilities that trigger at its beginning, then state-based actions
// and triggered abilities before the active player receives priority (117.3a, 117.5). An untap step goes on to the upkeep (502.4).
// An active player who has lost by then at an untap or upkeep step left the game before their turn began, which doesn't begin (800.4k): the next player's turn begins,
// numbered as the start's. From the draw step on, their turn goes on without them (800.4j).
// The game may already be waiting for a choice ([Game.Waiting]), or be over. The start's objects are new objects (400.7), whose IDs follow the order [Start] gives.
// It returns [ErrTooFewPlayers] for fewer than two players, then the errors [NewGame] returns for the configuration, [ErrNoFormat] and those of its checks, before the start's other errors:
// an error for a start whose fields break their own docs, wrapping [ErrUnknownCard] where it applies.
func NewGameAt(cfg Config, s Start) (*Game, error) {
	g, err := newGameAt(cfg, s)
	if err != nil {
		return nil, err
	}
	return g, g.act(func(g *Game) error {
		g.performStateBasedActionsUntilNone()
		switch {
		case g.endIfDecided():
		case s.Step <= StepUpkeep && !g.inGame(s.Active):
			beginNextTurn(g)
		default:
			g.beginStep(s.Step)
		}
		return nil
	})
}

// newGameAt returns the game at the start, as configured, with every object of the start put in its place and the game settled, before any state-based action.
func newGameAt(cfg Config, s Start) (*Game, error) {
	g, err := newGameOf(cfg, len(s.Players))
	if err != nil {
		return nil, err
	}
	if err := s.check(); err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	g.turn, g.active, g.step = s.Turn, s.Active, s.Step
	g.beginSimultaneous() // one batch, so that the game settles once everything is in place
	err = putStart(g, s)
	g.endSimultaneous()
	if err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	g.phaseOut(s.phasingOut()) // as the layers make the control of each, once the game has settled (702.26d)
	if err := noteSummoningSickness(g, s); err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	return g, nil
}

// check returns why the start breaks the docs of its fields, nil if it doesn't, for what can be told without the catalog or the game; it has at least two players.
func (s Start) check() error {
	switch {
	case s.Turn < 1:
		return fmt.Errorf("turn %d: turns are numbered from 1", s.Turn)
	case !s.isPlayer(s.Active):
		return fmt.Errorf("active player %d: no such player", s.Active)
	case s.Step < StepUntap || s.Step > StepCleanup:
		return fmt.Errorf("step %d: no such step", s.Step)
	case s.Step == StepDeclareBlockers || s.Step == StepCombatDamage:
		return fmt.Errorf("step %v: a turn without attacking creatures skips it (508.8)", s.Step)
	}
	for i, perm := range s.Battlefield {
		if err := s.checkPermanent(perm); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, perm.Card, err)
		}
		if err := s.checkHost(i, perm); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, perm.Card, err)
		}
	}
	return nil
}

// checkHost returns why the permanent at index i of the battlefield can't be attached to what it is, nil if it can be: nothing, or a permanent listed before it (613.7e).
func (s Start) checkHost(i int, perm Permanent) error {
	if perm.AttachedTo < 0 || perm.AttachedTo >= permanentID(i) {
		return fmt.Errorf("attached to object %d, which isn't a permanent listed before it: it became attached after its host's timestamp (613.7e)", perm.AttachedTo)
	}
	if perm.AttachedTo != 0 && !perm.PhasedOut && s.permanent(perm.AttachedTo).PhasedOut {
		return fmt.Errorf("phased in, attached to object %d, which is phased out: it phased out with it (702.26g)", perm.AttachedTo)
	}
	return nil
}

// checkPermanent returns why the permanent breaks the docs of its fields, nil if it doesn't, for what can be told without the catalog or the game.
func (s Start) checkPermanent(perm Permanent) error {
	switch {
	case !s.isPlayer(perm.Owner):
		return fmt.Errorf("owner %d: no such player", perm.Owner)
	case !s.isPlayer(perm.EnteredUnder):
		return fmt.Errorf("entered under player %d: no such player", perm.EnteredUnder)
	case perm.Token && perm.Owner != perm.EnteredUnder:
		return fmt.Errorf("a token owned by player %d entered under player %d: a token is owned by the player it entered under (111.2)", perm.Owner, perm.EnteredUnder)
	case perm.Damage < 0:
		return fmt.Errorf("damage %d: damage is marked, or not (120.6)", perm.Damage)
	case perm.Damage > 0 && (s.Step == StepUntap || s.Step == StepUpkeep):
		return fmt.Errorf("damage %d at the %v step: the cleanup step removed it (514.2)", perm.Damage, s.Step)
	}
	return nil
}

// phasingOut returns the phased-out permanents of the start, as the game's objects: [Game.phaseOut] has those attached to another of them phase out with it, indirectly (702.26g).
func (s Start) phasingOut() []ObjectID {
	var ids []ObjectID
	for i, perm := range s.Battlefield {
		if perm.PhasedOut {
			ids = append(ids, permanentID(i))
		}
	}
	return ids
}

// isPlayer reports whether a player of the start has the ID.
func (s Start) isPlayer(p PlayerID) bool { return p >= 0 && int(p) < len(s.Players) }

// permanentID returns the object that the permanent at index i of [Start.Battlefield] is in the game: the permanents are its first objects.
func permanentID(i int) ObjectID { return ObjectID(i + 1) }

// permanent returns the permanent of the start that the object id of the game is, as [permanentID] gives it.
func (s Start) permanent(id ObjectID) Permanent { return s.Battlefield[id-1] }

// putStart puts the objects of the start in their zones, in the order the start gives them.
func putStart(g *Game, s Start) error {
	for i, perm := range s.Battlefield {
		if err := putPermanent(g, perm); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, perm.Card, err)
		}
	}
	for p, ps := range s.Players {
		if err := putPlayer(g, PlayerID(p), ps); err != nil {
			return fmt.Errorf("player %d: %w", p, err)
		}
	}
	return nil
}

// putPermanent puts the permanent onto the battlefield, as a new object under the control of the player it entered under (110.2), then turns its back face up (613.7g)
// and puts its counters on it (613.7c), each taking its timestamp: what the layers read goes through the paths a game takes. Its status and its damage are marks, which the layers don't read.
func putPermanent(g *Game, perm Permanent) error {
	def, ok := g.catalog.lookup(perm.Card)
	if !ok {
		return fmt.Errorf("card %s: %w", perm.Card, ErrUnknownCard)
	}
	c := g.newCard(def, perm.Owner, false)
	g.cards[c].token = perm.Token
	face := model.FormNormal
	if perm.BackFaceUp {
		face = model.FormBackFace
		if _, ok := def.form(face); !ok {
			return errors.New("its back face is up, and it has none (712.1)")
		}
	}
	if t := g.faceOf(c, face).Types; t.Has(CardTypeInstant) || t.Has(CardTypeSorcery) {
		return errors.New("an instant or sorcery face can't be up on the battlefield (110.4)")
	}
	id := g.putCard(c, zoneBattlefield, perm.EnteredUnder)
	if perm.BackFaceUp {
		g.setFace(id, face)
	}
	for kind, n := range perm.Counters.All() {
		g.addCounters(id, kind, n)
	}
	o := &g.objects[id]
	o.tapped, o.damage = perm.Tapped, perm.Damage
	o.attachedTo = perm.AttachedTo // its timestamp, after its host's, is that of its attachment (613.7e)
	return nil
}

// noteSummoningSickness has each permanent of the start under its controller's control since the turn its SummoningSick says (302.6): the start's turn, or before that player's
// most recent turn began; and the active player's most recent turn begun at the start's turn once its untap step, which begins it, is past.
// It returns why a permanent can't be as the start says, the control of each read as the layers make it.
func noteSummoningSickness(g *Game, s Start) error {
	if s.Step > StepUntap {
		g.players[s.Active].turnBegan = s.Turn
	}
	for i, perm := range s.Battlefield {
		id := permanentID(i)
		o, _ := g.Object(id)
		switch {
		case perm.SummoningSick && o.Controller == s.Active && (s.Step == StepUntap || s.Step == StepUpkeep):
			return fmt.Errorf("battlefield %d (%s): summoning sick under the active player at the %v step, whose turn began with nothing new under their control (502.4)", i, perm.Card, s.Step)
		case !perm.SummoningSick && o.Controller != s.Active && s.Turn == 1:
			return fmt.Errorf("battlefield %d (%s): not summoning sick under player %d, who has had no turn (302.6)", i, perm.Card, o.Controller)
		}
		g.objects[id].enteredTurn = 0
		if perm.SummoningSick {
			g.objects[id].enteredTurn = s.Turn
		}
	}
	return nil
}

// putPlayer gives player p their life total and counters, and puts their cards in their zones, each list from its first card.
func putPlayer(g *Game, p PlayerID, ps PlayerStart) error {
	pl := &g.players[p]
	pl.life, pl.counters = ps.Life, ps.Counters
	zones := []struct {
		name  string
		zone  zone
		cards []string
	}{{"library", zoneLibrary, ps.Library}, {"hand", zoneHand, ps.Hand}, {"graveyard", zoneGraveyard, ps.Graveyard}, {"exile", zoneExile, ps.Exile}}
	for _, z := range zones {
		for _, name := range z.cards {
			def, ok := g.catalog.lookup(name)
			if !ok {
				return fmt.Errorf("%s card %s: %w", z.name, name, ErrUnknownCard)
			}
			g.putCard(g.newCard(def, p, false), z.zone, p)
		}
	}
	return nil
}

// beginNextTurn begins the next player's turn in place of the start's, which doesn't begin: its active player left the game before it began (800.4k).
// The turn before the start's was the last to begin, so the next player's takes the start's number.
// What the start says came under the next player's control in its turn came under it before their turn began (302.6). Another player's permanent keeps its turn:
// at turn 1 the one before is 0, which no player who has had no turn controls a permanent since.
func beginNextTurn(g *Game) {
	next := g.nextInGame(g.active)
	for id := ObjectID(1); int(id) < len(g.objects); id++ { // object 0 is none
		if o := &g.objects[id]; o.zone == zoneBattlefield && o.enteredTurn == g.turn && g.controller(id) == next {
			o.enteredTurn = g.turn - 1
		}
	}
	g.turn--
	g.beginStep(StepCleanup + 1)
}
