package knowing

import (
	"slices"

	"mtg-engine/engine/internal/rules"
	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what following the cards asks of the others.
type Asks interface {
	Renew(id model.ObjectID) model.ObjectID // makes the card a new object where it is (400.7)
	Resolving() bool                        // a spell or ability is resolving
	KeptRevealed(card model.ObjectID) bool  // an ability keeps the card revealed (701.20a)
}

// revealedTops are the cards of libraries the effects have revealed on top of them (401.5), each while it is the same object.
type revealedTops []revealedTop

type revealedTop struct {
	card   model.ObjectID
	lapsed bool // it has stopped being revealed since
}

// lapse has the cards of the player's library stop being revealed, but the one revealed, 0 for none.
func (r revealedTops) lapse(w *world.State, p model.PlayerID, revealed model.ObjectID) {
	for i := range r {
		if r[i].card != revealed && w.Owner(r[i].card) == p {
			r[i].lapsed = true
		}
	}
}

func (r revealedTops) fingerprint(w writer) {
	if len(r) == 0 {
		return
	}
	w.Line("revealed")
	for _, e := range r {
		w.Num(int(e.card))
		w.Flag(e.lapsed)
	}
}

// NoteShown has the players the rules in force show the top cards of libraries to now know those cards (401.5), notes which of them they reveal, and has one revealed again
// after it stopped being revealed become a new object (401.6), which the players who knew it know in its place. It does so last once no spell or ability is resolving and
// no act is being done: until then, what has the card goes on with it.
// It has too whoever controls a permanent that lets them look at a card exiled face down know that card (702.75a).
func (k *Knowledge) NoteShown(w *world.State, g Asks) {
	k.revealed = slices.DeleteFunc(k.revealed, func(e revealedTop) bool { return !w.Objects.Exists(e.card) })
	k.noteControllers(w)
	settled := len(k.tops) == 0 && !g.Resolving()
	for p := range w.Count() {
		top := k.rememberTop(w, p)
		k.revealed.lapse(w, p, top)
		if top == 0 {
			continue
		}
		switch i := slices.IndexFunc(k.revealed, func(e revealedTop) bool { return e.card == top }); {
		case i < 0:
			k.revealed = append(k.revealed, revealedTop{card: top})
		case k.revealed[i].lapsed && settled:
			now := g.Renew(top)
			k.rename(top, now)
			k.revealed[i] = revealedTop{card: now}
		}
	}
}

// ShownOnTop has the players a rule in force shows the card, which is in a library, know it, if it is the one on top (401.5): it is about to leave.
func (k *Knowledge) ShownOnTop(w *world.State, card model.ObjectID) {
	if w.Objects.OnTopOfLibrary(card) {
		k.rememberTop(w, w.Owner(card))
	}
}

// rememberTop has those a rule in force shows the card on top of the player's library know it, so that they go on being shown it once it isn't anymore,
// and returns that card if it is revealed, 0 otherwise.
func (k *Knowledge) rememberTop(w *world.State, p model.PlayerID) model.ObjectID {
	if top := k.topRevealed(w, p); top != 0 {
		k.learnByAll(w.Count(), top)
		return top
	}
	if top := w.Objects.TopCard(p); top != 0 && k.mayLookAt(w, p, top) {
		k.learn(p, top)
	}
	return 0
}

// Shows reports whether a rule in force shows the player the card, which is in a library (401.5): the top one alone, its owner's, whom the rules are about,
// and either they play with it revealed or the player is its owner and may look at it.
func (k *Knowledge) Shows(w *world.State, p model.PlayerID, card model.ObjectID) bool {
	if !w.Objects.OnTopOfLibrary(card) {
		return false
	}
	owner := w.Owner(card)
	return k.PlaysRevealed(w, owner, card) || owner == p && k.mayLookAt(w, owner, card)
}

// mayLookAt reports whether a rule in force lets the player look at the card on top of their library (401.5): not one that got there during the act being done.
func (k *Knowledge) mayLookAt(w *world.State, owner model.PlayerID, top model.ObjectID) bool {
	return !k.NewOnTop(owner, top) && rules.AppliesTo[model.MayLookAtTopCard](w, owner)
}

// Reordered has the revealed card, reordered in its library, become a new object, which the players who knew it know in its place, and returns that object (701.20d).
func (k *Knowledge) Reordered(g Asks, card model.ObjectID) model.ObjectID {
	now := g.Renew(card)
	k.rename(card, now)
	return now
}

// topRevealed returns the card on top of the player's library an effect has them play with revealed, 0 if there is none.
func (k *Knowledge) topRevealed(w *world.State, p model.PlayerID) model.ObjectID {
	if top := w.Objects.TopCard(p); top != 0 && k.PlaysRevealed(w, p, top) {
		return top
	}
	return 0
}

// rename has what the players know of the card be of the new object it became where it is.
func (k *Knowledge) rename(was, now model.ObjectID) { rename(k.known, was, now) }

// rename has the entries of the card, was, be of the object now.
func rename(entries []known, was, now model.ObjectID) {
	for i := range entries {
		if entries[i].card == was {
			entries[i].card = now
		}
	}
}
