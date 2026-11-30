package proton

import (
	"fmt"
	"sort"
	"strings"
	"sync"

	"github.com/chainreactors/neutron/protocols"
	"github.com/chainreactors/proton/proton/file"
	"github.com/chainreactors/proton/template"
	"gopkg.in/yaml.v3"
)

// This file is the runtime overlay for the proton command's three kinds of
// content: the built-in templates (found_keys/found_spray), the extension
// deny list (found_filter_ext) and the directory skip list
// (found_filter_dir). The built-in bytes stay in the engine's resource set;
// the layer only holds the instance entries the rule brick writes, and
// Config.Load/ApplyFileFilters merge them on top, with the instance entry
// winning when the identity is the same (template id, extension or directory
// basename).

const (
	// CategoryKeys and CategorySpray are the proton command's -c values.
	CategoryKeys  = "keys"
	CategorySpray = "spray"
)

type templateLayer struct {
	mu   sync.RWMutex
	docs map[string]map[string][]byte // category -> template id -> YAML document
}

var templates templateLayer

// AddInstanceTemplate adds or replaces one instance template. The document is
// a single proton YAML template; its id is the identity. category is the
// command category (keys or spray), not the resource key with the found_
// prefix.
func AddInstanceTemplate(category, id string, doc []byte) error {
	category = normalizeCategory(category)
	id = strings.TrimSpace(id)
	if category == "" || id == "" {
		return fmt.Errorf("proton: instance template needs a category and an id")
	}
	if _, err := parseInstanceTemplate(id, doc); err != nil {
		return err
	}
	templates.mu.Lock()
	defer templates.mu.Unlock()
	if templates.docs == nil {
		templates.docs = make(map[string]map[string][]byte)
	}
	if templates.docs[category] == nil {
		templates.docs[category] = make(map[string][]byte)
	}
	templates.docs[category][id] = append([]byte(nil), doc...)
	return nil
}

// RemoveInstanceTemplate drops one instance template; the built-in template of
// the same id, if any, comes back on the next Load.
func RemoveInstanceTemplate(category, id string) {
	category = normalizeCategory(category)
	id = strings.TrimSpace(id)
	if category == "" || id == "" {
		return
	}
	templates.mu.Lock()
	defer templates.mu.Unlock()
	delete(templates.docs[category], id)
	if len(templates.docs[category]) == 0 {
		delete(templates.docs, category)
	}
}

// SetInstanceTemplates replaces one category's instance templates whole.
func SetInstanceTemplates(category string, next map[string][]byte) error {
	category = normalizeCategory(category)
	if category == "" {
		return fmt.Errorf("proton: instance templates need a category")
	}
	parsed := make(map[string][]byte, len(next))
	for id, doc := range next {
		id = strings.TrimSpace(id)
		if id == "" {
			continue
		}
		if _, err := parseInstanceTemplate(id, doc); err != nil {
			return err
		}
		parsed[id] = append([]byte(nil), doc...)
	}
	templates.mu.Lock()
	defer templates.mu.Unlock()
	if templates.docs == nil {
		templates.docs = make(map[string]map[string][]byte)
	}
	if len(parsed) == 0 {
		delete(templates.docs, category)
	} else {
		templates.docs[category] = parsed
	}
	return nil
}

// InstanceTemplates returns a copy of one category's instance templates.
func InstanceTemplates(category string) map[string][]byte {
	category = normalizeCategory(category)
	templates.mu.RLock()
	defer templates.mu.RUnlock()
	next := make(map[string][]byte, len(templates.docs[category]))
	for id, doc := range templates.docs[category] {
		next[id] = append([]byte(nil), doc...)
	}
	return next
}

// filterLayer holds the instance extension deny entries and directory skip
// entries. Extensions land in the walk-level always-deny list (that is the
// list the proton command's walk consults); directories land in the
// walk-level skip list.
type filterLayer struct {
	mu   sync.RWMutex
	exts map[string]struct{}
	dirs map[string]struct{}
}

var filters filterLayer

