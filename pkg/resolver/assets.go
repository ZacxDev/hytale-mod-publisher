// Package resolver handles asset path resolution and cross-referencing.
package resolver

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// AssetResolver resolves relative asset paths to absolute filesystem paths.
type AssetResolver struct {
	resRoot    string            // Resources root (e.g., src/main/resources)
	commonPath string            // Path to Common/ directory
	serverPath string            // Path to Server/ directory
	assets     map[string]string // Discovered assets: relative path -> absolute path
}

// NewAssetResolver creates a new asset resolver.
func NewAssetResolver(resRoot string) *AssetResolver {
	return &AssetResolver{
		resRoot:    resRoot,
		commonPath: filepath.Join(resRoot, "Common"),
		serverPath: filepath.Join(resRoot, "Server"),
		assets:     make(map[string]string),
	}
}

// DiscoverAssets scans the Common/ directory for all assets.
func (r *AssetResolver) DiscoverAssets() error {
	return filepath.Walk(r.commonPath, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() {
			return nil
		}

		// Store relative path from Common/
		relPath, err := filepath.Rel(r.commonPath, path)
		if err != nil {
			return err
		}

		r.assets[relPath] = path
		return nil
	})
}

// ResolveIcon resolves an icon path from an item definition.
// Input: "Icons/ItemsGenerated/Weapon_Arrow_Fire.png"
// Output: absolute path to the file
func (r *AssetResolver) ResolveIcon(iconPath string) (string, error) {
	return r.resolveCommonAsset(iconPath)
}

// ResolveTexture resolves a texture path from an item definition.
// Input: "Items/Weapons/Arrow/Arrow_Fire_Texture.png"
// Output: absolute path to the file
func (r *AssetResolver) ResolveTexture(texturePath string) (string, error) {
	return r.resolveCommonAsset(texturePath)
}

// ResolveModel resolves a model path from an item definition.
// Input: "Items/Weapons/Arrow/Arrow.blockymodel"
// Output: absolute path to the file
func (r *AssetResolver) ResolveModel(modelPath string) (string, error) {
	return r.resolveCommonAsset(modelPath)
}

// resolveCommonAsset resolves a path relative to Common/.
func (r *AssetResolver) resolveCommonAsset(relPath string) (string, error) {
	if relPath == "" {
		return "", nil
	}

	// Normalize path separators
	relPath = filepath.FromSlash(relPath)

	// Check if we've discovered this asset
	if absPath, ok := r.assets[relPath]; ok {
		return absPath, nil
	}

	// Try direct resolution
	fullPath := filepath.Join(r.commonPath, relPath)
	if _, err := os.Stat(fullPath); err == nil {
		return fullPath, nil
	}

	return "", fmt.Errorf("asset not found: %s", relPath)
}

// ResolveAllAssets resolves all asset references in a manifest.
// Returns a map of item ID -> resolved asset paths.
func (r *AssetResolver) ResolveAllAssets(manifest *schema.ModManifest) (*ResolvedAssets, error) {
	resolved := &ResolvedAssets{
		Icons:    make(map[string]string),
		Textures: make(map[string]string),
		Models:   make(map[string]string),
		Errors:   make(map[string][]string),
	}

	// Resolve item assets
	for _, item := range manifest.Items {
		r.resolveItemAssets(item.ID, item.IconURL, item.TextureURL, item.ModelURL, resolved)
	}

	// Resolve weapon assets (weapons duplicate items, so skip if already resolved)
	for _, weapon := range manifest.Weapons {
		if _, exists := resolved.Icons[weapon.ID]; !exists {
			r.resolveItemAssets(weapon.ID, weapon.IconURL, weapon.TextureURL, weapon.ModelURL, resolved)
		}
	}

	// Resolve effect icons
	for _, effect := range manifest.Effects {
		if effect.IconURL != "" {
			if path, err := r.ResolveIcon(effect.IconURL); err == nil {
				resolved.Icons[effect.ID] = path
			} else {
				resolved.Errors[effect.ID] = append(resolved.Errors[effect.ID], fmt.Sprintf("icon: %v", err))
			}
		}
	}

	// Resolve mod logo
	if manifest.LogoURL != "" {
		if _, err := os.Stat(manifest.LogoURL); err == nil {
			resolved.Logo = manifest.LogoURL
		}
	}

	return resolved, nil
}

// resolveItemAssets resolves icon, texture, and model for an item.
func (r *AssetResolver) resolveItemAssets(id, iconURL, textureURL, modelURL string, resolved *ResolvedAssets) {
	if iconURL != "" {
		if path, err := r.ResolveIcon(iconURL); err == nil {
			resolved.Icons[id] = path
		} else {
			resolved.Errors[id] = append(resolved.Errors[id], fmt.Sprintf("icon: %v", err))
		}
	}

	if textureURL != "" {
		if path, err := r.ResolveTexture(textureURL); err == nil {
			resolved.Textures[id] = path
		} else {
			resolved.Errors[id] = append(resolved.Errors[id], fmt.Sprintf("texture: %v", err))
		}
	}

	if modelURL != "" {
		if path, err := r.ResolveModel(modelURL); err == nil {
			resolved.Models[id] = path
		} else {
			resolved.Errors[id] = append(resolved.Errors[id], fmt.Sprintf("model: %v", err))
		}
	}
}

// ResolvedAssets contains all resolved asset paths.
type ResolvedAssets struct {
	Icons    map[string]string   // item/effect ID -> absolute icon path
	Textures map[string]string   // item ID -> absolute texture path
	Models   map[string]string   // item ID -> absolute model path
	Logo     string              // absolute path to mod logo
	Errors   map[string][]string // ID -> list of resolution errors
}

// HasErrors returns true if there were any resolution errors.
func (r *ResolvedAssets) HasErrors() bool {
	return len(r.Errors) > 0
}

// ErrorSummary returns a formatted summary of resolution errors.
func (r *ResolvedAssets) ErrorSummary() string {
	if !r.HasErrors() {
		return ""
	}

	var b strings.Builder
	b.WriteString("Asset resolution errors:\n")
	for id, errs := range r.Errors {
		for _, err := range errs {
			fmt.Fprintf(&b, "  %s: %s\n", id, err)
		}
	}
	return b.String()
}

// AllAssets returns a flat list of all resolved asset paths.
func (r *ResolvedAssets) AllAssets() []string {
	seen := make(map[string]bool)
	var paths []string

	addUnique := func(path string) {
		if path != "" && !seen[path] {
			seen[path] = true
			paths = append(paths, path)
		}
	}

	for _, p := range r.Icons {
		addUnique(p)
	}
	for _, p := range r.Textures {
		addUnique(p)
	}
	for _, p := range r.Models {
		addUnique(p)
	}
	addUnique(r.Logo)

	return paths
}
