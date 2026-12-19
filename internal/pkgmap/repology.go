package pkgmap

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/ycftbwc/rpac/internal/ir"
)

const (
	defaultRepologyBase = "https://repology.org"
	defaultRepologyTTL  = 7 * 24 * time.Hour
	minRequestInterval  = 1 * time.Second
)

// RepologyClient resolves cross-distro package names via Repology API v1
// with compliant User-Agent, 1 req/sec rate limit, and local disk cache.
type RepologyClient struct {
	BaseURL    string
	UserAgent  string
	CachePath  string
	TTL        time.Duration
	HTTPClient *http.Client

	mu      sync.Mutex
	lastReq time.Time
	cache   map[string]cacheEntry
	loaded  bool
}

type cacheEntry struct {
	Name      string    `json:"name"`
	FetchedAt time.Time `json:"fetched_at"`
}

type repologyPkg struct {
	Repo        string `json:"repo"`
	BinName     string `json:"binname"`
	SrcName     string `json:"srcname"`
	VisibleName string `json:"visiblename"`
	Status      string `json:"status"`
}

// DefaultRepologyCachePath returns ~/.cache/rpac/repology.json (respecting XDG_CACHE_HOME).
func DefaultRepologyCachePath() string {
	if xdg := os.Getenv("XDG_CACHE_HOME"); xdg != "" {
		return filepath.Join(xdg, "rpac", "repology.json")
	}
	home, err := os.UserHomeDir()
	if err != nil {
		return filepath.Join(".cache", "rpac", "repology.json")
	}
	return filepath.Join(home, ".cache", "rpac", "repology.json")
}

// NewRepologyClient constructs a Repology client with compliant defaults.
func NewRepologyClient(version string) *RepologyClient {
	if version == "" {
		version = "dev"
	}
	return &RepologyClient{
		BaseURL:   defaultRepologyBase,
		UserAgent: fmt.Sprintf("rpac/%s (+https://github.com/ycftbwc/rpac/issues)", version),
		CachePath: DefaultRepologyCachePath(),
		TTL:       defaultRepologyTTL,
		HTTPClient: &http.Client{
			Timeout: 6 * time.Second,
		},
	}
}

// RepologyRepo maps an ir.Family to a representative Repology repository ID.
func RepologyRepo(f ir.Family) string {
	switch f {
	case ir.FamilyArch:
		return "arch"
	case ir.FamilyDebian:
		return "debian_stable"
	case ir.FamilyFedora:
		return "fedora_41"
	case ir.FamilySUSE:
		return "opensuse_tumbleweed"
	case ir.FamilyAlpine:
		return "alpine_edge"
	case ir.FamilyVoid:
		return "void_x86_64"
	case ir.FamilyGentoo:
		return "gentoo"
	case ir.FamilyBSD:
		return "freebsd"
	case ir.FamilyMacOS:
		return "homebrew"
	case ir.FamilyNix:
		return "nix_unstable"
	default:
		return ""
	}
}

// Resolve looks up pkg from srcFamily in dstFamily via Repology (cached locally).
func (c *RepologyClient) Resolve(pkg string, srcFamily, dstFamily ir.Family) (string, bool) {
	srcRepo := RepologyRepo(srcFamily)
	dstRepo := RepologyRepo(dstFamily)
	if srcRepo == "" || dstRepo == "" || pkg == "" {
		return "", false
	}

	key := srcRepo + ":" + pkg + "->" + dstRepo
	c.mu.Lock()
	c.ensureCacheLocked()
	if ent, ok := c.cache[key]; ok && time.Since(ent.FetchedAt) < c.ttl() {
		c.mu.Unlock()
		if ent.Name == "" {
			return "", false
		}
		return ent.Name, true
	}
	c.mu.Unlock()

	pkgs, err := c.fetchProjectBy(srcRepo, "binname", pkg)
	if err != nil || len(pkgs) == 0 {
		pkgs, err = c.fetchProjectBy(srcRepo, "srcname", pkg)
	}
	if err != nil || len(pkgs) == 0 {
		pkgs, err = c.fetchProject(pkg)
	}
	if err != nil || len(pkgs) == 0 {
		c.storeCache(key, "")
		return "", false
	}

	name := pickBestRepoName(pkgs, dstRepo)
	c.storeCache(key, name)
	if name == "" {
		return "", false
	}
	return name, true
}

