// Command cards-data writes the two generated files of package cards from cards/names.txt: all_gen.go, the All that returns the cards it names,
// and printed_gen.go, what is printed on each of them, from Scryfall's Oracle cards bulk data:
// each face's name, mana cost, types, power, toughness, loyalty, color indicator and Oracle text, and each card's layout, faces, mana value, color identity and keywords.
// The cards take their printed data from that file, and their code writes only what they do.
//
// Run it from the repository root with `task cards-data`. It downloads the bulk data once per Scryfall update into the user's cache directory
// (mtg-engine/scryfall under [os.UserCacheDir], ~/.cache on Linux), which every clone and worktree shares, and sends nothing but the request for it.
package main

import (
	"bufio"
	"bytes"
	"cmp"
	"compress/gzip"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"go/format"
	"io"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"path"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"mtg-engine/model"
)

const (
	namesFile = "cards/names.txt"
	output    = "cards/printed_gen.go"
	bulkIndex = "https://api.scryfall.com/bulk-data"
	bulkType  = "oracle_cards"
	userAgent = "mtg-engine/1.0"
	timeout   = 5 * time.Minute // the longest the download of the bulk data may take
	maxLine   = 1 << 22         // the longest line of the bulk data, one card object, read
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	err := run(ctx, logger)
	stop()
	if err != nil {
		logger.ErrorContext(context.Background(), "generating the list of the cards and their printed data", "error", err)
		os.Exit(1) //nolint:forbidigo // main is the one place that exits
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	names, err := readNames(namesFile)
	if err != nil {
		return err
	}
	userCache, err := os.UserCacheDir()
	if err != nil {
		return fmt.Errorf("finding the cache directory: %v", err)
	}
	client := &http.Client{Timeout: timeout}
	bulk, err := cachedBulk(ctx, client, logger, filepath.Join(userCache, "mtg-engine", "scryfall"))
	if err != nil {
		return err
	}
	found, err := scan(bulk, names)
	if err != nil {
		return err
	}
	var printed []card
	for _, name := range names {
		c, ok := found[name]
		if !ok {
			return fmt.Errorf("no card named %q in Scryfall's Oracle cards", name)
		}
		p, err := convert(c)
		if err != nil {
			return fmt.Errorf("converting card %q: %v", name, err)
		}
		printed = append(printed, p)
	}
	src, err := render(names, printed)
	if err != nil {
		return err
	}
	all, err := renderAll(names)
	if err != nil {
		return err
	}
	if err := os.WriteFile(output, src, 0o600); err != nil {
		return fmt.Errorf("writing %s: %v", output, err)
	}
	if err := os.WriteFile(allOutput, all, 0o600); err != nil {
		return fmt.Errorf("writing %s: %v", allOutput, err)
	}
	logger.InfoContext(ctx, "list of the cards and printed data written", "cards", len(printed), "list", allOutput, "data", output, "bulk", bulk)
	return nil
}

// readNames returns the card names of the file, one per line, which must be sorted and each once: a card is added by a line, which merges with no other.
func readNames(file string) ([]string, error) {
	data, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("reading the card names: %v", err)
	}
	var names []string
	for line := range strings.Lines(string(data)) {
		if name := strings.TrimSpace(line); name != "" {
			names = append(names, name)
		}
	}
	if !slices.IsSorted(names) || len(slices.Compact(slices.Clone(names))) != len(names) {
		return nil, fmt.Errorf("%s: the names aren't sorted, or one comes twice", file)
	}
	return names, nil
}

// cachedBulk returns the path of the Oracle cards bulk data in the cache directory, downloading it if the cache doesn't hold Scryfall's latest,
// or the newest the cache holds if Scryfall's list of bulk data can't be had.
func cachedBulk(ctx context.Context, client *http.Client, logger *slog.Logger, cacheDir string) (string, error) {
	uri, err := latestBulkURI(ctx, client)
	if err != nil {
		if newest := newestCached(cacheDir); newest != "" {
			logger.WarnContext(ctx, "using the newest bulk data of the cache", "file", newest, "error", err)
			return newest, nil
		}
		return "", err
	}
	file := filepath.Join(cacheDir, path.Base(uri)) // the name holds the time of the update: a new update is a new file
	if _, err := os.Stat(file); err == nil {
		return file, nil
	}
	logger.InfoContext(ctx, "downloading Scryfall's bulk data", "uri", uri)
	if err := download(ctx, client, uri, file); err != nil {
		return "", err
	}
	removeCachedBut(cacheDir, file)
	return file, nil
}

