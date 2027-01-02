package engine

import (
	"cmp"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"

	"mtg-engine/engine/internal/counters"
	"mtg-engine/engine/internal/doublefaced"
	"mtg-engine/engine/internal/knowing"
	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/phasing"
	"mtg-engine/engine/internal/priority"
	"mtg-engine/engine/internal/zonechange"
	"mtg-engine/internal/cardtext"
	"mtg-engine/model"
)

// Start is a game as one of its steps begins (500), which [NewGameAt] begins a game at: whose turn and which step it is, and what each player has.
// It holds no history, which is reached by playing from it: no spell or ability on the stack, no continuous effect a resolution created and no link one made (611.2, 607.2a),
// no combat, nothing done earlier in the turn (lands played 305.2, spells cast, loyalty abilities activated 606.3), no mana in a pool (500.5),
// no player who has left the game (800.4a), no object as it was before it last changed zones (400.7), and no card in exile that an effect keeps a permission or a link for,
// such as a warped card (702.185b).
// A start can't state what a timestamp it doesn't hold would make: a keyword counter put on a permanent after a later one entered, or a host that transformed after an Aura became attached to it.
type Start struct {
	// Turn is the turn's number, from 1. The active player of turn 1 is the starting player, who skips the draw step of a two-player game (103.8a).
	Turn int
	// Active is the active player, whose turn it is (102.1).
	Active model.PlayerID
	// Step is the step the game begins. It can be any step but the declare blockers and combat damage steps, which a combat with no attacker declared skips (508.8), and a start has no combat.
	Step model.Step
	// Players are the players in the game, in turn order (101.4): Players[i] is player i; at least two.
	// Their cards are the game's objects by player in turn order: each player's library, hand, graveyard and exile, with IDs in the order they list them,
	// which a shuffled library's positions don't follow.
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
	// Library is the player's library ([NewLibrary]), which says which part of its order is stated: all of it ([NewLibrary]), none of it ([Library.Shuffled]), or its top alone ([Library.Shuffled] with [Library.WithTop]).
	Library Library
	// Hand names the cards in the player's hand.
	Hand []string
	// Graveyard names the cards of the player's graveyard from the bottom up, the last one on top (404.1).
	Graveyard []string
	// Exile names the cards the player owns in exile, face up (406.3), in the order they were exiled. [Game.Exile] lists each player's in turn.
	Exile []string
	// Commanders are the player's commanders (903.3), which the format must allow, as [CheckCommanders] says.
	Commanders []Commander
}

// Commander is a commander of a player of a [Start] (903.3). It is the card with that name the player owns, wherever the start lists it, which can be only one place,
// or the command zone if the start lists it nowhere (903.6). The commanders put there are the game's last objects, by player in turn order.
// A commander in a graveyard or in exile is one its owner chose to leave there (903.9a): state-based actions have been checked since it was put there.
type Commander struct {
	// Card names the commander's card.
	Card string
	// Casts is how many times its owner has cast it from the command zone this game, 0 or more, which the commander tax counts (903.8).
	Casts int
	// CombatDamage is the combat damage it has dealt each player over the course of the game (903.10a), 0 or more, by player.
	CombatDamage map[model.PlayerID]int
}

