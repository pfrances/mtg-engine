package model

// Number is what a text says how many of something there are by (107.1): a number, or what it is worked out from, such as [View.X].
type Number interface {
	int | func(v View) int
}

// count is a [Number], once it is known which it is.
type count struct {
	fixed int
	of    func(v View) int // nil if it is fixed
}

func countOf[N Number](n N) count {
	switch n := any(n).(type) {
	case int:
		return count{fixed: n}
	case func(View) int:
		return count{of: n}
	default:
		return count{}
	}
}

// in returns it as the view sees it; a negative number is 0 (107.1b).
func (c count) in(v View) int {
	n := c.fixed
	if c.of != nil {
		n = c.of(v)
	}
	return max(n, 0)
}

// isFixed reports whether it is the number, whatever the view.
func (c count) isFixed(n int) bool { return c.of == nil && c.fixed == n }

// isLess reports whether it is known to be less than the other, whatever the view.
func (c count) isLess(other count) bool {
	return c.of == nil && other.of == nil && c.fixed < other.fixed
}
