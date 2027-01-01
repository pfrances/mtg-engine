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

// First returns its first element; ok is false if it is empty.
func (l List[T]) First() (first T, ok bool) {
	if len(l.elems) == 0 {
		return first, false
	}
	return l.elems[0], true
}

// Equal reports whether the list has the elements of the other, in the same order.
func (l List[T]) Equal(other List[T]) bool { return slices.Equal(l.elems, other.elems) }

func (l List[T]) Has(e T) bool { return slices.Contains(l.elems, e) }

// HasAny reports whether any element of the other list is in this one, which is false when the other is empty.
func (l List[T]) HasAny(other List[T]) bool {
	return slices.ContainsFunc(other.elems, l.Has)
}
