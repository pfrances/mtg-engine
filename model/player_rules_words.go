package model

// HandSize is a player's maximum hand size (402.2): a number of cards, or no maximum.
type HandSize struct {
	Cards     int
	NoMaximum bool
}
