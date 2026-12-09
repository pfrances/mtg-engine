package cards

// Printed is what is printed on a card as a whole, for the test of the cards against the generated data.
type Printed = printed

// PrintedFace is [printedFace], what is printed on the face named so.
var PrintedFace = printedFace //nolint:gochecknoglobals // a bridge for the tests

// PrintedCard is [printedCard], what is printed on the card named so.
var PrintedCard = printedCard //nolint:gochecknoglobals // a bridge for the tests

// GeneratedNames is [generatedNames], the names printed_gen.go was generated from.
var GeneratedNames = generatedNames //nolint:gochecknoglobals // a bridge for the tests