// latestBulkURI returns the URI of Scryfall's latest Oracle cards bulk data.
func latestBulkURI(ctx context.Context, client *http.Client) (string, error) {
	var index bytes.Buffer
	if err := get(ctx, client, bulkIndex, &index); err != nil {
		return "", err
	}
	var list struct {
		Data []struct {
			Type string `json:"type"`
			URI  string `json:"jsonl_download_uri"`
		} `json:"data"`
	}
	if err := json.Unmarshal(index.Bytes(), &list); err != nil {
		return "", fmt.Errorf("decoding Scryfall's bulk data list: %v", err)
	}
	for _, d := range list.Data {
		if d.Type == bulkType && d.URI != "" {
			return d.URI, nil
		}
	}
	return "", fmt.Errorf("no %s in Scryfall's bulk data list", bulkType)
}

// download writes the body of Scryfall's answer to a GET of the URI to the file, which exists only once it is whole.
func download(ctx context.Context, client *http.Client, uri, file string) (err error) {
	cacheDir := filepath.Dir(file)
	if err := os.MkdirAll(cacheDir, 0o750); err != nil {
		return fmt.Errorf("making the cache: %v", err)
	}
	tmp, err := os.CreateTemp(cacheDir, "download-*")
	if err != nil {
		return fmt.Errorf("creating a file in the cache: %v", err)
	}
	defer func() {
		if err != nil {
			_ = os.Remove(tmp.Name()) // the download is lost anyway: the error to report is the one that failed it
		}
	}()
	if err := get(ctx, client, uri, tmp); err != nil {
		_ = tmp.Close()
		return err
	}
	if err := tmp.Close(); err != nil {
		return fmt.Errorf("writing the cache: %v", err)
	}
	if err := os.Rename(tmp.Name(), file); err != nil {
		return fmt.Errorf("writing the cache: %v", err)
	}
	return nil
}

// cachedBulkFiles returns the bulk data files of the cache directory, the oldest update first.
func cachedBulkFiles(cacheDir string) []string {
	files, _ := filepath.Glob(filepath.Join(cacheDir, "*.jsonl.gz")) // the only error is a malformed pattern
	slices.Sort(files)                                               // each name holds the time of its update
	return files
}

// newestCached returns the newest bulk data file of the cache directory, "" if it holds none.
func newestCached(cacheDir string) string {
	files := cachedBulkFiles(cacheDir)
	if len(files) == 0 {
		return ""
	}
	return files[len(files)-1]
}

// removeCachedBut removes the bulk data files of the cache directory other than the one given, which are older updates.
func removeCachedBut(cacheDir, keep string) {
	for _, f := range cachedBulkFiles(cacheDir) {
		if f != keep {
			_ = os.Remove(f) // an old file left is a few megabytes the next download tries again
		}
	}
}

// get writes the body of Scryfall's answer to a GET of the URI to dst.
func get(ctx context.Context, client *http.Client, uri string, dst io.Writer) (err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, uri, nil)
	if err != nil {
		return fmt.Errorf("building the request: %v", err)
	}
	req.Header.Set("User-Agent", userAgent)
	req.Header.Set("Accept", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("asking Scryfall: %v", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("closing Scryfall's answer: %v", cerr)
		}
	}()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("asking Scryfall for %s: %s", uri, resp.Status)
	}
	if _, err := io.Copy(dst, resp.Body); err != nil {
		return fmt.Errorf("reading Scryfall's answer: %v", err)
	}
	return nil
}

