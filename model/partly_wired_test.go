package model_test

import (
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestPartlyWiredCardSaysWhatIsMissing checks (issue 178) that a card says what of its Oracle text the engine doesn't play, through each constructor that builds it
// from others: what each part misses, the front first. Each card is a real one, with only the characteristics the constructor reads.
func TestPartlyWiredCardSaysWhatIsMissing(t *testing.T) {
	t.Parallel()

	creature := func(name string) *model.OracleCard {
		return model.Permanent(model.CopiableValues{Name: name, Types: model.NewTypeSet(model.CardTypeCreature)})
	}
	instant := func(name string, subtypes ...string) *model.OracleCard {
		return model.Instant(model.CopiableValues{Name: name, Subtypes: model.ListOf(subtypes...)})
	}
	land := model.Permanent(model.CopiableValues{Name: "Soporific Springs", Types: model.NewTypeSet(model.CardTypeLand)})
	tests := []struct {
		name string
		card *model.OracleCard
		want []string
	}{
		{name: "whole", card: creature("Grizzly Bears"), want: nil},
		{name: "normal", card: model.PartlyWired(creature("Walking Ballista"), "its abilities", "its X"), want: []string{"its abilities", "its X"}},
		{name: "twice", card: model.PartlyWired(model.PartlyWired(creature("Walking Ballista"), "its abilities"), "its X"), want: []string{"its abilities", "its X"}},
		{
			name: "adventurer",
			card: model.Adventurer(creature("Bonecrusher Giant"), model.PartlyWired(instant("Stomp", model.SubtypeAdventure), "damage can't be prevented")),
			want: []string{"damage can't be prevented"},
		},
		{
			name: "split",
			card: model.Split(model.PartlyWired(instant("Far"), "far"), model.PartlyWired(instant("Away"), "away"), false),
			want: []string{"far", "away"},
		},
		{
			name: "modal double-faced",
			card: model.ModalDoubleFaced(model.PartlyWired(instant("Sink into Stupor"), "front"), model.PartlyWired(land, "back")),
			want: []string{"front", "back"},
		},
		{
			name: "nonmodal double-faced",
			card: model.NonmodalDoubleFaced(model.PartlyWired(creature("Archangel Avacyn"), "its enters ability"), creature("Avacyn, the Purifier")),
			want: []string{"its enters ability"},
		},
		{
			name: "prototype",
			card: model.Prototype(model.PartlyWired(creature("Phyrexian Fleshgorger"), "ward"), model.ManaCost{Generic: 1}, 3, 3),
			want: []string{"ward"},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := tc.card.Missing(); !slices.Equal(got, tc.want) {
				t.Errorf("Missing() = %q, want %q", got, tc.want)
			}
		})
	}
}