// Permanent is a permanent of a [Start] (110.1): a card or a token on the battlefield, with its status (110.5) and what is marked on it.
type Permanent struct {
	// Card names the card it is. Exactly one of Card, Token and TokenCopyOf is set.
	Card string
	// Token is what the effect that created it said it is (111.3), for a token: a predefined one, such as [model.TreasureToken] (111.10),
	// or one built with [model.CreatureToken] or [model.NewToken], as it is on the battlefield, an X it was created with included. [model.Token.Check] must accept it.
	Token model.Token
	// TokenCopyOf names the card a token is a copy of (707.2), or by whose name alone it was created (111.11): it has that card's characteristics, mana cost included.
	TokenCopyOf string
	// Owner is the player who owns it (108.3). A token is owned by the player it entered the battlefield under (111.2).
	Owner model.PlayerID
	// EnteredUnder is the player it entered the battlefield under. That player controls it, unless a control-changing effect of a static ability in the start,
	// such as Control Magic's, gives it to another (110.2, 613.1b). A permanent an effect gave a player for the rest of the game, such as Aura Graft's, is stated as entered under that player.
	// Layer 2 then gives the same result, except for that effect's timestamp against a static one. A token can't be: it entered under its owner (111.2).
	EnteredUnder model.PlayerID
	// BackFaceUp reports whether it is a double-faced permanent with its back face up (712.6d, 712.6e): transformed, or put onto the battlefield that way, with the timestamp it took
	// as it turned that face up (613.7g). The face up can't be an instant or sorcery face (110.4).
	BackFaceUp bool
	// Tapped reports whether it is tapped (110.5). The untap step untaps the active player's permanents as it begins (502.3): a tapped permanent of theirs at their upkeep
	// is one their untap step left so, as an effect kept it tapped or the step was skipped.
	Tapped bool
	// SummoningSick reports that its controller hasn't controlled it continuously since their most recent turn began (302.6).
	// It is true for every permanent of a player who has had no turn, which at turn 1 is every player but the active one.
	// It is false for every permanent of the active player at the untap or upkeep step: their turn begins with the untap step, and nothing comes under their control before the upkeep's priority (502.4).
	// One that isn't summoning sick also entered before this turn, which read ahead asks (702.155a).
	SummoningSick bool
	// Counters are the counters on it (122.1). A planeswalker's loyalty is its loyalty counters (306.5b), so a start states them.
	// Its keyword counters take their timestamps just after its own (613.7c).
	Counters model.Counters
	// Damage is the damage marked on it (120.6), 0 or more. It is 0 at the untap and upkeep steps: the cleanup step before them removed all damage (514.2), and nothing deals damage in the untap step (502.4).
	Damage int
	// AttachedTo is the object it is attached to (301.5a, 303.4b), as [Object.AttachedTo] reads it, 0 for nothing: a permanent listed before it, as it became attached
	// after that one's timestamp (613.7e).
	// The start doesn't check that it can be attached there: the game performs state-based actions before the step begins (704.5m, 704.5n).
	AttachedTo model.ObjectID
	// PhasedOut reports whether it is phased out (702.26b). It phased out under the player who controls it as the start is otherwise, during whose untap step it phases in (502.1, 702.26d):
	// a phased-out permanent of the active player at their upkeep is one their untap step left so, as it has phasing (502.1) or the step was skipped.
	// What is attached to a phased-out permanent is phased out with it, indirectly (702.26g). An Aura that phased out directly before its host phased out can't be stated (702.26i).
	PhasedOut bool
}

// checkStated returns why the permanent doesn't say what it is in one way, if it doesn't: exactly one of Card, Token and TokenCopyOf is set.
func (p Permanent) checkStated() error {
	var set []string
	if p.Card != "" {
		set = append(set, fmt.Sprintf("Card %q", p.Card))
	}
	if !p.Token.IsZero() {
		set = append(set, fmt.Sprintf("Token %q", p.Token.Values().Name))
	}
	if p.TokenCopyOf != "" {
		set = append(set, fmt.Sprintf("TokenCopyOf %q", p.TokenCopyOf))
	}
	switch len(set) {
	case 1:
		return nil
	case 0:
		return errors.New("sets none of Card, Token and TokenCopyOf")
	}
	return fmt.Errorf("sets %s: one of Card, Token and TokenCopyOf alone says what it is", strings.Join(set, " and "))
}

// isToken reports whether it is a token (111.1).
func (p Permanent) isToken() bool { return !p.Token.IsZero() || p.TokenCopyOf != "" }

// label returns how the errors of a start name the permanent, by the one of [Permanent.Card], [Permanent.Token] and [Permanent.TokenCopyOf] that is set.
func (p Permanent) label() string {
	switch {
	case !p.Token.IsZero():
		return p.Token.Values().Name
	case p.TokenCopyOf != "":
		return "token copy of " + p.TokenCopyOf
	}
	return p.Card
}