// scryfallFace is a face of a card as Scryfall's card object words it, or the card itself for a card with one face.
type scryfallFace struct {
	Name       string    `json:"name"`
	ManaCost   string    `json:"mana_cost"`
	TypeLine   string    `json:"type_line"`
	OracleText string    `json:"oracle_text"`
	Power      *string   `json:"power"`
	Toughness  *string   `json:"toughness"`
	Loyalty    *string   `json:"loyalty"`
	Defense    *string   `json:"defense"`
	Colors     *[]string `json:"colors"` // nil where Scryfall gives the colors of the card only: the faces of a split or adventurer card
	// ColorIndicator is the face's color indicator (204.1). Colors has it, and also what a characteristic-defining ability of the card defines (604.3), as "is all colors".
	ColorIndicator []string `json:"color_indicator"`
}

// scryfallCard is a card as Scryfall's card object words it: its faces' fields at the top for a card with one face, in card_faces for one with several.
type scryfallCard struct {
	scryfallFace

	Layout        string         `json:"layout"`
	CMC           float64        `json:"cmc"`
	ColorIdentity []string       `json:"color_identity"`
	Keywords      []string       `json:"keywords"`
	CardFaces     []scryfallFace `json:"card_faces"`
}

// gameLayouts are the layouts of Scryfall's card objects that are cards of a game, as opposed to tokens, art cards and the cards of special variants, which share names with them.
var gameLayouts = []string{"normal", "split", "flip", "transform", "modal_dfc", "meld", "leveler", "class", "case", "saga", "adventure", "mutate", "prototype", "station"} //nolint:gochecknoglobals // a read-only table

// scan returns the cards of the bulk data that are named, by the name names.txt gives them: their own, or their front face's for a card whose faces' names Scryfall joins.
func scan(file string, names []string) (found map[string]scryfallCard, err error) {
	f, err := os.Open(file)
	if err != nil {
		return nil, fmt.Errorf("opening the bulk data: %v", err)
	}
	defer func() {
		if cerr := f.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("closing the bulk data: %v", cerr)
		}
	}()
	z, err := gzip.NewReader(f)
	if err != nil {
		return nil, fmt.Errorf("reading the bulk data: %v", err)
	}
	wanted := map[string]bool{}
	for _, n := range names {
		wanted[n] = true
	}
	found = map[string]scryfallCard{}
	lines := bufio.NewScanner(z)
	lines.Buffer(nil, maxLine)
	for lines.Scan() {
		line := bytes.TrimRight(lines.Bytes(), ",")
		if len(line) == 0 || line[0] != '{' {
			continue
		}
		var c scryfallCard
		if err := json.Unmarshal(line, &c); err != nil {
			return nil, fmt.Errorf("decoding a card of the bulk data: %v", err)
		}
		if !slices.Contains(gameLayouts, c.Layout) {
			continue
		}
		name := c.Name
		if front, _, _ := strings.Cut(name, " // "); !wanted[name] && wanted[front] {
			name = front
		}
		if !wanted[name] {
			continue
		}
		if _, ok := found[name]; ok {
			return nil, fmt.Errorf("two cards named %q in Scryfall's Oracle cards", name)
		}
		found[name] = c
	}
	if err := lines.Err(); err != nil {
		return nil, fmt.Errorf("reading the bulk data: %v", err)
	}
	return found, nil
}

// face is the printed data of a face, in the model's terms.
type face struct {
	name           string
	manaCost       manaCost
	supertypes     []string
	types          []string
	subtypes       []string
	power          int
	toughness      int
	loyalty        int
	colorIndicator []string // the colors its color indicator denotes (204.1)
	oracle         string
	// box is the power and toughness box of a face that isn't a creature's and whose box belongs to an ability: a Spacecraft's station symbol's (722.2b).
	box *[2]int
}

// card is the printed data of a card, in the model's terms.
type card struct {
	name          string
	layout        string
	faces         []face
	manaValue     int
	colorIdentity []string
	keywords      []string
	prototype     *prototype
	box           *[2]int // the power and toughness box of its face that isn't a creature's
}

// prototype is a prototype card's alternative mana cost, power and toughness (719.2).
type prototype struct {
	manaCost         manaCost
	power, toughness int
}

