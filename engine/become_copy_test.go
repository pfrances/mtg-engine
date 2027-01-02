package engine_test

// A permanent that becomes a copy of another while it stays on the battlefield (707.4).

import (
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule707_4_ItBecomesACopyWithoutEnteringOrLeaving checks 707.4, 613.2a: the Bears become a copy and stay the same permanent: the copy's enters trigger doesn't
// trigger, and what applied to them still does.
func TestRule707_4_ItBecomesACopyWithoutEnteringOrLeaving(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	permanent := engine.PutOntoBattlefield(g, 0, bearsName)
	of := engine.PutCardOntoBattlefield(g, 0, lifeOnEntering())
	engine.PutOntoBattlefield(g, 0, "Glorious Anthem")
	engine.PutCounters(g, permanent, model.CounterKindPlusOnePlusOne, 1)
	mustResolveStack(t, g)
	before, life := len(g.Permanents(0)), g.Life(0)

	engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, of)

	if got := g.Name(permanent); got != "Greeter" {
		t.Errorf("Name = %q, want Greeter", got)
	}
	if got, want := g.Toughness(permanent), 5; got != want {
		t.Errorf("Toughness = %d, want %d: the copy's 3, the Anthem and the counter", got, want)
	}
	mustResolveStack(t, g)
	if got := len(g.Permanents(0)); got != before || g.Life(0) != life {
		t.Errorf("len(Permanents(0)) = %d and Life(0) = %d, want %d and %d: nothing entered", got, g.Life(0), before, life)
	}
}

// lifeOnEntering is a 3/3 Elemental whose controller gains 5 life as it enters, and flies.
func lifeOnEntering() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Greeter", Types: model.NewTypeSet(model.CardTypeCreature), Subtypes: model.ListOf("Elemental"), Power: 3, Toughness: 3,
		Keywords:  model.NewKeywordSet(model.KeywordFlying),
		Abilities: []model.Ability{model.Whenever(model.Enters(model.This()), model.Do(func(ctx model.Ctx) { ctx.GainLife(5, ctx.You()) }))},
	})
}

// TestRule707_4_TheLatestCopyEffectWins checks 613.2a, 613.7b: a permanent that was a copy, then becomes Glorious Anthem, has its name and its static ability, whether
// it entered as the first copy or became it.
func TestRule707_4_TheLatestCopyEffectWins(t *testing.T) {
	t.Parallel()

	for _, tt := range []struct {
		name string
		copy func(g *engine.Game, bears model.ObjectID) model.ObjectID // a permanent that is a copy of the Bears
	}{
		{"ItBecameTheFirst", func(g *engine.Game, bears model.ObjectID) model.ObjectID {
			id := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
			engine.BecomeCopy(g, model.UntilEndOfTurn, id, bears)
			return id
		}},
		{"ItEnteredAsTheFirst", func(g *engine.Game, _ model.ObjectID) model.ObjectID {
			mustCastFree(t, g, creatureMimic()) // DefaultChooser takes the first creature, the Bears
			permanents := g.Permanents(0)
			return permanents[len(permanents)-1]
		}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
			bears := engine.PutOntoBattlefield(g, 0, bearsName)
			permanent := tt.copy(g, bears)
			anthem := engine.PutOntoBattlefield(g, 0, "Glorious Anthem")

			engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, anthem)
			engine.ExilePermanent(g, anthem)

			if got := g.Name(permanent); got != "Glorious Anthem" {
				t.Errorf("Name = %q, want Glorious Anthem", got)
			}
			if got := g.Toughness(bears); got != 3 {
				t.Errorf("Toughness of the Bears = %d, want 3: the last copy's anthem applies", got)
			}
		})
	}
}

// TestRule613_2a_TheCopyItEnteredWithStaysUnderALaterOneOnceItAttaches checks 613.2a, 613.7e: a permanent that entered as a copy of the Bears and became a copy of
// Lightning Greaves stays one as it becomes attached to a creature and takes a new timestamp.
func TestRule613_2a_TheCopyItEnteredWithStaysUnderALaterOneOnceItAttaches(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	bears := engine.PutOntoBattlefield(g, 0, bearsName)
	mustCastFree(t, g, creatureMimic()) // DefaultChooser takes the first creature, the Bears
	permanents := g.Permanents(0)
	permanent := permanents[len(permanents)-1]
	engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, engine.PutOntoBattlefield(g, 0, "Lightning Greaves"))

	mustEquip(t, g, permanent, bears)

	if got := g.Name(permanent); got != "Lightning Greaves" {
		t.Errorf("Name = %q, want Lightning Greaves", got)
	}
}

// creatureMimic is a 1/1 creature that may enter as a copy of a creature on the battlefield.
func creatureMimic() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Mimic", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.MayEnterAsCopy("You may have Mimic enter as a copy of a creature on the battlefield.",
			model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)}, nil)},
	})
}

