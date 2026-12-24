package engine

import (
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/paying"
	"mtg-engine/engine/internal/replacement"
	"mtg-engine/model"
)

// applying is the game as a replacement effect sees it as it modifies an event ([model.Replacing]): a view from its source for its controller, and the choices it has players make,
// about the affected object, 0 for an event that affects a player.
type applying struct {
	view

	affected model.ObjectID
}

var _ model.Replacing = (*applying)(nil)

func (a *applying) MayPayLife(p model.PlayerID, n int) bool {
	return paying.MayPayLife((*payingPort)(a.g), p, n, a.affected)
}

func (a *applying) MayChoosePermanent(p model.PlayerID, purpose model.Purpose, f model.ObjectFilter) (chosen model.ObjectID, ok bool) {
	var among []model.ObjectID
	chooser := a.g.viewValue(a.source, p)
	for _, id := range replacement.BeforeEvent((*replacementPort)(a.g)).Battlefield { // 614.12a: what is already there, not what enters with it
		if a.g.objects.Permanent(id) != nil && chooser.matches(&f, id) {
			among = append(among, id)
		}
	}
	if len(among) == 0 {
		return 0, false
	}
	o, ok := choosing.First(a.g.choose(Choice{Player: p, Object: a.affected, Purpose: purpose, Options: choosing.ObjectOptions(among), Most: 1}))
	return o.Object, ok
}

// MayReveal shows nothing: the engine has no hidden information, so the choice is all there is to revealing, and the card stays where it is (701.20b).
// TODO(#113): show the card revealed, once a player sees only what they may.
func (a *applying) MayReveal(p model.PlayerID, f model.ObjectFilter) bool {
	options := choosing.ObjectOptions(a.Hand(p, f))
	_, revealed := choosing.First(a.g.choose(Choice{Player: p, Object: a.affected, Purpose: model.Purpose{Action: model.ActionReveal}, Options: options, Most: 1}))
	return revealed
}