// convert returns the printed data of the card in the model's terms; an error for what the model can't hold.
func convert(c scryfallCard) (card, error) {
	p := card{name: c.Name, layout: c.Layout, manaValue: int(c.CMC), colorIdentity: c.ColorIdentity, keywords: c.Keywords}
	if float64(p.manaValue) != c.CMC {
		return card{}, fmt.Errorf("a mana value of %v, which isn't a whole number", c.CMC)
	}
	faces := c.CardFaces
	if len(faces) == 0 {
		faces = []scryfallFace{c.scryfallFace}
	}
	for _, sf := range faces {
		f, err := convertFace(sf)
		if err != nil {
			return card{}, fmt.Errorf("converting face %q: %v", sf.Name, err)
		}
		p.faces = append(p.faces, f)
		if f.box != nil {
			if p.box != nil {
				return card{}, errors.New("two faces with a power and toughness box but no creature type, which the generated data has one field for")
			}
			p.box = f.box
		}
	}
	if c.Layout == "prototype" {
		pr, err := parsePrototype(p.faces[0].oracle)
		if err != nil {
			return card{}, err
		}
		p.prototype = &pr
	}
	return p, nil
}

func convertFace(sf scryfallFace) (face, error) {
	f := face{name: sf.Name, oracle: sf.OracleText}
	var err error
	if f.manaCost, err = parseManaCost(sf.ManaCost); err != nil {
		return face{}, err
	}
	if f.supertypes, f.types, f.subtypes, err = parseTypeLine(sf.TypeLine); err != nil {
		return face{}, err
	}
	for _, n := range []struct {
		to   *int
		from *string
	}{{&f.power, sf.Power}, {&f.toughness, sf.Toughness}, {&f.loyalty, sf.Loyalty}} {
		if *n.to, err = parseNumber(n.from); err != nil {
			return face{}, err
		}
	}
	// A Vehicle's box is its printed power and toughness, which are copiable (707.2), and which it has only as a creature (208.3, 301.7a).
	if !slices.Contains(f.types, "Creature") && !slices.Contains(f.subtypes, "Vehicle") && (sf.Power != nil || sf.Toughness != nil) {
		f.box = &[2]int{f.power, f.toughness}
		f.power, f.toughness = 0, 0
	}
	if sf.Defense != nil {
		return face{}, errors.New("a defense, which the model has no field for (310.4)")
	}
	if sf.Colors != nil {
		for _, c := range f.manaCost.colors() {
			if !slices.Contains(*sf.Colors, c) {
				return face{}, fmt.Errorf("colors %v without the color %s of its mana cost, which the model can't say (devoid, 702.114)", *sf.Colors, c)
			}
		}
	}
	for _, c := range colorOrder {
		if slices.Contains(sf.ColorIndicator, c) {
			f.colorIndicator = append(f.colorIndicator, c)
		}
	}
	return f, nil
}

// parseNumber returns a power, toughness or loyalty: 0 for none, or for "*", which a characteristic-defining ability of the card's sets (604.3).
func parseNumber(s *string) (int, error) {
	if s == nil || *s == "*" {
		return 0, nil
	}
	var n int
	if _, err := fmt.Sscanf(*s, "%d", &n); err != nil || strconv.Itoa(n) != *s {
		return 0, fmt.Errorf("the number %q, which the model has no field for", *s)
	}
	return n, nil
}

// colorOrder is the colors in WUBRG order, as Scryfall's letters.
var colorOrder = []string{"W", "U", "B", "R", "G"} //nolint:gochecknoglobals // a read-only table

// hybridSymbols are the hybrid symbols of two colors (107.4), as Scryfall writes them without their braces, "W/U", which name the model's constants.
var hybridSymbols = func() (symbols []string) { //nolint:gochecknoglobals // a read-only table
	for h := model.HybridSymbolWU; h <= model.HybridSymbolGU; h++ {
		symbols = append(symbols, strings.Trim(h.String(), "{}"))
	}
	return symbols
}()

