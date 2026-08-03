package main

import (
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"
)

const (
	defaultBudget = 2048
	maxBodyBytes  = 1 << 20
	headerTokens  = 8
)

type Snippet struct {
	ID     string
	Source string
	Body   string
	Tokens int
}

func EstimateTokens(s string) int {
	n := len(strings.TrimSpace(s))
	if n == 0 {
		return 0
	}
	return (n + 3) / 4
}

func LoadDir(root string) ([]Snippet, error) {
	var out []Snippet
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != root && strings.HasPrefix(d.Name(), ".") {
				return filepath.SkipDir
			}
			return nil
		}
		if !isSnippetFile(path) {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if len(data) > maxBodyBytes {
			data = data[:maxBodyBytes]
		}
		body := strings.TrimSpace(string(data))
		if body == "" {
			return nil
		}
		rel, err := filepath.Rel(root, path)
		if err != nil {
			return err
		}
		out = append(out, Snippet{
			ID:     filepath.ToSlash(rel),
			Source: path,
			Body:   body,
			Tokens: EstimateTokens(body),
		})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ID < out[j].ID })
	return out, nil
}

func isSnippetFile(path string) bool {
	switch strings.ToLower(filepath.Ext(path)) {
	case ".md", ".markdown", ".rst", ".txt":
		return true
	default:
		return false
	}
}

func Pack(snippets []Snippet, budget int) ([]Snippet, error) {
	if budget <= 0 {
		return nil, errors.New("budget must be positive")
	}
	used := 0
	selected := make([]Snippet, 0, len(snippets))
	for _, s := range snippets {
		if s.Tokens == 0 {
			continue
		}
		cost := s.Tokens + headerTokens
		if used+cost > budget {
			continue
		}
		selected = append(selected, s)
		used += cost
	}
	return selected, nil
}

func Render(selected []Snippet, budget int) string {
	var b strings.Builder
	used := 0
	for _, s := range selected {
		used += s.Tokens + headerTokens
	}
	fmt.Fprintf(&b, "CONTEXT budget=%d snippets=%d tokens=%d\n", budget, len(selected), used)
	for _, s := range selected {
		fmt.Fprintf(&b, "\n--- %s (%d tokens) ---\n%s\n", s.ID, s.Tokens, s.Body)
	}
	b.WriteString("\nEND CONTEXT\n")
	return b.String()
}

func FetchSnippet(rawURL string, timeout time.Duration) (Snippet, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return Snippet{}, err
	}
	client := &http.Client{Timeout: timeout}
	resp, err := client.Do(req)
	if err != nil {
		return Snippet{}, err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return Snippet{}, fmt.Errorf("fetch %s: status %s", rawURL, resp.Status)
	}
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxBodyBytes))
	if err != nil {
		return Snippet{}, err
	}
	body := strings.TrimSpace(string(data))
	if body == "" {
		return Snippet{}, errors.New("remote snippet is empty")
	}
	return Snippet{ID: rawURL, Source: rawURL, Body: body, Tokens: EstimateTokens(body)}, nil
}
