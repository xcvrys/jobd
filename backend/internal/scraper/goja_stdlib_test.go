package scraper

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"

	"github.com/dop251/goja"
)

func newTestScraper() *DynamicScraper {
	return NewDynamicScraper("test", "Test", "Test scraper", "", "", "[]")
}

func newTestVM(ctx context.Context, s *DynamicScraper) *goja.Runtime {
	vm := goja.New()
	s.injectFetch(ctx, vm)
	return vm
}

func newDOMVM(s *DynamicScraper) *goja.Runtime {
	vm := goja.New()
	s.injectDOM(vm)
	return vm
}

func TestFetch(t *testing.T) {
	tests := []struct {
		name string
		run  func(t *testing.T)
	}{
		{
			name: "GET succeeds",
			run: func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "text/plain")
					fmt.Fprint(w, "hello world")
				}))
				defer srv.Close()

				vm := newTestVM(context.Background(), newTestScraper())
				val, err := vm.RunString(fmt.Sprintf(`var r = fetch(%q); r.status;`, srv.URL))
				if err != nil {
					t.Fatal(err)
				}
				if val.ToInteger() != 200 {
					t.Fatalf("expected status 200, got %v", val)
				}
			},
		},
		{
			name: "POST with options",
			run: func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPost {
						w.WriteHeader(http.StatusMethodNotAllowed)
						return
					}
					if r.Header.Get("X-Custom") != "yes" {
						w.WriteHeader(http.StatusBadRequest)
						return
					}
					w.WriteHeader(http.StatusCreated)
					fmt.Fprint(w, "created")
				}))
				defer srv.Close()

				vm := newTestVM(context.Background(), newTestScraper())
				val, err := vm.RunString(fmt.Sprintf(`
					var r = fetch(%q, {
						method: "POST",
						headers: { "X-Custom": "yes" },
						body: "payload"
					});
					r.status;
				`, srv.URL))
				if err != nil {
					t.Fatal(err)
				}
				if val.ToInteger() != 201 {
					t.Fatalf("expected status 201, got %v", val)
				}
			},
		},
		{
			name: "non-2xx sets ok=false, no throw",
			run: func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.WriteHeader(http.StatusNotFound)
					fmt.Fprint(w, "not found")
				}))
				defer srv.Close()

				vm := newTestVM(context.Background(), newTestScraper())
				val, err := vm.RunString(fmt.Sprintf(`var r = fetch(%q); [r.status, r.ok];`, srv.URL))
				if err != nil {
					t.Fatalf("expected no throw for non-2xx, got: %v", err)
				}

				arr := val.Export().([]any)
				status := int(arr[0].(int64))
				ok := arr[1].(bool)

				if status != 404 {
					t.Errorf("expected status 404, got %d", status)
				}
				if ok {
					t.Error("expected ok=false for 404")
				}
			},
		},
		{
			name: "network error throws JS exception",
			run: func(t *testing.T) {
				vm := newTestVM(context.Background(), newTestScraper())
				_, err := vm.RunString(`fetch("http://127.0.0.1:1");`)
				if err == nil {
					t.Fatal("expected JS exception for network error, got nil")
				}
			},
		},
		{
			name: "text() returns body",
			run: func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					fmt.Fprint(w, "response body")
				}))
				defer srv.Close()

				vm := newTestVM(context.Background(), newTestScraper())
				val, err := vm.RunString(fmt.Sprintf(`var r = fetch(%q); r.text();`, srv.URL))
				if err != nil {
					t.Fatal(err)
				}
				if val.String() != "response body" {
					t.Errorf("expected 'response body', got %q", val.String())
				}
			},
		},
		{
			name: "json() returns parsed object",
			run: func(t *testing.T) {
				payload := map[string]any{"id": float64(42), "name": "engineer"}
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")
					json.NewEncoder(w).Encode(payload)
				}))
				defer srv.Close()

				vm := newTestVM(context.Background(), newTestScraper())
				val, err := vm.RunString(fmt.Sprintf(`var r = fetch(%q); var d = r.json(); d.id;`, srv.URL))
				if err != nil {
					t.Fatal(err)
				}
				if val.ToInteger() != 42 {
					t.Errorf("expected id=42, got %v", val)
				}
			},
		},
		{
			name: "context cancellation",
			run: func(t *testing.T) {
				started := make(chan struct{})
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					close(started)
					<-r.Context().Done()
				}))
				defer srv.Close()

				ctx, cancel := context.WithCancel(context.Background())
				s := newTestScraper()
				vm := goja.New()
				s.injectFetch(ctx, vm)

				go func() {
					<-started
					cancel()
				}()

				_, err := vm.RunString(fmt.Sprintf(`fetch(%q);`, srv.URL))
				if err == nil {
					t.Fatal("expected error from cancelled context, got nil")
				}
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			tc.run(t)
		})
	}
}