// manaCost is a mana cost in the model's terms: its colored and colorless symbols, its Phyrexian symbols, its hybrid symbols, its generic mana and its {X}s (107.4).
type manaCost struct {
	symbols   map[string]int // by Scryfall's letter: W, U, B, R, G, C
	phyrexian map[string]int // by the letter of the color
	hybrid    map[string]int // by the letters of the two colors, as hybridSymbols writes them
	generic   int
	x         int
}

// colors returns the colors of the cost's symbols, in WUBRG order (202.2).
func (m manaCost) colors() []string {
	var cs []string
	for _, c := range colorOrder {
		hybrid := slices.ContainsFunc(hybridSymbols, func(s string) bool { return m.hybrid[s] > 0 && strings.Contains(s, c) })
		if m.symbols[c] > 0 || m.phyrexian[c] > 0 || hybrid {
			cs = append(cs, c)
		}
	}
	return cs
}

// parseManaCost returns the mana cost Scryfall writes as symbols, "{2}{W}{U/P}{R/G}"; an error for a symbol the model has no field for, such as a monocolored hybrid one.
func parseManaCost(s string) (manaCost, error) {
	m := manaCost{symbols: map[string]int{}, phyrexian: map[string]int{}, hybrid: map[string]int{}}
	rest := s
	for rest != "" {
		if rest[0] != '{' {
			return manaCost{}, fmt.Errorf("malformed mana cost %q", s)
		}
		end := strings.IndexByte(rest, '}')
		if end < 0 {
			return manaCost{}, fmt.Errorf("malformed mana cost %q", s)
		}
		sym := rest[1:end]
		rest = rest[end+1:]
		var n int
		switch {
		case sym == "X":
			m.x++
		case slices.Contains(colorOrder, sym) || sym == "C":
			m.symbols[sym]++
		case len(sym) == 3 && sym[1:] == "/P" && slices.Contains(colorOrder, sym[:1]):
			m.phyrexian[sym[:1]]++
		case slices.Contains(hybridSymbols, sym):
			m.hybrid[sym]++
		default:
			if _, err := fmt.Sscanf(sym, "%d", &n); err != nil || strconv.Itoa(n) != sym {
				return manaCost{}, fmt.Errorf("the mana symbol {%s}, which the model has no field for", sym)
			}
			m.generic += n
		}
	}
	return m, nil
}

// supertypeNames and typeNames are the supertypes (205.4a) and card types (300.1) the model has, by name.
var (
	supertypeNames = []string{"Basic", "Legendary", "Snow", "World"}                                                                    //nolint:gochecknoglobals // a read-only table
	typeNames      = []string{"Artifact", "Battle", "Creature", "Enchantment", "Instant", "Kindred", "Land", "Planeswalker", "Sorcery"} //nolint:gochecknoglobals // a read-only table
	// spacedSubtypes are the subtypes whose name has a space (205.3m), which a type line can't tell from two subtypes otherwise.
	spacedSubtypes = []string{"Time Lord"} //nolint:gochecknoglobals // a read-only table
)

// parseTypeLine returns the supertypes, card types and subtypes of the type line (205.1a), "Legendary Creature — Human Soldier".
func parseTypeLine(s string) (supertypes, types, subtypes []string, err error) {
	left, right, _ := strings.Cut(s, " — ")
	for w := range strings.FieldsSeq(left) {
		switch {
		case slices.Contains(supertypeNames, w):
			supertypes = append(supertypes, w)
		case slices.Contains(typeNames, w):
			types = append(types, w)
		default:
			return nil, nil, nil, fmt.Errorf("the type line %q, whose %q is no supertype or card type the model has", s, w)
		}
	}
	for _, spaced := range spacedSubtypes {
		right = strings.ReplaceAll(right, spaced, strings.ReplaceAll(spaced, " ", "\x00"))
	}
	for w := range strings.FieldsSeq(right) {
		subtypes = append(subtypes, strings.ReplaceAll(w, "\x00", " "))
	}
	return supertypes, types, subtypes, nil
}

