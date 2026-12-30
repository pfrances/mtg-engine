// Package knowing keeps which cards the players know besides those the rules let them look at at any time (400.2): those they looked at (701.20e), were shown (701.20a) or saw in a public zone,
// for as long as they can follow the card, and which top card of a library an effect may show while a player acts (401.5). It forgets where a player would have to guess: it never tells one more than they saw.
// It asks the game for each thing that is another's, through the interfaces it declares.
package knowing

import (
	"iter"
	"slices"

	"mtg-engine/model"
)

// placing is what telling where a card is asks: for one that has ceased to exist, where it last was.
type placing interface {
	Zone(id model.ObjectID) model.Zone
	Owner(id model.ObjectID) model.PlayerID
}

// following is what following a card that changes zones asks.
type following interface {
	placing
	CardName(id model.ObjectID) string
	ExiledFaceDown(id model.ObjectID) bool // 406.3
	Count() model.PlayerID                 // how many players started the game
}

// revealing is what revealing cards asks.
type revealing interface {
	placing
	Exists(id model.ObjectID) bool
	Count() model.PlayerID // how many players started the game
}

// writer is what the knowledge writes its state in, for the game's fingerprint.
type writer interface {
	Num(n int)
	Line(part string)
}

// Knowledge is what the players know: few cards, each as many times as players know it.
type Knowledge struct {
	known []known
	tops  []model.ObjectID // by the owner, the top card of each library as the act being done began, 0 for none; empty while none is
}

// known is a card a player knows.
type known struct {
	card   model.ObjectID
	player model.PlayerID
}

// Knows reports whether the player knows the card.
func (k *Knowledge) Knows(p model.PlayerID, card model.ObjectID) bool {
	return slices.Contains(k.known, known{card: card, player: p})
}

// Look has the player know the cards, which they alone look at (701.20e). The others forget those cards if there are several:
// the player may then put them in an order, or take one of them, which the others don't see (401.4).
func (k *Knowledge) Look(p model.PlayerID, cards []model.ObjectID) {
	if len(cards) > 1 {
		k.forget(func(e known) bool { return slices.Contains(cards, e.card) })
	}
	for _, card := range cards {
		k.learn(p, card)
	}
}

// Reveal has every player know those of the cards that are in a hidden zone (701.20a): the others are seen by all where they are (400.2).
func (k *Knowledge) Reveal(g revealing, cards []model.ObjectID) {
	for _, card := range cards {
		if !g.Exists(card) {
			continue
		}
		if z := g.Zone(card); z != model.ZoneLibrary && z != model.ZoneHand {
			continue
		}
		k.learnByAll(g.Count(), card)
	}
}

// Moved has the players follow the card that changed zones, was, into the new object it is, now, or forget it if it is none, 0.
//
// A card seen by all where it was, in a public zone (400.2), is known to every player in the hand or library it goes to. So is that of a face-down permanent, which its owner reveals as they move it (708.9).
//
// A card in a library, or exiled face down, which not every player saw, is followed by those who know it: in its owner's hand, or in exile, where one who looked at it goes on looking at it
// face down (406.3). In a library, its owner alone does, who put it there: they don't tell the others where (401.4).
//
// A card put from a hand into a library has the players forget that hand: one who saw which of its cards are left would learn whether it was one they knew.
// One that leaves it seen has those who didn't know it forget the cards of its name there, as it could be any of them.
//
// TODO(#616): forget the hand too as one of its cards is put face down into a public zone (406.3, 708.2), which no card of the catalog does.
func (k *Knowledge) Moved(g following, was, now model.ObjectID) {
	from := g.Zone(was)
	var to model.Zone
	if now != 0 {
		to = g.Zone(now)
	}
	unseen := from == model.ZoneLibrary || g.ExiledFaceDown(was)
	switch {
	case unseen && (to == model.ZoneHand || to == model.ZoneExile):
		for i := range k.known {
			if k.known[i].card == was {
				k.known[i].card = now
			}
		}
	case unseen && to == model.ZoneLibrary:
		k.keepForOwner(g.Owner(was), was, now)
	case from == model.ZoneHand && to == model.ZoneLibrary:
		k.forgetZone(g, model.ZoneHand, g.Owner(was))
		k.learn(g.Owner(was), now)
	case from != model.ZoneHand && (to == model.ZoneHand || to == model.ZoneLibrary):
		k.forgetCard(was)
		k.learnByAll(g.Count(), now)
	default:
		if from == model.ZoneHand {
			k.forgetNamesakes(g, was)
		}
		k.forgetCard(was)
	}
}

