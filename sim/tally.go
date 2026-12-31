package sim

import (
	"maps"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// Tally is an [engine.Observer] that counts what happens to each player's cards in one game, started by [engine.NewGame]: the zero value counts one, given as its [engine.Config.Observer].
// A card is counted by its own name, whatever an object of it is called, as Bonecrusher Giant is cast as Stomp (716.3b), and what no card represents, such as a copy or a token, isn't counted.
// It is its owner's (108.3).
type Tally struct {
	players []tallied // by player
	begun   bool      // whether the first step has begun
}

// tallied is what a tally holds of a player.
type tallied struct {
	cards map[string]CardTally      // by the card's name
	hand  map[model.ObjectID]string // the names of the cards in their hand
	lost  bool                      // whether they have lost, from when their hand is no longer followed
}

// CardTally is what a player did in a game with the cards of one name they own.
type CardTally struct {
	// Drawn is how many times they drew one: those of the hand they kept, as the first step began (103.5), and each draw after it (121.1).
	// Those of that hand they began the game with on the battlefield count too (103.6a).
	Drawn int

	// Cast is how many times they cast one (601.2i); a land is played, never cast (305.1).
	Cast int

	// CastByOthers is how many times another player cast one of theirs, as one Hostage Taker exiled.
	CastByOthers int

	// InHand is how many were in their hand as they lost (800.4a), or as the game was left for a player who didn't.
	InHand int
}

// PlayerTally is what a tally counted of a player of a game.
type PlayerTally struct {
	Cards map[string]CardTally // by the card's name; a card nothing happened to is not listed
}

// Players returns what the tally counted of each player of g, the game it observed, by player.
func (t *Tally) Players(g *engine.Game) []PlayerTally {
	t.seat(g)
	players := make([]PlayerTally, len(t.players))
	for p, held := range t.players {
		players[p] = PlayerTally{Cards: held.withHand()}
	}
	return players
}

// Observe counts what happened in the act just done.
func (t *Tally) Observe(g *engine.Game, happened []engine.Observed) {
	t.seat(g)
	for _, o := range happened {
		switch e := o.Event.(type) { //nolint:gochecksumtype // only these move a card a tally counts, or say who lost
		case model.StepBegan:
			t.begin()
		case model.EnteredZone:
			t.entered(g, e)
		case model.LeftZone:
			t.left(g, e)
		case model.PlayerLost:
			t.players[e.Player].lost = true // told before what they own leaves the game (603.10f)
		case model.SpellCast:
			t.cast(g, e.Spell)
		case model.Drawn:
			if t.begun { // the cards drawn before are mulliganed, or in the hand as the first step begins
				t.drew(g, e.Card)
			}
		default: // nothing else is counted
		}
	}
}

// seat makes room for the players of g, once.
func (t *Tally) seat(g *engine.Game) {
	if t.players != nil {
		return
	}
	t.players = make([]tallied, g.PlayerCount())
	for p := range t.players {
		t.players[p] = tallied{cards: map[string]CardTally{}, hand: map[model.ObjectID]string{}}
	}
}

// card returns the name of the card of the object and its owner; ok is false for what no card represents.
func (t *Tally) card(g *engine.Game, id model.ObjectID) (name string, owner *tallied, ok bool) {
	o, ok := g.Object(id)
	if !ok || o.Card == 0 {
		return "", nil, false
	}
	return g.CardName(o.Card), &t.players[o.Owner], true
}

// entered follows a card into its owner's hand.
func (t *Tally) entered(g *engine.Game, e model.EnteredZone) {
	if e.To != model.ZoneHand {
		return
	}
	if name, owner, ok := t.card(g, e.Object); ok && !owner.lost {
		owner.hand[e.Object] = name
	}
}

// left follows a card out of its owner's hand.
func (t *Tally) left(g *engine.Game, e model.LeftZone) {
	if e.From != model.ZoneHand {
		return
	}
	if name, owner, ok := t.card(g, e.Object); ok && !owner.lost {
		delete(owner.hand, e.Object)
		if !t.begun && e.To == model.ZoneBattlefield { // begun on the battlefield from the opening hand (103.6a)
			owner.count(name, func(c *CardTally) { c.Drawn++ })
		}
	}
}

// begin counts the hands as drawn as the first step begins.
func (t *Tally) begin() {
	if t.begun {
		return
	}
	t.begun = true
	for _, p := range t.players {
		for _, name := range p.hand {
			p.count(name, func(c *CardTally) { c.Drawn++ })
		}
	}
}

// drew counts a draw of the card of the object.
func (t *Tally) drew(g *engine.Game, id model.ObjectID) {
	if name, owner, ok := t.card(g, id); ok {
		owner.count(name, func(c *CardTally) { c.Drawn++ })
	}
}

// cast counts a cast of the card of the spell, by its controller, its owner or another (601.2a).
func (t *Tally) cast(g *engine.Game, spell model.ObjectID) {
	name, owner, ok := t.card(g, spell)
	if !ok {
		return
	}
	o, _ := g.Object(spell)
	owner.count(name, func(c *CardTally) {
		if o.Controller == o.Owner {
			c.Cast++
		} else {
			c.CastByOthers++
		}
	})
}

// withHand returns what the player did with their cards, with those in their hand.
func (p *tallied) withHand() map[string]CardTally {
	cards := maps.Clone(p.cards)
	for _, name := range p.hand {
		c := cards[name]
		c.InHand++
		cards[name] = c
	}
	return cards
}

// count changes what the player did with the cards of the name.
func (p *tallied) count(name string, change func(*CardTally)) {
	c := p.cards[name]
	change(&c)
	p.cards[name] = c
}