// entry returns the definition of what the permanent is: what its token says, which [Start.check] has checked, or the card of the catalog it is or is a copy of.
func (p Permanent) entry(catalog *Catalog) (*cardtext.Entry, error) {
	if !p.Token.IsZero() {
		return cardtext.CompileToken(p.Token), nil
	}
	name := cmp.Or(p.Card, p.TokenCopyOf)
	def, ok := catalog.lookup(name)
	if !ok {
		return nil, fmt.Errorf("card %s: %w", name, ErrUnknownCard)
	}
	return def, nil
}

// NewGameAt starts a game at the start, as configured.
// In one act it first performs state-based actions until none applies or the game is over, as the last priority before the step would have (704.3); the abilities they trigger wait for the first priority (603.3),
// which comes after the step's turn-based actions: at a declare attackers step, after the attackers are declared.
// Then it begins the step as a game does: the step's turn-based actions (703.4), the abilities that trigger at its beginning, then state-based actions
// and triggered abilities before the active player receives priority (117.3a, 117.5). An untap step goes on to the upkeep (502.4).
// An active player who has lost by then at an untap or upkeep step left the game before their turn began, which doesn't begin (800.4k): the next player's turn begins,
// numbered as the start's. From the draw step on, their turn goes on without them (800.4j).
// Nothing has happened in its turn before the step it begins at: what a card reads of this turn, such as the spells cast, the life lost or the permanents
// that entered, starts empty.
// The game may already be waiting for a choice ([Game.Question]), or be over. The start's objects are new objects (400.7), whose IDs follow the order [Start] gives.
// It returns [ErrTooFewPlayers] for fewer than two players, then the errors [NewGame] returns for the configuration, [ErrNoFormat] and those of its checks, before the start's other errors:
// an error for a start whose fields break their own docs, wrapping [ErrUnknownCard] where it applies.
// For a player's commanders, it returns what [CheckCommanders] does.
func NewGameAt(cfg Config, s Start) (*Game, error) {
	g, err := newGameAt(cfg, s)
	if err != nil {
		return nil, err
	}
	return g, g.act(startingAt{step: s.Step, active: s.Active})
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
	g.world.Turn.StartAt(s.Turn, s.Active, s.Step)
	g.world.Players.NoteTurnsTakenBefore(s.Turn, s.Active)
	g.world.Batch.Begin() // one batch, so that the game settles once everything is in place
	err = putStart(g, s)
	g.world.End((*asks)(g))
	if err != nil {
		return nil, fmt.Errorf("starting a game: %w", err)
	}
	phasing.PhaseOut(&g.world, (*asks)(g), s.phasingOut()) // as the layers make the control of each, once the game has settled (702.26d)
	g.knowledge = knowing.Knowledge{}                      // what a permanent then phased out showed was never seen (702.26b)
	(*asks)(g).NoteShown()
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
	case s.Step < model.StepUntap || s.Step > model.StepCleanup:
		return fmt.Errorf("step %d: no such step", s.Step)
	case s.Step == model.StepDeclareBlockers || s.Step == model.StepCombatDamage:
		return fmt.Errorf("step %v: a combat with no attacker declared skips it (508.8)", s.Step)
	}
	for i, permanent := range s.Battlefield {
		if err := permanent.checkStated(); err != nil {
			return fmt.Errorf("battlefield %d: %w", i, err)
		}
		if !permanent.Token.IsZero() {
			if err := permanent.Token.Check(); err != nil {
				return fmt.Errorf("battlefield %d: %w", i, err) // which names the token
			}
		}
		if err := s.checkPermanent(permanent); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, permanent.label(), err)
		}
		if err := s.checkHost(i, permanent); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, permanent.label(), err)
		}
	}
	for p, ps := range s.Players {
		for _, c := range ps.Commanders {
			if err := s.checkCommander(c); err != nil {
				return fmt.Errorf("player %d: commander %s: %w", p, c.Card, err)
			}
		}
	}
	return nil
}

