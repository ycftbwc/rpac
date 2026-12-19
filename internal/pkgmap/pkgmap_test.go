package pkgmap

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/ycftbwc/rpac/internal/ir"
)

func TestEmbeddedDBValidity(t *testing.T) {
	m := New(Options{})
	if m.RowCount() < 180 {
		t.Fatalf("expected >= 180 curated rows, got %d", m.RowCount())
	}
	if len(m.Columns()) != 9 {
		t.Fatalf("expected 9 columns, got %d (%v)", len(m.Columns()), m.Columns())
	}
	lines := strings.Split(embeddedDB, "\n")
	for i, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if len(fields) != 9 {
			t.Errorf("db.tsv line %d has %d columns (want 9): %q", i+1, len(fields), line)
		}
	}
}

func TestBidirectionalMappings(t *testing.T) {
	m := New(Options{})
	cases := []struct {
		pkg  string
		src  ir.Family
		dst  ir.Family
		want []string
		tier string
	}{
		{"build-essential", ir.FamilyDebian, ir.FamilyArch, []string{"base-devel"}, "db"},
		{"base-devel", ir.FamilyArch, ir.FamilyDebian, []string{"build-essential"}, "db"},
		{"build-essential", ir.FamilyDebian, ir.FamilyFedora, []string{"@development-tools"}, "db"},
		{"build-essential", ir.FamilyDebian, ir.FamilyAlpine, []string{"build-base"}, "db"},
		{"build-essential", ir.FamilyDebian, ir.FamilyBSD, []string{"gmake", "gcc"}, "db"},
		{"libssl-dev", ir.FamilyDebian, ir.FamilyArch, []string{"openssl"}, "db"},
		{"libssl-dev", ir.FamilyDebian, ir.FamilyFedora, []string{"openssl-devel"}, "db"},
		{"libssl-dev", ir.FamilyDebian, ir.FamilySUSE, []string{"libopenssl-devel"}, "db"},
		{"libssl-dev", ir.FamilyDebian, ir.FamilyAlpine, []string{"openssl-dev"}, "db"},
		{"openssl-devel", ir.FamilyFedora, ir.FamilyDebian, []string{"libssl-dev"}, "db"},
		{"python3-venv", ir.FamilyDebian, ir.FamilyArch, nil, "skip"},
		{"software-properties-common", ir.FamilyDebian, ir.FamilyFedora, nil, "skip"},
		{"fd-find", ir.FamilyDebian, ir.FamilyArch, []string{"fd"}, "db"},
		{"dnsutils", ir.FamilyDebian, ir.FamilyAlpine, []string{"bind-tools"}, "db"},
		{"docker.io", ir.FamilyDebian, ir.FamilyFedora, []string{"docker-ce"}, "db"},
		// Heuristics
		{"libfoo-dev", ir.FamilyDebian, ir.FamilyFedora, []string{"libfoo-devel"}, "heuristic"},
		{"libfoo-devel", ir.FamilyFedora, ir.FamilyDebian, []string{"libfoo-dev"}, "heuristic"},
		{"libfoo-dev", ir.FamilyDebian, ir.FamilyArch, []string{"libfoo"}, "heuristic"},
		{"python3-flask", ir.FamilyDebian, ir.FamilyArch, []string{"python-flask"}, "heuristic"},
		{"python-flask", ir.FamilyArch, ir.FamilyDebian, []string{"python3-flask"}, "heuristic"},
		// Pass-through for local files & groups
		{"./foo-dev.deb", ir.FamilyDebian, ir.FamilyArch, []string{"./foo-dev.deb"}, ""},
		{"@development-tools", ir.FamilyFedora, ir.FamilyDebian, []string{"@development-tools"}, ""},
	}
	for _, tc := range cases {
		got, rec := m.MapOne(tc.pkg, tc.src, tc.dst, false)
		if !reflect.DeepEqual(got, tc.want) {
			t.Errorf("MapOne(%q, %s->%s) = %v, want %v", tc.pkg, tc.src, tc.dst, got, tc.want)
		}
		gotTier := ""
		if rec != nil {
			gotTier = rec.Tier
		}
		if gotTier != tc.tier {
			t.Errorf("MapOne(%q, %s->%s) tier = %q, want %q", tc.pkg, tc.src, tc.dst, gotTier, tc.tier)
		}
	}
}

func TestUserOverrideWins(t *testing.T) {
	m := New(Options{Overrides: map[string]string{
		"libssl-dev": "openssl-custom",
		"unwanted":   "@skip:not needed",
	}})
	got, rec := m.MapOne("libssl-dev", ir.FamilyDebian, ir.FamilyArch, false)
	if !reflect.DeepEqual(got, []string{"openssl-custom"}) || rec == nil || rec.Tier != "override" {
		t.Fatalf("unexpected override result: %v, %+v", got, rec)
	}
	got, rec = m.MapOne("unwanted", ir.FamilyDebian, ir.FamilyArch, false)
	if len(got) != 0 || rec == nil || rec.Tier != "skip" {
		t.Fatalf("unexpected skip override: %v, %+v", got, rec)
	}
}

func TestRepologyClientRedirectAndCache(t *testing.T) {
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		if !strings.Contains(r.Header.Get("User-Agent"), "rpac/") {
			t.Errorf("missing compliant User-Agent: %q", r.Header.Get("User-Agent"))
		}
		if r.URL.Path == "/tools/project-by" {
			http.Redirect(w, r, "/api/v1/project/somecoollib", http.StatusFound)
			return
		}
		if r.URL.Path == "/api/v1/project/somecoollib" {
			_ = json.NewEncoder(w).Encode([]repologyPkg{
				{Repo: "arch", BinName: "somecool", Status: "newest"},
				{Repo: "debian_stable", BinName: "libsomecool-dev", Status: "outdated"},
			})
			return
		}
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	cachePath := filepath.Join(t.TempDir(), "repology.json")
	client := &RepologyClient{
		BaseURL:    srv.URL,
		UserAgent:  "rpac/test (+https://github.com/ycftbwc/rpac/issues)",
		CachePath:  cachePath,
		HTTPClient: srv.Client(),
	}

	got, ok := client.Resolve("libsomecool-dev", ir.FamilyDebian, ir.FamilyArch)
	if !ok || got != "somecool" {
		t.Fatalf("Resolve() = (%q, %v), want (somecool, true)", got, ok)
	}
	firstHits := hits
	if firstHits < 2 {
		t.Fatalf("expected redirect + JSON fetch, got %d hits", firstHits)
	}

	// Reload new client backed by same cache file -> zero HTTP hits.
	client2 := &RepologyClient{
		BaseURL:    srv.URL,
		UserAgent:  "rpac/test",
		CachePath:  cachePath,
		HTTPClient: srv.Client(),
	}
	got2, ok2 := client2.Resolve("libsomecool-dev", ir.FamilyDebian, ir.FamilyArch)
	if !ok2 || got2 != "somecool" {
		t.Fatalf("cached Resolve() = (%q, %v), want (somecool, true)", got2, ok2)
	}
	if hits != firstHits {
		t.Fatalf("expected cache hit with no extra HTTP requests, hits went %d -> %d", firstHits, hits)
	}
}
