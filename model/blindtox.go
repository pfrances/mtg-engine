package model

import (
	"errors"
	"iter"
	"slices"
)

// errReadsX is a rule about casting whose filter, or the mana values it names, reads X.
var errReadsX = errors.New("it reads X, which isn't chosen when it applies: it says the mana values it covers instead") // 601.3a

// blindToX returns [errReadsX] if f says of some sample casting other things for other values of X: a rule about casting applies before X is chosen,
// and says the mana values it covers with a [ManaValues], which the engine solves for X (601.3a). It may read whether the spell has X in its mana cost.
// The values are 0 and 1, for a parity, and two past any threshold a card prints or counts to, 1<<30 and the next (an XX spell's mana value is then
// still an int). costs are the names of the alternative costs the card that has f has, which f may name besides warp and without paying its mana cost.
// A nil f reads nothing.
func blindToX[T comparable, F ~func(View, Casting) T](f F, costs []string) error {
	if f == nil {
		return nil
	}
	for v, c := range sampleCastings(costs) {
		want := f(v, c)
		for _, x := range []int{1, 1 << 30, 1<<30 + 1} {
			c.Spell.X = x
			if f(v, c) != want {
				return errReadsX
			}
		}
	}
	return nil
}

// sampleCastings returns castings of spells with X in their mana cost, X being 0, each with the view it is seen from, enough that a filter's other clauses
// let it read X for some. The whole product of what a filter may read would be too many to try for each card of a catalog, so it is a covering design:
//
//   - each situation: by each of two players, on either's turn, from each zone a spell is cast from, at a time a sorcery can be cast or not,
//     in a game where nothing has happened and in one that holds one of everything ([sampleView]);
//   - of each base spell, {X}{1} of each card type, cast for its mana cost, warp, without paying its mana cost, or each of costs;
//   - and of each base spell cast for its mana cost and varied in one way at a time: {X}{X}{1}, {X}{G}, {X}{W}{U}, legendary, an Adventure.
//
// That is 2×2×5×3×2 situations of 8×(3+len(costs)+5) spells: 7680 castings for a card without alternative costs of its own,
// which keeps a catalog's checks to a few milliseconds.
func sampleCastings(costs []string) iter.Seq2[View, Casting] {
	costs = append([]string{"", WarpCost, WithoutPayingManaCost}, costs...)
	slices.Sort(costs)
	costs = slices.Compact(costs)
	type spell struct {
		Object

		cost string
	}
	var spells []spell
	for _, t := range []CardType{
		CardTypeArtifact, CardTypeBattle, CardTypeCreature, CardTypeEnchantment, CardTypeInstant, CardTypeLand, CardTypePlaneswalker, CardTypeSorcery,
	} {
		base := Object{Kind: ObjectKindSpell, Zone: ZoneStack}
		base.Name, base.Types, base.ManaCost = "Sample Spell", NewTypeSet(t), ManaCost{Generic: 1, X: 1}
		for _, cost := range costs {
			spells = append(spells, spell{base, cost})
		}
		xx, green, whiteBlue, legendary, adventure := base, base, base, base, base
		xx.ManaCost.X = 2
		green.ManaCost = ManaCost{Symbols: Mana{ColorGreen: 1}, X: 1}
		whiteBlue.ManaCost = ManaCost{Symbols: Mana{ColorWhite: 1, ColorBlue: 1}, X: 1}
		legendary.Supertypes = NewSupertypeSet(SupertypeLegendary)
		adventure.Subtypes = ListOf("Adventure")
		for _, o := range []Object{xx, green, whiteBlue, legendary, adventure} {
			spells = append(spells, spell{o, ""})
		}
	}
	return func(yield func(View, Casting) bool) {
		for _, v := range []sampleView{{}, {held: true}} {
			for _, from := range []Zone{ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile, ZoneCommand} {
				for _, step := range []Step{StepUpkeep, StepPrecombatMain, StepEnd} {
					for p := range PlayerID(2) {
						for active := range PlayerID(2) {
							sorcery := step.IsMain() && p == active
							for _, s := range spells {
								s.Owner, s.Controller = p, p
								if !yield(v, Casting{Player: p, Spell: s.Object, From: from, Cost: s.cost, Active: active, Step: step, SorceryTiming: sorcery}) {
									return
								}
							}
						}
					}
				}
			}
		}
	}
}

// sampleView is a two-player game seen by player 0 (player 1 is their opponent). In the one not held, nothing has happened: no permanents,
// no cards in hand, no spells cast. In the one held, whatever is asked for is there once: one permanent of each filter, one card in each hand,
// one spell cast by each player; so that a filter that compares a spell's mana value with what the game holds reads X for some spell.
type sampleView struct{ held bool }

func (sampleView) You() PlayerID          { return 0 }
func (sampleView) Source() ObjectID       { return 0 }
func (sampleView) Object(ObjectID) Object { return Object{} }
func (sampleView) Opponents() []PlayerID  { return []PlayerID{1} }
func (sampleView) Players() []PlayerID    { return []PlayerID{0, 1} }
func (sampleView) Life(PlayerID) int      { return 40 }
func (v sampleView) Permanents(ObjectFilter) []ObjectID {
	if v.held {
		return []ObjectID{1}
	}
	return nil
}

func (v sampleView) Hand(PlayerID, ObjectFilter) []ObjectID {
	if v.held {
		return []ObjectID{2}
	}
	return nil
}
func (v sampleView) Graveyard(PlayerID, ObjectFilter) []ObjectID { return v.Hand(0, ObjectFilter{}) }
func (v sampleView) CanBeAttached(ObjectID, ObjectID) bool       { return v.held }
func (sampleView) PoisonCounters(PlayerID) int                   { return 0 }
func (sampleView) X() int                                        { return 0 }
func (v sampleView) SpellsCast(PlayerID) int {
	if v.held {
		return 1
	}
	return 0
}
func (sampleView) Paid() []ObjectID { return nil }
