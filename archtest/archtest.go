package archtest

import (
	"fmt"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"sort"
	"strings"
)

// Rule forbids imports matching ImportPrefix under packages whose relative
// path matches any of PackageGlobs (slash-separated path.Match patterns
// against the directory containing the .go file, or the file's top-level
// directory name when Globs is empty and TopDir is set).
type Rule struct {
	// Name is included in violation messages.
	Name string
	// PackageGlobs match filepath.ToSlash(relDir) with path.Match semantics
	// (e.g. "controller", "controller/*", "tools/*"). Empty + TopDir uses TopDir.
	PackageGlobs []string
	// TopDir, when PackageGlobs is empty, matches files whose first path
	// segment equals TopDir (e.g. "controller", "service").
	TopDir string
	// ImportPrefixes lists forbidden import path prefixes (exact or prefix+/).
	ImportPrefixes []string
	// ImportExact lists forbidden exact import paths.
	ImportExact []string
}

// Options configures a layering check run.
type Options struct {
	// ModuleRoot is the filesystem path to the module under test (required).
	ModuleRoot string
	// ModulePath is the Go module path (e.g. from go.mod). When empty, Read
	// from ModuleRoot/go.mod.
	ModulePath string
	// EntryGlobs are convenience globs treated as entry packages that must not
	// import ModulePath+"/repository" (and repository subpackages). Examples:
	// "controller", "controller/*", "tools", "cmd".
	EntryGlobs []string
	// Rules are additional forbidden-import rules. When empty and EntryGlobs
	// is also empty, Validate fails.
	Rules []Rule
	// SkipDirs are directory base names to skip while walking (default:
	// .git, vendor, testdata, node_modules).
	SkipDirs []string
	// IncludeTests includes *_test.go files when true.
	IncludeTests bool
	// Allowlist maps "relpath\x00importpath" pairs that are tolerated.
	Allowlist map[string]bool
}

// Violation is one forbidden import.
type Violation struct {
	File string
	Imp  string
	Rule string
}

func (v Violation) String() string {
	return fmt.Sprintf("%s imports %q: %s", v.File, v.Imp, v.Rule)
}

// Validate checks that Options is usable.
func (o Options) Validate() error {
	if strings.TrimSpace(o.ModuleRoot) == "" {
		return fmt.Errorf("archtest: ModuleRoot is required")
	}
	if len(o.EntryGlobs) == 0 && len(o.Rules) == 0 {
		return fmt.Errorf("archtest: EntryGlobs or Rules required")
	}
	return nil
}

// DefaultServiceRules returns layering rules for the common controller/service/repository/domain layout for ModulePath:
// service must not import gin; repository must not import service/controller;
// domain must not import gin/gorm/redis/wire.
func DefaultServiceRules(modulePath string) []Rule {
	return []Rule{
		{
			Name:           "service must not import gin",
			TopDir:         "service",
			ImportExact:    []string{"github.com/gin-gonic/gin"},
			ImportPrefixes: []string{"github.com/gin-gonic/gin/"},
		},
		{
			Name:           "repository must not import service/controller",
			TopDir:         "repository",
			ImportPrefixes: []string{modulePath + "/service", modulePath + "/controller"},
		},
		{
			Name:   "domain must not import gin/gorm/redis/wire",
			TopDir: "domain",
			ImportExact: []string{
				"github.com/gin-gonic/gin",
				"github.com/google/wire",
			},
			ImportPrefixes: []string{
				"github.com/gin-gonic/gin/",
				"gorm.io/",
				"github.com/redis/go-redis",
				"github.com/google/wire/",
			},
		},
	}
}

