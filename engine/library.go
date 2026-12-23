package engine

import (
	"slices"

	"mtg-engine/engine/internal/libraries"
	"mtg-engine/model"
)

func (r *resolution) LookAtTop(p model.PlayerID, n int) []model.ObjectID {
	if r.over || !r.g.players.InGame(p) {
		return nil
	}
	return r.g.objects.TopOf(p, n)
}

func (r *resolution) PutBackInAnyOrder(p model.PlayerID, n int) {
	if !r.g.players.InGame(p) {
		return
	}
	top := r.g.objects.TopOf(p, n)
	r.g.objects.ArrangeTop(p, r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top))
}

func (r *resolution) PutOnTopInAnyOrder(ids ...model.ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnTop, false)
}

func (r *resolution) PutOnBottomInAnyOrder(ids ...model.ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnBottom, true)
}

// putInAnyOrder has each owner of the cards that exist order theirs, owners in APNAP order (101.4), then puts all the cards on top of, or under, their owners' libraries at once (401.4).
func (r *resolution) putInAnyOrder(ids []model.ObjectID, action model.Action, bottom bool) []model.LeftZone {
	if r.over {
		return nil
	}
	ids = slices.DeleteFunc(slices.Clone(ids), func(id model.ObjectID) bool { return !r.g.objects.Exists(id) })
	return libraries.PutInOrder((*librariesPort)(r.g), r.inPlayersOrder(ids, r.g.objects.Owner, action), bottom)
}

func (r *resolution) PutIntoHand(ids ...model.ObjectID) []model.LeftZone {
	return r.move(ids, model.ZoneHand, r.isNotAbility)
}

func (r *resolution) Scry(p model.PlayerID, n int) {
	if r.over {
		return
	}
	if n <= 0 || !r.g.players.InGame(p) {
		return // 701.22b
	}
	bottom, top := r.lookAndChoose(p, n, model.ActionScry)
	bottom = r.Order(p, model.Purpose{Action: model.ActionPutOnBottom}, bottom)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.batch.Begin() // the cards move at the same time, and what triggers on scrying sees it complete (701.22c-d)
	libraries.PutInOrder((*librariesPort)(r.g), bottom, true)
	r.g.objects.ArrangeTop(p, top)
	r.g.batch.Record((*batchPort)(r.g), model.Scried{Player: p})
	r.g.batch.End((*batchPort)(r.g))
}

func (r *resolution) Surveil(p model.PlayerID, n int) {
	if r.over {
		return
	}
	if n <= 0 || !r.g.players.InGame(p) {
		return // 701.25c
	}
	graveyard, top := r.lookAndChoose(p, n, model.ActionSurveil)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.batch.Begin() // what triggers on surveilling sees it complete (701.25d)
	r.move(graveyard, model.ZoneGraveyard, r.isNotAbility)
	r.g.objects.ArrangeTop(p, top)
	r.g.batch.Record((*batchPort)(r.g), model.Surveilled{Player: p})
	r.g.batch.End((*batchPort)(r.g))
}

// lookAndChoose has player p look at the top n cards of their library and choose any number of them for what the action does with those chosen, scrying or surveilling:
// it returns those chosen, and the others, the top one first.
func (r *resolution) lookAndChoose(p model.PlayerID, n int, action model.Action) (chosen, rest []model.ObjectID) {
	top := r.g.objects.TopOf(p, n)
	chosen = r.ChooseSome(p, model.Purpose{Action: action}, 0, len(top), top)
	return chosen, slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return slices.Contains(chosen, id) })
}
