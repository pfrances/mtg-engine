package engine_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/google/go-cmp/cmp"
	"github.com/google/go-cmp/cmp/cmpopts"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule903_3_CheckCommandersNamesTheRuleTheCommandersBreak checks 903.3, 903.12c, 702.124a, 702.124f, 702.124g, 702.124j and 702.124k: the check of a player's commanders returns the rule they break and each card concerned,
// in one *CommanderError, for the count, a card that can't be a commander, and a pair that no partner ability allows.
func TestRule903_3_CheckCommandersNamesTheRuleTheCommandersBreak(t *testing.T) {
	t.Parallel()

	const unknown = "Not A Card"
	var (
		wrongCount, cantBe, cantPair = engine.ErrWrongCommanderCount, engine.ErrCantBeCommander, engine.ErrCommandersCantPair
		notAllowed, noFormat         = engine.ErrCommandersNotAllowed, engine.ErrNoFormat
		unknownCard                  = engine.ErrUnknownCard
	)
	tests := []struct {
		name       string
		format     engine.Format
		commanders []string
		want       *engine.CommanderError // nil if the error has none
		wantErrs   []error                // each of which the error reaches, besides the one in want
		wantNotErr error                  // which the error doesn't reach
	}{
		{name: "a_commander", format: engine.FormatCommander, commanders: []string{thalia}},
		{name: "a_pair", format: engine.FormatCommander, commanders: []string{rograkh, ishai}},
		{name: "a_commander_and_a_background", format: engine.FormatCommander, commanders: []string{jaheira, raisedByGiants}},
		{name: "a_planeswalker_in_brawl", format: engine.FormatBrawl, commanders: []string{teferi}},
		{name: "no_commander", format: engine.FormatCommander, want: &engine.CommanderError{Rule: "903.3", Err: wrongCount}},
		{name: "no_commander_in_brawl", format: engine.FormatBrawl, want: &engine.CommanderError{Rule: "903.12c", Err: wrongCount}},
		{name: "three_commanders", format: engine.FormatCommander, commanders: []string{elmar, sophina, thalia}, want: &engine.CommanderError{Rule: "702.124g", Cards: []string{elmar, sophina, thalia}, Err: wrongCount}},
		{name: "three_commanders_in_brawl", format: engine.FormatBrawl, commanders: []string{rograkh, ishai, rograkh}, want: &engine.CommanderError{Rule: "702.124g", Cards: []string{rograkh, ishai}, Err: wrongCount}},
		{name: "three_commanders_one_of_them_unknown", format: engine.FormatCommander, commanders: []string{elmar, sophina, unknown}, want: &engine.CommanderError{Rule: "702.124g", Cards: []string{elmar, sophina, unknown}, Err: wrongCount}, wantNotErr: unknownCard},
		{name: "two_cards_that_cant_be_commanders", format: engine.FormatCommander, commanders: []string{"Grizzly Bears", "Sol Ring"}, want: &engine.CommanderError{Rule: "903.3", Cards: []string{"Grizzly Bears", "Sol Ring"}, Err: cantBe}},
		{name: "a_partner_and_a_card_that_cant_be_a_commander", format: engine.FormatCommander, commanders: []string{rograkh, "Grizzly Bears"}, want: &engine.CommanderError{Rule: "903.3", Cards: []string{"Grizzly Bears"}, Err: cantBe}, wantNotErr: cantPair},
		{name: "a_planeswalker", format: engine.FormatCommander, commanders: []string{teferi}, want: &engine.CommanderError{Rule: "903.3", Cards: []string{teferi}, Err: cantBe}},
		{name: "a_nonlegendary_creature_in_brawl", format: engine.FormatBrawl, commanders: []string{"Grizzly Bears"}, want: &engine.CommanderError{Rule: "903.12c", Cards: []string{"Grizzly Bears"}, Err: cantBe}},
		{name: "a_background_alone", format: engine.FormatCommander, commanders: []string{raisedByGiants}, want: &engine.CommanderError{Rule: "702.124k", Cards: []string{raisedByGiants}, Err: cantBe}},
		{name: "a_background_alone_in_brawl", format: engine.FormatBrawl, commanders: []string{raisedByGiants}, want: &engine.CommanderError{Rule: "702.124k", Cards: []string{raisedByGiants}, Err: cantBe}},
		{name: "a_background_and_a_card_without_choose_a_background", format: engine.FormatCommander, commanders: []string{raisedByGiants, thalia}, want: &engine.CommanderError{Rule: "702.124k", Cards: []string{raisedByGiants, thalia}, Err: cantPair}},
		{name: "two_cards_without_partner", format: engine.FormatCommander, commanders: []string{thalia, karador}, want: &engine.CommanderError{Rule: "702.124a", Cards: []string{thalia, karador}, Err: cantPair}},
		{name: "partners_that_differ", format: engine.FormatCommander, commanders: []string{rograkh, elmar}, want: &engine.CommanderError{Rule: "702.124f", Cards: []string{rograkh, elmar}, Err: cantPair}},
		{name: "partner_with_itself", format: engine.FormatCommander, commanders: []string{sylvia, sylvia}, want: &engine.CommanderError{Rule: "702.124j", Cards: []string{sylvia}, Err: cantPair}},
		{name: "a_commander_in_a_game_without_commanders", format: engine.FormatNoCommander, commanders: []string{thalia}, wantErrs: []error{notAllowed}},
		{name: "a_pair_in_a_game_without_commanders", format: engine.FormatNoCommander, commanders: []string{rograkh, ishai}, wantErrs: []error{notAllowed}},
		{name: "no_commander_in_a_game_without_commanders", format: engine.FormatNoCommander},
		{name: "no_format", format: 0, commanders: []string{thalia}, wantErrs: []error{noFormat}},
		{name: "an_unknown_card", format: engine.FormatCommander, commanders: []string{rograkh, unknown}, wantErrs: []error{unknownCard}, wantNotErr: cantPair},
		{name: "a_background_and_an_unknown_card", format: engine.FormatCommander, commanders: []string{raisedByGiants, unknown}, wantErrs: []error{unknownCard}, wantNotErr: cantBe},
		{
			name: "an_unknown_card_beside_a_card_that_cant_be_a_commander", format: engine.FormatCommander, commanders: []string{"Grizzly Bears", unknown},
			want: &engine.CommanderError{Rule: "903.3", Cards: []string{"Grizzly Bears"}, Err: cantBe}, wantErrs: []error{unknownCard},
		},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			err := engine.CheckCommanders(tc.format, tc.commanders, mustCatalog(t))

			got, _ := errors.AsType[*engine.CommanderError](err)
			if diff := cmp.Diff(tc.want, got, cmp.FilterPath(func(p cmp.Path) bool { return p.Last().String() == ".Err" }, cmpopts.EquateErrors())); diff != "" {
				t.Errorf("CheckCommanders(%d, %q) *CommanderError mismatch (-want +got):\n%s", tc.format, tc.commanders, diff)
			}
			if tc.want == nil && len(tc.wantErrs) == 0 && err != nil {
				t.Errorf("CheckCommanders(%d, %q) = %v, want nil", tc.format, tc.commanders, err)
			}
			for _, want := range tc.wantErrs {
				if !errors.Is(err, want) {
					t.Errorf("CheckCommanders(%d, %q) error = %v, want %v", tc.format, tc.commanders, err, want)
				}
			}
			if tc.wantNotErr != nil && errors.Is(err, tc.wantNotErr) {
				t.Errorf("CheckCommanders(%d, %q) error = %v, want not %v", tc.format, tc.commanders, err, tc.wantNotErr)
			}
		})
	}
}

