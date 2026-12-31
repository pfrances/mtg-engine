package knowing

import (
	"slices"

	"mtg-engine/engine/internal/world"
	"mtg-engine/model"
)

// Asks is what following the top cards the effects reveal asks of the others.
type Asks interface {
	Renew(id model.ObjectID) model.ObjectID // makes the card a new object where it is (400.7)
	Resolving() bool                        // a spell or ability is resolving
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

// NoteRevealedTops notes which cards the effects reveal on top of libraries now, and has one revealed again after it stopped being revealed become a new object (401.6),
// which the players who knew it know in its place. It does so once no spell or ability is resolving and no act is being done: until then, what has the card goes on with it.
func (k *Knowledge) NoteRevealedTops(w *world.State, g Asks) {
	k.revealed = slices.DeleteFunc(k.revealed, func(e revealedTop) bool { return !w.Objects.Exists(e.card) })
	settled := len(k.tops) == 0 && !g.Resolving()
	for p := range w.Count() {
		top := k.topRevealed(w, p)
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

// topRevealed returns the card on top of the player's library an effect has them play with revealed, 0 if there is none.
func (k *Knowledge) topRevealed(w *world.State, p model.PlayerID) model.ObjectID {
	if top := w.Objects.TopCard(p); top != 0 && k.PlaysRevealed(w, p, top) {
		return top
	}
	return 0
}

// rename has what the players know of the card be of the new object it became where it is.
func (k *Knowledge) rename(was, now model.ObjectID) {
	for i := range k.known {
		if k.known[i].card == was {
			k.known[i].card = now
		}
	}
}
