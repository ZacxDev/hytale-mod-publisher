package parser

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// ModParser is the main parser that orchestrates all sub-parsers.
type ModParser struct {
	modPath string // Path to the mod directory (containing build.gradle or src/)
	resRoot string // Path to resources root (usually src/main/resources)
}

// NewModParser creates a new mod parser.
// modPath should be the root of the mod directory.
func NewModParser(modPath string) (*ModParser, error) {
	absPath, err := filepath.Abs(modPath)
	if err != nil {
		return nil, fmt.Errorf("resolving path: %w", err)
	}

	// Find resources root
	resRoot := findResourcesRoot(absPath)
	if resRoot == "" {
		return nil, fmt.Errorf("could not find resources directory in %s", absPath)
	}

	return &ModParser{
		modPath: absPath,
		resRoot: resRoot,
	}, nil
}

// findResourcesRoot locates the resources directory within a mod.
func findResourcesRoot(modPath string) string {
	// Standard Gradle layout
	candidates := []string{
		filepath.Join(modPath, "src", "main", "resources"),
		filepath.Join(modPath, "resources"),
		modPath, // Might be pointed directly at resources
	}

	for _, candidate := range candidates {
		// Check for manifest.json as indicator
		manifestPath := filepath.Join(candidate, "manifest.json")
		if _, err := os.Stat(manifestPath); err == nil {
			return candidate
		}
	}

	return ""
}

// Parse parses the entire mod and returns a ModManifest.
func (p *ModParser) Parse() (*schema.ModManifest, error) {
	// Parse manifest first
	manifestParser := NewManifestParser()
	manifestPath := filepath.Join(p.resRoot, "manifest.json")

	manifest, err := manifestParser.Parse(manifestPath)
	if err != nil {
		return nil, fmt.Errorf("parsing manifest: %w", err)
	}

	// Set the resources root for asset resolution
	manifest.SourcePath = p.resRoot

	// Parse items, weapons, and recipes
	itemParser := NewItemParser(p.resRoot)
	items, weapons, recipes, err := itemParser.ParseAll()
	if err != nil {
		return nil, fmt.Errorf("parsing items: %w", err)
	}
	manifest.Items = items
	manifest.Weapons = weapons
	manifest.Recipes = recipes

	// Parse projectiles
	projParser := NewProjectileParser(p.resRoot)
	projectiles, err := projParser.ParseAll()
	if err != nil {
		return nil, fmt.Errorf("parsing projectiles: %w", err)
	}
	manifest.Projectiles = projectiles

	// Parse effects
	effectParser := NewEffectParser(p.resRoot)
	effects, err := effectParser.ParseAll()
	if err != nil {
		return nil, fmt.Errorf("parsing effects: %w", err)
	}
	manifest.Effects = effects

	// Link projectile damage to weapons
	p.linkProjectileDamage(manifest)

	// Check for logo
	logoPath := filepath.Join(p.modPath, "logo.png")
	if _, err := os.Stat(logoPath); err == nil {
		manifest.LogoURL = logoPath
	}

	return manifest, nil
}

// linkProjectileDamage copies projectile damage into weapon damage profiles.
func (p *ModParser) linkProjectileDamage(manifest *schema.ModManifest) {
	// Build projectile lookup
	projMap := make(map[string]*schema.Projectile)
	for i := range manifest.Projectiles {
		proj := &manifest.Projectiles[i]
		projMap[proj.ID] = proj
	}

	// Update weapons with projectile damage
	for i := range manifest.Weapons {
		weapon := &manifest.Weapons[i]
		if weapon.ProjectileID == "" {
			continue
		}

		proj, ok := projMap[weapon.ProjectileID]
		if !ok {
			continue
		}

		// Link projectile config path
		weapon.ProjectileConfig = proj.ConfigFile

		// Copy projectile hit damage
		if proj.OnHit != nil && proj.OnHit.Damage != nil {
			weapon.Damage.Projectile = proj.OnHit.Damage
		}

		// Copy knockback from projectile
		if proj.OnHit != nil && proj.OnHit.Knockback != nil {
			weapon.Knockback = proj.OnHit.Knockback
		}
	}
}

// ResourcesRoot returns the path to the mod's resources directory.
func (p *ModParser) ResourcesRoot() string {
	return p.resRoot
}

// ModPath returns the path to the mod's root directory.
func (p *ModParser) ModPath() string {
	return p.modPath
}
