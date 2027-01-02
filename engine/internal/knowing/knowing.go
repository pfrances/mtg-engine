// Package knowing keeps which cards the players know besides those the rules let them look at at any time (400.2): those they looked at (701.20e), were shown (701.20a) or saw in a public zone,
// for as long as they can follow the card, which top card of a library the rules in force show (401.5), and which top cards the effects have revealed, to make new objects
// of those revealed again (401.6). It forgets where a player would have to guess: it never tells one more than they saw.
// It keeps what the resolving spell or ability has revealed (701.20a), and makes a revealed card reordered in its library a new object (701.20d).
// It keeps too which cards exiled face down each player may look at (406.3), which knowing a card doesn't say, and those whoever controls a permanent may look at (702.75a).
// It reads the state the mechanics share ([world.State]), and asks for what is another's through [Asks].
package knowing

import (
	"iter"
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// writer is what the knowledge writes its state in, for the game's fingerprint.
type writer interface {
	Num(n int)
	Line(part string)
	Flag(v bool)
}

// Knowledge is what the players know: few cards, each as many times as players know it.
type Knowledge struct {
	revealed  revealedTops
	known     []known
	tops      []model.ObjectID // by the owner, the top card of each library as the act being done began, 0 for none; empty while none is
	revealing []model.ObjectID // the cards of libraries the resolving spell or ability has revealed, which stay revealed until it is done (701.20a)
	granted   []granted        // the cards exiled face down that whoever controls a permanent may look at
	looked    []known          // the cards the resolving spell or ability has had a player look at
	allowed   []known          // the cards face down in exile each player may look at (406.3)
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
		k.looked = append(k.looked, known{card: card, player: p})
	}
}

// MayLookInExile reports whether the player may look at the card exiled face down (406.3): they looked at it as the spell or ability that exiled it resolved, or
// were let look at it there (702.75a). Having seen it elsewhere before, as a card revealed on top of a library, doesn't let them.
func (k *Knowledge) MayLookInExile(p model.PlayerID, card model.ObjectID) bool {
	return slices.Contains(k.allowed, known{card: card, player: p})
}

// Reveal has every player know those of the cards that are in a hidden zone (701.20a): the others are seen by all where they are (400.2).
func (k *Knowledge) Reveal(w *world.State, cards []model.ObjectID) {
	for _, card := range cards {
		if !w.Objects.Exists(card) {
			continue
		}
		switch w.Zone(card) { //nolint:exhaustive // the hidden zones (400.2)
		case model.ZoneLibrary:
			k.revealing = append(k.revealing, card)
		case model.ZoneHand:
		default:
			continue
		}
		k.learnByAll(w.Count(), card)
	}
}

// StopRevealing has the cards the resolving spell or ability revealed stop being revealed: it is done with them (701.20a). Those it had a player look at, and did not
// exile face down, give no look at them once exiled.
func (k *Knowledge) StopRevealing() {
	k.revealing = k.revealing[:0]
	k.looked = k.looked[:0]
}

// Revealed reports whether the card is in a library and revealed: a top card a rule has its owner play with revealed (401.5), or one the resolving spell or ability revealed (701.20a).
func (k *Knowledge) Revealed(w *world.State, card model.ObjectID) bool {
	return w.Objects.Exists(card) && w.Zone(card) == model.ZoneLibrary && (slices.Contains(k.revealing, card) || k.topRevealed(w, w.Owner(card)) == card)
}

