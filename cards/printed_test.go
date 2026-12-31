package cards_test

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"mtg-engine/cards"
	"mtg-engine/model"
)

// Printed data comes from Scryfall through printed_gen.go, which `task cards-data` writes for the cards of names.txt (#176, #177): these tests hold the cards to it, offline.

const regenerate = "add the card's name to cards/names.txt, in order, and run task cards-data"

// TestNamesAreTheCatalog checks that names.txt names exactly the cards of the catalog, and that printed_gen.go was generated from it as it is.
func TestNamesAreTheCatalog(t *testing.T) {
	t.Parallel()

	data, err := os.ReadFile("names.txt")
	if err != nil {
		t.Fatalf("reading names.txt: %v", err)
	}
	var listed []string
	for line := range strings.Lines(string(data)) {
		if name := strings.TrimSpace(line); name != "" {
			listed = append(listed, name)
		}
	}
	var catalog []string
	for _, c := range cards.All() {
		catalog = append(catalog, c.Front().Name)
	}
	slices.Sort(catalog)
	for _, name := range catalog {
		if !slices.Contains(listed, name) {
			t.Errorf("%s is in the catalog, not in names.txt: %s", name, regenerate)
		}
	}
	for _, name := range listed {
		if !slices.Contains(catalog, name) {
			t.Errorf("%s is in names.txt, not in the catalog: remove it from names.txt and run task cards-data", name)
		}
	}
	if !slices.IsSorted(listed) {
		t.Errorf("names.txt isn't sorted")
	}
	if generated := cards.GeneratedNames(); !slices.Equal(generated, listed) {
		t.Errorf("printed_gen.go was generated from other names than names.txt's: run task cards-data")
	}
}

// TestCardsArePrinted checks that each face of each card has what is printed on it, as the generated data has it: a card's code that wrote any of it by hand,
// or a face the generated data doesn't know, shows here.
func TestCardsArePrinted(t *testing.T) {
	t.Parallel()

	for _, card := range cards.All() {
		name := card.Front().Name
		p, ok := cards.PrintedCard(name)
		if !ok {
			t.Errorf("%s has no generated printed data: %s", name, regenerate)
			continue
		}
		faces := printedFaces(card)
		var faceNames []string
		for _, f := range faces {
			faceNames = append(faceNames, f.Name)
		}
		if len(faceNames) > len(p.Faces) || !slices.Equal(faceNames, p.Faces[:len(faceNames)]) {
			t.Errorf("%s has the faces %q, printed %q", name, faceNames, p.Faces)
			continue
		}
		// A card may lack its last faces only if it says it is partly wired for each (#178): Sink into Stupor is its front face alone.
		for _, absent := range p.Faces[len(faceNames):] {
			if !slices.ContainsFunc(card.Missing(), func(missing string) bool { return strings.Contains(missing, absent) }) {
				t.Errorf("%s lacks its printed face %s without saying it is partly wired for it", name, absent)
			}
		}
		var landColors model.Colors
		for _, f := range faces {
			landColors |= basicLandTypeColors(f)
			if want, ok := cards.PrintedFace(f.Name); ok {
				comparePrinted(t, f, want)
			}
		}
		if got := card.Front().ManaCost.ManaValue(); got != p.ManaValue {
			t.Errorf("%s has mana value %d, printed %d", name, got, p.ManaValue)
		}
		// Scryfall counts the colors of a land's basic land types in its color identity, which 903.4 leaves to 903.5d.
		if got := card.ColorIdentity() | landColors; got != p.ColorIdentity {
			t.Errorf("%s has color identity %b with its basic land types, printed %b", name, got, p.ColorIdentity)
		}
		compareKeywords(t, faces, p.Keywords)
		comparePrototype(t, card, p)
	}
}

// basicLandTypeColors returns the colors of the mana the basic land types of a land face let it produce (305.6).
func basicLandTypeColors(f model.CopiableValues) model.Colors {
	var colors model.Colors
	for subtype, color := range map[string]model.Color{"Plains": model.ColorWhite, "Island": model.ColorBlue, "Swamp": model.ColorBlack, "Mountain": model.ColorRed, "Forest": model.ColorGreen} {
		if f.Types.Has(model.CardTypeLand) && f.Subtypes.Has(subtype) {
			colors |= model.NewColors(color)
		}
	}
	return colors
}

