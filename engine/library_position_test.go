package engine_test

import (
	"slices"
	"testing"

	"mtg-engine/engine"
	"mtg-engine/model"
)

// putCreatures is a test instant that puts all creatures into their owners' libraries at the position.
func putCreatures(at model.LibraryPosition) *model.OracleCard {
	return instant("Put Creatures", model.Do(func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: at}, ctx.Permanents(model.ObjectFilter{Types: model.NewTypeSet(model.CardTypeCreature)})...)
	}))
}

// movesFromTheBottom is a test enchantment that has the card of that name, or every card if it is empty, put at the position of a library instead of on its bottom.
func movesFromTheBottom(name string, to model.LibraryPosition) *model.OracleCard {
	return model.Permanent(model.CopiableValues{
		Name: "Moves From The Bottom", Types: model.NewTypeSet(model.CardTypeEnchantment),
		Abilities: []model.Ability{
			model.Static{Effect: model.Continuous{Replacements: []model.ScopedReplacement{{Effect: model.Replacement[model.ProposedZoneChange]{
				Text: "If a card would be put on the bottom of a library, put it elsewhere in it instead.",
				Applies: func(v model.View, m model.ProposedZoneChange) bool {
					return m.To == model.ZoneLibrary && m.Position == model.LibraryPositionBottom && (name == "" || v.Object(m.Object).Name == name)
				},
				Modify: func(_ model.Replacing, m model.ProposedZoneChange) model.ProposedZoneChange {
					m.Position = to
					return m
				},
			}}}}},
		},
	})
}

// TestRule401_4_AndRule401_7_CardsPutAtOnePositionAreInTheOrderTheirOwnerChooses checks 401.4: two cards put at one position of a library are arranged as their owner chooses,
// here Darksteel Myr above Grizzly Bears, and 401.7: put "Nth from the top" of a library with fewer than N cards, they go on the bottom, still in that order.
func TestRule401_4_AndRule401_7_CardsPutAtOnePositionAreInTheOrderTheirOwnerChooses(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		at      model.LibraryPosition
		ordered model.Action
		library []string
		want    []string // bottom first
	}{
		{name: "on_top", at: model.LibraryPositionTop, ordered: model.ActionPutOnTop, library: scryTop(), want: []string{"Plains", "Swamp", "Mountain", "Forest", "Grizzly Bears", "Darksteel Myr"}},
		{name: "on_the_bottom", at: model.LibraryPositionBottom, ordered: model.ActionPutOnBottom, library: scryTop(), want: []string{"Grizzly Bears", "Darksteel Myr", "Plains", "Swamp", "Mountain", "Forest"}},
		{name: "third_from_the_top", at: model.NthFromTop(3), ordered: model.ActionPutOnTop, library: scryTop(), want: []string{"Plains", "Swamp", "Grizzly Bears", "Darksteel Myr", "Mountain", "Forest"}},
		{name: "third_of_two_cards", at: model.NthFromTop(3), ordered: model.ActionPutOnTop, library: []string{"Mountain", "Forest"}, want: []string{"Grizzly Bears", "Darksteel Myr", "Mountain", "Forest"}},
		{name: "third_of_one_card", at: model.NthFromTop(3), ordered: model.ActionPutOnTop, library: []string{"Forest"}, want: []string{"Grizzly Bears", "Darksteel Myr", "Forest"}},
		{name: "second_of_an_empty_library", at: model.NthFromTop(2), ordered: model.ActionPutOnTop, want: []string{"Grizzly Bears", "Darksteel Myr"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, pickByAction{{tc.ordered, picking("Darksteel Myr", "Grizzly Bears")}}, tc.library,
				putCreatures(tc.at))
			engine.PutOntoBattlefield(g.Game, caster, "Grizzly Bears")
			engine.PutOntoBattlefield(g.Game, caster, "Darksteel Myr")

			g.cast(t, "Put Creatures")

			g.check(t, tc.want, nil)
			g.checkAsked(t, tc.ordered)
		})
	}
}

