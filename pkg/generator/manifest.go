// Package generator produces the final mod manifest JSON.
package generator

import (
	"encoding/json"
	"os"
	"time"

	"github.com/zacx-z/hytale-mod-publisher/pkg/resolver"
	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// ManifestGenerator produces the final mod manifest.
type ManifestGenerator struct {
	baseURL string // Base URL for uploaded assets
}

// NewManifestGenerator creates a new manifest generator.
func NewManifestGenerator(baseURL string) *ManifestGenerator {
	return &ManifestGenerator{baseURL: baseURL}
}

// Generate creates the final manifest with resolved asset URLs.
func (g *ManifestGenerator) Generate(
	manifest *schema.ModManifest,
	resolved *resolver.ResolvedAssets,
	uploadedURLs map[string]string, // local path -> S3 URL
) *schema.ModManifest {
	// Create asset manifest
	assets := schema.NewAssetManifest(g.baseURL)

	// Map uploaded URLs to item IDs
	for id, localPath := range resolved.Icons {
		if url, ok := uploadedURLs[localPath]; ok {
			assets.Icons[id] = url
		}
	}
	for id, localPath := range resolved.Textures {
		if url, ok := uploadedURLs[localPath]; ok {
			assets.Textures[id] = url
		}
	}
	for id, localPath := range resolved.Models {
		if url, ok := uploadedURLs[localPath]; ok {
			assets.Models[id] = url
		}
	}
	if resolved.Logo != "" {
		if url, ok := uploadedURLs[resolved.Logo]; ok {
			assets.Logo = url
			manifest.LogoURL = url
		}
	}

	manifest.Assets = assets

	// Update item URLs
	for i := range manifest.Items {
		item := &manifest.Items[i]
		if url, ok := assets.Icons[item.ID]; ok {
			item.IconURL = url
		}
		if url, ok := assets.Textures[item.ID]; ok {
			item.TextureURL = url
		}
		if url, ok := assets.Models[item.ID]; ok {
			item.ModelURL = url
		}
	}

	// Update weapon URLs
	for i := range manifest.Weapons {
		weapon := &manifest.Weapons[i]
		if url, ok := assets.Icons[weapon.ID]; ok {
			weapon.IconURL = url
		}
		if url, ok := assets.Textures[weapon.ID]; ok {
			weapon.TextureURL = url
		}
		if url, ok := assets.Models[weapon.ID]; ok {
			weapon.ModelURL = url
		}
	}

	// Update effect icons
	for i := range manifest.Effects {
		effect := &manifest.Effects[i]
		if url, ok := assets.Icons[effect.ID]; ok {
			effect.IconURL = url
		}
	}

	// Resolve recipes with uploaded URLs
	recipeResolver := resolver.NewRecipeResolver()
	recipeResolver.RegisterModItems(manifest.Items)
	recipeResolver.RegisterModIconURLs(assets.Icons)
	manifest.Recipes = recipeResolver.ResolveRecipes(manifest.Recipes)

	// Set upload timestamp
	manifest.UploadedAt = time.Now().UTC()

	return manifest
}

// GenerateLocal creates a manifest without uploading (for dry-run/testing).
// Asset URLs are set to local file:// paths.
func (g *ManifestGenerator) GenerateLocal(
	manifest *schema.ModManifest,
	resolved *resolver.ResolvedAssets,
) *schema.ModManifest {
	assets := schema.NewAssetManifest("file://")

	// Use local paths directly
	for id, localPath := range resolved.Icons {
		assets.Icons[id] = "file://" + localPath
	}
	for id, localPath := range resolved.Textures {
		assets.Textures[id] = "file://" + localPath
	}
	for id, localPath := range resolved.Models {
		assets.Models[id] = "file://" + localPath
	}
	if resolved.Logo != "" {
		assets.Logo = "file://" + resolved.Logo
		manifest.LogoURL = assets.Logo
	}

	manifest.Assets = assets

	// Update item URLs
	for i := range manifest.Items {
		item := &manifest.Items[i]
		if url, ok := assets.Icons[item.ID]; ok {
			item.IconURL = url
		}
		if url, ok := assets.Textures[item.ID]; ok {
			item.TextureURL = url
		}
		if url, ok := assets.Models[item.ID]; ok {
			item.ModelURL = url
		}
	}

	// Update weapon URLs
	for i := range manifest.Weapons {
		weapon := &manifest.Weapons[i]
		if url, ok := assets.Icons[weapon.ID]; ok {
			weapon.IconURL = url
		}
		if url, ok := assets.Textures[weapon.ID]; ok {
			weapon.TextureURL = url
		}
		if url, ok := assets.Models[weapon.ID]; ok {
			weapon.ModelURL = url
		}
	}

	return manifest
}

// WriteJSON writes the manifest to a JSON file.
func WriteJSON(manifest *schema.ModManifest, path string) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(path, data, 0644)
}

// ToJSON serializes the manifest to JSON bytes.
func ToJSON(manifest *schema.ModManifest) ([]byte, error) {
	return json.MarshalIndent(manifest, "", "  ")
}
