package generator

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/zacx-z/hytale-mod-publisher/pkg/resolver"
	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

func TestNewManifestGenerator(t *testing.T) {
	gen := NewManifestGenerator("https://s3.example.com")
	if gen == nil {
		t.Fatal("expected non-nil generator")
	}
	if gen.baseURL != "https://s3.example.com" {
		t.Errorf("baseURL = %q, want 'https://s3.example.com'", gen.baseURL)
	}
}

func TestManifestGenerator_Generate(t *testing.T) {
	gen := NewManifestGenerator("https://s3.example.com")

	manifest := &schema.ModManifest{
		Name:    "TestMod",
		Version: "1.0.0",
		Slug:    "test-mod",
		Items: []schema.Item{
			{ID: "Test_Item_1", Name: "Test Item 1", IconURL: "Icons/Test1.png"},
			{ID: "Test_Item_2", Name: "Test Item 2", TextureURL: "Textures/Test2.png"},
		},
		Weapons: []schema.Weapon{
			{Item: schema.Item{ID: "Test_Weapon_1", Name: "Test Weapon", ModelURL: "Models/Weapon.blockymodel"}},
		},
		Effects: []schema.Effect{
			{ID: "Test_Effect_1"},
		},
		Recipes: []schema.Recipe{
			{
				OutputItemID: "Test_Item_1",
				OutputCount:  1,
				Inputs: []schema.RecipeInput{
					{ItemID: "Vanilla_Item", Quantity: 2},
				},
			},
		},
	}

	resolved := &resolver.ResolvedAssets{
		Icons:    map[string]string{"Test_Item_1": "/path/to/icon1.png"},
		Textures: map[string]string{"Test_Item_2": "/path/to/texture2.png"},
		Models:   map[string]string{"Test_Weapon_1": "/path/to/weapon.blockymodel"},
		Logo:     "/path/to/logo.png",
		Errors:   make(map[string][]string),
	}

	uploadedURLs := map[string]string{
		"/path/to/icon1.png":           "https://s3.example.com/mods/test-mod/icons/icon1.png",
		"/path/to/texture2.png":        "https://s3.example.com/mods/test-mod/textures/texture2.png",
		"/path/to/weapon.blockymodel": "https://s3.example.com/mods/test-mod/models/weapon.blockymodel",
		"/path/to/logo.png":            "https://s3.example.com/mods/test-mod/logo.png",
	}

	result := gen.Generate(manifest, resolved, uploadedURLs)

	// Check items have updated URLs
	if result.Items[0].IconURL != "https://s3.example.com/mods/test-mod/icons/icon1.png" {
		t.Errorf("Item[0].IconURL = %q, want S3 URL", result.Items[0].IconURL)
	}
	if result.Items[1].TextureURL != "https://s3.example.com/mods/test-mod/textures/texture2.png" {
		t.Errorf("Item[1].TextureURL = %q, want S3 URL", result.Items[1].TextureURL)
	}

	// Check weapons have updated URLs
	if result.Weapons[0].ModelURL != "https://s3.example.com/mods/test-mod/models/weapon.blockymodel" {
		t.Errorf("Weapon[0].ModelURL = %q, want S3 URL", result.Weapons[0].ModelURL)
	}

	// Check logo
	if result.LogoURL != "https://s3.example.com/mods/test-mod/logo.png" {
		t.Errorf("LogoURL = %q, want S3 URL", result.LogoURL)
	}

	// Check assets manifest (AssetManifest is a value type, check for populated maps)
	if result.Assets.Icons == nil {
		t.Fatal("expected Assets.Icons to be non-nil")
	}
	if result.Assets.Icons["Test_Item_1"] != "https://s3.example.com/mods/test-mod/icons/icon1.png" {
		t.Errorf("Assets.Icons[Test_Item_1] = %q", result.Assets.Icons["Test_Item_1"])
	}

	// Check timestamp was set
	if result.UploadedAt.IsZero() {
		t.Error("UploadedAt should be set")
	}
}

