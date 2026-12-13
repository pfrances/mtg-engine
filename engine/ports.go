package engine

import "mtg-engine/model"

// A port is the game as one of its mechanics asks it: each method makes one call, with no branch, loop or write, as a rule belongs to a mechanic (docs/engine.md).

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8).
type playersPort Game

func (g *playersPort) CantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) CantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}

// playersFingerprint is the fingerprint's writer as the players write their state in it.
type playersFingerprint writer

func (w *playersFingerprint) Num(n int)                 { (*writer)(w).num(n) }
func (w *playersFingerprint) Flag(v bool)               { (*writer)(w).flag(v) }
func (w *playersFingerprint) Mana(m Mana)               { ints((*writer)(w), m[:]) }
func (w *playersFingerprint) Counters(c model.Counters) { (*writer)(w).counters(c) }
func (w *playersFingerprint) Open()                     { (*writer)(w).open() }
func (w *playersFingerprint) Close()                    { (*writer)(w).close() }