// checkHost returns why the permanent at index i of the battlefield can't be attached to what it is, nil if it can be: nothing, or a permanent listed before it (613.7e).
func (s Start) checkHost(i int, permanent Permanent) error {
	if permanent.AttachedTo < 0 || permanent.AttachedTo >= permanentID(i) {
		return fmt.Errorf("attached to object %d, which isn't a permanent listed before it: it became attached after its host's timestamp (613.7e)", permanent.AttachedTo)
	}
	if permanent.AttachedTo != 0 && !permanent.PhasedOut && s.permanent(permanent.AttachedTo).PhasedOut {
		return fmt.Errorf("phased in, attached to object %d, which is phased out: it phased out with it (702.26g)", permanent.AttachedTo)
	}
	return nil
}

// checkCommander returns why the commander breaks the docs of its fields, nil if it doesn't, for what can be told without the catalog or the game.
func (s Start) checkCommander(c Commander) error {
	if c.Casts < 0 {
		return fmt.Errorf("cast %d times: a count is 0 or more (903.8)", c.Casts)
	}
	for _, p := range slices.Sorted(maps.Keys(c.CombatDamage)) {
		switch n := c.CombatDamage[p]; {
		case !s.isPlayer(p):
			return fmt.Errorf("combat damage to player %d: no such player", p)
		case n < 0:
			return fmt.Errorf("combat damage %d to player %d: damage dealt is 0 or more (903.10a)", n, p)
		}
	}
	return nil
}

// checkPermanent returns why the permanent breaks the docs of its fields, nil if it doesn't, for what can be told without the catalog or the game.
func (s Start) checkPermanent(permanent Permanent) error {
	switch {
	case !s.isPlayer(permanent.Owner):
		return fmt.Errorf("owner %d: no such player", permanent.Owner)
	case !s.isPlayer(permanent.EnteredUnder):
		return fmt.Errorf("entered under player %d: no such player", permanent.EnteredUnder)
	case permanent.isToken() && permanent.Owner != permanent.EnteredUnder:
		return fmt.Errorf("a token owned by player %d entered under player %d: a token is owned by the player it entered under (111.2)", permanent.Owner, permanent.EnteredUnder)
	case permanent.Damage < 0:
		return fmt.Errorf("damage %d: damage is marked, or not (120.6)", permanent.Damage)
	case permanent.Damage > 0 && (s.Step == model.StepUntap || s.Step == model.StepUpkeep):
		return fmt.Errorf("damage %d at the %v step: the cleanup step removed it (514.2)", permanent.Damage, s.Step)
	}
	return nil
}

// phasingOut returns the phased-out permanents of the start, as the game's objects: [phasing.PhaseOut] has those attached to another of them phase out with it, indirectly (702.26g).
func (s Start) phasingOut() []model.ObjectID {
	var ids []model.ObjectID
	for i, permanent := range s.Battlefield {
		if permanent.PhasedOut {
			ids = append(ids, permanentID(i))
		}
	}
	return ids
}

// isPlayer reports whether a player of the start has the ID.
func (s Start) isPlayer(p model.PlayerID) bool { return p >= 0 && int(p) < len(s.Players) }

// permanentID returns the object that the permanent at index i of [Start.Battlefield] is in the game: the permanents are its first objects.
func permanentID(i int) model.ObjectID { return model.ObjectID(i + 1) }

// permanent returns the permanent of the start that the object id of the game is, as [permanentID] gives it.
func (s Start) permanent(id model.ObjectID) Permanent { return s.Battlefield[id-1] }

// putStart makes the objects of the start and puts them in their zones, in the order the start gives them, a shuffled library's then shuffled.
func putStart(g *Game, s Start) error {
	for i, permanent := range s.Battlefield {
		if err := putPermanent(g, permanent); err != nil {
			return fmt.Errorf("battlefield %d (%s): %w", i, permanent.label(), err)
		}
	}
	for p, ps := range s.Players {
		if err := putPlayer(g, model.PlayerID(p), ps); err != nil {
			return fmt.Errorf("player %d: %w", p, err)
		}
	}
	for p, ps := range s.Players {
		if err := putCommanders(g, model.PlayerID(p), ps.Commanders); err != nil {
			return fmt.Errorf("player %d: %w", p, err)
		}
	}
	return nil
}