// TestRule613_7a_AStaticAbilityACopyEffectGivesHasItsTimestamp checks 613.7a, 702.26d: Control Magic gives the Bears to player 0, a later effect gives them to player 2,
// and Control Magic, becoming a copy of itself, has the later ability again: player 0 controls them, and still does while they are phased out.
func TestRule613_7a_AStaticAbilityACopyEffectGivesHasItsTimestamp(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhase(t)
	bears := engine.PutOntoBattlefield(g, 1, bearsName)
	controlMagic := engine.PutOntoBattlefield(g, 0, "Control Magic")
	mustAttach(t, g, controlMagic, bears)
	engine.Create(g, bears, 2, model.UntilEndOfGame, model.Continuous{Objects: model.TheseObjects{bears}, Mods: []model.Mod{model.GainControl{}}})

	engine.BecomeCopy(g, model.UntilEndOfTurn, controlMagic, controlMagic)

	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Errorf("Controller = %d, want 0: the ability of the copy is the latest", o.Controller)
	}
	mustPhaseOut(t, g, bears)
	if o := mustObject(t, g, bears); o.Controller != 0 {
		t.Errorf("Controller of the phased-out Bears = %d, want 0", o.Controller)
	}
}

// TestRule707_4_OnlyAPermanentBecomesACopy checks 707.4: a card in a graveyard doesn't become a copy.
func TestRule707_4_OnlyAPermanentBecomesACopy(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	engine.PutInGraveyard(g, 0, bearsName)
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	card := g.Graveyard(0)[0]

	engine.BecomeCopy(g, model.UntilEndOfTurn, card, giant)

	if got := g.Name(card); got != bearsName {
		t.Errorf("Name = %q, want %q", got, bearsName)
	}
}

// TestRule707_4_ItCopiesWhatACopyEffectGaveTheOther checks 707.3, 613.2c: the values copied are those the other permanent has once copy effects have applied to it.
func TestRule707_4_ItCopiesWhatACopyEffectGaveTheOther(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	permanent := engine.PutOntoBattlefield(g, 0, bearsName)
	other := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
	giant := engine.PutOntoBattlefield(g, 0, "Hill Giant")

	engine.BecomeCopy(g, model.UntilEndOfTurn, other, giant)
	engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, other)

	if got := g.Name(permanent); got != "Hill Giant" {
		t.Errorf("Name = %q, want Hill Giant", got)
	}
}

// TestRule707_4_TheCopiedStaticAbilityApplies checks 613.1, 604.2: the static ability of the copy applies once nothing else has it on the battlefield: an anthem, which
// reaches other objects, and one that modifies its own permanent.
func TestRule707_4_TheCopiedStaticAbilityApplies(t *testing.T) {
	t.Parallel()

	selfPumped := model.Permanent(model.CopiableValues{
		Name: "Self Pumped", Types: model.NewTypeSet(model.CardTypeCreature), Power: 1, Toughness: 1,
		Abilities: []model.Ability{model.Static{Effect: model.Continuous{Objects: model.Matching{Filter: model.ObjectFilter{This: true}},
			Mods: []model.Mod{model.ModifyPT{PT: model.Fixed(model.PT{Power: 3, Toughness: 3})}}}}},
	})
	for _, tt := range []struct {
		name          string
		put           func(g *engine.Game) model.ObjectID
		bears, copied int // the toughness of the Bears and of the copy once the permanent is a copy and the original is gone
	}{
		{"AnAnthem", func(g *engine.Game) model.ObjectID { return engine.PutOntoBattlefield(g, 0, "Glorious Anthem") }, 3, 0},
		{"ItsOwn", func(g *engine.Game) model.ObjectID { return engine.PutCardOntoBattlefield(g, 0, selfPumped) }, 2, 4},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
			permanent := engine.PutOntoBattlefield(g, 0, "Typhoid Rats")
			bears := engine.PutOntoBattlefield(g, 0, bearsName)
			of := tt.put(g)

			engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, of)
			engine.ExilePermanent(g, of)

			if got := g.Toughness(bears); got != tt.bears {
				t.Errorf("Toughness of the Bears = %d, want %d", got, tt.bears)
			}
			if got := g.Toughness(permanent); got != tt.copied {
				t.Errorf("Toughness of the copy = %d, want %d", got, tt.copied)
			}
		})
	}
}

// TestRule707_4_TheCopiedTriggeredAbilityTriggers checks 707.4, 603.2: a permanent that became a copy of Zulaport Cutthroat triggers as a creature dies, once the
// Cutthroat itself is gone.
func TestRule707_4_TheCopiedTriggeredAbilityTriggers(t *testing.T) {
	t.Parallel()

	g := mustNewGameInMainPhaseWith(t, engine.DefaultChooser{})
	permanent := engine.PutOntoBattlefield(g, 0, "Hill Giant")
	of := engine.PutOntoBattlefield(g, 0, "Zulaport Cutthroat")
	bears := engine.PutOntoBattlefield(g, 0, bearsName)

	engine.BecomeCopy(g, model.UntilEndOfTurn, permanent, of)
	engine.ExilePermanent(g, of)
	before := g.Life(1)
	engine.MarkDamage(g, bears, 2)
	engine.PerformStateBasedActions(g)
	passAll(t, g) // the ability goes on the stack as a player would receive priority
	mustResolveStack(t, g)

	if got := before - g.Life(1); got != 1 {
		t.Errorf("player 1 lost %d life, want 1", got)
	}
}
