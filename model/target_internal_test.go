package model

import "testing"

// TestRule115_1_ATargetSpecSaysOnlyWhatItsKindHas checks 115.1, 115.2: a spec of a target player says whom by its Player and not by a filter of objects,
// and a spec of anything else says what by its filter and not by a Player, so the part a kind doesn't read is refused rather than ignored.
func TestRule115_1_ATargetSpecSaysOnlyWhatItsKindHas(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		spec    TargetSpec
		wantErr bool
	}{
		{name: "player", spec: TargetSpec{Kind: TargetKindPlayer}},
		{name: "opponent", spec: TargetSpec{Kind: TargetKindPlayer, Player: AnOpponent()}},
		{name: "player_with_an_object_filter", spec: TargetSpec{Kind: TargetKindPlayer, Filter: ObjectFilter{Types: NewTypeSet(CardTypeCreature)}}, wantErr: true},
		{name: "permanent", spec: TargetSpec{Kind: TargetKindPermanent, Filter: ObjectFilter{Types: NewTypeSet(CardTypeCreature)}}},
		{name: "permanent_of_an_opponent", spec: TargetSpec{Kind: TargetKindPermanent, Player: AnOpponent()}, wantErr: true},
		{name: "spell_of_you", spec: TargetSpec{Kind: TargetKindSpell, Player: You()}, wantErr: true},
		{name: "ability_of_an_opponent", spec: TargetSpec{Kind: TargetKindAbility, Player: AnOpponent()}, wantErr: true},
		{name: "card_of_an_opponent", spec: TargetSpec{Kind: TargetKindCard, Zone: ZoneGraveyard, Player: AnOpponent()}, wantErr: true},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			if err := OneTarget(tc.spec).check(); (err != nil) != tc.wantErr {
				t.Errorf("check() = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}

// TestATargetForEachOpponentThatIsNoCardOrPermanentIsRefused checks the engine's limit (#491): the targets of a target for each opponent are cards, told apart by
// their owner (400.3), or permanents, whose target holds the opponent it is for ([Target.Player]); other kinds are refused.
func TestATargetForEachOpponentThatIsNoCardOrPermanentIsRefused(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name    string
		spec    TargetSpec
		wantErr bool
	}{
		{name: "card", spec: TargetSpec{Kind: TargetKindCard, Zone: ZoneGraveyard}},
		{name: "permanent", spec: TargetSpec{Kind: TargetKindPermanent}},
		{name: "spell", spec: TargetSpec{Kind: TargetKindSpell}, wantErr: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			instance := OneTarget(tc.spec)
			instance.ForEachOpponent = true
			if err := instance.check(); (err != nil) != tc.wantErr {
				t.Errorf("check() = %v, wantErr %t", err, tc.wantErr)
			}
		})
	}
}