func (c *RepologyClient) ttl() time.Duration {
	if c.TTL <= 0 {
		return defaultRepologyTTL
	}
	return c.TTL
}

func (c *RepologyClient) baseURL() string {
	b := strings.TrimRight(c.BaseURL, "/")
	if b == "" {
		return defaultRepologyBase
	}
	return b
}

func (c *RepologyClient) client() *http.Client {
	if c.HTTPClient != nil {
		return c.HTTPClient
	}
	return http.DefaultClient
}

func (c *RepologyClient) rateLimit() {
	c.mu.Lock()
	wait := minRequestInterval - time.Since(c.lastReq)
	if wait > 0 {
		c.mu.Unlock()
		time.Sleep(wait)
		c.mu.Lock()
	}
	c.lastReq = time.Now()
	c.mu.Unlock()
}

func (c *RepologyClient) fetchProjectBy(repo, nameType, name string) ([]repologyPkg, error) {
	q := url.Values{}
	q.Set("repo", repo)
	q.Set("name_type", nameType)
	q.Set("name", name)
	q.Set("target_page", "api_v1_project")
	u := c.baseURL() + "/tools/project-by?" + q.Encode()
	return c.getJSONPackages(u)
}

func (c *RepologyClient) fetchProject(name string) ([]repologyPkg, error) {
	u := c.baseURL() + "/api/v1/project/" + url.PathEscape(name)
	return c.getJSONPackages(u)
}

func (c *RepologyClient) getJSONPackages(u string) ([]repologyPkg, error) {
	c.rateLimit()
	req, err := http.NewRequest(http.MethodGet, u, nil)
	if err != nil {
		return nil, err
	}
	if c.UserAgent != "" {
		req.Header.Set("User-Agent", c.UserAgent)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.client().Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("repology HTTP %d", resp.StatusCode)
	}
	var pkgs []repologyPkg
	if err := json.NewDecoder(resp.Body).Decode(&pkgs); err != nil {
		return nil, err
	}
	return pkgs, nil
}

func pickBestRepoName(pkgs []repologyPkg, targetRepo string) string {
	// Prefer non-ignored entries in the exact target repo.
	fallback := ""
	for _, p := range pkgs {
		if p.Repo != targetRepo {
			continue
		}
		name := p.BinName
		if name == "" {
			name = p.VisibleName
		}
		if name == "" {
			name = p.SrcName
		}
		if name == "" {
			continue
		}
		if p.Status == "newest" || p.Status == "rolling" || p.Status == "devel" {
			return name
		}
		if fallback == "" && p.Status != "ignored" && p.Status != "legacy" {
			fallback = name
		}
	}
	return fallback
}

func (c *RepologyClient) ensureCacheLocked() {
	if c.loaded {
		return
	}
	c.loaded = true
	c.cache = make(map[string]cacheEntry)
	if c.CachePath == "" {
		return
	}
	data, err := os.ReadFile(c.CachePath)
	if err != nil {
		return
	}
	_ = json.Unmarshal(data, &c.cache)
}

func (c *RepologyClient) storeCache(key, val string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.ensureCacheLocked()
	c.cache[key] = cacheEntry{Name: val, FetchedAt: time.Now()}
	if c.CachePath == "" {
		return
	}
	if err := os.MkdirAll(filepath.Dir(c.CachePath), 0o755); err != nil {
		return
	}
	if data, err := json.Marshal(c.cache); err == nil {
		_ = os.WriteFile(c.CachePath, data, 0o644)
	}
}
