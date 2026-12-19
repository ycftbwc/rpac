package pkgmap

import (
	_ "embed"
	"strings"

	"github.com/ycftbwc/rpac/internal/ir"
)

//go:embed db.tsv
var embeddedDB string

// Row represents one cross-ecosystem mapping record loaded from db.tsv.
type Row map[string]string

// Mapper translates package names across ecosystem families using 4 tiers:
// Tier 0: user overrides, Tier 1: embedded db.tsv, Tier 2: heuristics, Tier 3: Repology (opt-in).
type Mapper struct {
	cols      []string
	rows      []Row
	byColName map[string]map[string]Row // col -> pkgName -> first matching row
	overrides map[string]string
	repology  *RepologyClient
}

// Options configures optional Mapper behaviors.
type Options struct {
	Overrides map[string]string
	Repology  *RepologyClient
}

// New parses the embedded db.tsv and returns a ready Mapper.
func New(opts Options) *Mapper {
	m := &Mapper{
		byColName: make(map[string]map[string]Row),
		overrides: opts.Overrides,
		repology:  opts.Repology,
	}
	m.loadTSV(embeddedDB)
	return m
}

func (m *Mapper) loadTSV(data string) {
	lines := strings.Split(data, "\n")
	for _, raw := range lines {
		line := strings.TrimSpace(raw)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		fields := strings.Split(line, "\t")
		if m.cols == nil {
			m.cols = make([]string, len(fields))
			for i, c := range fields {
				col := strings.TrimSpace(c)
				m.cols[i] = col
				m.byColName[col] = make(map[string]Row)
			}
			continue
		}
		if len(fields) != len(m.cols) {
			continue
		}
		row := make(Row, len(m.cols))
		for i, c := range m.cols {
			val := strings.TrimSpace(fields[i])
			row[c] = val
		}
		m.rows = append(m.rows, row)
		for _, c := range m.cols {
			val := row[c]
			if val == "" || val == "-" || strings.HasPrefix(val, "@skip:") || strings.Contains(val, "+") {
				continue
			}
			if _, exists := m.byColName[c][val]; !exists {
				m.byColName[c][val] = row
			}
		}
	}
}

// Columns returns the ecosystem columns loaded from db.tsv.
func (m *Mapper) Columns() []string {
	out := make([]string, len(m.cols))
	copy(out, m.cols)
	return out
}

// RowCount returns the number of curated package mapping rows.
func (m *Mapper) RowCount() int {
	return len(m.rows)
}

// Rows returns a copy of all loaded mapping rows.
func (m *Mapper) Rows() []Row {
	out := make([]Row, len(m.rows))
	copy(out, m.rows)
	return out
}

// MapPackages translates a slice of package names from srcFamily to dstFamily.
// Returns the flattened target package slice and detailed mapping records for changed/skipped entries.
func (m *Mapper) MapPackages(pkgs []string, srcFamily, dstFamily ir.Family, online bool) ([]string, []ir.PkgMapping) {
	if len(pkgs) == 0 {
		return nil, nil
	}
	var out []string
	var records []ir.PkgMapping
	for _, pkg := range pkgs {
		targets, rec := m.MapOne(pkg, srcFamily, dstFamily, online)
		out = append(out, targets...)
		if rec != nil {
			records = append(records, *rec)
		}
	}
	return out, records
}

// MapOne translates a single package name across families.
// A nil *ir.PkgMapping means the name passed through unchanged.
func (m *Mapper) MapOne(pkg string, srcFamily, dstFamily ir.Family, online bool) ([]string, *ir.PkgMapping) {
	if shouldPassThrough(pkg) {
		return []string{pkg}, nil
	}

	// Tier 0: user override (always wins, even within same family).
	if m.overrides != nil {
		if ov, ok := m.overrides[pkg]; ok {
			targets, note := expandValue(ov)
			if len(targets) == 0 {
				return nil, &ir.PkgMapping{Source: pkg, Tier: "skip", Note: note}
			}
			return targets, &ir.PkgMapping{Source: pkg, Targets: targets, Tier: "override", Note: note}
		}
	}

	// Same ecosystem: keep exact package name.
	if srcFamily == dstFamily {
		return []string{pkg}, nil
	}

	srcCol := srcFamily.PkgMapColumn()
	dstCol := dstFamily.PkgMapColumn()

	// Tier 1: curated bidirectional embedded TSV.
	if dstCol != "" {
		if row, ok := m.findRow(pkg, srcCol); ok {
			if targetVal, has := row[dstCol]; has && targetVal != "" && targetVal != "-" {
				if strings.HasPrefix(targetVal, "@skip:") {
					reason := strings.TrimSpace(strings.TrimPrefix(targetVal, "@skip:"))
					return nil, &ir.PkgMapping{Source: pkg, Tier: "skip", Note: reason}
				}
				targets, _ := expandValue(targetVal)
				if len(targets) == 1 && targets[0] == pkg {
					return targets, nil
				}
				if len(targets) > 0 {
					return targets, &ir.PkgMapping{Source: pkg, Targets: targets, Tier: "db"}
				}
			}
		}
	}

	// Tier 3 (opt-in online): Repology resolves real cross-distro names before heuristics guess.
	if online && m.repology != nil && srcCol != "" && dstCol != "" {
		if resolved, ok := m.repology.Resolve(pkg, srcFamily, dstFamily); ok && resolved != "" {
			if resolved == pkg {
				return []string{pkg}, nil
			}
			return []string{resolved}, &ir.PkgMapping{Source: pkg, Targets: []string{resolved}, Tier: "repology"}
		}
	}

	// Tier 2: safe naming-convention heuristics.
	if dst, note, ok := applyHeuristic(pkg, srcFamily, dstFamily); ok && dst != pkg {
		return []string{dst}, &ir.PkgMapping{Source: pkg, Targets: []string{dst}, Tier: "heuristic", Note: note}
	}

	return []string{pkg}, nil
}

