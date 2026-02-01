package resolver

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

func TestAssetResolver_DiscoverAssets(t *testing.T) {
	tmpDir := t.TempDir()

	// Create Common directory structure
	commonDir := filepath.Join(tmpDir, "Common")
	iconsDir := filepath.Join(commonDir, "Icons", "ItemsGenerated")
	texturesDir := filepath.Join(commonDir, "Items", "Weapons", "Arrow")
	modelsDir := filepath.Join(commonDir, "Items", "Weapons", "Arrow")

	for _, dir := range []string{iconsDir, texturesDir, modelsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create %s: %v", dir, err)
		}
	}

	// Create test files
	files := []struct {
		dir  string
		name string
	}{
		{iconsDir, "Weapon_Arrow_Fire.png"},
		{iconsDir, "Weapon_Arrow_Ice.png"},
		{texturesDir, "Arrow_Fire_Texture.png"},
		{modelsDir, "Arrow.blockymodel"},
	}

	for _, f := range files {
		path := filepath.Join(f.dir, f.name)
		if err := os.WriteFile(path, []byte("test content"), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", f.name, err)
		}
	}

	resolver := NewAssetResolver(tmpDir)
	if err := resolver.DiscoverAssets(); err != nil {
		t.Fatalf("DiscoverAssets failed: %v", err)
	}

	// Verify assets were discovered
	if len(resolver.assets) != 4 {
		t.Errorf("discovered %d assets, want 4", len(resolver.assets))
	}
}

func TestAssetResolver_ResolveIcon(t *testing.T) {
	tmpDir := t.TempDir()
	commonDir := filepath.Join(tmpDir, "Common")
	iconsDir := filepath.Join(commonDir, "Icons", "ItemsGenerated")
	if err := os.MkdirAll(iconsDir, 0755); err != nil {
		t.Fatalf("failed to create icons dir: %v", err)
	}

	iconPath := filepath.Join(iconsDir, "Weapon_Arrow_Fire.png")
	if err := os.WriteFile(iconPath, []byte("icon"), 0644); err != nil {
		t.Fatalf("failed to write icon: %v", err)
	}

	resolver := NewAssetResolver(tmpDir)
	if err := resolver.DiscoverAssets(); err != nil {
		t.Fatalf("DiscoverAssets failed: %v", err)
	}

	// Test resolving existing icon
	result, err := resolver.ResolveIcon("Icons/ItemsGenerated/Weapon_Arrow_Fire.png")
	if err != nil {
		t.Errorf("ResolveIcon failed: %v", err)
	}
	if result != iconPath {
		t.Errorf("resolved path = %q, want %q", result, iconPath)
	}

	// Test resolving non-existent icon
	_, err = resolver.ResolveIcon("Icons/ItemsGenerated/NonExistent.png")
	if err == nil {
		t.Error("expected error for non-existent icon")
	}

	// Test empty path
	result, err = resolver.ResolveIcon("")
	if err != nil {
		t.Errorf("empty path should not error: %v", err)
	}
	if result != "" {
		t.Errorf("empty path should return empty string, got %q", result)
	}
}

