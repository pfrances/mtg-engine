package engine

import (
	"slices"

	"mtg-engine/model"
)

// topOf returns the top n cards of player p's library, the top one first, or all of them if there are fewer.
func (g *Game) topOf(p PlayerID, n int) []ObjectID {
	library := g.players[p].library
	n = min(max(n, 0), len(library))
	top := slices.Clone(library[len(library)-n:])
	slices.Reverse(top)
	return top
}

// arrangeTop puts the cards of player p's library that are among ids on top of it, in that order, the first one on top, without moving them from their zone:
// the player puts back what they looked at (401.4). A card that isn't in the library anymore is left out.
func (g *Game) arrangeTop(p PlayerID, ids []ObjectID) {
	library := &g.players[p].library
	kept := slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !slices.Contains(*library, id) })
	*library = slices.DeleteFunc(*library, func(id ObjectID) bool { return slices.Contains(kept, id) })
	for _, id := range slices.Backward(kept) {
		*library = append(*library, id)
	}
}

func (r *resolution) LookAtTop(p PlayerID, n int) []ObjectID {
	if !r.g.inGame(p) {
		return nil
	}
	return r.g.topOf(p, n)
}

func (r *resolution) RearrangeTop(p PlayerID, n int) {
	if !r.g.inGame(p) {
		return
	}
	top := r.g.topOf(p, n)
	r.g.arrangeTop(p, r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top))
}

func (r *resolution) PutOnTopInAnyOrder(ids ...ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnTop, false)
}

func (r *resolution) PutOnBottomInAnyOrder(ids ...ObjectID) []model.LeftZone {
	return r.putInAnyOrder(ids, model.ActionPutOnBottom, true)
}

// putInAnyOrder has each owner of the cards that exist order theirs, owners in APNAP order (101.4), then puts all the cards on top of, or under, their owners' libraries at once (401.4).
func (r *resolution) putInAnyOrder(ids []ObjectID, action model.Action, bottom bool) []model.LeftZone {
	ids = slices.DeleteFunc(slices.Clone(ids), func(id ObjectID) bool { return !r.g.exists(id) })
	owners := make([]PlayerID, len(ids))
	for i, id := range ids {
		owners[i] = r.g.owner(id)
	}
	var ordered []ObjectID
	for _, owner := range r.g.apnap(owners) {
		theirs := make([]ObjectID, 0, len(ids))
		for i, id := range ids {
			if owners[i] == owner {
				theirs = append(theirs, id)
			}
		}
		ordered = append(ordered, r.Order(owner, model.Purpose{Action: action}, theirs)...)
	}
	return r.putInOrder(ordered, bottom)
}

// putInOrder puts the cards on top of, or under, their owners' libraries at once, the first one the highest of those that go to the same one (401.4).
func (r *resolution) putInOrder(ordered []ObjectID, bottom bool) []model.LeftZone {
	return r.g.putInOrder(ordered, bottom)
}

func (g *Game) putInOrder(ordered []ObjectID, bottom bool) []model.LeftZone {
	if !bottom {
		ordered = slices.Clone(ordered) // each goes on top of those put before it, so the top one goes last
		slices.Reverse(ordered)
	}
	var moved []model.LeftZone
	g.beginSimultaneous()
	for _, id := range ordered {
		moved = append(moved, g.move(zoneMove{id: id, enters: objectState{zone: zoneLibrary}, bottom: bottom}))
	}
	g.endSimultaneous()
	return moved
}

func (r *resolution) PutIntoHand(ids ...ObjectID) []model.LeftZone {
	return r.move(ids, zoneHand, r.isNotAbility)
}

func (r *resolution) Scry(p PlayerID, n int) {
	if n <= 0 || !r.g.inGame(p) {
		return // 701.22b
	}
	bottom, top := r.lookAndChoose(p, n, model.ActionScry)
	bottom = r.Order(p, model.Purpose{Action: model.ActionPutOnBottom}, bottom)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.beginSimultaneous() // the cards move at the same time, and what triggers on scrying sees it complete (701.22c-d)
	r.putInOrder(bottom, true)
	r.g.arrangeTop(p, top)
	r.g.record(model.Scried{Player: p})
	r.g.endSimultaneous()
}

func (r *resolution) Surveil(p PlayerID, n int) {
	if n <= 0 || !r.g.inGame(p) {
		return // 701.25c
	}
	graveyard, top := r.lookAndChoose(p, n, model.ActionSurveil)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.beginSimultaneous() // what triggers on surveilling sees it complete (701.25d)
	r.move(graveyard, zoneGraveyard, r.isNotAbility)
	r.g.arrangeTop(p, top)
	r.g.record(model.Surveilled{Player: p})
	r.g.endSimultaneous()
}

// lookAndChoose has player p look at the top n cards of their library and choose any number of them for what the action does with those chosen, scrying or surveilling:
// it returns those chosen, and the others, the top one first.
func (r *resolution) lookAndChoose(p PlayerID, n int, action model.Action) (chosen, rest []ObjectID) {
	top := r.g.topOf(p, n)
	chosen = r.ChooseSome(p, model.Purpose{Action: action}, 0, len(top), top)
	return chosen, slices.DeleteFunc(slices.Clone(top), func(id ObjectID) bool { return slices.Contains(chosen, id) })
}
