package model_test

import (
	"testing"

	"github.com/google/go-cmp/cmp"

	"mtg-engine/model"
)

// TestRule702_122a_CrewTapsOtherCreaturesYouControlWithTotalPowerN checks 702.122a: "Crew N" is "Tap any number of other untapped creatures you control with total power N or greater:
// This permanent becomes an artifact creature until end of turn", a crew ability, not at sorcery speed.
func TestRule702_122a_CrewTapsOtherCreaturesYouControlWithTotalPowerN(t *testing.T) {
	t.Parallel()

	got := model.Crew(3)

	want := model.PowerCost{Least: 3, Filter: &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature), Another: true, Controller: model.You()}}
	if diff := cmp.Diff(want, got.Cost.TapPower, cmp.AllowUnexported(model.List[string]{}, model.Numbers{})); diff != "" {
		t.Errorf("Crew(3).Cost.TapPower mismatch (-want +got):\n%s", diff)
	}
	if got.Keyword != model.KeywordCrew || got.SorcerySpeed {
		t.Errorf("Crew(3) has keyword %d and sorcery speed %t, want crew at instant speed", got.Keyword, got.SorcerySpeed)
	}
}

// TestCheckRejectsAPowerCostTheEngineCantPlay checks (issue 360) that a cost that taps permanents for their power says which, and is the only part to name.
func TestCheckRejectsAPowerCostTheEngineCantPlay(t *testing.T) {
	t.Parallel()

	creatures := &model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}
	for name, c := range map[string]struct {
		cost    model.Cost
		wantErr bool
	}{
		"a total power":              {cost: model.Cost{TapPower: model.PowerCost{Least: 1, Filter: creatures}}},
		"without saying which":       {cost: model.Cost{TapPower: model.PowerCost{Least: 1}}, wantErr: true},
		"a negative total":           {cost: model.Cost{TapPower: model.PowerCost{Least: -1, Filter: creatures}}, wantErr: true},
		"beside a number to tap":     {cost: model.Cost{TapPower: model.PowerCost{Least: 1, Filter: creatures}, TapUntapped: model.NamedCost{N: 1, Filter: creatures}}, wantErr: true},
		"beside a number to discard": {cost: model.Cost{TapPower: model.PowerCost{Least: 1, Filter: creatures}, Discard: model.NamedCost{N: 1, Filter: creatures}}, wantErr: true},
	} {
		card := model.Permanent(model.CopiableValues{Name: "Test Permanent", Types: model.NewTypeSet(model.CardTypeArtifact), Abilities: []model.Ability{
			model.ActivatedAbility{Cost: c.cost, Effect: model.Do(nothing)},
		}})

		if err := card.Check(); (err != nil) != c.wantErr {
			t.Errorf("%s: Check() = %v, want error presence = %t", name, err, c.wantErr)
		}
	}
}
