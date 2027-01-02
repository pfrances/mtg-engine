package engine_test

// Playing a card (701.18b): casting it as a spell or playing it as a land, which an ability may watch by the zone it was played from.

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule701_18b_ACardIsPlayedByCastingItOrByPlayingItAsALand checks 701.18b: "whenever you play a card from exile" triggers on a spell cast from there and on a
// land played from there.
func TestRule701_18b_ACardIsPlayedByCastingItOrByPlayingItAsALand(t *testing.T) {
	t.Parallel()

	for _, top := range []string{"Hill Giant", "Mountain"} {
		t.Run(top, func(t *testing.T) {
			t.Parallel()

			g, card := mustStartHidden(t, top, model.Ctx.Look, playedFromExileWatcher())
			actions := g.Actions(0)
			play := slices.IndexFunc(actions, func(a engine.Action) bool { return a.Object == card })
			if play < 0 {
				t.Fatalf("Actions(0) offers no way to play the exiled %s", top)
			}

			if err := g.Perform(0, actions[play]); err != nil {
				t.Fatalf("Perform(play the exiled %s) returned unexpected error: %v", top, err)
			}
			passAll(g)

			if p := mustPlayer(t, g, 0); p.Life != 21 {
				t.Errorf("Life of player 0 = %d, want 21: they played a card from exile", p.Life)
			}
		})
	}
}

// TestRule707_12_CastingACopyOfACardPlaysNoCard checks 707.12 and 701.18b: the copy of Grizzly Bears that Shiko has player 0 cast from exile is no card, so casting
// it isn't playing a card from there.
func TestRule707_12_CastingACopyOfACardPlaysNoCard(t *testing.T) {
	t.Parallel()

	battlefield := []engine.Permanent{{Card: "Test Watcher"}}
	for _, land := range []string{"Island", "Island", "Island", "Mountain", "Plains"} {
		battlefield = append(battlefield, engine.Permanent{Card: land})
	}
	g := mustStartAt(t, engine.Config{Catalog: mustCatalog(t, playedFromExileWatcher())}, engine.Start{
		Turn: 3, Step: model.StepPrecombatMain, Battlefield: battlefield,
		Players: []engine.PlayerStart{{Life: 20, Hand: []string{shiko}, Graveyard: []string{bears}}, {Life: 20}},
	})

	mustCast(t, g, 0, shiko)
	passAll(g) // Shiko resolves, and its trigger is put on the stack
	passAll(g) // the trigger resolves, casting the copy
	passAll(g)

	if p := mustPlayer(t, g, 0); p.Life != 20 {
		t.Errorf("Life of player 0 = %d, want 20: a copy of a card was cast, no card played", p.Life)
	}
}

// playedFromExileWatcher returns an artifact that has its controller gain 1 life whenever they play a card from exile.
func playedFromExileWatcher() *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Test Watcher", Types: model.NewTypeSet(model.CardTypeArtifact),
		Abilities: []model.Ability{
			model.Whenever(model.Plays(model.You(), model.ZoneExile), model.Do(func(ctx model.Ctx) { ctx.GainLife(1, ctx.You()) })),
		},
	})
}