// comparePrinted reports each of what is printed on the face that the face has otherwise.
func comparePrinted(t *testing.T, got, want model.CopiableValues) {
	t.Helper()

	n := got.Name
	if got.ManaCost != want.ManaCost {
		t.Errorf("%s has mana cost %s, printed %s", n, manaText(got.ManaCost), manaText(want.ManaCost))
	}
	if got.Supertypes != want.Supertypes || got.Types != want.Types {
		t.Errorf("%s has supertypes %b and card types %b, printed %b and %b", n, got.Supertypes, got.Types, want.Supertypes, want.Types)
	}
	if g, w := slices.Collect(got.Subtypes.All), slices.Collect(want.Subtypes.All); !slices.Equal(g, w) {
		t.Errorf("%s has subtypes %q, printed %q", n, g, w)
	}
	if got.Power != want.Power || got.Toughness != want.Toughness || got.Loyalty != want.Loyalty {
		t.Errorf("%s has power %d, toughness %d and loyalty %d, printed %d, %d and %d", n, got.Power, got.Toughness, got.Loyalty, want.Power, want.Toughness, want.Loyalty)
	}
	if got.ColorIndicator != want.ColorIndicator {
		t.Errorf("%s has color indicator %b, printed %b", n, got.ColorIndicator, want.ColorIndicator)
	}
	if got.Oracle != want.Oracle {
		t.Errorf("%s has the Oracle text\n%q\nprinted\n%q", n, got.Oracle, want.Oracle)
	}
}

// manaText returns the mana cost as its symbols: {X}s, generic mana, then the colored, Phyrexian and colorless symbols in WUBRG order (107.4); "" for none.
func manaText(c model.ManaCost) string {
	var s strings.Builder
	s.WriteString(strings.Repeat("{X}", c.X))
	if c.Generic > 0 {
		s.WriteString("{" + strconv.Itoa(c.Generic) + "}")
	}
	for _, color := range []model.Color{model.ColorWhite, model.ColorBlue, model.ColorBlack, model.ColorRed, model.ColorGreen, model.ColorColorless} {
		s.WriteString(strings.Repeat("{"+color.String()+"}", c.Symbols[color]))
		s.WriteString(strings.Repeat("{"+color.String()+"/P}", c.Phyrexian[color]))
	}
	return s.String()
}

// keywordNames are Scryfall's names of the keywords a [model.KeywordSet] holds.
var keywordNames = map[model.Keyword]string{ //nolint:gochecknoglobals // a read-only table of the test
	model.KeywordInfect: "Infect", model.KeywordFlying: "Flying", model.KeywordReach: "Reach", model.KeywordVigilance: "Vigilance",
	model.KeywordDeathtouch: "Deathtouch", model.KeywordLifelink: "Lifelink", model.KeywordHaste: "Haste", model.KeywordFirstStrike: "First strike",
	model.KeywordDoubleStrike: "Double strike", model.KeywordTrample: "Trample", model.KeywordMenace: "Menace", model.KeywordHexproof: "Hexproof",
	model.KeywordShroud: "Shroud", model.KeywordIndestructible: "Indestructible", model.KeywordFlash: "Flash", model.KeywordCompleated: "Compleated",
	model.KeywordShadow: "Shadow", model.KeywordEquip: "Equip", model.KeywordStation: "Station", model.KeywordCrew: "Crew", model.KeywordToxic: "Toxic", model.KeywordHexproofFrom: "Hexproof from",
	model.KeywordWard: "Ward", model.KeywordCycling: "Cycling", model.KeywordProtection: "Protection", model.KeywordDefender: "Defender",
	model.KeywordUnearth:   "Unearth",
	model.KeywordReadAhead: "Read Ahead",
	model.KeywordBushido:   "Bushido", model.KeywordFlanking: "Flanking", model.KeywordRampage: "Rampage", model.KeywordAfflict: "Afflict", model.KeywordMelee: "Melee", model.KeywordMyriad: "Myriad", model.KeywordHideaway: "Hideaway",
	model.KeywordRebound: "Rebound", model.KeywordSuspend: "Suspend", model.KeywordReplicate: "Replicate", model.KeywordExalted: "Exalted",
	model.KeywordBattleCry: "Battle Cry", model.KeywordSquad: "Squad", model.KeywordFear: "Fear", model.KeywordLandwalk: "Landwalk", model.KeywordDethrone: "Dethrone", model.KeywordImprovise: "Improvise", model.KeywordMorph: "Morph",
}