// putCommanders has the cards player p owns with the names of the commanders be their commanders (903.3), once the format allows them ([CheckCommanders]):
// each the card the start lists, or else a new one in their command zone (903.6), with the times it was cast from there (903.8), whether its owner left it in a graveyard
// or exile (903.9a), and the combat damage it dealt each player (903.10a).
func putCommanders(g *Game, p model.PlayerID, commanders []Commander) error {
	names := make([]string, len(commanders))
	for i, c := range commanders {
		names[i] = c.Card
	}
	if err := CheckCommanders(g.format, names, g.catalog); err != nil {
		return err
	}
	for _, c := range commanders {
		def, _ := g.catalog.lookup(c.Card) // CheckCommanders has checked that the catalog holds it (ADR 0001)
		id, err := listedObject(g, p, def)
		if err != nil {
			return fmt.Errorf("commander %s: %w", c.Card, err)
		}
		if id == 0 {
			id = zonechange.PutCard(&g.world, g.world.Objects.NewCard(def, p, true), model.ZoneCommand, p)
		}
		o := g.world.Objects.Object(id)
		g.world.Objects.SetCommander(id, c.Casts)
		g.world.Objects.SetStayedOutOfCommandZone(id, o.Zone == model.ZoneGraveyard || o.Zone == model.ZoneExile)
		for q, n := range c.CombatDamage { // each key is another player's, so the map's order makes no difference
			if n > 0 { // a game notes only a commander that dealt the player damage
				g.world.Players.AddCommanderDamage(q, o.Card(), n)
			}
		}
	}
	return nil
}

// listedObject returns the object of the card of the definition that player p owns that the start has put in a zone, a token aside; 0 for none.
// It returns an error for two, as a commander is one card (903.3).
func listedObject(g *Game, p model.PlayerID, def *cardtext.Entry) (model.ObjectID, error) {
	var found model.ObjectID
	for id := range g.world.Objects.IDs() { // object 0 is of no card, whose entry is none
		if c := g.world.Objects.Card(g.world.Objects.Object(id).Card()); c.Entry() != def || c.Owner() != p || c.IsToken() {
			continue
		}
		if found != 0 {
			return 0, errors.New("listed twice: a commander is one card (903.3)")
		}
		found = id
	}
	return found, nil
}

// putPermanent puts the permanent onto the battlefield, as a new object under the control of the player it entered under (110.2), then turns its back face up (613.7g)
// and puts its counters on it (613.7c), each taking its timestamp: what the layers read goes through the paths a game takes. Its status and its damage are marks, which the layers don't read.
func putPermanent(g *Game, permanent Permanent) error {
	def, err := permanent.entry(g.catalog)
	if err != nil {
		return err
	}
	c := g.world.Objects.NewCard(def, permanent.Owner, false)
	if permanent.isToken() {
		g.world.Objects.MarkToken(c)
	}
	face := model.FormNormal
	if permanent.BackFaceUp {
		face = model.FormBackFace
		if _, ok := def.Form(face); !ok {
			return errors.New("its back face is up, and it has none (712.1)")
		}
	}
	if t := layers.FaceIn(g.world.Objects.Card(c).Entry(), face).Types; t.Has(model.CardTypeInstant) || t.Has(model.CardTypeSorcery) {
		return errors.New("an instant or sorcery face can't be up on the battlefield (110.4)")
	}
	id := zonechange.PutCard(&g.world, c, model.ZoneBattlefield, permanent.EnteredUnder)
	if permanent.BackFaceUp {
		doublefaced.SetFace(&g.world, (*asks)(g), id, face)
	}
	for kind, n := range permanent.Counters.All() {
		counters.Add(&g.world, (*asks)(g), id, kind, n)
	}
	g.world.Objects.SetTapped(id, permanent.Tapped)
	g.world.Objects.MarkDamage(id, permanent.Damage)
	g.world.Objects.SetAttachedTo(id, model.RecipientObject(permanent.AttachedTo)) // its timestamp, after its host's, is that of its attachment (613.7e)
	return nil
}

