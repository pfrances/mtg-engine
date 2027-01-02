package model_test

import (
	"testing"

	"mtg-engine/model"
)

// TestRule508_1c_ARestrictionForbidsTheAttacksItNames checks 508.1c: "can't attack you" covers your planeswalkers unless it says "you" alone, and "can't attack
// planeswalkers" leaves their controller to be attacked.
func TestRule508_1c_ARestrictionForbidsTheAttacksItNames(t *testing.T) {
	t.Parallel()

	you := model.Attack{Attacker: 1, Defender: 0}
	yourPlaneswalker := model.Attack{Attacker: 1, Defender: 0, Planeswalker: 5}
	another := model.Attack{Attacker: 1, Defender: 1}
	view := board{}
	for _, tt := range []struct {
		name   string
		forbid func(model.View, model.Attack) bool
		attack model.Attack
		want   bool
	}{
		{name: "you", forbid: model.CantAttackYou{}.Forbids, attack: you, want: true},
		{name: "your_planeswalker", forbid: model.CantAttackYou{}.Forbids, attack: yourPlaneswalker, want: true},
		{name: "another_player", forbid: model.CantAttackYou{}.Forbids, attack: another},
		{name: "player_only_and_your_planeswalker", forbid: model.CantAttackYou{OnlyPlayer: true}.Forbids, attack: yourPlaneswalker},
		{name: "planeswalkers_and_a_planeswalker", forbid: model.CantAttackPlaneswalkers{}.Forbids, attack: yourPlaneswalker, want: true},
		{name: "planeswalkers_and_you", forbid: model.CantAttackPlaneswalkers{}.Forbids, attack: you},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.forbid(view, tt.attack); got != tt.want {
				t.Errorf("Forbids() = %t, want %t", got, tt.want)
			}
		})
	}
}

// TestRule508_1d_AttacksThatPlayerIfAbleIsObeyedByAttackingThem checks 508.1d: a planeswalker of the player isn't the player.
func TestRule508_1d_AttacksThatPlayerIfAbleIsObeyedByAttackingThem(t *testing.T) {
	t.Parallel()

	requirement := model.AttacksPlayerIfAble{Player: 1}
	for _, tt := range []struct {
		attacked model.Recipient
		want     bool
	}{
		{attacked: model.RecipientPlayer(1), want: true},
		{attacked: model.RecipientPlayer(2)},
		{attacked: model.RecipientObject(5)},
	} {
		if got := requirement.ObeyedBy(tt.attacked); got != tt.want {
			t.Errorf("ObeyedBy(%v) = %t, want %t", tt.attacked, got, tt.want)
		}
	}
}

// TestRule603_2d_AnAdditionalTriggerIsCausedByWhatItsTextNames checks the events that cause an ability to trigger an additional time (603.2d), which the two card
// texts name: a permanent entering for the one, a creature being declared as an attacker for the other.
func TestRule603_2d_AnAdditionalTriggerIsCausedByWhatItsTextNames(t *testing.T) {
	t.Parallel()

	entering := model.AdditionalTriggerOnEntering{Entering: model.ObjectFilter{}}
	attacking := model.AdditionalTriggerOnAttacking{}
	for _, tt := range []struct {
		name  string
		rule  model.AdditionalTrigger
		event model.Event
		want  bool
	}{
		{name: "entering_the_battlefield", rule: entering, event: model.EnteredZone{Object: 1, To: model.ZoneBattlefield}, want: true},
		{name: "entering_a_graveyard", rule: entering, event: model.EnteredZone{Object: 1, To: model.ZoneGraveyard}},
		{name: "attacking_for_an_entering_rule", rule: entering, event: model.AttackerDeclared{Attacker: 1}},
		{name: "attacking", rule: attacking, event: model.AttackerDeclared{Attacker: 1}, want: true},
		{name: "becoming_tapped", rule: attacking, event: model.Tapped{Object: 1}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := tt.rule.CausedBy(board{}, tt.event); got != tt.want {
				t.Errorf("CausedBy() = %t, want %t", got, tt.want)
			}
		})
	}
}
