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
// still an int). A nil f reads nothing.
func blindToX[T comparable, F ~func(View, Casting) T](f F) error {
	if f == nil {
		return nil
	}
	for v, c := range sampleCastings() {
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

// sampleTypes returns the type lines of the spells cast for the alternative cost (601.3a): every card type, but for bestow, which makes the spell an Aura (702.103b).
func (k AlternativeCostKind) sampleTypes() []TypeLine {
	switch k {
	case AlternativeCostKindBestow:
		return []TypeLine{bestowedTypeLine()}
	case AlternativeCostKindFlashback:
		return spellTypeLines("") // 702.34a
	case AlternativeCostKindWarp, AlternativeCostKindDisturb, AlternativeCostKindMayhem, AlternativeCostKindMadness, AlternativeCostKindImpending, AlternativeCostKindWithoutPayingManaCost,
		AlternativeCostKindFromAnotherEffect, AlternativeCostKindRatherThanPayingManaCost, AlternativeCostKindMorph:
	}
	return cardTypeLines()
}

// sampleForm returns the form of the spells cast for the alternative cost (601.3a): a disturbed spell is always a back face (702.146a, 712.8a), and the others are cast as the normal one.
func (k AlternativeCostKind) sampleForm() Form {
	if k == AlternativeCostKindDisturb {
		return FormBackFace
	}
	return FormNormal
}

// sampleTypes returns the type lines of the spells cast in the form (601.3a): an instant and a sorcery, with the subtype the form needs, if it is a spell's ([Form.spellForm]),
// and a spell cast prototyped or as a back face may be of any card type.
func (f Form) sampleTypes() []TypeLine {
	if spell, subtype := f.spellForm(); spell {
		return spellTypeLines(subtype)
	}
	return cardTypeLines()
}

// cardTypeLines returns the type lines of a spell of each card type.
func cardTypeLines() []TypeLine {
	var lines []TypeLine
	for _, t := range []CardType{
		CardTypeArtifact, CardTypeBattle, CardTypeCreature, CardTypeEnchantment, CardTypeInstant, CardTypeLand, CardTypePlaneswalker, CardTypeSorcery,
	} {
		lines = append(lines, TypeLine{Types: NewTypeSet(t)})
	}
	return lines
}

// spellTypeLines returns the type lines of an instant and of a sorcery with the subtype, if there is one.
func spellTypeLines(subtype string) []TypeLine {
	var subtypes List[string]
	if subtype != "" {
		subtypes = ListOf(subtype)
	}
	return []TypeLine{
		{Types: NewTypeSet(CardTypeInstant), Subtypes: subtypes},
		{Types: NewTypeSet(CardTypeSorcery), Subtypes: subtypes},
	}
}

// sampleCastings returns castings of spells with X in their mana cost, X being 0, each with the view it is seen from, enough that a filter's other clauses
// let it read X for some. The whole product of what a filter may read would be too many to try for each card of a catalog, so it is a covering design,
// one variation at a time, which doesn't cover a filter that reads X only for a spell with two of them:
//
//   - each situation: by each of two players, on either's turn, from each zone a spell is cast from, at a time a sorcery can be cast or not,
//     in a game where nothing has happened and in one that holds one of everything ([sampleView]);
//   - of each base spell, {X}{1} of each card type, cast for its mana cost, and for each alternative cost, which it is sampled for only as the types the rules give it:
//     a bestowed spell is an Aura enchantment, once, a flashed back one an instant or a sorcery ([AlternativeCostKind.sampleTypes]), and a disturbed one is a back face ([AlternativeCostKind.sampleForm]);
//   - of each base spell, cast in each form but the normal one, which it is sampled for only as the types the rules give it ([Form.sampleTypes]);
//   - and of each base spell cast for its mana cost and varied in one way at a time: {X}{X}{1}, {X}{G}, {X}{W}{U}, legendary.
//
// That is 2×2×5×3×2 situations of 8×(1+4+6)+1+2+8+16 spells: 13800 castings, which keeps a catalog's checks to a few milliseconds.
func sampleCastings() iter.Seq2[View, Casting] {
	type spell struct {
		Object

		cost AlternativeCostKind
	}
	var spells []spell
	sample := func(line TypeLine) Object {
		o := Object{Kind: ObjectKindSpell, Zone: ZoneStack}
		o.Name, o.Types, o.Subtypes, o.ManaCost = "Sample Spell", line.Types, line.Subtypes, ManaCost{Generic: 1, X: 1}
		return o
	}
	for _, line := range cardTypeLines() {
		base := sample(line)
		spells = append(spells, spell{Object: base})
		xx, green, whiteBlue, legendary := base, base, base, base
		xx.ManaCost.X = 2
		green.ManaCost = ManaCost{Symbols: Mana{ColorGreen: 1}, X: 1}
		green.Colors = green.ManaCost.Colors()
		whiteBlue.ManaCost = ManaCost{Symbols: Mana{ColorWhite: 1, ColorBlue: 1}, X: 1}
		whiteBlue.Colors = whiteBlue.ManaCost.Colors()
		legendary.Supertypes = NewSupertypeSet(SupertypeLegendary)
		for _, o := range []Object{xx, green, whiteBlue, legendary} {
			spells = append(spells, spell{Object: o})
		}
	}
	for k := range alternativeCostKinds() {
		for _, line := range k.sampleTypes() {
			o := sample(line)
			o.Form = k.sampleForm()
			spells = append(spells, spell{Object: o, cost: k})
		}
	}
	for f := range otherForms() {
		for _, line := range f.sampleTypes() {
			o := sample(line)
			o.Form = f
			spells = append(spells, spell{Object: o})
		}
	}
	players := []PlayerID{0, 1} // read, never written, by every view, which would otherwise allocate it at each of the thousands of calls
	return func(yield func(View, Casting) bool) {
		for _, v := range []*sampleView{{players: players}, {players: players, held: true}} {
			for _, from := range []Zone{ZoneHand, ZoneLibrary, ZoneGraveyard, ZoneExile, ZoneCommand} {
				for _, step := range []Step{StepUpkeep, StepPrecombatMain, StepEnd} {
					for p := range PlayerID(2) {
						for active := range PlayerID(2) {
							sorcery := step.IsMain() && p == active
							for _, s := range spells {
								s.Owner, s.Controller = p, p
								if !yield(v, Casting{Player: p, Spell: s.Object, From: from, AlternativeCost: s.cost, Active: active, Step: step, SorceryTiming: sorcery}) {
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
type sampleView struct {
	players []PlayerID
	held    bool
}

func (sampleView) You() PlayerID           { return 0 }
func (sampleView) Source() ObjectID        { return 0 }
func (sampleView) SourceBecame() ObjectID  { return 0 }
func (sampleView) Linked() []ObjectID      { return nil }
func (sampleView) Object(ObjectID) Object  { return Object{} }
func (v sampleView) Opponents() []PlayerID { return v.players[1:] }
func (v sampleView) OpponentsIncludingLeft() []PlayerID {
	return v.Opponents()
}
func (v sampleView) Players() []PlayerID    { return v.players }
func (v sampleView) InGame(p PlayerID) bool { return slices.Contains(v.players, p) }
func (sampleView) Life(PlayerID) int        { return 40 }
func (sampleView) UnspentMana(PlayerID) int { return 1 }
func (sampleView) StartingLife() int        { return 40 }
func (v sampleView) LifeGained(PlayerID) int {
	if v.held {
		return 1
	}
	return 0
}
func (v sampleView) LifeLost(p PlayerID) int      { return v.LifeGained(p) }
func (v sampleView) DamageDealtTo(p PlayerID) int { return v.LifeGained(p) }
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
func (v sampleView) Commanders(PlayerID) []ObjectID              { return v.Hand(0, ObjectFilter{}) }
func (sampleView) PoisonCounters(PlayerID) int                   { return 0 }
func (sampleView) X() int                                        { return 0 }
func (sampleView) Step() Step                                    { return StepPrecombatMain }
func (sampleView) ActivePlayer() PlayerID                        { return 0 }
func (sampleView) TurnsTaken(PlayerID) int                       { return 1 }
func (sampleView) DeclareAttackersStepBegan() bool               { return false }
func (v sampleView) SpellsCast(ObjectFilter) int {
	if v.held {
		return 1
	}
	return 0
}
func (v sampleView) PermanentsEntered(ObjectFilter) int {
	if v.held {
		return 1
	}
	return 0
}
func (v sampleView) PermanentsLeft(ObjectFilter) int {
	if v.held {
		return 1
	}
	return 0
}
func (v sampleView) PlayersAttackedThisTurn(PlayerID) int {
	if v.held {
		return 1
	}
	return 0
}
func (v sampleView) PlayersAttackedThisCombat(p PlayerID) int { return v.PlayersAttackedThisTurn(p) }
func (v sampleView) AttackedThisTurn(ObjectID) bool           { return v.held }
func (v sampleView) CombatDamagedBy(PlayerID, ObjectID) bool  { return v.held }
func (v sampleView) AttackersThisCombat(PlayerID) []Object {
	if v.held {
		return []Object{{}}
	}
	return nil
}
func (v sampleView) EnteredThisTurn(ObjectID) bool { return v.held }
func (v sampleView) DiedThisTurn(ObjectID) bool    { return v.held }
func (v sampleView) Attacking(ObjectID) bool       { return v.held }
func (v sampleView) PlayerAttackedBy(ObjectID) (PlayerID, bool) {
	return v.players[1], v.held
}
func (v sampleView) DefendingPlayer(ObjectID) (PlayerID, bool) {
	return v.players[1], v.held
}
func (v sampleView) Attacked(ObjectID) (Recipient, bool) {
	return RecipientPlayer(v.players[1]), v.held
}
func (v sampleView) Goaded(ObjectID) bool      { return v.held }
func (v sampleView) Monarch() (PlayerID, bool) { return 0, v.held }
func (sampleView) Paid() []ObjectID            { return nil }
