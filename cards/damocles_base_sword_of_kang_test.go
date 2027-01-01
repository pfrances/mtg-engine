package cards_test

import (
	"strings"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/engine/choices"
	"mtg-engine/model"
)

const damoclesBase = "Damocles Base, Sword of Kang"

// villainy has each player facing a villainous choice pick the option of the index, and records who was asked.
type villainy struct {
	option int
	asked  *[]model.PlayerID
}

func (v villainy) Choose(view engine.PlayerView, c choices.Choice) ([]int, bool) {
	if len(c.Options) == 2 && strings.HasPrefix(c.Options[0].Text, "They sacrifice") {
		*v.asked = append(*v.asked, c.Player)
		return []int{v.option}, true
	}
	return engine.DefaultChooser{}.Choose(view, c)
}

// TestDamoclesBaseHasTheDamagedPlayerFaceAVillainousChoice checks "Whenever Damocles Base deals combat damage to a player, that player faces a villainous
// choice — They sacrifice a nontoken creature of their choice, or they lose 2 life and you draw two cards.", with "Crew 3", flying and deathtouch.
func TestDamoclesBaseHasTheDamagedPlayerFaceAVillainousChoice(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		option   int
		nontoken bool
		creature int // creatures left to the opponent
		life     int
		hand     int
	}{
		{"sacrifice", 0, true, 1, 15, 0},
		{"life and cards", 1, true, 2, 13, 2},
		{"sacrifice with no nontoken creature", 0, false, 1, 15, 0},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()

			token := engine.Permanent{Card: "Grizzly Bears", Token: true, Owner: 1, EnteredUnder: 1}
			battlefield := with([]engine.Permanent{token}, damoclesBase, "Hill Giant")
			if test.nontoken {
				battlefield = append(battlefield, opponents("Mother of Runes")...)
			}
			var asked []model.PlayerID
			g := mustGameChoosingAt(t, villainy{option: test.option, asked: &asked}, mainPhase(nil, battlefield...))
			base := mustPermanentNamed(t, g, 0, damoclesBase)
			if !base.Keywords.Has(model.KeywordFlying) || !base.Keywords.Has(model.KeywordDeathtouch) {
				t.Errorf("%s lacks flying or deathtouch", damoclesBase)
			}
			crew := engine.CastChoices{Paid: []model.ObjectID{mustPermanentNamed(t, g, 0, "Hill Giant").ID}}
			mustActivate(t, g, damoclesBase, 1, crew)
			mustResolveStack(t, g)

			mustAttackWith(t, g, []string{damoclesBase}, []model.PlayerID{1})

			if len(asked) != 1 || asked[0] != 1 {
				t.Errorf("players asked to face the choice = %v, want [1]", asked)
			}
			if got := len(g.Permanents(1)); got != test.creature {
				t.Errorf("len(Permanents(1)) = %d, want %d", got, test.creature)
			}
			if got := mustPlayer(t, g, 1).Life; got != test.life {
				t.Errorf("Player(1).Life = %d, want %d", got, test.life)
			}
			if got := len(g.Hand(0)); got != test.hand {
				t.Errorf("len(Hand(0)) = %d, want %d", got, test.hand)
			}
		})
	}
}
