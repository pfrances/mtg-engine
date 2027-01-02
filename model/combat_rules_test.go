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
		if got := requirement.ObeyedBy(board{}, tt.attacked); got != tt.want {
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

// mustRuleOfKeyword returns the keyword's rule of the kind M.
func mustRuleOfKeyword[M any](t *testing.T, k model.Keyword) M {
	t.Helper()
	for _, rule := range model.RulesOfKeyword(k) {
		if mod, ok := rule.Mod.(M); ok {
			return mod
		}
	}
	var none M
	t.Fatalf("keyword %v has no rule of type %T", k, none)
	return none
}

// TestRule702_9b_EvasionLeavesOutTheBlockersItsRuleNames checks 702.9b, 702.36b and 702.28b: which creatures can't block one with flying, fear or shadow.
func TestRule702_9b_EvasionLeavesOutTheBlockersItsRuleNames(t *testing.T) {
	t.Parallel()

	creature := func(c model.Object) model.Object {
		c.Kind, c.Types = model.ObjectKindPermanent, c.Types|model.NewTypeSet(model.CardTypeCreature)
		return c
	}
	plain := creature(model.Object{})
	for _, tt := range []struct {
		name    string
		keyword model.Keyword
		blocker model.Object
		blocks  bool
	}{
		{name: "flying_and_no_keyword", keyword: model.KeywordFlying, blocker: plain},
		{name: "flying_and_flying", keyword: model.KeywordFlying, blocker: creature(model.Object{Keywords: model.NewKeywordSet(model.KeywordFlying)}), blocks: true},
		{name: "flying_and_reach", keyword: model.KeywordFlying, blocker: creature(model.Object{Keywords: model.NewKeywordSet(model.KeywordReach)}), blocks: true},
		{name: "fear_and_no_color", keyword: model.KeywordFear, blocker: plain},
		{name: "fear_and_black", keyword: model.KeywordFear, blocker: creature(model.Object{Colors: model.NewColors(model.ColorBlack)}), blocks: true},
		{name: "fear_and_artifact", keyword: model.KeywordFear, blocker: creature(model.Object{Types: model.NewTypeSet(model.CardTypeArtifact)}), blocks: true},
		{name: "shadow_and_no_shadow", keyword: model.KeywordShadow, blocker: plain},
		{name: "shadow_and_shadow", keyword: model.KeywordShadow, blocker: creature(model.Object{Keywords: model.NewKeywordSet(model.KeywordShadow)}), blocks: true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			restriction := mustRuleOfKeyword[model.CantBeBlocked](t, tt.keyword)
			if got := !restriction.By.Matches(board{}, tt.blocker); got != tt.blocks {
				t.Errorf("can block = %t, want %t", got, tt.blocks)
			}
		})
	}
}

// TestRule702_28b_ACreatureWithShadowCantBeBlockedWithoutItNorBlockWithoutIt checks the second half of 702.28b: one with shadow can't block one without it.
func TestRule702_28b_ACreatureWithShadowCantBeBlockedWithoutItNorBlockWithoutIt(t *testing.T) {
	t.Parallel()

	restriction := mustRuleOfKeyword[model.CantBlock](t, model.KeywordShadow)
	attacker := model.Object{Kind: model.ObjectKindPermanent, Types: model.NewTypeSet(model.CardTypeCreature)}
	if !restriction.Attackers.Matches(board{}, attacker) {
		t.Error("can block a creature without shadow, want it can't")
	}
	attacker.Keywords = model.NewKeywordSet(model.KeywordShadow)
	if restriction.Attackers.Matches(board{}, attacker) {
		t.Error("can't block a creature with shadow, want it can")
	}
}
