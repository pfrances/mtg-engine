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
	nonlegendary := legendaryCreature("A Doctor Who Isn't Legendary", "Time Lord", "Doctor")
	nonlegendary.Supertypes = model.NewSupertypeSet()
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
		{name: "time_lord_doctor_with_another_type", other: legendaryCreature("The Doctor Who Was Human", "Time Lord", "Doctor", "Human"), want: false},
		{name: "nonlegendary_time_lord_doctor", other: nonlegendary, want: false},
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

// legendaryCard returns a legendary card of the types, with the partner abilities.
func legendaryCard(name string, types model.TypeSet, partners ...model.PartnerAbility) model.CopiableValues {
	return model.CopiableValues{Name: name, Supertypes: model.NewSupertypeSet(model.SupertypeLegendary), Types: types, Partners: partners}
}

// TestRule702_124i_PartnerDashNeedsTheSameText checks 702.124i: two cards with "partner—[text]" are paired if the text is the same, and not if it differs.
func TestRule702_124i_PartnerDashNeedsTheSameText(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	friends := legendaryCard("A Friend", creature, model.PartnerDash("Friends forever"))
	tests := []struct {
		name  string
		other model.CopiableValues
		want  bool
	}{
		{name: "the_same_text", other: legendaryCard("Another Friend", creature, model.PartnerDash("Friends forever")), want: true},
		{name: "another_text", other: legendaryCard("A Character", creature, model.PartnerDash("Character select")), want: false},
		{name: "plain_partner", other: legendaryCard("A Partner", creature, model.Partner()), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.CanBeCommandersTogether(friends, tc.other); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", friends.Name, tc.other.Name, got, tc.want)
			}
			if got := model.CanBeCommandersTogether(tc.other, friends); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", tc.other.Name, friends.Name, got, tc.want)
			}
		})
	}
}

// TestRule702_124j_PartnerWithNeedsEachToNameTheOther checks 702.124j: two cards are paired by "partner with [name]" only if each has that ability with the other's name.
func TestRule702_124j_PartnerWithNeedsEachToNameTheOther(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	tests := []struct {
		name string
		a, b model.CopiableValues
		want bool
	}{
		{name: "each_names_the_other", a: legendaryCard("A", creature, model.PartnerWith("B")), b: legendaryCard("B", creature, model.PartnerWith("A")), want: true},
		{name: "a_names_b_and_b_names_another", a: legendaryCard("A", creature, model.PartnerWith("B")), b: legendaryCard("B", creature, model.PartnerWith("C")), want: false},
		{name: "a_names_b_and_b_has_partner", a: legendaryCard("A", creature, model.PartnerWith("B")), b: legendaryCard("B", creature, model.Partner()), want: false},
		{name: "a_names_b_and_b_has_no_partner_ability", a: legendaryCard("A", creature, model.PartnerWith("B")), b: legendaryCard("B", creature), want: false},
		{name: "a_wrong_name_on_both_sides", a: legendaryCard("A", creature, model.PartnerWith("X")), b: legendaryCard("B", creature, model.PartnerWith("Y")), want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.CanBeCommandersTogether(tc.a, tc.b); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", tc.a.Name, tc.b.Name, got, tc.want)
			}
			if got := model.CanBeCommandersTogether(tc.b, tc.a); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", tc.b.Name, tc.a.Name, got, tc.want)
			}
		})
	}
}

// TestRule702_124k_ChooseABackgroundNeedsALegendaryBackgroundEnchantment checks 702.124k: a card with "choose a Background" is paired with a legendary Background enchantment card,
// and not with a Background that isn't legendary, nor with a legendary enchantment that isn't a Background.
func TestRule702_124k_ChooseABackgroundNeedsALegendaryBackgroundEnchantment(t *testing.T) {
	t.Parallel()

	enchantment := model.NewTypeSet(model.CardTypeEnchantment)
	chooser := legendaryCard("A Chooser", model.NewTypeSet(model.CardTypeCreature), model.ChooseABackground())
	legendaryBackground := legendaryCard("A Legendary Background", enchantment)
	legendaryBackground.Subtypes = model.ListOf(model.SubtypeBackground)
	nonlegendaryBackground := legendaryBackground
	nonlegendaryBackground.Name = "A Background"
	nonlegendaryBackground.Supertypes = model.NewSupertypeSet()
	legendaryNonBackground := legendaryCard("A Legendary Enchantment", enchantment)
	legendaryNonBackground.Subtypes = model.ListOf("Saga")

	tests := []struct {
		name  string
		other model.CopiableValues
		want  bool
	}{
		{name: "legendary_background", other: legendaryBackground, want: true},
		{name: "nonlegendary_background", other: nonlegendaryBackground, want: false},
		{name: "legendary_enchantment_that_is_no_background", other: legendaryNonBackground, want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if got := model.CanBeCommandersTogether(chooser, tc.other); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", chooser.Name, tc.other.Name, got, tc.want)
			}
			if got := model.CanBeCommandersTogether(tc.other, chooser); got != tc.want {
				t.Errorf("CanBeCommandersTogether(%s, %s) = %t, want %t", tc.other.Name, chooser.Name, got, tc.want)
			}
		})
	}
}