func TestAssetResolver_ResolveAllAssets(t *testing.T) {
	tmpDir := t.TempDir()
	commonDir := filepath.Join(tmpDir, "Common")

	// Create directories
	iconsDir := filepath.Join(commonDir, "Icons", "ItemsGenerated")
	texturesDir := filepath.Join(commonDir, "Items", "Weapons", "Arrow")
	modelsDir := filepath.Join(commonDir, "Items", "Weapons", "Arrow")

	for _, dir := range []string{iconsDir, texturesDir, modelsDir} {
		if err := os.MkdirAll(dir, 0755); err != nil {
			t.Fatalf("failed to create %s: %v", dir, err)
		}
	}

	// Create assets
	os.WriteFile(filepath.Join(iconsDir, "Weapon_Arrow_Fire.png"), []byte("icon"), 0644)
	os.WriteFile(filepath.Join(texturesDir, "Arrow_Fire_Texture.png"), []byte("texture"), 0644)
	os.WriteFile(filepath.Join(modelsDir, "Arrow.blockymodel"), []byte("model"), 0644)

	resolver := NewAssetResolver(tmpDir)
	resolver.DiscoverAssets()

	// Create manifest with items
	manifest := &schema.ModManifest{
		Items: []schema.Item{
			{
				ID:         "Weapon_Arrow_Fire",
				IconURL:    "Icons/ItemsGenerated/Weapon_Arrow_Fire.png",
				TextureURL: "Items/Weapons/Arrow/Arrow_Fire_Texture.png",
				ModelURL:   "Items/Weapons/Arrow/Arrow.blockymodel",
			},
			{
				ID:      "Weapon_Arrow_Ice",
				IconURL: "Icons/ItemsGenerated/Weapon_Arrow_Ice.png", // Does not exist
			},
		},
	}

	resolved, err := resolver.ResolveAllAssets(manifest)
	if err != nil {
		t.Fatalf("ResolveAllAssets failed: %v", err)
	}

	// Fire arrow should have all assets resolved
	if _, ok := resolved.Icons["Weapon_Arrow_Fire"]; !ok {
		t.Error("expected Fire arrow icon to be resolved")
	}
	if _, ok := resolved.Textures["Weapon_Arrow_Fire"]; !ok {
		t.Error("expected Fire arrow texture to be resolved")
	}
	if _, ok := resolved.Models["Weapon_Arrow_Fire"]; !ok {
		t.Error("expected Fire arrow model to be resolved")
	}

	// Ice arrow should have error for missing icon
	if _, ok := resolved.Errors["Weapon_Arrow_Ice"]; !ok {
		t.Error("expected error for missing Ice arrow icon")
	}
}

func TestResolvedAssets_HasErrors(t *testing.T) {
	t.Run("no errors", func(t *testing.T) {
		resolved := &ResolvedAssets{
			Icons:  map[string]string{"item1": "/path/icon.png"},
			Errors: make(map[string][]string),
		}
		if resolved.HasErrors() {
			t.Error("HasErrors should be false when no errors")
		}
	})

	t.Run("with errors", func(t *testing.T) {
		resolved := &ResolvedAssets{
			Icons:  map[string]string{},
			Errors: map[string][]string{"item1": {"icon not found"}},
		}
		if !resolved.HasErrors() {
			t.Error("HasErrors should be true when errors exist")
		}
	})
}

func TestResolvedAssets_AllAssets(t *testing.T) {
	resolved := &ResolvedAssets{
		Icons:    map[string]string{"item1": "/path/icon1.png", "item2": "/path/icon2.png"},
		Textures: map[string]string{"item1": "/path/texture1.png"},
		Models:   map[string]string{"item1": "/path/model1.blockymodel"},
		Logo:     "/path/logo.png",
		Errors:   make(map[string][]string),
	}

	assets := resolved.AllAssets()

	// Should have 5 unique assets (2 icons + 1 texture + 1 model + 1 logo)
	if len(assets) != 5 {
		t.Errorf("len(assets) = %d, want 5", len(assets))
	}

	// Verify no duplicates
	seen := make(map[string]bool)
	for _, a := range assets {
		if seen[a] {
			t.Errorf("duplicate asset: %s", a)
		}
		seen[a] = true
	}
}

func TestResolvedAssets_ErrorSummary(t *testing.T) {
	resolved := &ResolvedAssets{
		Errors: map[string][]string{
			"item1": {"icon not found", "texture not found"},
			"item2": {"model not found"},
		},
	}

	summary := resolved.ErrorSummary()

	if summary == "" {
		t.Error("expected non-empty error summary")
	}

	// Check that all errors are mentioned
	if !containsSubstring(summary, "item1") {
		t.Error("summary should contain item1")
	}
	if !containsSubstring(summary, "icon not found") {
		t.Error("summary should contain 'icon not found'")
	}
}

func containsSubstring(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr || len(s) > 0 && containsSubstring(s[1:], substr) || s[:len(substr)] == substr)
}
