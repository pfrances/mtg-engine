package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule601_2c_TheNumberOfTargetsIsReadFromTheGame checks 601.2c: how many targets a spell or ability with a variable number of them takes is known as they are
// chosen.
func TestRule601_2c_TheNumberOfTargetsIsReadFromTheGame(t *testing.T) {
	t.Parallel()

	view := board{players: []model.PlayerID{0, 1, 2}}
	ignore := func(model.Ctx, []model.Recipient) {}
	two := func(model.View) int { return 2 }
	for _, tt := range []struct {
		name        string
		effect      model.Effect
		least, most int
	}{
		{name: "one_and_up_to_two_others", effect: model.On(model.AndUpToOther(two, model.AnyTarget()), ignore), least: 1, most: 3},
		{name: "up_to_one_for_each_opponent", effect: model.On(model.UpToOneForEachOpponent(model.AnyTarget()), ignore), most: 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			instances := tt.effect.Announcement().TargetInstances([]int{0})
			if least, most := instances[0].Number(view); least != tt.least || most != tt.most {
				t.Errorf("Number() = %d, %d, want %d, %d", least, most, tt.least, tt.most)
			}
		})
	}
}

// TestRule702_174m_AGiftNotPromisedAsksNoTargetOfWhatNeedsIt checks 702.174m: a target chosen only "if the gift was promised" isn't chosen otherwise, and the
// announcement it is read from, which the card shares between its casts, is unchanged.
func TestRule702_174m_AGiftNotPromisedAsksNoTargetOfWhatNeedsIt(t *testing.T) {
	t.Parallel()

	effect := model.OnTwo(model.AnyTarget(), model.IfGiftPromised(model.AnyTarget()), func(model.Ctx, []model.Recipient, []model.Recipient) {})
	announcement := effect.Announcement()
	number := func(a model.Announcement) (numbers [2][2]int) {
		for i, instance := range a.TargetInstances([]int{0}) {
			numbers[i][0], numbers[i][1] = instance.Number(board{})
		}
		return numbers
	}
	if got, want := number(announcement.WithoutGift()), ([2][2]int{{1, 1}, {0, 0}}); got != want {
		t.Errorf("without the gift, numbers of targets = %v, want %v", got, want)
	}
	if got, want := number(announcement), ([2][2]int{{1, 1}, {1, 1}}); got != want {
		t.Errorf("after reading it without the gift, numbers of targets = %v, want %v", got, want)
	}
}