// parsePrototype returns the prototype's mana cost, power and toughness, which its Oracle text begins with: "Prototype {1}{B}{B} — 3/3" (702.160a).
func parsePrototype(oracle string) (prototype, error) {
	var cost string
	var p prototype
	if _, err := fmt.Sscanf(oracle, "Prototype %s — %d/%d", &cost, &p.power, &p.toughness); err != nil {
		return prototype{}, fmt.Errorf("a prototype card whose Oracle text doesn't begin with its prototype: %v", err)
	}
	var err error
	if p.manaCost, err = parseManaCost(cost); err != nil {
		return prototype{}, err
	}
	return p, nil
}

// render returns the Go source of printed_gen.go, formatted.
func render(names []string, cards []card) ([]byte, error) {
	var b bytes.Buffer
	b.WriteString("// Code generated by cmd/cards-data from Scryfall's Oracle cards; DO NOT EDIT.\n// Run `task cards-data` to write it again.\n\npackage cards\n\nimport \"mtg-engine/model\"\n\n")
	b.WriteString("// generatedNames returns the names of names.txt this file was generated from, in its order.\nfunc generatedNames() []string {\n\treturn []string{\n")
	for _, n := range names {
		fmt.Fprintf(&b, "\t\t%q,\n", n)
	}
	b.WriteString("\t}\n}\n\n")

	b.WriteString("// printedFace returns what is printed on the face of a card of names.txt named so (707.2): its characteristics but its keywords, and its Oracle text.\n")
	b.WriteString("// ok is false for a name that is no such face.\nfunc printedFace(name string) (v model.CopiableValues, ok bool) {\n\tswitch name {\n")
	var faces []face
	for _, c := range cards {
		faces = append(faces, c.faces...)
	}
	slices.SortFunc(faces, func(a, b face) int { return cmp.Compare(a.name, b.name) })
	for i, f := range faces {
		if i > 0 && faces[i-1].name == f.name {
			return nil, fmt.Errorf("two faces named %q", f.name)
		}
		fmt.Fprintf(&b, "\tcase %q:\n\t\treturn model.CopiableValues{Characteristics: model.Characteristics{\n", f.name)
		fmt.Fprintf(&b, "\t\t\tName: %q,\n", f.name)
		writeField(&b, "ManaCost", f.manaCost.goExpr())
		writeField(&b, "Supertypes", setExpr("model.NewSupertypeSet", "model.Supertype", f.supertypes))
		writeField(&b, "Types", setExpr("model.NewTypeSet", "model.CardType", f.types))
		writeField(&b, "Subtypes", listExpr(f.subtypes))
		writeInt(&b, "Power", f.power)
		writeInt(&b, "Toughness", f.toughness)
		writeInt(&b, "Loyalty", f.loyalty)
		writeField(&b, "ColorIndicator", colorsExpr(f.colorIndicator))
		fmt.Fprintf(&b, "\t\t}, Oracle: %q}, true\n", f.oracle)
	}
	b.WriteString("\t}\n\treturn model.CopiableValues{}, false\n}\n\n")

	b.WriteString("// printedCard returns what is printed on the card of names.txt named so, as a whole; ok is false for a name that is no such card.\n")
	b.WriteString("func printedCard(name string) (c printed, ok bool) {\n\tswitch name {\n")
	for i, c := range cards {
		fmt.Fprintf(&b, "\tcase %q:\n\t\treturn printed{\n", names[i])
		fmt.Fprintf(&b, "\t\t\tName: %q, Layout: %q,\n", c.name, c.layout)
		var fn []string
		for _, f := range c.faces {
			fn = append(fn, fmt.Sprintf("%q", f.name))
		}
		fmt.Fprintf(&b, "\t\t\tFaces: []string{%s},\n", strings.Join(fn, ", "))
		writeInt(&b, "ManaValue", c.manaValue)
		writeField(&b, "ColorIdentity", colorsExpr(sortColors(c.colorIdentity)))
		if len(c.keywords) > 0 {
			var kw []string
			for _, k := range c.keywords {
				kw = append(kw, fmt.Sprintf("%q", k))
			}
			fmt.Fprintf(&b, "\t\t\tKeywords: []string{%s},\n", strings.Join(kw, ", "))
		}
		if c.prototype != nil {
			fmt.Fprintf(&b, "\t\t\tPrototype: &printedPrototype{ManaCost: %s, Power: %d, Toughness: %d},\n", cmp.Or(c.prototype.manaCost.goExpr(), "model.ManaCost{}"), c.prototype.power, c.prototype.toughness)
		}
		if c.box != nil {
			fmt.Fprintf(&b, "\t\t\tPTBox: &model.PT{Power: %d, Toughness: %d},\n", c.box[0], c.box[1])
		}
		b.WriteString("\t\t}, true\n")
	}
	b.WriteString("\t}\n\treturn printed{}, false\n}\n")
	src, err := format.Source(b.Bytes())
	if err != nil {
		return nil, fmt.Errorf("formatting the generated source: %v", err)
	}
	return src, nil
}

