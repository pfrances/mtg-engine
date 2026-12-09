package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule107_1b_WardAsksForNoLifeForANegativeNumber checks 107.1b, 119.4b: a ward that asks for a negative amount of life, fixed or worked out as it resolves, asks for 0.
func TestRule107_1b_WardAsksForNoLifeForANegativeNumber(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		ward model.TriggeredAbility
	}{
		{name: "fixed", ward: model.WardPayLife(-3)},
		{name: "worked_out", ward: model.WardPayLife(func(model.View) int { return -3 })},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			ctx := &warding{}
			triggered := tt.ward.Triggers(ctx, model.Batch{Events: []model.Event{model.BecameTarget{Object: 1, Of: 2}}})
			if len(triggered) != 1 {
				t.Fatalf("len(Triggers()) = %d, want 1", len(triggered))
			}
			triggered[0].Effect().Resolve(ctx, []int{0}, nil)
			if want := []int{0}; !slices.Equal(ctx.asked, want) {
				t.Errorf("MayPayLife(1, n) called with n = %v, want %v", ctx.asked, want)
			}
		})
	}
}

// warding resolves player 0's ward ability, whose source is object 1, targeted by object 2, a spell player 1 controls. It records the life each MayPayLife asks for.
type warding struct {
	model.Ctx

	asked []int
}

func (*warding) You() model.PlayerID    { return 0 }
func (*warding) Source() model.ObjectID { return 1 }

func (*warding) InGame(model.PlayerID) bool { return true }

func (*warding) Object(id model.ObjectID) model.Object {
	if id == 2 {
		return model.Object{ID: id, Kind: model.ObjectKindSpell, Controller: 1}
	}
	return model.Object{ID: id, Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature)}
}

func (w *warding) MayPayLife(_ model.PlayerID, n int) bool {
	w.asked = append(w.asked, n)
	return true
}