// keepForOwner has the card, put from its owner's library or from face down in exile into their library, known to them alone, and only if they knew it.
func (k *Knowledge) keepForOwner(owner model.PlayerID, was, now model.ObjectID) {
	knew := k.Knows(owner, was)
	k.forgetCard(was)
	if knew {
		k.learn(owner, now)
	}
}

// Arranged has the players but their owner forget where each of the cards is, put into their library at one time: the owner arranges them as they wish and doesn't reveal the order (401.4).
func (k *Knowledge) Arranged(owner model.PlayerID, cards []model.ObjectID) {
	k.forget(func(e known) bool { return e.player != owner && slices.Contains(cards, e.card) })
}

// PutInRandomOrder has the players forget the cards, put in a library in an order nobody chose nor saw. One card alone is where it was put.
func (k *Knowledge) PutInRandomOrder(cards []model.ObjectID) {
	if len(cards) > 1 {
		k.forget(func(e known) bool { return slices.Contains(cards, e.card) })
	}
}

// Shuffled has the players forget the player's library, as none knows the order of its cards anymore (701.24a).
func (k *Knowledge) Shuffled(g placing, p model.PlayerID) { k.forgetZone(g, model.ZoneLibrary, p) }

// BeginAct has the top card of each library, by the owner, 0 for an empty one, be the only one an effect shows until [Knowledge.EndAct]: a player begins to cast a spell,
// to activate an ability or to take a special action (401.5).
func (k *Knowledge) BeginAct(tops iter.Seq[model.ObjectID]) {
	k.tops = slices.AppendSeq(k.tops[:0], tops)
}

// EndAct has an effect show the top card of a library whichever it is: the spell became cast (601.2i), the ability activated, the special action is finished, or none of them was done (401.5).
func (k *Knowledge) EndAct() { k.tops = k.tops[:0] }

// NewOnTop reports whether the card, on top of its owner's library, got there while a player was casting a spell, activating an ability or taking a special action they aren't done with (401.5).
func (k *Knowledge) NewOnTop(owner model.PlayerID, card model.ObjectID) bool {
	return len(k.tops) > 0 && k.tops[owner] != card
}

func (k *Knowledge) learn(p model.PlayerID, card model.ObjectID) {
	if !k.Knows(p, card) {
		k.known = append(k.known, known{card: card, player: p})
	}
}

func (k *Knowledge) learnByAll(players model.PlayerID, card model.ObjectID) {
	for p := range players {
		k.learn(p, card)
	}
}

func (k *Knowledge) forgetZone(g placing, z model.Zone, owner model.PlayerID) {
	k.forget(func(e known) bool { return g.Zone(e.card) == z && g.Owner(e.card) == owner })
}

func (k *Knowledge) forgetCard(card model.ObjectID) {
	k.forget(func(e known) bool { return e.card == card })
}

// forgetNamesakes has the players who don't know the card that left a hand forget the cards of its name that are left there.
func (k *Knowledge) forgetNamesakes(g following, left model.ObjectID) {
	if len(k.known) == 0 {
		return
	}
	before := k.CopyInto(Knowledge{})
	owner, name := g.Owner(left), g.CardName(left)
	k.forget(func(e known) bool {
		return !before.Knows(e.player, left) && g.Zone(e.card) == model.ZoneHand && g.Owner(e.card) == owner && g.CardName(e.card) == name
	})
}

func (k *Knowledge) forget(which func(known) bool) { k.known = slices.DeleteFunc(k.known, which) }

// CopyInto returns a copy of the knowledge that shares no memory with it, made in what into holds where it is large enough.
func (k *Knowledge) CopyInto(into Knowledge) Knowledge {
	return Knowledge{known: append(into.known[:0], k.known...), tops: append(into.tops[:0], k.tops...)}
}

// Fingerprint writes what the players know, nothing while they know nothing, and the top cards of the act being done, nothing while none is.
func (k *Knowledge) Fingerprint(w writer) {
	if len(k.known) > 0 {
		w.Line("known")
		for _, e := range k.known {
			w.Num(int(e.card))
			w.Num(int(e.player))
		}
	}
	if len(k.tops) > 0 {
		w.Line("tops")
		for _, card := range k.tops {
			w.Num(int(card))
		}
	}
}
