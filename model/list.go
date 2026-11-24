package model

import (
	"iter"
	"slices"
)

// List is a list nothing changes once it is built, so that games, their clones and the cards can share it. Its zero value is the empty list.
type List[T comparable] struct {
	elems []T
}

// ListOf returns the list of the elements. A caller that passes a slice no longer changes it.
func ListOf[T comparable](elems ...T) List[T] { return List[T]{elems: elems} }

func (l List[T]) Len() int { return len(l.elems) }

// All returns the elements, in order.
func (l List[T]) All() iter.Seq[T] { return slices.Values(l.elems) }

func (l List[T]) Has(e T) bool { return slices.Contains(l.elems, e) }