// LookupAll returns the curated mapping row matching pkg in any ecosystem column (or srcCol first).
func (m *Mapper) LookupAll(pkg string, srcFamily ir.Family) (Row, bool) {
	return m.findRow(pkg, srcFamily.PkgMapColumn())
}

func (m *Mapper) findRow(pkg, srcCol string) (Row, bool) {
	if srcCol != "" {
		if idx, ok := m.byColName[srcCol]; ok {
			if row, found := idx[pkg]; found {
				return row, true
			}
		}
	}
	// Fallback search across all columns so universal/unknown frontends (e.g. brew/nix/winget) still resolve.
	for _, c := range m.cols {
		if c == srcCol {
			continue
		}
		if row, found := m.byColName[c][pkg]; found {
			return row, true
		}
	}
	return nil, false
}

func expandValue(val string) ([]string, string) {
	val = strings.TrimSpace(val)
	if val == "" || val == "-" {
		return nil, ""
	}
	if strings.HasPrefix(val, "@skip:") {
		return nil, strings.TrimSpace(strings.TrimPrefix(val, "@skip:"))
	}
	parts := strings.Split(val, "+")
	var out []string
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			out = append(out, p)
		}
	}
	return out, ""
}

func shouldPassThrough(pkg string) bool {
	if pkg == "" {
		return true
	}
	// Do not mangle paths, URLs, package groups, or local archive filenames.
	if strings.HasPrefix(pkg, "/") || strings.HasPrefix(pkg, "./") || strings.HasPrefix(pkg, "../") ||
		strings.HasPrefix(pkg, "@") || strings.Contains(pkg, "://") || strings.Contains(pkg, "/") {
		return true
	}
	lower := strings.ToLower(pkg)
	for _, ext := range []string{".deb", ".rpm", ".pkg.tar.zst", ".pkg.tar.xz", ".apk", ".xbps", ".flatpak", ".snap"} {
		if strings.HasSuffix(lower, ext) {
			return true
		}
	}
	return false
}

func applyHeuristic(pkg string, src, dst ir.Family) (string, string, bool) {
	// Only apply heuristics between well-known Linux families.
	switch dst {
	case ir.FamilyDebian, ir.FamilyArch, ir.FamilyFedora, ir.FamilySUSE, ir.FamilyAlpine, ir.FamilyVoid, ir.FamilyGentoo:
	default:
		return "", "", false
	}

	// python3-foo <-> python-foo (Arch uses python-*).
	if strings.HasPrefix(pkg, "python3-") && dst == ir.FamilyArch {
		return "python-" + strings.TrimPrefix(pkg, "python3-"), "heuristic: python3-* -> python-*", true
	}
	if strings.HasPrefix(pkg, "python-") && src == ir.FamilyArch &&
		(dst == ir.FamilyDebian || dst == ir.FamilyFedora || dst == ir.FamilySUSE || dst == ir.FamilyVoid) {
		return "python3-" + strings.TrimPrefix(pkg, "python-"), "heuristic: python-* -> python3-*", true
	}

	// *-dev <-> *-devel (and stripped on Arch where headers ship inside the main package).
	if strings.HasSuffix(pkg, "-dev") && len(pkg) > 4 {
		base := strings.TrimSuffix(pkg, "-dev")
		switch dst {
		case ir.FamilyFedora, ir.FamilySUSE, ir.FamilyVoid:
			return base + "-devel", "heuristic: *-dev -> *-devel", true
		case ir.FamilyArch:
			return base, "heuristic: headers included in main Arch package", true
		}
	}
	if strings.HasSuffix(pkg, "-devel") && len(pkg) > 6 {
		base := strings.TrimSuffix(pkg, "-devel")
		switch dst {
		case ir.FamilyDebian, ir.FamilyAlpine:
			return base + "-dev", "heuristic: *-devel -> *-dev", true
		case ir.FamilyArch:
			return base, "heuristic: headers included in main Arch package", true
		}
	}

	return "", "", false
}
