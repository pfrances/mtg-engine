package engine

import "mtg-engine/model"

// A port is the game, or the writer of its fingerprint, as a mechanic asks it: each method makes one call, with no branch, loop or write, as a rule belongs to a mechanic (docs/engine.md).

// playersPort is the game as its players ask it about the rules in force (119.7, 119.8).
type playersPort Game

func (g *playersPort) CantGainLife(p PlayerID) bool {
	return isRuledFor[model.CantGainLife]((*Game)(g), p)
}

func (g *playersPort) CantLoseLife(p PlayerID) bool {
	return isRuledFor[model.CantLoseLife]((*Game)(g), p)
}

// mechanicWriter is the fingerprint's writer as the mechanics write their state in it, a method for each kind of value.
type mechanicWriter writer

func (w *mechanicWriter) Num(n int)                 { (*writer)(w).num(n) }
func (w *mechanicWriter) Flag(v bool)               { (*writer)(w).flag(v) }
func (w *mechanicWriter) Mana(m Mana)               { ints((*writer)(w), m[:]) }
func (w *mechanicWriter) Counters(c model.Counters) { (*writer)(w).counters(c) }
func (w *mechanicWriter) Open()                     { (*writer)(w).open() }
func (w *mechanicWriter) Close()                    { (*writer)(w).close() }
