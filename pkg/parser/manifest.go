// Package parser provides JSON file parsers for Hytale mod files.
package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"time"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// ManifestParser parses manifest.json files.
type ManifestParser struct{}

// NewManifestParser creates a new manifest parser.
func NewManifestParser() *ManifestParser {
	return &ManifestParser{}
}

// Parse reads and parses a manifest.json file.
func (p *ManifestParser) Parse(path string) (*schema.ModManifest, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading manifest: %w", err)
	}

	var raw schema.RawManifest
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing manifest JSON: %w", err)
	}

	manifest := p.convert(raw)
	manifest.SourcePath = filepath.Dir(path)
	manifest.ParsedAt = time.Now().UTC()

	return manifest, nil
}

// convert transforms a RawManifest to a ModManifest.
func (p *ManifestParser) convert(raw schema.RawManifest) *schema.ModManifest {
	// Convert authors
	authors := make([]schema.Author, len(raw.Authors))
	for i, a := range raw.Authors {
		authors[i] = schema.Author{
			Name:  a.Name,
			Email: a.Email,
			URL:   a.URL,
		}
	}

	// Convert dependencies to slice
	deps := make([]string, 0, len(raw.Dependencies))
	for dep := range raw.Dependencies {
		deps = append(deps, dep)
	}

	optDeps := make([]string, 0, len(raw.OptionalDependencies))
	for dep := range raw.OptionalDependencies {
		optDeps = append(optDeps, dep)
	}

	return &schema.ModManifest{
		Slug:                 toSlug(raw.Name),
		Name:                 raw.Name,
		Version:              raw.Version,
		Description:          raw.Description,
		Authors:              authors,
		Website:              raw.Website,
		Dependencies:         deps,
		OptionalDependencies: optDeps,
		Items:                []schema.Item{},
		Weapons:              []schema.Weapon{},
		Projectiles:          []schema.Projectile{},
		Effects:              []schema.Effect{},
		Recipes:              []schema.Recipe{},
		Assets:               schema.NewAssetManifest(""),
	}
}

// toSlug converts a mod name to a URL-friendly slug.
// "CustomArrows" -> "custom-arrows"
// "My Awesome Mod" -> "my-awesome-mod"
func toSlug(name string) string {
	// Insert hyphens before uppercase letters (for CamelCase)
	re := regexp.MustCompile(`([a-z])([A-Z])`)
	slug := re.ReplaceAllString(name, `${1}-${2}`)

	// Replace spaces and underscores with hyphens
	slug = strings.ReplaceAll(slug, " ", "-")
	slug = strings.ReplaceAll(slug, "_", "-")

	// Lowercase
	slug = strings.ToLower(slug)

	// Remove any non-alphanumeric characters except hyphens
	re = regexp.MustCompile(`[^a-z0-9-]`)
	slug = re.ReplaceAllString(slug, "")

	// Collapse multiple hyphens
	re = regexp.MustCompile(`-+`)
	slug = re.ReplaceAllString(slug, "-")

	// Trim leading/trailing hyphens
	slug = strings.Trim(slug, "-")

	return slug
}