// Run walks ModuleRoot and returns layering violations.
func Run(opts Options) ([]Violation, error) {
	if err := opts.Validate(); err != nil {
		return nil, err
	}
	root := filepath.Clean(opts.ModuleRoot)
	mod := opts.ModulePath
	if mod == "" {
		var err error
		mod, err = readModulePath(root)
		if err != nil {
			return nil, err
		}
	}

	skip := opts.SkipDirs
	if len(skip) == 0 {
		skip = []string{".git", "vendor", "testdata", "node_modules"}
	}
	skipSet := map[string]bool{}
	for _, d := range skip {
		skipSet[d] = true
	}

	rules := append([]Rule(nil), opts.Rules...)
	if len(opts.EntryGlobs) > 0 {
		rules = append(rules, Rule{
			Name:           "entry must not import repository",
			PackageGlobs:   append([]string(nil), opts.EntryGlobs...),
			ImportPrefixes: []string{mod + "/repository"},
		})
	}

	files, err := collectGoFiles(root, skipSet, opts.IncludeTests)
	if err != nil {
		return nil, err
	}

	allow := opts.Allowlist
	if allow == nil {
		allow = map[string]bool{}
	}

	var violations []Violation
	for _, f := range files {
		for _, rule := range rules {
			if !matchRule(f, rule) {
				continue
			}
			for _, imp := range f.imports {
				if !forbidden(imp, rule) {
					continue
				}
				if allow[f.rel+"\x00"+imp] {
					continue
				}
				name := rule.Name
				if name == "" {
					name = "forbidden import"
				}
				violations = append(violations, Violation{File: f.rel, Imp: imp, Rule: name})
			}
		}
	}
	sort.Slice(violations, func(i, j int) bool {
		if violations[i].File != violations[j].File {
			return violations[i].File < violations[j].File
		}
		return violations[i].Imp < violations[j].Imp
	})
	return violations, nil
}

type goFile struct {
	rel     string
	relDir  string
	topDir  string
	imports []string
}

func readModulePath(root string) (string, error) {
	data, err := os.ReadFile(filepath.Join(root, "go.mod")) //nolint:gosec // G304: root is the module root passed by the caller
	if err != nil {
		return "", fmt.Errorf("archtest: read go.mod: %w", err)
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module ")), nil
		}
	}
	return "", fmt.Errorf("archtest: module path not found in go.mod")
}

func collectGoFiles(root string, skipDirs map[string]bool, includeTests bool) ([]goFile, error) {
	var out []goFile
	fset := token.NewFileSet()
	err := filepath.Walk(root, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			if skipDirs[info.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(path, ".go") {
			return nil
		}
		base := filepath.Base(path)
		if base == "wire_gen.go" {
			return nil
		}
		if !includeTests && strings.HasSuffix(base, "_test.go") {
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		parts := strings.Split(rel, "/")
		f, perr := parser.ParseFile(fset, path, nil, parser.ImportsOnly)
		if perr != nil {
			return nil //nolint:nilerr // unparsable files are skipped; the compiler reports them
		}
		gf := goFile{
			rel:    rel,
			relDir: filepath.ToSlash(filepath.Dir(rel)),
			topDir: parts[0],
		}
		if gf.relDir == "." {
			gf.relDir = ""
		}
		for _, imp := range f.Imports {
			gf.imports = append(gf.imports, strings.Trim(imp.Path.Value, `"`))
		}
		out = append(out, gf)
		return nil
	})
	return out, err
}

func matchRule(f goFile, rule Rule) bool {
	if len(rule.PackageGlobs) > 0 {
		for _, g := range rule.PackageGlobs {
			if matchGlob(g, f.relDir) || matchGlob(g, f.topDir) {
				return true
			}
			// Also allow globs like "controller/*" against "controller/user".
			if matchGlob(g, f.relDir) {
				return true
			}
		}
		return false
	}
	if rule.TopDir != "" {
		return f.topDir == rule.TopDir
	}
	return false
}

func matchGlob(pattern, name string) bool {
	ok, err := filepath.Match(pattern, name)
	return err == nil && ok
}

func forbidden(imp string, rule Rule) bool {
	for _, exact := range rule.ImportExact {
		if imp == exact {
			return true
		}
	}
	for _, p := range rule.ImportPrefixes {
		if imp == p || strings.HasPrefix(imp, p+"/") {
			return true
		}
	}
	return false
}