func TestManifestGenerator_GenerateLocal(t *testing.T) {
	gen := NewManifestGenerator("")

	manifest := &schema.ModManifest{
		Name:    "TestMod",
		Version: "1.0.0",
		Slug:    "test-mod",
		Items: []schema.Item{
			{ID: "Test_Item_1", Name: "Test Item 1"},
		},
		Weapons: []schema.Weapon{
			{Item: schema.Item{ID: "Test_Weapon_1", Name: "Test Weapon"}},
		},
	}

	resolved := &resolver.ResolvedAssets{
		Icons:    map[string]string{"Test_Item_1": "/path/to/icon1.png"},
		Textures: map[string]string{"Test_Item_1": "/path/to/texture1.png"},
		Models:   map[string]string{"Test_Weapon_1": "/path/to/weapon.blockymodel"},
		Logo:     "/path/to/logo.png",
		Errors:   make(map[string][]string),
	}

	result := gen.GenerateLocal(manifest, resolved)

	// Check items have file:// URLs
	if result.Items[0].IconURL != "file:///path/to/icon1.png" {
		t.Errorf("Item[0].IconURL = %q, want file:// URL", result.Items[0].IconURL)
	}
	if result.Items[0].TextureURL != "file:///path/to/texture1.png" {
		t.Errorf("Item[0].TextureURL = %q, want file:// URL", result.Items[0].TextureURL)
	}

	// Check weapons have file:// URLs
	if result.Weapons[0].ModelURL != "file:///path/to/weapon.blockymodel" {
		t.Errorf("Weapon[0].ModelURL = %q, want file:// URL", result.Weapons[0].ModelURL)
	}

	// Check logo
	if result.LogoURL != "file:///path/to/logo.png" {
		t.Errorf("LogoURL = %q, want file:// URL", result.LogoURL)
	}

	// Check assets manifest
	if result.Assets.Icons == nil {
		t.Fatal("expected Assets.Icons to be non-nil")
	}
	if result.Assets.Logo != "file:///path/to/logo.png" {
		t.Errorf("Assets.Logo = %q", result.Assets.Logo)
	}
}

func TestManifestGenerator_Generate_NoLogo(t *testing.T) {
	gen := NewManifestGenerator("https://s3.example.com")

	manifest := &schema.ModManifest{
		Name: "TestMod",
	}

	resolved := &resolver.ResolvedAssets{
		Icons:    make(map[string]string),
		Textures: make(map[string]string),
		Models:   make(map[string]string),
		Logo:     "", // No logo
		Errors:   make(map[string][]string),
	}

	result := gen.Generate(manifest, resolved, make(map[string]string))

	if result.LogoURL != "" {
		t.Errorf("LogoURL should be empty, got %q", result.LogoURL)
	}
}

func TestWriteJSON(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "manifest.json")

	manifest := &schema.ModManifest{
		Name:    "TestMod",
		Version: "1.0.0",
		Slug:    "test-mod",
		Items: []schema.Item{
			{ID: "Test_Item", Name: "Test Item"},
		},
	}

	err := WriteJSON(manifest, outPath)
	if err != nil {
		t.Fatalf("WriteJSON failed: %v", err)
	}

	// Verify file exists and has content
	data, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty output file")
	}

	// Check it's valid JSON containing our mod name
	if !contains(string(data), "TestMod") {
		t.Error("output should contain mod name")
	}
}

func TestWriteJSON_InvalidPath(t *testing.T) {
	manifest := &schema.ModManifest{Name: "Test"}

	err := WriteJSON(manifest, "/nonexistent/dir/manifest.json")
	if err == nil {
		t.Error("expected error for invalid path")
	}
}

func TestToJSON(t *testing.T) {
	manifest := &schema.ModManifest{
		Name:    "TestMod",
		Version: "1.0.0",
		Slug:    "test-mod",
	}

	data, err := ToJSON(manifest)
	if err != nil {
		t.Fatalf("ToJSON failed: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty JSON output")
	}

	str := string(data)
	if !contains(str, "TestMod") {
		t.Error("JSON should contain mod name")
	}
	if !contains(str, "test-mod") {
		t.Error("JSON should contain slug")
	}
}

func contains(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
