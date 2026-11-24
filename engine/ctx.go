package engine

import "mtg-engine/model"

// View is the game as an ability sees it: from its source (113.7), for its controller (109.5). It changes nothing, and leads to nothing that does:
// the [Game] isn't reachable from it. Its zero value is a view of a game without players or objects.
type View struct {
	g      *Game
	source ObjectID
	you    PlayerID
	over   *bool // whether the resolution it is of is over; nil for the view of none
}

func (g *Game) view(source ObjectID, you PlayerID) View {
	return View{g: g, source: source, you: you}
}

// game returns the game seen: one without players or objects once the resolution is over.
func (v View) game() *Game {
	if v.g == nil || (v.over != nil && *v.over) {
		return &Game{cards: []card{{def: &CardDef{}}}, objects: make([]object, 1), chooser: DefaultChooser{}}
	}
	return v.g
}

// You returns the controller of the ability or spell, whom its text calls "you" (109.5).
func (v View) You() PlayerID { return v.you }

// Source returns the source of the ability (113.7), or the spell itself, which may have ceased to exist.
func (v View) Source() ObjectID { return v.source }

// Life returns the life total of the player (119.1).
func (v View) Life(p PlayerID) int { return v.game().Life(p) }

// PoisonCounters returns the number of poison counters the player has (122.1f).
func (v View) PoisonCounters(p PlayerID) int { return v.game().PoisonCounters(p) }

// Permanents returns the permanents that match (110.1), in the order they entered the battlefield: "creatures you control".
func (v View) Permanents(f ObjectFilter) []ObjectID { return v.matching(v.game().battlefield, &f) }

// Hand returns the cards in the player's hand that match (402.1): "land cards".
func (v View) Hand(p PlayerID, f ObjectFilter) []ObjectID { return v.matching(v.game().Hand(p), &f) }

// matching returns the objects that match the filter, in a slice of its own.
func (v View) matching(ids []ObjectID, f *ObjectFilter) []ObjectID {
	var matching []ObjectID
	for _, id := range ids {
		if v.matches(f, id) {
			matching = append(matching, id)
		}
	}
	return matching
}

// Object returns the object as it is, or as it last was if it has ceased to exist (608.2h).
func (v View) Object(id ObjectID) model.Object {
	g := v.game()
	if !g.known(id) {
		return model.Object{}
	}
	c := g.characteristics(id)
	o := &g.objects[id]
	return model.Object{
		Name: c.name, ManaCost: c.cost, Supertypes: c.supertypes, Types: c.types, Subtypes: c.subtypes,
		Keywords: c.keywords, Toxic: c.toxic, Restrictions: c.restrictions, Power: c.power, Toughness: c.toughness,
		ID: id, Kind: g.kind(id), Token: g.cards[o.card].token, Zone: o.zone,
		Owner: g.owner(id), Controller: g.controller(id), Counters: model.Counters(o.counters), X: o.x,
	}
}

// Opponents returns your opponents still in the game, in turn order (102.3).
func (v View) Opponents() []PlayerID {
	g := v.game()
	var opponents []PlayerID
	for p := range g.playerCount() {
		if p != v.you && !g.players[p].lost {
			opponents = append(opponents, p)
		}
	}
	return opponents
}

// Ctx is what a spell or ability resolving does the game's actions through (608.2), the only way a card changes the game: each goes through the engine's own path for it.
// Every choice made during the resolution is made through it. Once the resolution is over it acts on nothing and sees nothing, as its zero value does.
//
// Its actions are each on all the players or objects given at once (608.2f), as a single event: what triggers on it sees it done to all of them (603.10a).
// One given twice, as a target chosen for two instances of the word "target" (115.3), is acted on twice.
// A negative number is 0 instead (107.1b). A player who has left the game (800.4a), an object that has ceased to exist (400.7)
// and an object the action can't be done to are left out.
type Ctx struct {
	View

	r *ResolveCtx
}

// newCtx returns the Ctx of the spell or ability resolving, and what ends it as the resolution does.
func newCtx(r *ResolveCtx) (ctx Ctx, end func()) {
	over := new(bool)
	return Ctx{g: r.g, source: r.source, you: r.controller, over: over, r: r}, func() { *over = true }
}

// resolution returns the spell or ability resolving; one without targets once the resolution is over, or for the zero value.
func (c Ctx) resolution() *ResolveCtx {
	if c.r == nil {
		return &ResolveCtx{}
	}
	return c.r
}

// X returns the value announced for X (107.3a); for an ability that triggered as its source entered, the one announced for the spell its source was (107.3m);
// 0 for any other triggered ability.
func (c Ctx) X() int { return c.resolution().x }

// Target returns the target of the index, in the order of the target specs (115.1).
func (c Ctx) Target(i int) Target { return c.resolution().Target(i) }

// Legal reports whether the target of the index was still legal as the resolution began (608.2b); with a single target, it always was.
func (c Ctx) Legal(i int) bool { return c.resolution().Legal(i) }

// Choosable is what a player can be had choose among as a spell or ability resolves (608.2d).
type Choosable interface{ ObjectID | PlayerID }

// Choose has the player, or another for one who has left the game (800.4g), choose one of those given as the spell or ability resolves (608.2d); ok is false if there is none.
func (c Ctx) Choose[T Choosable](p PlayerID, among []T) (chosen T, ok bool) {
	return c.choose(p, among, false)
}

