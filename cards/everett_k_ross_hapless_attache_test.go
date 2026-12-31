package cards_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestEverettKRossRaisesYourCommandersAndGivesThemLifelink checks "Commander creatures you control get +1/+1 and have lifelink.": neither your other
// creatures nor an opponent's commander.
func TestEverettKRossRaisesYourCommandersAndGivesThemLifelink(t *testing.T) {
	t.Parallel()

	g := mustGameOfFormatAt(t, model.FormatCommander, nil, marshalStart("Tobias Andrion", "Lyra Dawnbringer",
		with(theirs("Lyra Dawnbringer"), "Everett K. Ross, Hapless Attaché", "Tobias Andrion", "Grizzly Bears")...))

	wantStats(t, g, model.KeywordLifelink,
		stats{0, "Tobias Andrion", 5, 5, true},
		stats{0, "Grizzly Bears", 2, 2, false},
		stats{1, "Lyra Dawnbringer", 5, 5, true}, // her own lifelink, and no bonus
	)
}

// TestEverettKRossDrawsWhenAnOpponentAttacksYouWithTwoOrMore checks "Whenever an opponent attacks you with two or more creatures, draw a card.":
// not with one creature at you, the other at another player, nor when you attack.
func TestEverettKRossDrawsWhenAnOpponentAttacksYouWithTwoOrMore(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name      string
		attacker  model.PlayerID
		defenders []model.PlayerID
		want      []int
	}{
		{"both at you", 1, []model.PlayerID{0, 0}, []int{1, 0, 0}},
		{"one at you", 1, []model.PlayerID{0, 2}, []int{0, 0, 0}},
		{"both at another", 1, []model.PlayerID{2, 2}, []int{0, 0, 0}},
		{"you attack", 0, []model.PlayerID{1, 1}, []int{0, 0, 0}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			permanents := permanentsNamed("Everett K. Ross, Hapless Attaché")
			for p := range model.PlayerID(3) {
				bears := engine.Permanent{Card: "Grizzly Bears", Owner: p, EnteredUnder: p}
				permanents = append(permanents, bears, bears)
			}
			s := threePlayers(permanents...)
			s.Active = tc.attacker

			if got := firemaneAttack(t, s, tc.defenders...); !slices.Equal(got, tc.want) {
				t.Errorf("hands = %v, want %v", got, tc.want)
			}
		})
	}
}
