package model_test

import (
	"slices"

	"mtg-engine/model"
)

// board is the game a condition or an effect of player 0 reads, its source object 1: the players still in the game, their life and the objects, each of which is a
// permanent of player 0 unless objects says otherwise.
type board struct {
	watching

	objects map[model.ObjectID]model.Object
	players []model.PlayerID
	life    map[model.PlayerID]int

	permanents []model.ObjectID // those on the battlefield that [model.View.Permanents] lists
}

func (b board) Object(id model.ObjectID) model.Object {
	o := b.objects[id]
	o.ID = id
	if o.Kind == 0 {
		o.Kind = model.ObjectKindPermanent
	}
	return o
}

func (b board) InGame(p model.PlayerID) bool { return slices.Contains(b.players, p) }

func (b board) Players() []model.PlayerID { return b.players }

func (b board) Life(p model.PlayerID) int { return b.life[p] }

// casting is a board in which the spells cast this turn are those of the objects.
type casting struct {
	board

	spells []model.ObjectID
}

func (c casting) SpellsCast(f model.ObjectFilter) int {
	n := 0
	for _, id := range c.spells {
		if f.Matches(c, c.Object(id)) {
			n++
		}
	}
	return n
}

func (b board) Permanents(f model.ObjectFilter) []model.ObjectID {
	var ids []model.ObjectID
	for _, id := range b.permanents {
		if f.Matches(b, b.Object(id)) {
			ids = append(ids, id)
		}
	}
	return ids
}
