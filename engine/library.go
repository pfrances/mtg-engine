package engine

import (
	"slices"

	"mtg-engine/engine/choices"
	"mtg-engine/engine/internal/choosing"
	"mtg-engine/engine/internal/libraries"
	"mtg-engine/model"
)

func (r *resolution) LookAtTop(p model.PlayerID, n int) []model.ObjectID {
	if r.over || !r.g.world.Players.InGame(p) {
		return nil
	}
	return r.lookAtTop(p, n)
}

func (r *resolution) Look(ids ...model.ObjectID) {
	if r.over || !r.g.world.Players.InGame(r.you) {
		return
	}
	r.g.knowledge.Look(r.you, ids)
}

func (r *resolution) UnseenTopCards(p model.PlayerID, n int) []model.ObjectID {
	if r.over || !r.g.world.Players.InGame(p) {
		return nil
	}
	return r.g.world.Objects.TopOf(p, n)
}

// lookAtTop has the player look at the top n cards of their library (701.20e), and returns them, the top one first.
func (r *resolution) lookAtTop(p model.PlayerID, n int) []model.ObjectID {
	top := r.g.world.Objects.TopOf(p, n)
	r.g.knowledge.Look(p, top)
	return top
}

func (r *resolution) Reveal(ids ...model.ObjectID) {
	if r.over {
		return
	}
	r.g.knowledge.Reveal(&r.g.world, ids)
}

func (r *resolution) PutBackInAnyOrder(p model.PlayerID, n int) {
	if r.over || !r.g.world.Players.InGame(p) {
		return
	}
	top := r.lookAtTop(p, n)
	libraries.ArrangeTop(&r.g.world, (*asks)(r.g), p, r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top))
}

// ChooseLibraryPosition has the player choose among the positions (608.2d). The position is the top if the player can't be asked.
func (r *resolution) ChooseLibraryPosition(p model.PlayerID, among ...model.LibraryPosition) model.LibraryPosition {
	var options []choices.Option
	for _, at := range among {
		options = append(options, choices.Option{Kind: choices.OptionKindLibraryPosition, Number: int(at)})
	}
	o, _ := choosing.First(r.choose(p, choices.Choice{Purpose: model.Purpose{Action: model.ActionChooseLibraryPosition}, Options: options, Least: 1, Most: 1}))
	return model.LibraryPosition(o.Number)
}

// PutIntoLibrary puts the cards that exist into their owners' libraries at once (401.4). Unless the order is random, each owner orders theirs, owners in APNAP order (101.4).
func (r *resolution) PutIntoLibrary(how model.LibraryPlacement, ids ...model.ObjectID) []model.LeftZone {
	if r.over {
		return nil
	}
	ids = slices.DeleteFunc(slices.Clone(ids), func(id model.ObjectID) bool { return !r.g.world.Objects.Exists(id) || r.g.world.Objects.IsAbility(id) })
	if how.RandomOrder {
		return libraries.PutInRandomOrder(&r.g.world, (*asks)(r.g), ids, how.At)
	}
	action := model.ActionPutOnTop
	if how.At == model.LibraryPositionBottom {
		action = model.ActionPutOnBottom
	}
	ids = r.inPlayersOrder(ids, r.g.world.Objects.Owner, action)
	return libraries.PutInOrder(&r.g.world, (*asks)(r.g), ids, how.At)
}

func (r *resolution) PutIntoHand(ids ...model.ObjectID) []model.LeftZone {
	return r.move(ids, model.ZoneHand, r.isNotAbility)
}

func (r *resolution) PutIntoGraveyard(ids ...model.ObjectID) []model.LeftZone {
	return r.move(ids, model.ZoneGraveyard, r.isNotAbility)
}

func (r *resolution) Scry(p model.PlayerID, n int) {
	if r.over {
		return
	}
	if n <= 0 || !r.g.world.Players.InGame(p) {
		return // 701.22b
	}
	bottom, top := r.lookAndChoose(p, n, model.ActionScry)
	bottom = r.Order(p, model.Purpose{Action: model.ActionPutOnBottom}, bottom)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.world.Batch.Begin() // the cards move at the same time, and what triggers on scrying sees it complete (701.22c-d)
	libraries.PutInOrder(&r.g.world, (*asks)(r.g), bottom, model.LibraryPositionBottom)
	libraries.ArrangeTop(&r.g.world, (*asks)(r.g), p, top)
	r.g.world.Record(model.Scried{Player: p}, (*asks)(r.g))
	r.g.world.End((*asks)(r.g))
}

func (r *resolution) Surveil(p model.PlayerID, n int) {
	if r.over {
		return
	}
	if n <= 0 || !r.g.world.Players.InGame(p) {
		return // 701.25c
	}
	graveyard, top := r.lookAndChoose(p, n, model.ActionSurveil)
	top = r.Order(p, model.Purpose{Action: model.ActionPutOnTop}, top)
	r.g.world.Batch.Begin() // what triggers on surveilling sees it complete (701.25d)
	r.move(graveyard, model.ZoneGraveyard, r.isNotAbility)
	libraries.ArrangeTop(&r.g.world, (*asks)(r.g), p, top)
	r.g.world.Record(model.Surveilled{Player: p}, (*asks)(r.g))
	r.g.world.End((*asks)(r.g))
}

// lookAndChoose has player p look at the top n cards of their library and choose any number of them for what the action does with those chosen, scrying or surveilling:
// it returns those chosen, and the others, the top one first.
func (r *resolution) lookAndChoose(p model.PlayerID, n int, action model.Action) (chosen, rest []model.ObjectID) {
	top := r.lookAtTop(p, n)
	chosen = r.ChooseSome(p, model.Purpose{Action: action}, 0, len(top), top)
	return chosen, slices.DeleteFunc(slices.Clone(top), func(id model.ObjectID) bool { return slices.Contains(chosen, id) })
}