// noteSummoningSickness has each permanent of the start under its controller's control since the turn its SummoningSick says (302.6): the start's turn, or before that player's
// most recent turn began; and the active player's most recent turn begun at the start's turn once its untap step, which begins it, is past.
// One under its control from before is also noted as having entered during no turn (400.7).
// It returns why a permanent can't be as the start says, the control of each read as the layers make it.
func noteSummoningSickness(g *Game, s Start) error {
	if s.Step > model.StepUntap {
		g.world.Players.TurnBegan(s.Active, s.Turn)
	}
	for i, permanent := range s.Battlefield {
		id := permanentID(i)
		o, _ := g.Object(id)
		switch {
		case permanent.SummoningSick && o.Controller == s.Active && (s.Step == model.StepUntap || s.Step == model.StepUpkeep):
			return fmt.Errorf("battlefield %d (%s): summoning sick under the active player at the %v step, whose turn began with nothing new under their control (502.4)", i, permanent.label(), s.Step)
		case !permanent.SummoningSick && o.Controller != s.Active && s.Turn == 1:
			return fmt.Errorf("battlefield %d (%s): not summoning sick under player %d, who has had no turn (302.6)", i, permanent.label(), o.Controller)
		}
		g.world.Objects.SetControlledSinceTurn(id, 0)
		if permanent.SummoningSick {
			g.world.Objects.SetControlledSinceTurn(id, s.Turn)
		} else {
			g.world.Objects.SetEnteredBeforeTheGame(id)
		}
	}
	return nil
}

// putPlayer gives player p their life total and counters, and puts their cards in their zones, their library first, then each list from its first card.
func putPlayer(g *Game, p model.PlayerID, ps PlayerStart) error {
	g.world.Players.StartWithLife(p, ps.Life)
	g.world.Layers.ChangedIfRead(layers.LifeTotals)
	g.world.Players.StartWithCounters(p, ps.Counters)
	if err := putLibrary(g, p, ps.Library); err != nil {
		return err
	}
	zones := []struct {
		name  string
		zone  model.Zone
		cards []string
	}{{"hand", model.ZoneHand, ps.Hand}, {"graveyard", model.ZoneGraveyard, ps.Graveyard}, {"exile", model.ZoneExile, ps.Exile}}
	for _, z := range zones {
		if err := putCards(g, p, z.zone, z.name, z.cards); err != nil {
			return err
		}
	}
	return nil
}

// putCards puts new cards of the names, which player p owns, on top of the zone in turn; zoneName names it in the error for a card the catalog doesn't hold.
func putCards(g *Game, p model.PlayerID, zone model.Zone, zoneName string, names []string) error {
	for _, name := range names {
		def, ok := g.catalog.lookup(name)
		if !ok {
			return fmt.Errorf("%s card %s: %w", zoneName, name, ErrUnknownCard)
		}
		zonechange.PutCard(&g.world, g.world.Objects.NewCard(def, p, false), zone, p)
	}
	return nil
}

// beginNextTurn begins the next player's turn in place of the start's, which doesn't begin: its active player left the game before it began (800.4k).
// The turn before the start's was the last to begin, so the next player's takes the start's number.
// What the start says came under the next player's control in its turn came under it before their turn began (302.6). Another player's permanent keeps its turn:
// at turn 1 the one before is 0, which no player who has had no turn controls a permanent since.
func beginNextTurn(g *Game) {
	next := g.world.Players.NextInGame(g.world.Turn.Active())
	g.world.Objects.EnteredATurnEarlier(g.world.Turn.Number(), next, g.controller)
	g.world.Turn.StepBack()
	priority.BeginTurn(&g.world, (*asks)(g))
}
