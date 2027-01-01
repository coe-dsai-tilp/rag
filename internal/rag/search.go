package rag

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"time"
)

const maxSearchResponseBytes = 2 << 20

// Searcher retrieves verified lesson matches using the caller's bearer token.
type Searcher interface {
	Search(ctx context.Context, bearerToken, query, run string, limit int) ([]SearchItem, error)
}

// SearchItem mirrors one item from search's POST /api/v1/search response.
type SearchItem struct {
	Course  CourseRef     `json:"course"`
	Run     RunRef        `json:"run"`
	ItemID  string        `json:"item_id"`
	Title   string        `json:"title"`
	Kind    string        `json:"kind"`
	Read    ReadAccess    `json:"read"`
	Matches []SearchMatch `json:"matches"`
}

// SearchMatch mirrors one matched place inside a SearchItem.
type SearchMatch struct {
	Anchor  json.RawMessage `json:"anchor"`
	Snippet string          `json:"snippet"`
}

// SearchClient calls search's HTTP API with the caller's bearer token.
// Redirects are refused so caller credentials are never forwarded elsewhere.
type SearchClient struct {
	baseURL string
	client  *http.Client
}

// NewSearchClient creates a fail-closed client for search.
func NewSearchClient(baseURL string, timeout time.Duration) *SearchClient {
	return &SearchClient{
		baseURL: strings.TrimRight(baseURL, "/"),
		client: &http.Client{
			Timeout: timeout,
			CheckRedirect: func(*http.Request, []*http.Request) error {
				return http.ErrUseLastResponse
			},
		},
	}
}

type searchRequestBody struct {
	Filter struct {
		Q   string `json:"q"`
		Run string `json:"run,omitempty"`
	} `json:"filter"`
	Limit int `json:"limit"`
}

type searchResponseBody struct {
	Items []SearchItem `json:"items"`
}

// Search calls POST /api/v1/search forwarding the caller's token verbatim.
func (c *SearchClient) Search(ctx context.Context, bearerToken, query, run string, limit int) ([]SearchItem, error) {
	if limit < 1 {
		limit = 10
	}
	if limit > 20 {
		limit = 20
	}
	var payload searchRequestBody
	payload.Filter.Q = query
	payload.Filter.Run = run
	payload.Limit = limit

	raw, err := json.Marshal(payload)
	if err != nil {
		return nil, err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, c.baseURL+"/api/v1/search", bytes.NewReader(raw))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json, application/problem+json")
	req.Header.Set("Authorization", "Bearer "+bearerToken)

	resp, err := c.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("search request failed: %w", err)
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSearchResponseBytes+1))
	if err != nil || len(body) > maxSearchResponseBytes {
		return nil, errors.New("search response unreadable or too large")
	}
	if resp.StatusCode != http.StatusOK {
		return nil, problemFromSearch(resp.StatusCode, body)
	}
	var out searchResponseBody
	if err := json.Unmarshal(body, &out); err != nil {
		return nil, fmt.Errorf("search response invalid JSON: %w", err)
	}
	return out.Items, nil
}

// problemFromSearch translates upstream search/Core errors without exposing internals.
func problemFromSearch(status int, body []byte) *Problem {
	var raw struct {
		Type   string `json:"type"`
		Title  string `json:"title"`
		Detail string `json:"detail"`
	}
	_ = json.Unmarshal(body, &raw)

	probType := raw.Type
	if i := strings.LastIndex(probType, "/"); i >= 0 {
		probType = probType[i+1:]
	}
	switch status {
	case http.StatusUnauthorized:
		return unauthenticated("The token is invalid or expired.")
	case http.StatusForbidden:
		if probType == "" {
			probType = "forbidden"
		}
		title := raw.Title
		if title == "" {
			title = "Access denied"
		}
		return forbidden(probType, title, raw.Detail)
	case http.StatusGone:
		return &Problem{Type: "user-erased", Status: http.StatusGone, Title: "The account has been erased"}
	case http.StatusTooManyRequests:
		return &Problem{Type: "rate-limited", Status: http.StatusTooManyRequests, Title: "Too many requests", Detail: "Try again in a moment."}
	case http.StatusUnprocessableEntity:
		return invalid("/question", raw.Detail)
	default:
		return searchUnavailable()
	}
}

// collectPassages flattens verified search items into 1-based Passage entries.
// Items with read.allowed == false are dropped as a defense-in-depth safeguard.
// Matches from the active item_id are placed first while preserving search order.
func collectPassages(items []SearchItem, activeItemID string, maxPassages int) []Passage {
	if maxPassages < 1 {
		return nil
	}
	var primary, secondary []Passage
	for _, it := range items {
		if !it.Read.Allowed || it.Read.Href == "" {
			continue
		}
		same := activeItemID != "" && it.ItemID == activeItemID
		for _, m := range it.Matches {
			text := strings.TrimSpace(m.Snippet)
			if text == "" {
				continue
			}
			anchor := m.Anchor
			if len(anchor) == 0 {
				anchor = json.RawMessage("null")
			}
			p := Passage{
				Course:   it.Course,
				Run:      it.Run,
				ItemID:   it.ItemID,
				Title:    it.Title,
				Kind:     it.Kind,
				Read:     it.Read,
				Anchor:   anchor,
				Text:     text,
				SameItem: same,
			}
			if same {
				primary = append(primary, p)
			} else {
				secondary = append(secondary, p)
			}
		}
	}
	combined := append(primary, secondary...)
	if len(combined) > maxPassages {
		combined = combined[:maxPassages]
	}
	for i := range combined {
		combined[i].Index = i + 1
	}
	return combined
}