// Moved has the players follow the card that changed zones, was, into the new object it is, now, or forget it if it is none, 0.
// A card moved within its library is followed so too, was and now being the object it stays (400.7).
//
// A card seen by all where it was, in a public zone (400.2), is known to every player in the hand or library it goes to. So is that of a face-down permanent or spell, which its owner reveals
// as it leaves (708.9), along with what it was: every player knows the object that is gone too, so that they may look under it still.
//
// A card in a library, or exiled face down, which not every player saw, is followed by those who know it: in its owner's hand, or in exile, where one who looked at it goes on looking at it
// face down (406.3). In a library, its owner alone does, who put it there: they don't tell the others where (401.4).
//
// A card put from a hand into a library, or cast or exiled face down from it (708.2, 406.3, [Knowledge.TurnedFaceDown]), has the players forget that hand: one who saw which of its cards are left would learn whether it was
// one they knew. One that leaves it seen has those who didn't know it forget the cards of its name there, as it could be any of them.
// A card an ability keeps revealed in its owner's hand (701.20a, 702.94b) is forgotten by neither: the players see it there.
func (k *Knowledge) Moved(w *world.State, g Asks, was, now model.ObjectID) {
	from := w.Zone(was)
	var to model.Zone
	if now != 0 {
		to = w.Zone(now)
	}
	if to == model.ZoneExile {
		rename(k.looked, was, now)
	}
	k.allowed = slices.DeleteFunc(k.allowed, func(e known) bool { return e.card == was && was != now }) // 400.7
	unseen := from == model.ZoneLibrary || w.Objects.Object(was).Facing == layers.ExiledFaceDown        // 406.3
	switch {
	case unseen && (to == model.ZoneHand || to == model.ZoneExile):
		for i := range k.known {
			if k.known[i].card == was {
				k.known[i].card = now
			}
		}
	case unseen && to == model.ZoneLibrary:
		k.keepForOwner(w.Owner(was), was, now)
	case from == model.ZoneHand && to == model.ZoneLibrary:
		k.forgetHand(w, g, w.Owner(was))
		k.learn(w.Owner(was), now)
	case from == model.ZoneHand && now != 0 && w.Objects.Object(now).Facing != layers.FaceUp:
		k.TurnedFaceDown(w, g, now, from) // cast face down
	case from != model.ZoneHand && (to == model.ZoneHand || to == model.ZoneLibrary):
		k.forgetCard(was)
		k.learnByAll(w.Count(), now)
	default:
		if from == model.ZoneHand {
			k.forgetNamesakes(w, g, was)
		}
		k.forgetCard(was)
	}
	// 708.9: its owner reveals a face-down permanent or spell that leaves, unless it enters the battlefield. Every player knows what it was, wherever the card goes.
	if f := w.Objects.Object(was).Facing; (f == layers.Manifested || f == layers.CastWithMorph) && to != model.ZoneBattlefield {
		k.learnByAll(w.Count(), was)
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

// TurnedFaceDown has the players forget the hand the card went face down from, its owner's, cast or exiled so (708.2, 406.3): one who saw which cards are left in it would learn which it was.
// A card exiled so may be looked at there by those the resolving spell or ability had look at it (406.3).
func (k *Knowledge) TurnedFaceDown(w *world.State, g Asks, card model.ObjectID, from model.Zone) {
	if from == model.ZoneHand {
		k.forgetHand(w, g, w.Owner(card))
	}
	if w.Zone(card) != model.ZoneExile {
		return
	}
	for _, e := range k.looked {
		if e.card == card {
			k.allow(e.player, card)
		}
	}
}

func (k *Knowledge) allow(p model.PlayerID, card model.ObjectID) {
	if !k.MayLookInExile(p, card) {
		k.allowed = append(k.allowed, known{card: card, player: p})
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

// Shuffled has the players forget the player's library, as none knows the order of its cards anymore (701.24a), and the card revealed on top of it stop being revealed (701.20d).
func (k *Knowledge) Shuffled(w *world.State, p model.PlayerID) {
	k.forgetZone(w, model.ZoneLibrary, p)
	k.revealed.lapse(w, p, 0) // 701.20d
}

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

// PlaysRevealed reports whether a rule in force has the player play with the card, on top of their library, revealed (401.5): not one that got there during the act being done.
func (k *Knowledge) PlaysRevealed(w *world.State, owner model.PlayerID, top model.ObjectID) bool {
	return !k.NewOnTop(owner, top) && rules.AppliesTo[model.TopCardRevealed](w, owner)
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

func (k *Knowledge) forgetZone(w *world.State, z model.Zone, owner model.PlayerID) {
	k.forget(func(e known) bool { return w.Zone(e.card) == z && w.Owner(e.card) == owner })
}

// forgetHand has the players forget the cards in the owner's hand, but those kept revealed there (701.20a).
func (k *Knowledge) forgetHand(w *world.State, g Asks, owner model.PlayerID) {
	k.forget(func(e known) bool {
		return w.Zone(e.card) == model.ZoneHand && w.Owner(e.card) == owner && !g.KeptRevealed(e.card)
	})
}

func (k *Knowledge) forgetCard(card model.ObjectID) {
	k.forget(func(e known) bool { return e.card == card })
}

// forgetNamesakes has the players who don't know the card that left a hand forget the cards of its name that are left there, but those kept revealed there (701.20a).
func (k *Knowledge) forgetNamesakes(w *world.State, g Asks, left model.ObjectID) {
	if len(k.known) == 0 {
		return
	}
	before := k.CopyInto(Knowledge{})
	owner, name := w.Owner(left), w.Objects.Entry(left).Name
	k.forget(func(e known) bool {
		return !before.Knows(e.player, left) && w.Zone(e.card) == model.ZoneHand && w.Owner(e.card) == owner && w.Objects.Entry(e.card).Name == name && !g.KeptRevealed(e.card)
	})
}

func (k *Knowledge) forget(which func(known) bool) { k.known = slices.DeleteFunc(k.known, which) }

// CopyInto returns a copy of the knowledge that shares no memory with it, made in what into holds where it is large enough.
func (k *Knowledge) CopyInto(into Knowledge) Knowledge {
	return Knowledge{
		known:     append(into.known[:0], k.known...),
		tops:      append(into.tops[:0], k.tops...),
		revealed:  append(into.revealed[:0], k.revealed...),
		revealing: append(into.revealing[:0], k.revealing...),
		granted:   append(into.granted[:0], k.granted...),
		looked:    append(into.looked[:0], k.looked...),
		allowed:   append(into.allowed[:0], k.allowed...),
	}
}

// Fingerprint writes what the players know, nothing while they know nothing, the top cards of the act being done, nothing while none is, those the resolving spell or ability has revealed,
// nothing while it has revealed none, those it has had a player look at and those each may look at in exile, nothing while there are none, and those the effects have revealed, nothing while none has.
// It writes too the cards whoever controls a permanent may look at, nothing while there is none.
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
	if len(k.revealing) > 0 {
		w.Line("revealing")
		for _, card := range k.revealing {
			w.Num(int(card))
		}
	}
	if len(k.granted) > 0 {
		w.Line("granted")
		for _, e := range k.granted {
			w.Num(int(e.card))
			w.Num(int(e.source))
		}
	}
	for _, list := range []struct {
		title string
		cards []known
	}{{"looked", k.looked}, {"allowed", k.allowed}} {
		if len(list.cards) == 0 {
			continue
		}
		w.Line(list.title)
		for _, e := range list.cards {
			w.Num(int(e.card))
			w.Num(int(e.player))
		}
	}
	k.revealed.fingerprint(w)
}
