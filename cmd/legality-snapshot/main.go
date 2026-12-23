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
	"strconv"
	"strings"
	"time"

	"mtg-engine/cards"
	"mtg-engine/legality"
)

const (
	endpoint = "https://api.scryfall.com/cards/collection"
	output   = "legality/legalities.json"
	batch    = 75                     // the most identifiers a request to the collection endpoint takes
	pause    = 500 * time.Millisecond // between two requests: Scryfall limits /cards/collection to 2 requests a second

	timeout    = 30 * time.Second // the longest a request may take
	attempts   = 4                // the most times a request is sent when Scryfall answers 429
	retryAfter = 30 * time.Second // the wait after a 429 that names none: Scryfall limits access for 30 seconds after a 429
)

// errRateLimited is Scryfall's 429: too many requests, to be sent again after a wait.
var errRateLimited = errors.New("rate limited")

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
	client := &http.Client{Timeout: timeout}
	snapshot := map[string]map[string]string{}
	for start := 0; start < len(names); start += batch {
		if start > 0 {
			if err := sleep(ctx, pause); err != nil {
				return err
			}
		}
		chunk := names[start:min(start+batch, len(names))]
		found, err := fetch(ctx, client, chunk)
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
func fetch(ctx context.Context, client *http.Client, names []string) (map[string]map[string]string, error) {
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
	payload, err := ask(ctx, client, body)
	if err != nil {
		return nil, err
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

// ask returns Scryfall's answer to the request body, sending it again after the wait Scryfall asks for when it answers 429, up to a few times.
func ask(ctx context.Context, client *http.Client, body []byte) ([]byte, error) {
	for attempt := 1; ; attempt++ {
		payload, wait, err := post(ctx, client, body)
		if !errors.Is(err, errRateLimited) {
			return payload, err
		}
		if attempt == attempts {
			return nil, fmt.Errorf("asking Scryfall, %d times: %w", attempts, err)
		}
		if err := sleep(ctx, wait); err != nil {
			return nil, err
		}
	}
}

// post sends the request body once, and returns the answer; for a 429, errRateLimited and how long Scryfall asks to wait.
func post(ctx context.Context, client *http.Client, body []byte) (payload []byte, wait time.Duration, err error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, 0, fmt.Errorf("building the request: %w", err)
	}
	req.Header.Set("User-Agent", "mtg-engine/1.0")
	req.Header.Set("Accept", "application/json")
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return nil, 0, fmt.Errorf("asking Scryfall: %w", err)
	}
	defer func() {
		if cerr := resp.Body.Close(); cerr != nil && err == nil {
			err = fmt.Errorf("closing Scryfall's answer: %w", cerr)
		}
	}()
	payload, err = io.ReadAll(resp.Body)
	if err != nil {
		return nil, 0, fmt.Errorf("reading Scryfall's answer: %w", err)
	}
	switch resp.StatusCode {
	case http.StatusOK:
		return payload, 0, nil
	case http.StatusTooManyRequests:
		wait = retryAfter
		if seconds, convErr := strconv.Atoi(resp.Header.Get("Retry-After")); convErr == nil && seconds >= 0 {
			wait = time.Duration(seconds) * time.Second
		}
		return nil, wait, errRateLimited
	default:
		return nil, 0, fmt.Errorf("asking Scryfall: %s", resp.Status)
	}
}

// sleep waits for the duration, or returns the context's error if it is done first.
func sleep(ctx context.Context, d time.Duration) error {
	select {
	case <-ctx.Done():
		return fmt.Errorf("waiting for Scryfall: %w", ctx.Err())
	case <-time.After(d):
		return nil
	}
}

// front returns the name of the front face of a card with several faces, whose name joins them with " // "; a card with one face is its own.
func front(name string) string {
	before, _, _ := strings.Cut(name, " // ")
	return before
}
