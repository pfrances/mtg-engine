package model_test

import (
	"fmt"
	"slices"
	"testing"

	"mtg-engine/model"
)

// TestRule702_105a_DethroneSeesThePlayerWithTheMostLife checks 702.105a: dethrone triggers as its creature attacks a player no other has more life than, a player who
// left the game not counted (800.4), and never on a planeswalker.
func TestRule702_105a_DethroneSeesThePlayerWithTheMostLife(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		players  []model.PlayerID
		life     map[model.PlayerID]int
		attacked model.Recipient
		want     int
	}{
		{name: "tied_for_most", players: []model.PlayerID{0, 1, 2}, life: map[model.PlayerID]int{0: 20, 1: 30, 2: 30}, attacked: model.RecipientPlayer(1), want: 1},
		{name: "less_than_another", players: []model.PlayerID{0, 1, 2}, life: map[model.PlayerID]int{0: 20, 1: 25, 2: 30}, attacked: model.RecipientPlayer(1)},
		{name: "less_than_one_who_left", players: []model.PlayerID{0, 1}, life: map[model.PlayerID]int{0: 20, 1: 25, 2: 30}, attacked: model.RecipientPlayer(1), want: 1},
		{name: "a_planeswalker", players: []model.PlayerID{0, 1}, life: map[model.PlayerID]int{0: 20, 1: 30}, attacked: model.RecipientObject(5)},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			view := board{players: tt.players, life: tt.life}
			attack := model.AttackerDeclared{Attacker: 1, Attacked: tt.attacked}
			if got := len(model.Dethrone().Triggers(view, model.Batch{Events: []model.Event{attack}})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// TestRule506_5_ExaltedTriggersForACreatureOfYoursAttackingAlone checks 702.83a and 506.5: a creature attacks alone if no other creature is declared as an attacker.
func TestRule506_5_ExaltedTriggersForACreatureOfYoursAttackingAlone(t *testing.T) {
	t.Parallel()

	creature := model.NewTypeSet(model.CardTypeCreature)
	view := board{objects: map[model.ObjectID]model.Object{
		2: {Types: creature, Controller: 0},
		3: {Types: creature, Controller: 0},
		4: {Types: creature, Controller: 1},
	}}
	for _, tt := range []struct {
		name      string
		attackers []model.ObjectID
		want      int
	}{
		{name: "alone", attackers: []model.ObjectID{2}, want: 1},
		{name: "with_another", attackers: []model.ObjectID{2, 3}},
		{name: "an_opponents_creature", attackers: []model.ObjectID{4}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var events []model.Event
			for _, id := range tt.attackers {
				events = append(events, model.AttackerDeclared{Attacker: id, Attacked: model.RecipientPlayer(1)})
			}
			if got := len(model.Exalted().Triggers(view, model.Batch{Events: events})); got != tt.want {
				t.Errorf("triggered %d times, want %d", got, tt.want)
			}
		})
	}
}

// pumpingCtx records the power and toughness the resolution adds to objects and the life it has players lose, blockers blocking its source.
type pumpingCtx struct {
	model.Ctx

	blockers []model.ObjectID
	actions  []string
}

func (*pumpingCtx) Source() model.ObjectID { return 1 }

func (c *pumpingCtx) Blockers(model.ObjectID) []model.ObjectID { return c.blockers }

func (c *pumpingCtx) Create(_ model.Duration, effect model.Continuous) {
	ids, _ := effect.Objects.(model.TheseObjects)
	for _, mod := range effect.Mods {
		if modify, ok := mod.(model.ModifyPT); ok {
			pt, _ := modify.PT.Fixed()
			c.actions = append(c.actions, fmt.Sprintf("%v gets %+d/%+d", []model.ObjectID(ids), pt.Power, pt.Toughness))
		}
	}
}

func (c *pumpingCtx) LoseLife(n int, players ...model.PlayerID) int {
	c.actions = append(c.actions, fmt.Sprintf("players %v lose %d", players, n))
	return n
}

// blockedBoard has two creatures, the source among them.
func blockedBoard() board {
	creature := model.Object{Types: model.NewTypeSet(model.CardTypeCreature)}
	return board{objects: map[model.ObjectID]model.Object{1: creature, 2: creature}}
}

// resolvedOnBlock is what the ability does as it resolves after the creature 2 blocks its source, the blockers blocking that source then.
func resolvedOnBlock(ability model.TriggeredAbility, blockers ...model.ObjectID) []string {
	block := model.BlockerDeclared{Blocker: 2, Attacker: 1, Attacked: model.RecipientPlayer(1), Defending: 1}
	ctx := &pumpingCtx{blockers: blockers}
	for _, triggering := range ability.Triggers(blockedBoard(), model.Batch{Events: []model.Event{block}}) {
		triggering.Effect().Resolve(ctx, []int{0}, nil, nil)
	}
	return ctx.actions
}

// TestRule702_45a_BushidoPumpsItsCreatureByN checks 702.45a.
func TestRule702_45a_BushidoPumpsItsCreatureByN(t *testing.T) {
	t.Parallel()

	if got, want := resolvedOnBlock(model.Bushido(2)), []string{"[1] gets +2/+2"}; !slices.Equal(got, want) {
		t.Errorf("actions = %q, want %q", got, want)
	}
}

// TestRule702_25a_FlankingShrinksTheBlocker checks 702.25a.
func TestRule702_25a_FlankingShrinksTheBlocker(t *testing.T) {
	t.Parallel()

	if got, want := resolvedOnBlock(model.Flanking()), []string{"[2] gets -1/-1"}; !slices.Equal(got, want) {
		t.Errorf("actions = %q, want %q", got, want)
	}
}

// TestRule702_23a_RampageCountsTheBlockersBeyondTheFirst checks 702.23a.
func TestRule702_23a_RampageCountsTheBlockersBeyondTheFirst(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name     string
		blockers []model.ObjectID
		want     []string
	}{
		{name: "three_blockers", blockers: []model.ObjectID{2, 3, 4}, want: []string{"[1] gets +4/+4"}},
		{name: "no_blocker_left", want: []string{"[1] gets +0/+0"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := resolvedOnBlock(model.Rampage(2), tt.blockers...); !slices.Equal(got, tt.want) {
				t.Errorf("actions = %q, want %q", got, tt.want)
			}
		})
	}
}

// TestRule702_130a_AfflictHasTheDefendingPlayerLoseTheLife checks 702.130a: the player who loses life is the defending one of the creature as it became blocked.
func TestRule702_130a_AfflictHasTheDefendingPlayerLoseTheLife(t *testing.T) {
	t.Parallel()

	view := board{}
	block := model.BlockerDeclared{Blocker: 2, Attacker: 1, Attacked: model.RecipientObject(5), Defending: 3}
	ctx := &pumpingCtx{}
	for _, triggering := range model.Afflict(2).Triggers(view, model.Batch{Events: []model.Event{block}}) {
		triggering.Effect().Resolve(ctx, []int{0}, nil, nil)
	}
	if want := []string{"players [3] lose 2"}; !slices.Equal(ctx.actions, want) {
		t.Errorf("actions = %q, want %q", ctx.actions, want)
	}
}
