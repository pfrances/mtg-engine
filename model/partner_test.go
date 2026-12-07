package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule702_124m_DoctorsCompanionNeedsATimeLordDoctorWithNoOtherCreatureType checks 702.124m: a card with Doctor's companion is paired with a legendary Time Lord Doctor creature card
// that has no other creature types, not with a Doctor of other types, nor with a Time Lord that isn't a Doctor.
func TestRule702_124m_DoctorsCompanionNeedsATimeLordDoctorWithNoOtherCreatureType(t *testing.T) {
	t.Parallel()

	legendaryCreature := func(name string, subtypes ...string) model.CopiableValues {
		return model.CopiableValues{
			Name: name, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf(subtypes...),
		}
	}
	susan := legendaryCreature("Susan Foreman", "Time Lord")
	susan.Partners = []model.PartnerAbility{model.DoctorsCompanion()}

	tests := []struct {
		name  string
		other model.CopiableValues
		want  bool
	}{
		{name: "time_lord_doctor", other: legendaryCreature("The Ninth Doctor", "Time Lord", "Doctor"), want: true},
		{name: "doctor_of_another_type", other: legendaryCreature("Doctor Jane Foster", "Human", "Doctor"), want: false},
		{name: "time_lord_that_is_no_doctor", other: legendaryCreature("Romana II", "Time Lord", "Scientist"), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.CanBeCommandersTogether(susan, tc.other); got != tc.want {
				t.Errorf("CanBeCommandersTogether(Susan Foreman, %s) = %t, want %t", tc.other.Name, got, tc.want)
			}
			if got := model.CanBeCommandersTogether(tc.other, susan); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, Susan Foreman) = %t, want %t", tc.other.Name, got, tc.want)
			}
		})
	}
}