// MayChoose has the player, or another for one who has left the game (800.4g), choose one of those given or none as the spell or ability resolves (608.2d);
// ok is false if they choose none.
func (c Ctx) MayChoose[T Choosable](p PlayerID, among []T) (chosen T, ok bool) {
	return c.choose(p, among, true)
}

// choose returns the one whose index [Chooser.Choose] returns for the player, if it is the index of one; or else none if they may choose none, or the first one.
func (c Ctx) choose[T Choosable](p PlayerID, among []T, mayChooseNone bool) (chosen T, ok bool) {
	p, ok = c.whoChooses(p)
	if len(among) == 0 || !ok {
		return chosen, false
	}
	g := c.game()
	options := make([]Option, len(among))
	for i, o := range among {
		switch o := any(o).(type) {
		case ObjectID:
			options[i].Object = o
		case PlayerID:
			options[i].Player = o
		}
	}
	i := g.chooser.Choose(g, p, c.resolution().object, options, mayChooseNone)
	switch {
	case i >= 0 && i < len(among):
		return among[i], true
	case mayChooseNone:
		return chosen, false
	default:
		return among[0], true
	}
}

// whoChooses returns the player who makes a choice required of the player: for one who has left the game, the next opponent of the controller in turn order,
// or else the controller (800.4g); ok is false if there is none.
// TODO: let the controller choose which player does.
func (c Ctx) whoChooses(p PlayerID) (chooser PlayerID, ok bool) {
	g := c.game()
	switch {
	case !g.isPlayer(p):
		return 0, false
	case !g.players[p].lost:
		return p, true
	}
	for range g.players {
		p = g.nextInGame(p)
		if p != c.you {
			return p, true
		}
	}
	return c.you, !g.players[c.you].lost
}

// Draw has the players draw n cards each, the active player all of theirs first, then the others in turn order (121.2c).
func (c Ctx) Draw(n int, players ...PlayerID) {
	g := c.game()
	for _, p := range g.apnap(players) {
		for _, q := range players {
			if q != p {
				continue
			}
			for range n {
				g.draw(p)
			}
		}
	}
}

// Exile exiles the objects (406.2); an ability isn't one that can be.
func (c Ctx) Exile(ids ...ObjectID) {
	c.together(ids, func(g *Game, id ObjectID) { g.moveObject(id, zoneExile, g.owner(id)) })
}

// GainLife has the players gain n life each (119.3).
func (c Ctx) GainLife(n int, players ...PlayerID) {
	c.each(players, func(g *Game, p PlayerID) { g.gainLife(p, max(n, 0)) })
}

// GetCounters has the players get n counters of the kind each (122.1).
func (c Ctx) GetCounters(kind CounterKind, n int, players ...PlayerID) {
	if !isCounterKind(kind) {
		return
	}
	c.each(players, func(g *Game, p PlayerID) { g.addPlayerCounters(p, kind, max(n, 0)) })
}

// LoseLife has the players lose n life each (119.3).
func (c Ctx) LoseLife(n int, players ...PlayerID) {
	c.each(players, func(g *Game, p PlayerID) { g.loseLife(p, max(n, 0)) })
}

// Proliferate has you proliferate (701.34a).
func (c Ctx) Proliferate() { c.game().proliferate(c.you) }

// PutCounters puts n counters of the kind on each of the permanents (122.6).
func (c Ctx) PutCounters(kind CounterKind, n int, ids ...ObjectID) {
	if !isCounterKind(kind) {
		return
	}
	c.together(ids, func(g *Game, id ObjectID) {
		if g.permanent(id) != nil {
			g.addCounters(id, kind, max(n, 0))
		}
	})
}

// PutOntoBattlefield puts the cards onto the battlefield under your control; a permanent isn't one that can be.
func (c Ctx) PutOntoBattlefield(ids ...ObjectID) {
	c.together(ids, func(g *Game, id ObjectID) {
		if g.permanent(id) == nil && g.characteristics(id).types.IsPermanent() {
			g.putOntoBattlefield(id, c.you, false)
		}
	})
}

// ReturnToHand returns the objects to their owners' hands; an ability isn't one that can be.
func (c Ctx) ReturnToHand(ids ...ObjectID) {
	c.together(ids, func(g *Game, id ObjectID) { g.moveObject(id, zoneHand, g.owner(id)) })
}

// SacrificeChosen has each of the players sacrifice n of the permanents they control that match, for you, or all of them if there are fewer (701.21a):
// each chooses theirs in APNAP order (101.4), then all are sacrificed at once (608.2e).
func (c Ctx) SacrificeChosen(n int, f ObjectFilter, players ...PlayerID) {
	c.game().sacrificeEach(players, func(_ PlayerID, id ObjectID) bool { return c.matches(&f, id) }, max(n, 0))
}

// together does the action to all the objects at once (608.2f), as one event, leaving out those that don't exist anymore, and abilities:
// as many times as it is given an object, which can be a target twice (115.3).
func (c Ctx) together(ids []ObjectID, act func(*Game, ObjectID)) {
	g := c.game()
	g.beginSimultaneous()
	for _, id := range ids {
		if g.exists(id) && !g.isAbility(id) {
			act(g, id)
		}
	}
	g.endSimultaneous()
}

// each does the action to all the players still in the game at once (608.2f), as one event, as many times as it is given a player.
func (c Ctx) each(players []PlayerID, act func(*Game, PlayerID)) {
	g := c.game()
	g.beginSimultaneous()
	for _, p := range players {
		if g.isPlayer(p) && !g.players[p].lost {
			act(g, p)
		}
	}
	g.endSimultaneous()
}
