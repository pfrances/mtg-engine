// Command legality-snapshot refreshes the snapshot of Scryfall's card legalities that package legality checks decks against.
// It asks the Scryfall API for every card of the catalog, and writes name to format key to status for the formats of [legality.Formats] that have a list.
// Run it from the repository root with `task legality`; it sends nothing but card names.
package main

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"time"

	"mtg-engine/cards"
	"mtg-engine/legality"
)

const (
	endpoint = "https://api.scryfall.com/cards/collection"
	output   = "legality/legalities.json"
	batch    = 75                     // the most identifiers a request to the collection endpoint takes
	pause    = 100 * time.Millisecond // the least time Scryfall asks between two requests
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stderr, nil))
	if err := run(context.Background(), logger); err != nil {
		logger.ErrorContext(context.Background(), "refreshing the legality snapshot", "error", err)
		os.Exit(1) //nolint:forbidigo // main is the one place that exits
	}
}

func run(ctx context.Context, logger *slog.Logger) error {
	var names []string
	for _, card := range cards.All() {
		names = append(names, card.Front().Name)
	}
	snapshot := map[string]map[string]string{}
	for start := 0; start < len(names); start += batch {
		if start > 0 {
			time.Sleep(pause)
		}
		chunk := names[start:min(start+batch, len(names))]
		found, err := fetch(ctx, chunk)
		if err != nil {
			return err
		}
		for _, name := range chunk {
			legalities, ok := found[front(name)]
			if !ok {
				return fmt.Errorf("no card named %q on Scryfall", name)
			}
			snapshot[name] = legalities
		}
	}
	data, err := json.MarshalIndent(snapshot, "", "\t")
	if err != nil {
		return fmt.Errorf("encoding the snapshot: %w", err)
	}
	if err := os.WriteFile(output, append(data, '\n'), 0o600); err != nil {
		return fmt.Errorf("writing the snapshot: %w", err)
	}
	logger.InfoContext(ctx, "legality snapshot written", "cards", len(snapshot), "file", output)
	return nil
}

// fetch returns, for each of the named cards that Scryfall holds, its status in each format that has a list.
// A card is keyed by the name of its front face, which is all Scryfall takes for a card with several faces: "A // B" is asked for as "A".
func fetch(ctx context.Context, names []string) (map[string]map[string]string, error) {
	type identifier struct {
		Name string `json:"name"`
	}
	var request struct {
		Identifiers []identifier `json:"identifiers"`
	}
	for _, name := range names {
		request.Identifiers = append(request.Identifiers, identifier{Name: front(name)})
	}
	body, err := json.Marshal(request)
	if err != nil {
		return nil, fmt.Errorf("encoding the request: %w", err)
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, fmt.Errorf("building the request: %w", err)
	}
	req.Header.Set("User-Agent", "mtg-engine/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("asking Scryfall: %w", err)
	}
	defer resp.Body.Close()
	payload, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading Scryfall's answer: %w", err)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("asking Scryfall: %s", resp.Status)
	}
	var answer struct {
		Data []struct {
			Name       string            `json:"name"`
			Legalities map[string]string `json:"legalities"`
		} `json:"data"`
	}
	if err := json.Unmarshal(payload, &answer); err != nil {
		return nil, fmt.Errorf("decoding Scryfall's answer: %w", err)
	}
	found := map[string]map[string]string{}
	for _, card := range answer.Data {
		kept := map[string]string{}
		for _, f := range legality.Formats() {
			key := f.Key()
			if key == "" {
				continue
			}
			status, ok := card.Legalities[key]
			if !ok {
				return nil, errors.New("no " + key + " legality for " + card.Name + " on Scryfall")
			}
			kept[key] = status
		}
		found[front(card.Name)] = kept
	}
	return found, nil
}

// front returns the name of the front face of a card with several faces, whose name joins them with " // "; a card with one face is its own.
func front(name string) string {
	before, _, _ := strings.Cut(name, " // ")
	return before
}