// TestRule903_3_CheckCommandersSaysAVehicleCommanderIsNotSupportedYet checks 903.3: Shorikai, Genesis Engine, a legendary Vehicle card, can be a commander, which the engine refuses and says it doesn't support yet (#157).
// No card of package cards is a Vehicle yet, so the test defines it with its printed values.
func TestRule903_3_CheckCommandersSaysAVehicleCommanderIsNotSupportedYet(t *testing.T) {
	t.Parallel()

	const name = "Shorikai, Genesis Engine"
	shorikai := model.Permanent(model.CopiableValues{
		Name: name, ManaCost: model.ManaCost{Generic: 2, Symbols: model.Mana{model.ColorWhite: 1, model.ColorBlue: 1}}, Supertypes: engine.NewSupertypeSet(engine.SupertypeLegendary), Types: engine.NewTypeSet(engine.CardTypeArtifact),
		Subtypes: model.ListOf("Vehicle"), Power: 8, Toughness: 8,
	})

	err := engine.CheckCommanders(engine.FormatCommander, []string{name}, mustCatalog(t, shorikai))

	ce, ok := errors.AsType[*engine.CommanderError](err)
	if !ok || ce.Rule != "903.3" || !errors.Is(err, engine.ErrCantBeCommander) || !strings.Contains(ce.Error(), "#157") {
		t.Errorf("CheckCommanders(Commander, %s) = %v, want a 903.3 error that is ErrCantBeCommander and names #157", name, err)
	}
}
