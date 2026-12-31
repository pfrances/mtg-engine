package engine_test

// A card moved within its own library changes no zone, so it stays the object it is (400.7).

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// TestRule400_7_ACardOptPutsOnTheBottomOfItsLibraryIsTheSameObject checks 400.7, 701.22a: the card Opt scries to the bottom of the library is the object it was,
// and nothing sees a card leave a library for a library.
func TestRule400_7_ACardOptPutsOnTheBottomOfItsLibraryIsTheSameObject(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, pickByAction{{model.ActionScry, picking("Forest")}}, scryTop(), libraryWatcher())
	engine.PutOntoBattlefield(g.Game, caster, "Library Watcher")
	top := g.Library(caster)[3]

	g.cast(t, "Opt", model.ColorBlue)

	g.check(t, []string{"Forest", "Plains", "Swamp"}, []string{"Mountain"})
	if got := g.Library(caster)[0]; got != top {
		t.Errorf("the bottom card is object %d, want %d, the one Opt scried", got, top)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want it empty: no card left its library for a library", got)
	}
}

// libraryWatcher is a test creature with an ability that triggers on a card leaving a library for a library.
func libraryWatcher() *model.OracleCard {
	return testCreature("Library Watcher", model.Whenever(model.Each(func(_ model.View, e model.LeftZone) bool {
		return e.From == model.ZoneLibrary && e.To == model.ZoneLibrary
	}), model.Do(func(model.Ctx) {})))
}

// TestRule401_4_CardsPutOnTopFromDeeperInTheirLibraryArePutThereTogether checks 401.4, 401.7: two cards from the bottom of a library put at one position of it
// end up there together, in the order their owner chooses, and are the objects they were (400.7).
func TestRule401_4_CardsPutOnTopFromDeeperInTheirLibraryArePutThereTogether(t *testing.T) {
	t.Parallel()

	for name, tc := range map[string]struct {
		at   model.LibraryPosition
		want []string // bottom first
	}{
		"on_top":              {at: model.LibraryPositionTop, want: []string{"Mountain", "Forest", "Swamp", "Plains"}},
		"second_from_the_top": {at: model.NthFromTop(2), want: []string{"Mountain", "Swamp", "Plains", "Forest"}},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			var lifted []model.ObjectID
			var got []model.LeftZone
			lift := instant("Lift The Bottom Two", model.Do(func(ctx model.Ctx) {
				library := ctx.UnseenTopCards(ctx.You(), 4)
				lifted = []model.ObjectID{library[3], library[2]}
				got = ctx.PutIntoLibrary(model.LibraryPlacement{At: tc.at}, lifted...)
			}))
			g := newLibraryGame(t, pickByAction{{model.ActionPutOnTop, picking("Plains", "Swamp")}}, scryTop(), lift)
			before := g.Library(caster)

			g.cast(t, "Lift The Bottom Two")

			g.check(t, tc.want, nil)
			stayed := make([]model.LeftZone, len(lifted))
			for i, id := range lifted {
				stayed[i] = model.LeftZone{Object: id, Became: id, From: model.ZoneLibrary, To: model.ZoneLibrary}
			}
			if !slices.Equal(got, stayed) {
				t.Errorf("PutIntoLibrary() = %+v, want %+v", got, stayed)
			}
			after := g.Library(caster)
			slices.Sort(before)
			slices.Sort(after)
			if !slices.Equal(after, before) {
				t.Errorf("Library(1) holds the objects %v, want %v still", after, before)
			}
		})
	}
}

// TestRule400_7_AMilledCardAReplacementKeepsInItsLibraryIsTheSameObject checks 400.7, 614.6: a card that would be put into a graveyard from a library,
// put on the bottom of that library instead, never leaves it.
func TestRule400_7_AMilledCardAReplacementKeepsInItsLibraryIsTheSameObject(t *testing.T) {
	t.Parallel()

	keeper := model.Permanent(model.CopiableValues{
		Name: "Library Keeper", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a card would be put into a graveyard from a library, put it on the bottom of that library instead.",
				Applies: func(_ model.View, m model.ProposedZoneChange) bool {
					return m.From == model.ZoneLibrary && m.To == model.ZoneGraveyard
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.To, m.Position = model.ZoneLibrary, model.LibraryPositionBottom
					return m
				},
			}}}}},
		},
	})
	mill := instant("Mill One", model.Do(func(ctx model.Ctx) { ctx.Mill(1, ctx.You()) }))
	g := newLibraryGame(t, nil, scryTop(), keeper, mill, libraryWatcher())
	engine.PutOntoBattlefield(g.Game, caster, "Library Keeper")
	engine.PutOntoBattlefield(g.Game, caster, "Library Watcher")
	top := g.Library(caster)[3]

	g.cast(t, "Mill One")

	g.check(t, []string{"Forest", "Plains", "Swamp", "Mountain"}, nil)
	if got := g.Library(caster)[0]; got != top {
		t.Errorf("the bottom card is object %d, want %d, the one that would have been milled", got, top)
	}
	if got := g.Stack(); len(got) != 0 {
		t.Errorf("Stack() = %v, want it empty: no card left its library for a library", got)
	}
}

// TestRule400_8_AnExiledCardExiledAgainIsANewObject checks 400.8: unlike a card moved within its library, one in exile that is exiled becomes a new object.
func TestRule400_8_AnExiledCardExiledAgainIsANewObject(t *testing.T) {
	t.Parallel()

	var once, twice []model.ObjectID
	banish := instant("Banish Twice", model.Do(func(ctx model.Ctx) {
		once = model.Became(ctx.Exile(ctx.UnseenTopCards(ctx.You(), 1)...))
		twice = model.Became(ctx.Exile(once...))
	}))
	g := newLibraryGame(t, pickByAction{}, scryTop(), banish)

	g.cast(t, "Banish Twice")

	if len(once) != 1 || len(twice) != 1 || once[0] == twice[0] {
		t.Errorf("exiled as %v, then as %v, want another object", once, twice)
	}
}

// TestRule401_6_ACardPutBackOnTopIsANewObjectOnceItStoppedBeingRevealed checks 401.6, 701.20d: the top card Garruk's Horde has its controller play with revealed,
// put on the bottom and later back on top, stopped being revealed in between, so that it is a new object as it is revealed again.
func TestRule401_6_ACardPutBackOnTopIsANewObjectOnceItStoppedBeingRevealed(t *testing.T) {
	t.Parallel()

	var moved model.ObjectID
	g := startRevealing(t, []string{"Garruk's Horde"}, func(ctx model.Ctx) {
		moved = ctx.UnseenTopCards(ctx.You(), 1)[0]
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, moved)
	}, func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionTop}, moved)
	})

	castKnowing(t, g, 0)
	castKnowing(t, g, 1)

	wantNewTopCard(t, g, moved, "Grizzly Bears")
}