func writeField(b *bytes.Buffer, field, expr string) {
	if expr != "" {
		fmt.Fprintf(b, "\t\t\t%s: %s,\n", field, expr)
	}
}

func writeInt(b *bytes.Buffer, field string, n int) {
	if n != 0 {
		fmt.Fprintf(b, "\t\t\t%s: %d,\n", field, n)
	}
}

// colorConstants are the model's constants of the colors, by Scryfall's letter.
var colorConstants = map[string]string{"W": "model.ColorWhite", "U": "model.ColorBlue", "B": "model.ColorBlack", "R": "model.ColorRed", "G": "model.ColorGreen", "C": "model.ColorColorless"} //nolint:gochecknoglobals // a read-only table

func sortColors(cs []string) []string {
	var sorted []string
	for _, c := range colorOrder {
		if slices.Contains(cs, c) {
			sorted = append(sorted, c)
		}
	}
	return sorted
}

func colorsExpr(cs []string) string {
	if len(cs) == 0 {
		return ""
	}
	var args []string
	for _, c := range cs {
		args = append(args, colorConstants[c])
	}
	return "model.NewColors(" + strings.Join(args, ", ") + ")"
}

func setExpr(constructor, prefix string, names []string) string {
	if len(names) == 0 {
		return ""
	}
	var args []string
	for _, n := range names {
		args = append(args, prefix+n)
	}
	return constructor + "(" + strings.Join(args, ", ") + ")"
}

func listExpr(subtypes []string) string {
	if len(subtypes) == 0 {
		return ""
	}
	var args []string
	for _, s := range subtypes {
		args = append(args, fmt.Sprintf("%q", s))
	}
	return "model.ListOf(" + strings.Join(args, ", ") + ")"
}

// goExpr returns the cost as a model.ManaCost literal; "" for the zero cost, which no mana cost and {0} both are to the model.
func (m manaCost) goExpr() string {
	var fields []string
	if s := manaExpr(m.symbols, append(slices.Clone(colorOrder), "C")); s != "" {
		fields = append(fields, "Symbols: "+s)
	}
	if s := manaExpr(m.phyrexian, colorOrder); s != "" {
		fields = append(fields, "Phyrexian: "+s)
	}
	if s := hybridExpr(m.hybrid); s != "" {
		fields = append(fields, "Hybrid: "+s)
	}
	if m.generic != 0 {
		fields = append(fields, fmt.Sprintf("Generic: %d", m.generic))
	}
	if m.x != 0 {
		fields = append(fields, fmt.Sprintf("X: %d", m.x))
	}
	if len(fields) == 0 {
		return ""
	}
	return "model.ManaCost{" + strings.Join(fields, ", ") + "}"
}

func hybridExpr(counts map[string]int) string {
	var parts []string
	for _, s := range hybridSymbols {
		if counts[s] > 0 {
			parts = append(parts, fmt.Sprintf("model.HybridSymbol%s: %d", strings.ReplaceAll(s, "/", ""), counts[s]))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "model.HybridMana{" + strings.Join(parts, ", ") + "}"
}

func manaExpr(counts map[string]int, order []string) string {
	var parts []string
	for _, c := range order {
		if counts[c] > 0 {
			parts = append(parts, fmt.Sprintf("%s: %d", colorConstants[c], counts[c]))
		}
	}
	if len(parts) == 0 {
		return ""
	}
	return "model.Mana{" + strings.Join(parts, ", ") + "}"
}