// AddInstanceFilterExt adds one extension to the instance deny list. The
// extension is normalized to lower case with a leading dot.
func AddInstanceFilterExt(ext string) {
	ext = normalizeExt(ext)
	if ext == "" {
		return
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	if filters.exts == nil {
		filters.exts = make(map[string]struct{})
	}
	filters.exts[ext] = struct{}{}
}

// RemoveInstanceFilterExt drops one instance extension. A built-in entry of
// the same extension stays in the merged filter set.
func RemoveInstanceFilterExt(ext string) {
	ext = normalizeExt(ext)
	if ext == "" {
		return
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	delete(filters.exts, ext)
}

// SetInstanceFilterExts replaces the instance extension deny list whole.
func SetInstanceFilterExts(exts []string) {
	next := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		if ext = normalizeExt(ext); ext != "" {
			next[ext] = struct{}{}
		}
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	filters.exts = next
}

// InstanceFilterExts returns the instance extension deny list as a sorted
// slice.
func InstanceFilterExts() []string {
	filters.mu.RLock()
	defer filters.mu.RUnlock()
	exts := make([]string, 0, len(filters.exts))
	for ext := range filters.exts {
		exts = append(exts, ext)
	}
	sort.Strings(exts)
	return exts
}

// AddInstanceFilterDir adds one directory basename to the instance skip list.
func AddInstanceFilterDir(name string) {
	name = normalizeDir(name)
	if name == "" {
		return
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	if filters.dirs == nil {
		filters.dirs = make(map[string]struct{})
	}
	filters.dirs[name] = struct{}{}
}

// RemoveInstanceFilterDir drops one instance directory basename.
func RemoveInstanceFilterDir(name string) {
	name = normalizeDir(name)
	if name == "" {
		return
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	delete(filters.dirs, name)
}

// SetInstanceFilterDirs replaces the instance directory skip list whole.
func SetInstanceFilterDirs(dirs []string) {
	next := make(map[string]struct{}, len(dirs))
	for _, name := range dirs {
		if name = normalizeDir(name); name != "" {
			next[name] = struct{}{}
		}
	}
	filters.mu.Lock()
	defer filters.mu.Unlock()
	filters.dirs = next
}

// InstanceFilterDirs returns the instance directory skip list as a sorted
// slice.
func InstanceFilterDirs() []string {
	filters.mu.RLock()
	defer filters.mu.RUnlock()
	dirs := make([]string, 0, len(filters.dirs))
	for name := range filters.dirs {
		dirs = append(dirs, name)
	}
	sort.Strings(dirs)
	return dirs
}

// ApplyFileFilters builds the merged filter configuration from the engine
// resource bytes (found_filter_ext and found_filter_dir) plus the instance
// layer and installs it into the proton file package. The proton command calls
// it before building the scanner/walk; the instance layer is what makes a
// filter added by the rule brick visible on the next call. A nil provider or
// missing resource bytes leave the proton package's defaults in place.
func ApplyFileFilters(provider func(string) []byte) error {
	extData := resourceBytes(provider, "found_filter_ext")
	dirData := resourceBytes(provider, "found_filter_dir")
	if len(extData) == 0 && len(dirData) == 0 {
		return nil
	}

	var cfg file.FilterConfig
	if len(extData) > 0 {
		var groups struct {
			Always     []string `yaml:"always"`
			Executable []string `yaml:"executable"`
			Archive    []string `yaml:"archive"`
			Document   []string `yaml:"document"`
			Misc       []string `yaml:"misc"`
		}
		if err := yaml.Unmarshal(extData, &groups); err != nil {
			return fmt.Errorf("proton: parse found_filter_ext: %w", err)
		}
		cfg.AlwaysDenyExts = extSet(groups.Always)
		cfg.ExecDenyExts = extSet(groups.Executable)
		cfg.ArchiveDenyExts = extSet(groups.Archive)
		cfg.DocDenyExts = extSet(groups.Document)
		cfg.MiscDenyExts = extSet(groups.Misc)
	}
	if len(dirData) > 0 {
		var groups struct {
			Skip []string `yaml:"skip"`
		}
		if err := yaml.Unmarshal(dirData, &groups); err != nil {
			return fmt.Errorf("proton: parse found_filter_dir: %w", err)
		}
		cfg.SkipDirs = dirSet(groups.Skip)
	}

	filters.mu.RLock()
	if len(filters.exts) > 0 {
		if cfg.AlwaysDenyExts == nil {
			cfg.AlwaysDenyExts = make(map[string]struct{})
		}
		for ext := range filters.exts {
			cfg.AlwaysDenyExts[ext] = struct{}{}
		}
	}
	if len(filters.dirs) > 0 {
		if cfg.SkipDirs == nil {
			cfg.SkipDirs = make(map[string]struct{})
		}
		for name := range filters.dirs {
			cfg.SkipDirs[name] = struct{}{}
		}
	}
	filters.mu.RUnlock()

	file.SetFilters(cfg)
	return nil
}

// mergeInstanceTemplates replaces the loaded built-in templates whose id has
// an instance entry and appends the instance templates, before the CLI tag/id
// filters run. It is called by Config.Load.
func mergeInstanceTemplates(tmpls []*template.Template, categories []string, execOpts *protocols.ExecuterOptions) []*template.Template {
	docs := map[string][]byte{}
	templates.mu.RLock()
	for _, category := range categories {
		for id, doc := range templates.docs[normalizeCategory(category)] {
			docs[id] = doc
		}
	}
	templates.mu.RUnlock()
	if len(docs) == 0 {
		return tmpls
	}

	kept := make([]*template.Template, 0, len(tmpls)+len(docs))
	for _, tmpl := range tmpls {
		if tmpl == nil {
			continue
		}
		if _, overridden := docs[tmpl.Id]; overridden {
			continue
		}
		kept = append(kept, tmpl)
	}
	ids := make([]string, 0, len(docs))
	for id := range docs {
		ids = append(ids, id)
	}
	sort.Strings(ids)
	for _, id := range ids {
		tmpl, err := parseInstanceTemplate(id, docs[id])
		if err != nil {
			continue
		}
		if err := tmpl.Compile(execOpts); err != nil {
			continue
		}
		kept = append(kept, tmpl)
	}
	return kept
}

func parseInstanceTemplate(id string, doc []byte) (*template.Template, error) {
	var tmpl template.Template
	if err := yaml.Unmarshal(doc, &tmpl); err != nil {
		return nil, fmt.Errorf("proton: parse instance template %s: %w", id, err)
	}
	if strings.TrimSpace(tmpl.Id) == "" {
		tmpl.Id = id
	}
	if tmpl.Id != id {
		return nil, fmt.Errorf("proton: instance template id %q does not match %q", tmpl.Id, id)
	}
	if len(tmpl.RequestsFile) == 0 {
		return nil, fmt.Errorf("proton: instance template %s has no file requests", id)
	}
	return &tmpl, nil
}

func normalizeCategory(category string) string {
	category = strings.TrimSpace(strings.ToLower(category))
	switch category {
	case "":
		return ""
	case CategoryKeys, CategorySpray:
		return category
	default:
		return ""
	}
}

func normalizeExt(ext string) string {
	ext = strings.TrimSpace(strings.ToLower(ext))
	if ext == "" {
		return ""
	}
	if !strings.HasPrefix(ext, ".") {
		ext = "." + ext
	}
	return ext
}

func normalizeDir(name string) string {
	name = strings.TrimSpace(name)
	name = strings.Trim(name, `/\`)
	if name == "" || name == "." || name == ".." {
		return ""
	}
	return name
}

func resourceBytes(provider func(string) []byte, key string) []byte {
	if provider == nil {
		return nil
	}
	return provider(key)
}

func extSet(exts []string) map[string]struct{} {
	next := make(map[string]struct{}, len(exts))
	for _, ext := range exts {
		if ext = normalizeExt(ext); ext != "" {
			next[ext] = struct{}{}
		}
	}
	return next
}

func dirSet(dirs []string) map[string]struct{} {
	next := make(map[string]struct{}, len(dirs))
	for _, name := range dirs {
		if name = normalizeDir(name); name != "" {
			next[name] = struct{}{}
		}
	}
	return next
}
