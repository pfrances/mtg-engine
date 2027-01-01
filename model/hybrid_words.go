package model

// HybridSymbol is a hybrid mana symbol of two colors, {W/U} and the like (107.4e): a colored mana symbol of both of its colors, paid with one mana of either.
// TODO(#457): monocolored hybrid, colorless hybrid and hybrid Phyrexian symbols.
type HybridSymbol int

// The ten hybrid mana symbols of two colors (107.4).
const (
	HybridSymbolWU HybridSymbol = iota + 1
	HybridSymbolWB
	HybridSymbolUB
	HybridSymbolUR
	HybridSymbolBR
	HybridSymbolBG
	HybridSymbolRG
	HybridSymbolRW
	HybridSymbolGW
	HybridSymbolGU
)

// Halves returns the two colors the symbol can be paid with, in the order it is printed.
func (h HybridSymbol) Halves() [2]Color {
	const w, u, b, r, g = ColorWhite, ColorBlue, ColorBlack, ColorRed, ColorGreen
	return [...][2]Color{
		HybridSymbolWU: {w, u}, HybridSymbolWB: {w, b}, HybridSymbolUB: {u, b}, HybridSymbolUR: {u, r}, HybridSymbolBR: {b, r},
		HybridSymbolBG: {b, g}, HybridSymbolRG: {r, g}, HybridSymbolRW: {r, w}, HybridSymbolGW: {g, w}, HybridSymbolGU: {g, u},
	}[h]
}

// String returns the symbol as it is printed, "{W/U}".
func (h HybridSymbol) String() string {
	halves := h.Halves()
	return "{" + halves[0].String() + "/" + halves[1].String() + "}"
}

// HybridMana counts the hybrid mana symbols of a cost, indexed by symbol. A count is a byte, not the int of [Mana]'s, to keep a [ManaCost], which is passed by value, small.
type HybridMana [HybridSymbolGU + 1]uint8

// Add adds the other's symbols.
func (m *HybridMana) Add(other HybridMana) {
	for h, n := range other {
		m[h] += n
	}
}
