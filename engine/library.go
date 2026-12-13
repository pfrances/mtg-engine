package engine

import (
	"slices"

	"mtg-engine/engine/internal/layers"
	"mtg-engine/model"
)

func (r *resolution) LookAtTop(p PlayerID, n int) []ObjectID {
	if !r.g.players.InGame(p) {
		return nil
	}
	return r.g.objects.topOf(p, n)
}

func (r *resolution) RearrangeTop(p PlayerID, n int) {
	if !r.g.players.InGame(p) {
		return
	}
	top := r.g.objects.topOf(p, n)
	r.g.objects.arrangeTop(p, r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top))
}

func (r *resolution) PutOnTopInAnyOrder(ids ...ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnTop, false)
}

func (r *resolution) PutOnBottomInAnyOrder(ids ...ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnBottom, true)
}

// putInAnyOrder has each owner of the cards that exist order theirs, owners in APNAP order (101.4), then puts all the cards on top of, or under, their owners' libraries at once (401.4).
func (r *resolution) putInAnyOrder(ids []ObjectID, action model.Action, bottom bool) []model.LeftZone {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !r.g.objects.exists(id) })
	return r.g.putInOrder(r.inPlayersOrder(ids, r.g.objects.owner, action), bottom)
}

// putInOrder puts the cards on top of, or under, their owners' libraries at once, the first one the highest of those that go to the same one (401.4).
func (g *Game) putInOrder(ordered []ObjectID, bottom bool) []model.LeftZone {
	if !bottom {
		ordered = slices.Clone(ordered) // each goes on top of those put before it, so the top one goes last
		slices.Reverse(ordered)
	}
	ms := make([]zoneMove, len(ordered))
	for i, id := range ordered {
		ms[i] = zoneMove{id: id, enters: layers.ObjectState{Zone: zoneLibrary}, bottom: bottom}
	}
	return g.moveAll(ms)
}

func (r *resolution) PutIntoHand(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneHand, r.isNotAbility)
}

func (r *resolution) Scry(p PlayerID, n int) {
	if n <= 0 || !r.g.players.InGame(p) {
		return // 701.22b
	}
	bottom, top := r.lookAndChoose(p, n, model.ActionScry)
	bottom = r.Order(p, model.Purpose{Action: model.ActionPutOnBottom}, bottom)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.batch.begin() // the cards move at the same time, and what triggers on scrying sees it complete (701.22c-d)
	r.g.putInOrder(bottom, true)
	r.g.objects.arrangeTop(p, top)
	r.g.batch.record((*batchPort)(r.g), model.Scried{Player: p})
	r.g.batch.end((*batchPort)(r.g))
}

func (r *resolution) Surveil(p PlayerID, n int) {
	if n <= 0 || !r.g.players.InGame(p) {
		return // 701.25c
	}
	graveyard, top := r.lookAndChoose(p, n, model.ActionSurveil)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.batch.begin() // what triggers on surveilling sees it complete (701.25d)
	r.move(graveyard, zoneGraveyard, r.isNotAbility)
	r.g.objects.arrangeTop(p, top)
	r.g.batch.record((*batchPort)(r.g), model.Surveilled{Player: p})
	r.g.batch.end((*batchPort)(r.g))
}

// lookAndChoose has player p look at the top n cards of their library and choose any number of them for what the action does with those chosen, scrying or surveilling:
// it returns those chosen, and the others, the top one first.
func (r *resolution) lookAndChoose(p PlayerID, n int, action model.Action) (chosen, rest []ObjectID) {
	top := r.g.objects.topOf(p, n)
	chosen = r.ChooseSome(p, model.Purpose{Action: action}, 0, len(top), top)
	return chosen, slices.DeleteFunc(slices.Clone(top), func(id ObjectID) bool { return slices.Contains(chosen, id) })
}