func newFilterVM(s *DynamicScraper, keywords, bannedKeywords, bannedCompanies []string) *goja.Runtime {
	vm := goja.New()
	vm.Set("global", map[string]any{
		"keywords":         keywords,
		"banned_keywords":  bannedKeywords,
		"banned_companies": bannedCompanies,
	})
	s.injectFilter(vm)
	return vm
}

func TestFilterHelpers(t *testing.T) {
	tests := []struct {
		name            string
		keywords        []string
		bannedKeywords  []string
		bannedCompanies []string
		script          string
		want            bool
	}{
		{
			name:     "matchesKeywords returns true when text contains keyword",
			keywords: []string{"engineer"},
			script:   `matchesKeywords("Senior Engineer")`,
			want:     true,
		},
		{
			name:     "matchesKeywords is case-insensitive",
			keywords: []string{"ENGINEER"},
			script:   `matchesKeywords("senior engineer")`,
			want:     true,
		},
		{
			name:     "matchesKeywords returns false when no keyword matches",
			keywords: []string{"designer"},
			script:   `matchesKeywords("Senior Engineer")`,
			want:     false,
		},
		{
			name:     "matchesKeywords returns false when keywords list is empty",
			keywords: []string{},
			script:   `matchesKeywords("Senior Engineer")`,
			want:     false,
		},
		{
			name:           "isBanned returns true when title matches banned_keywords",
			bannedKeywords: []string{"intern"},
			script:         `isBanned("Summer Intern Position", "Acme")`,
			want:           true,
		},
		{
			name:            "isBanned returns true when company matches banned_companies",
			bannedCompanies: []string{"Evil Corp"},
			script:          `isBanned("Engineer", "Evil Corp Ltd")`,
			want:            true,
		},
		{
			name:            "isBanned is case-insensitive on company",
			bannedCompanies: []string{"evil corp"},
			script:          `isBanned("Engineer", "EVIL CORP")`,
			want:            true,
		},
		{
			name:            "isBanned returns false when neither matches",
			bannedKeywords:  []string{"intern"},
			bannedCompanies: []string{"Evil Corp"},
			script:          `isBanned("Senior Engineer", "Good Company")`,
			want:            false,
		},
		{
			name:           "shouldSaveJob returns true when keyword matches and not banned",
			keywords:       []string{"engineer"},
			bannedKeywords: []string{"intern"},
			script:         `shouldSaveJob("Senior Engineer", "Good Company")`,
			want:           true,
		},
		{
			name:           "shouldSaveJob returns false when banned",
			keywords:       []string{"engineer"},
			bannedKeywords: []string{"senior"},
			script:         `shouldSaveJob("Senior Engineer", "Good Company")`,
			want:           false,
		},
		{
			name:     "shouldSaveJob returns false when no keyword matches",
			keywords: []string{"designer"},
			script:   `shouldSaveJob("Senior Engineer", "Good Company")`,
			want:     false,
		},
		{
			name:           "isBanned is case-insensitive via banned_keywords title path",
			bannedKeywords: []string{"INTERN"},
			script:         `isBanned("Summer intern", "Acme")`,
			want:           true,
		},
		{
			name:            "shouldSaveJob returns false when company is banned",
			keywords:        []string{"engineer"},
			bannedCompanies: []string{"Evil Corp"},
			script:          `shouldSaveJob("Senior Engineer", "Evil Corp")`,
			want:            false,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vm := newFilterVM(newTestScraper(), tc.keywords, tc.bannedKeywords, tc.bannedCompanies)
			val, err := vm.RunString(tc.script)
			if err != nil {
				t.Fatalf("script error: %v", err)
			}
			got, ok := val.Export().(bool)
			if !ok {
				t.Fatalf("expected bool result, got %T: %v", val.Export(), val.Export())
			}
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func newBuiltinsVM(s *DynamicScraper) *goja.Runtime {
	vm := goja.New()
	s.injectBuiltins(vm)
	return vm
}

func TestBuiltins(t *testing.T) {
	tests := []struct {
		name   string
		script string
		want   any
	}{
		{
			name:   "encodeURIComponent encodes spaces as %20",
			script: `encodeURIComponent("hello world")`,
			want:   "hello%20world",
		},
		{
			name:   "encodeURIComponent encodes special characters",
			script: `encodeURIComponent("a?b&c=d")`,
			want:   "a%3Fb%26c%3Dd",
		},
		{
			name:   "encodeURIComponent encodes & and = characters",
			script: `encodeURIComponent("a&b=c")`,
			want:   "a%26b%3Dc",
		},
		{
			name:   "decodeURIComponent decodes percent-encoded string",
			script: `decodeURIComponent("hello%20world")`,
			want:   "hello world",
		},
		{
			name:   "decodeURIComponent returns original string on invalid input",
			script: `decodeURIComponent("invalid%ZZ")`,
			want:   "invalid%ZZ",
		},
		{
			name:   "sha256 returns correct hex hash",
			script: `sha256("test")`,
			want:   "9f86d081884c7d659a2feaa0c55ad015a3bf4f1b2b0b822cd15d6c15b0f00a08",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vm := newBuiltinsVM(newTestScraper())
			val, err := vm.RunString(tc.script)
			if err != nil {
				t.Fatalf("script error: %v", err)
			}
			got := val.Export()
			if got != tc.want {
				t.Errorf("got %v, want %v", got, tc.want)
			}
		})
	}
}

func TestExtractDOM(t *testing.T) {
	const doc = `<html><body>
		<a href="/a" class="link">Alpha</a>
		<a href="/b" class="link">Beta</a>
		<a href="/c">Gamma</a>
		<img src="img.png" alt="photo">
		<span class="item" data-id="1">one</span>
		<span class="item">two</span>
		<span class="item" data-id="3">three</span>
	</body></html>`

	tests := []struct {
		name   string
		script string
		want   any
	}{
		{
			name:   "extractAll returns all text matches",
			script: `extractAll(doc, ".item")`,
			want:   []string{"one", "two", "three"},
		},
		{
			name:   "extractAll returns empty slice on no match",
			script: `extractAll(doc, ".missing")`,
			want:   []string{},
		},
		{
			name:   "extractAttr returns attribute of first match",
			script: `extractAttr(doc, "a.link", "href")`,
			want:   "/a",
		},
		{
			name:   "extractAttr returns empty string when attribute absent",
			script: `extractAttr(doc, "img", "data-nope")`,
			want:   "",
		},
		{
			name:   "extractAllAttrs returns values skipping absent",
			script: `extractAllAttrs(doc, ".item", "data-id")`,
			want:   []string{"1", "3"},
		},
		{
			name:   "extractLinks returns raw hrefs when baseURL is empty",
			script: `extractLinks(doc, "a.link", "")`,
			want:   []string{"/a", "/b"},
		},
		{
			name:   "extractLinks resolves hrefs against baseURL",
			script: `extractLinks(doc, "a.link", "https://example.com")`,
			want:   []string{"https://example.com/a", "https://example.com/b"},
		},
		{
			name:   "extractLinks returns empty slice on no match",
			script: `extractLinks(doc, ".missing", "")`,
			want:   []string{},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			vm := newDOMVM(newTestScraper())
			vm.Set("doc", doc)
			val, err := vm.RunString(tc.script)
			if err != nil {
				t.Fatalf("script error: %v", err)
			}
			got := val.Export()
			if !reflect.DeepEqual(got, tc.want) {
				t.Errorf("got %#v, want %#v", got, tc.want)
			}
		})
	}
}
