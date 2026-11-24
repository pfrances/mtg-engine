package model

import "slices"

// List is a list nothing changes once it is built, so that games, their clones and the cards can share it. Its zero value is the empty list.
type List[T comparable] struct {
	elems []T
}

// ListOf returns the list of the elements.
func ListOf[T comparable](elems ...T) List[T] { return List[T]{elems: slices.Clone(elems)} }

func (l List[T]) Len() int { return len(l.elems) }

// All yields the elements, in order: range over it, as in "for e := range l.All". Being the iterator itself, it allocates none.
func (l List[T]) All(yield func(T) bool) {
	for _, e := range l.elems {
		if !yield(e) {
			return
		}
	}
}

func (l List[T]) Has(e T) bool { return slices.Contains(l.elems, e) }

// Plus returns the list with the elements of the other it doesn't have after its own.
func (l List[T]) Plus(other List[T]) List[T] {
	elems := slices.Clone(l.elems)
	for _, e := range other.elems {
		if !slices.Contains(elems, e) {
			elems = append(elems, e)
		}
	}
	return List[T]{elems: elems}
}

// hasAny reports whether the list has one of the elements of the other.
func (l List[T]) hasAny(other List[T]) bool {
	return slices.ContainsFunc(other.elems, l.Has)
}
