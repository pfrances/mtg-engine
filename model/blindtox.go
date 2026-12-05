package model

import "errors"

// errReadsX is a rule about casting whose filter, or the mana values it names, reads X.
var errReadsX = errors.New("it reads X, which isn't chosen when it applies: it says the mana values it covers instead") // 601.3a

// blindToX returns [errReadsX] if f says of some sample casting other things for other values of X: a rule about casting applies before X is chosen,
// and says the mana values it covers with a [ManaValues], which the engine solves for X (601.3a). It may read whether the spell has X in its mana cost.
// The values are 0 and 1, for a parity, and two past any threshold a card prints or counts to, 1<<30 and the next (an XX spell's mana value is then
// still an int). A nil f reads nothing.
func blindToX[T comparable, F ~func(View, Casting) T](f F) error {
	if f == nil {
		return nil
	}
	for _, c := range sampleCastings() {
		want := f(sampleView{}, c)
		for _, x := range []int{1, 1 << 30, 1<<30 + 1} {
			c.Spell.X = x
			if f(sampleView{}, c) != want {
				return errReadsX
			}
		}
	}
	return nil
}

// sampleCastings returns castings of spells with X in their mana cost, X being 0, by each of two players, either's turn, from each zone a spell is cast from,
// at a time a sorcery can be cast or not, of a creature, an instant and a noncreature permanent, with one X or two: enough that a filter's other clauses
// let it read X for some.
func sampleCastings() []Casting {
	var cs []Casting
	for _, types := range []TypeSet{NewTypeSet(CardTypeCreature), NewTypeSet(CardTypeInstant), NewTypeSet(CardTypeArtifact)} {
		for _, xs := range []int{1, 2} {
			for _, from := range []Zone{ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile, ZoneCommand} {
				for _, step := range []Step{StepUpkeep, StepPrecombatMain, StepEnd} {
					for p := range PlayerID(2) {
						for active := range PlayerID(2) {
							spell := Object{Kind: ObjectKindSpell, Zone: ZoneStack, Owner: p, Controller: p}
							spell.Name, spell.Types, spell.ManaCost = "Sample Spell", types, ManaCost{Generic: 1, X: xs}
							sorcery := step.IsMain() && p == active
							cs = append(cs, Casting{Player: p, Spell: spell, From: from, Active: active, Step: step, SorceryTiming: sorcery})
						}
					}
				}
			}
		}
	}
	return cs
}

// sampleView is a two-player game seen by player 0 (player 1 is their opponent), in which nothing has happened: no permanents, no cards in hand, no spells cast.
type sampleView struct{}

func (sampleView) You() PlayerID                          { return 0 }
func (sampleView) Source() ObjectID                       { return 0 }
func (sampleView) Object(ObjectID) Object                 { return Object{} }
func (sampleView) Opponents() []PlayerID                  { return []PlayerID{1} }
func (sampleView) Players() []PlayerID                    { return []PlayerID{0, 1} }
func (sampleView) Life(PlayerID) int                      { return 40 }
func (sampleView) Permanents(ObjectFilter) []ObjectID     { return nil }
func (sampleView) Hand(PlayerID, ObjectFilter) []ObjectID { return nil }
func (sampleView) PoisonCounters(PlayerID) int            { return 0 }
func (sampleView) X() int                                 { return 0 }
func (sampleView) SpellsCast(PlayerID) int                { return 0 }
func (sampleView) Paid() []ObjectID                       { return nil }