// TestRule401_7_AReplacedPositionBeyondTheLibraryIsItsBottom checks 614.1a, 401.7: a replacement changes where in a library a card goes, and a library with fewer than N cards
// has cards put "Nth from the top" of it on the bottom, in either case in the order their owner chose (401.4).
func TestRule401_7_AReplacedPositionBeyondTheLibraryIsItsBottom(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		only    string // the one card the replacement moves, both if empty
		to      model.LibraryPosition
		library []string
		want    []string // bottom first
	}{
		{name: "third_from_the_top", to: model.NthFromTop(3), library: scryTop(), want: []string{"Plains", "Swamp", "Grizzly Bears", "Darksteel Myr", "Mountain", "Forest"}},
		{name: "one_card", to: model.NthFromTop(3), library: []string{"Forest"}, want: []string{"Grizzly Bears", "Darksteel Myr", "Forest"}},
		{name: "one_of_them_on_top", only: "Grizzly Bears", to: model.LibraryPositionTop, library: scryTop(), want: []string{"Darksteel Myr", "Plains", "Swamp", "Mountain", "Forest", "Grizzly Bears"}},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			g := newLibraryGame(t, pickByAction{{model.ActionPutOnBottom, picking("Darksteel Myr", "Grizzly Bears")}}, tc.library, movesFromTheBottom(tc.only, tc.to), putCreatures(model.LibraryPositionBottom))
			engine.PutOntoBattlefield(g.Game, caster, "Moves From The Bottom")
			engine.PutOntoBattlefield(g.Game, caster, "Grizzly Bears")
			engine.PutOntoBattlefield(g.Game, caster, "Darksteel Myr")

			g.cast(t, "Put Creatures")

			g.check(t, tc.want, nil)
		})
	}
}

// TestRule401_4_CardsAlreadyInTheLibraryArePutAtThePosition checks 401.4 for cards taken from the library itself: the two on top, put third from the top,
// have two of the other cards above them, in the order their owner chose.
func TestRule401_4_CardsAlreadyInTheLibraryArePutAtThePosition(t *testing.T) {
	t.Parallel()

	bury := instant("Bury Them", model.Do(func(ctx model.Ctx) {
		ctx.PutIntoLibrary(model.LibraryPlacement{At: model.NthFromTop(3)}, ctx.LookAtTop(ctx.You(), 2)...)
	}))
	g := newLibraryGame(t, pickByAction{{model.ActionPutOnTop, picking("Forest", "Mountain")}}, []string{"Island", "Plains", "Swamp", "Mountain", "Forest"}, bury)

	g.cast(t, "Bury Them")

	g.check(t, []string{"Island", "Mountain", "Forest", "Plains", "Swamp"}, nil)
}

// TestRule401_4_EachOwnersLibraryIsArrangedOnItsOwn checks 401.4, 400.3: cards of two players put second from the top in one event each go under the top card of their owner's library.
func TestRule401_4_EachOwnersLibraryIsArrangedOnItsOwn(t *testing.T) {
	t.Parallel()

	g := newLibraryGame(t, nil, scryTop(), putCreatures(model.NthFromTop(2)))
	engine.PutOntoBattlefield(g.Game, 0, "Grizzly Bears")
	engine.PutOntoBattlefield(g.Game, caster, "Darksteel Myr")

	g.cast(t, "Put Creatures")

	if got, want := names(g.Game, g.Library(0)), []string{"Mountain", "Mountain", "Grizzly Bears", "Mountain"}; !slices.Equal(got, want) {
		t.Errorf("player 0's library, bottom first = %q, want %q", got, want)
	}
	if got, want := names(g.Game, g.Library(caster)), []string{"Plains", "Swamp", "Mountain", "Darksteel Myr", "Forest"}; !slices.Equal(got, want) {
		t.Errorf("player 1's library, bottom first = %q, want %q", got, want)
	}
}

// TestRule405_1_AnAbilityIsNotPutIntoALibrary checks 405.1: an ability on the stack has no card, so nothing puts it into a library.
func TestRule405_1_AnAbilityIsNotPutIntoALibrary(t *testing.T) {
	t.Parallel()

	var moved []model.LeftZone
	shelve := instant("Shelve", model.On(model.TargetAbility(model.ObjectFilter{}), func(ctx model.Ctx, ids []model.ObjectID) {
		moved = ctx.PutIntoLibrary(model.LibraryPlacement{At: model.LibraryPositionBottom}, ids...)
	}))
	g := mustNewMainPhaseWith(t, nil, shelve)
	bears := model.TargetObject(engine.PutOntoBattlefield(g, 0, "Grizzly Bears"))
	if err := g.ActivateAbility(0, engine.PutOntoBattlefield(g, 0, "Lightning Greaves"), 1, engine.CastChoices{Targets: oneEach(bears)}); err != nil {
		t.Fatalf("ActivateAbility() returned unexpected error: %v", err)
	}
	ability := g.Stack()[0]
	mustCastWith(t, g, 0, "Shelve", engine.CastChoices{Targets: oneEach(model.TargetObject(ability))})
	library := g.Library(0)

	mustPass(t, g, 0)
	mustPass(t, g, 1)

	if got := g.Library(0); !slices.Equal(got, library) || len(moved) != 0 {
		t.Errorf("Library(0) = %v and PutIntoLibrary() = %+v, want %v and nothing moved", got, moved, library)
	}
	if got := g.Stack(); !slices.Equal(got, []model.ObjectID{ability}) {
		t.Errorf("Stack() = %v, want the ability %d alone", got, ability)
	}
}
