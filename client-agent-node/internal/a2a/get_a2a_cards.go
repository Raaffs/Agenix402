package a2a

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
)

type AgentCardResult struct {
	URI   string         `json:"uri"`
	URL   string         `json:"url"`
	Card  map[string]any `json:"card,omitempty"`
	Error string         `json:"error,omitempty"`
}

func wellKnownURL(rawURI string) string {
	u := strings.TrimSpace(strings.TrimRight(rawURI, "/"))
	if u == "" {
		return ""
	}
	if strings.HasSuffix(u, "/.well-known/agent.json") {
		return u
	}
	return u + "/.well-known/agent.json"
}

func fetchOneCard(ctx context.Context, client *http.Client, rawURI string) AgentCardResult {
	res := AgentCardResult{
		URI: rawURI,
		URL: wellKnownURL(rawURI),
	}
	if res.URL == "" {
		res.Error = "empty URI"
		return res
	}

	reqCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	req, err := http.NewRequestWithContext(reqCtx, http.MethodGet, res.URL, nil)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		res.Error = err.Error()
		return res
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		res.Error = fmt.Sprintf("HTTP %d", resp.StatusCode)
		return res
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		res.Error = err.Error()
		return res
	}

	if err := json.Unmarshal(body, &res.Card); err != nil {
		res.Error = err.Error()
	}
	return res
}

func FetchAgentCards(ctx context.Context, uris []string) []AgentCardResult {
	client := &http.Client{}
	results := make([]AgentCardResult, len(uris))

	var wg sync.WaitGroup
	for i, uri := range uris {
		wg.Add(1)
		go func(idx int, targetURI string) {
			defer wg.Done()
			results[idx] = fetchOneCard(ctx, client, targetURI)
		}(i, uri)
	}

	done := make(chan struct{})
	go func() {
		wg.Wait()
		close(done)
	}()

	for {
		select {
		case <-ctx.Done():
			return results
		case <-done:
			return results
		}
	}
}