// compareKeywords reports each keyword a face has that its card's Oracle text doesn't: a keyword is an ability, which the card's code gives, and the text says which.
func compareKeywords(t *testing.T, faces []model.CopiableValues, printed []string) {
	t.Helper()

	for _, f := range faces {
		for k := range f.Keywords.All() {
			if !slices.Contains(printed, keywordNames[k]) {
				t.Errorf("%s has the keyword %q, which its Oracle text hasn't (it has %q)", f.Name, keywordNames[k], printed)
			}
		}
		for _, k := range keywordLines(f.Oracle) {
			if !k.Listed() && !f.Keywords.Has(k) {
				t.Errorf("%s hasn't the keyword %q, which a paragraph of its Oracle text is", f.Name, keywordNames[k])
			}
		}
	}
}

// reminderText is the text of a paragraph in parentheses, which only explains what is before it.
var reminderText = regexp.MustCompile(` ?\([^)]*\)`)

// stationLine is a paragraph of a Spacecraft's Oracle text that a charge counter threshold gives, "12+ | Flying, lifelink" (722.2a), which the face has only at times.
var stationLine = regexp.MustCompile(`(?m)^\d+\+ \|.*$`)

// keywordLines returns the keywords of a [model.KeywordSet] that paragraphs of the Oracle text are made of, "Flying, vigilance" (702.1), reminder text apart:
// what the text gives the face itself, where another paragraph may grant a keyword to other objects. A sentence, ending in a period, maybe inside quotes, that doesn't begin with one is none:
// it may list keywords it has something gain.
// A paragraph that mixes them with words that aren't one, "Flying, ward {2}", gives the ones it has, which the face must have as well.
func keywordLines(oracle string) []model.Keyword {
	var found []model.Keyword
	for paragraph := range strings.SplitSeq(stationLine.ReplaceAllString(reminderText.ReplaceAllString(oracle, ""), ""), "\n") {
		words := strings.Split(paragraph, ", ")
		if _, ok := keywordNamed(words[0]); !ok && strings.HasSuffix(strings.TrimSuffix(paragraph, `"`), ".") {
			continue
		}
		for _, word := range words {
			if k, ok := keywordNamed(word); ok {
				found = append(found, k)
			}
		}
	}
	return found
}

// keywordNamed returns the keyword of [keywordNames] whose name the word is, whatever its first letter's case.
func keywordNamed(word string) (model.Keyword, bool) {
	for k, name := range keywordNames {
		if strings.EqualFold(name, word) {
			return k, true
		}
	}
	return 0, false
}

// comparePrototype reports a prototype card whose prototype isn't the printed one, and a card built as a prototype that isn't one.
func comparePrototype(t *testing.T, card *model.OracleCard, p cards.Printed) {
	t.Helper()

	var prototyped *model.CopiableValues
	for _, f := range card.Forms() {
		if f.Form == model.FormPrototyped {
			prototyped = &f.Values
		}
	}
	switch {
	case p.Prototype == nil && prototyped == nil:
	case p.Prototype == nil || prototyped == nil:
		t.Errorf("%s is a prototype card %t, printed %t", p.Name, prototyped != nil, p.Prototype != nil)
	case prototyped.ManaCost != p.Prototype.ManaCost || prototyped.Power != p.Prototype.Power || prototyped.Toughness != p.Prototype.Toughness:
		t.Errorf("%s has the prototype %s %d/%d, printed %s %d/%d", p.Name, manaText(prototyped.ManaCost), prototyped.Power, prototyped.Toughness,
			manaText(p.Prototype.ManaCost), p.Prototype.Power, p.Prototype.Toughness)
	}
}

// printedFaces returns the faces printed on the card, the front one first: its one face, a split card's two halves, an adventurer card's card and Adventure,
// a double-faced card's front and back faces. A prototype card has one face, with its prototype in its text.
func printedFaces(card *model.OracleCard) []model.CopiableValues {
	if card.Layout() == model.LayoutSplit {
		var halves []model.CopiableValues
		for _, f := range card.Forms() {
			if f.Form == model.FormLeftHalf || f.Form == model.FormRightHalf {
				halves = append(halves, f.Values)
			}
		}
		return halves
	}
	faces := []model.CopiableValues{card.Front()}
	for _, f := range card.Forms() {
		if f.Form == model.FormAdventure || f.Form == model.FormBackFace {
			faces = append(faces, f.Values)
		}
	}
	return faces
}

// printedFields are the fields of [model.CopiableValues] that [face] sets from the generated data.
var printedFields = []string{"Name", "ManaCost", "Supertypes", "Types", "Subtypes", "Power", "Toughness", "Loyalty", "ColorIndicator", "Oracle", "Characteristics"} //nolint:gochecknoglobals // a read-only table of the test

