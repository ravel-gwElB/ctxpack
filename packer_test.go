package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestEstimateTokens(t *testing.T) {
	if got := EstimateTokens("   "); got != 0 {
		t.Fatalf("empty estimate = %d, want 0", got)
	}
	if got := EstimateTokens("abcd"); got != 1 {
		t.Fatalf("estimate = %d, want 1", got)
	}
}

func TestLoadDir(t *testing.T) {
	root := t.TempDir()
	if err := os.Mkdir(filepath.Join(root, "sub"), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(root, ".hidden"), 0o755); err != nil {
		t.Fatal(err)
	}
	files := map[string]string{
		"b.txt":         "second",
		"sub/a.md":      "first",
		"skip.json":     "{}",
		".hidden/x.txt": "hidden",
		"empty.txt":     "   ",
	}
	for name, body := range files {
		path := filepath.Join(root, name)
		if err := os.WriteFile(path, []byte(body), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	got, err := LoadDir(root)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 {
		t.Fatalf("len = %d, want 2", len(got))
	}
	if got[0].ID != "b.txt" || got[1].ID != "sub/a.md" {
		t.Fatalf("unexpected ids: %+v", got)
	}
}

func TestPack(t *testing.T) {
	snippets := []Snippet{
		{ID: "a", Tokens: 10},
		{ID: "b", Tokens: 40},
		{ID: "c", Tokens: 5},
	}
	got, err := Pack(snippets, 32)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].ID != "a" || got[1].ID != "c" {
		t.Fatalf("unexpected selection: %+v", got)
	}
	if _, err := Pack(snippets, 0); err == nil {
		t.Fatal("expected budget error")
	}
}

func TestRender(t *testing.T) {
	out := Render([]Snippet{{ID: "a.txt", Body: "hello", Tokens: 2}}, 64)
	for _, want := range []string{"budget=64", "a.txt", "hello", "END CONTEXT"} {
		if !strings.Contains(out, want) {
			t.Fatalf("output missing %q: %s", want, out)
		}
	}
}

func TestFetchSnippet(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/missing" {
			http.NotFound(w, r)
			return
		}
		_, _ = w.Write([]byte("remote body"))
	}))
	defer server.Close()

	got, err := FetchSnippet(server.URL+"/snippet.txt", time.Second)
	if err != nil {
		t.Fatal(err)
	}
	if got.Body != "remote body" || got.Tokens == 0 {
		t.Fatalf("unexpected snippet: %+v", got)
	}
	if _, err := FetchSnippet(server.URL+"/missing", time.Second); err == nil {
		t.Fatal("expected status error")
	}
}