// TestCardsWriteNoPrintedData checks that no card's code writes by hand what face takes from the generated data: it would be overwritten, and read as if it counted.
func TestCardsWriteNoPrintedData(t *testing.T) {
	t.Parallel()

	files, err := filepath.Glob("*.go")
	if err != nil {
		t.Fatalf("listing the cards' files: %v", err)
	}
	fset := token.NewFileSet()
	for _, file := range files {
		if strings.HasSuffix(file, "_test.go") || strings.HasSuffix(file, "_gen.go") {
			continue
		}
		f, err := parser.ParseFile(fset, file, nil, 0)
		if err != nil {
			t.Fatalf("parsing %s: %v", file, err)
		}
		ast.Inspect(f, func(n ast.Node) bool {
			call, ok := n.(*ast.CallExpr)
			if !ok || len(call.Args) != 2 {
				return true
			}
			if fn, ok := call.Fun.(*ast.Ident); !ok || fn.Name != "face" {
				return true
			}
			lit, ok := call.Args[1].(*ast.CompositeLit)
			if !ok {
				return true
			}
			for _, e := range lit.Elts {
				if kv, ok := e.(*ast.KeyValueExpr); ok {
					if key, ok := kv.Key.(*ast.Ident); ok && slices.Contains(printedFields, key.Name) {
						t.Errorf("%s: %s written by hand, which face takes from the generated data", fset.Position(kv.Pos()), key.Name)
					}
				}
			}
			return true
		})
	}
}

// abilityWord is an ability word and its dash (207.2c), which begins a paragraph and has no rules meaning.
var abilityWord = regexp.MustCompile(`^[A-Z][^—.,]{0,40} — `)

// triggeredKeywords are the keywords that are triggered abilities and whose paragraph doesn't begin "When", "Whenever" or "At" (702.21a, 702.23a, 702.25a, 702.35a, 702.45a, 702.62a, 702.75a, 702.85a, 702.91a, 702.92a, 702.105a, 702.116a, 702.121a, 702.124j, 702.130a, 702.157a, 702.174b, 702.176a).
var triggeredKeywords = []string{"Ward", "Cascade", "Partner with", "Bushido", "Flanking", "Rampage", "Afflict", "Melee", "Madness", "Hideaway", "Squad", "Battle cry", "Suspend", "Living weapon", "Myriad", "Dethrone", "Gift", "Impending"} //nolint:gochecknoglobals // a read-only table of the test

// chapterSymbols are the chapter symbols and their dash (715.2a, 715.2c), which begin the paragraph of a chapter ability.
var chapterSymbols = regexp.MustCompile(`^([IVX]+(?:, [IVX]+)*) — `)

// romanNumerals are the numbers of the chapter symbols printed (715.2a).
var romanNumerals = []string{1: "I", "II", "III", "IV", "V", "VI"} //nolint:gochecknoglobals // a read-only table of the test

// TestTriggeredAbilitiesArePrintedAsTriggeredParagraphs checks that the paragraph of the Oracle text that a triggered ability says is its own is a triggered one (113.2c):
// it begins "When", "Whenever" or "At", after an ability word and its dash if it has one, or it is a keyword that is a triggered ability,
// or, for a chapter ability, it begins with its chapter symbol (715.2),
// or it is the ability linked to exerting as a creature attacks, printed in the paragraph that lets it be exerted (701.43d).
func TestTriggeredAbilitiesArePrintedAsTriggeredParagraphs(t *testing.T) {
	t.Parallel()

	for _, card := range cards.All() {
		for _, f := range printedFaces(card) {
			for _, a := range f.Abilities {
				triggered, ok := a.(model.TriggeredAbility)
				if !ok || triggered.String() == "" {
					continue
				}
				if n := triggered.Chapter(); n > 0 {
					symbols := chapterSymbols.FindStringSubmatch(triggered.String())
					if symbols == nil || n >= len(romanNumerals) || !slices.Contains(strings.Split(symbols[1], ", "), romanNumerals[n]) {
						t.Errorf("%s has a chapter ability %d whose paragraph doesn't have its chapter symbol: %q", f.Name, n, triggered.String())
					}
					continue
				}
				text := abilityWord.ReplaceAllString(triggered.String(), "")
				isTriggered := strings.HasPrefix(text, "When ") || strings.HasPrefix(text, "Whenever ") || strings.HasPrefix(text, "At ") ||
					strings.Contains(text, " as it attacks. When you do,") ||
					slices.ContainsFunc(triggeredKeywords, func(k string) bool { return strings.HasPrefix(text, k) })
				if !isTriggered {
					t.Errorf("%s has a triggered ability whose paragraph isn't a triggered one: %q", f.Name, triggered.String())
				}
			}
		}
	}
}
