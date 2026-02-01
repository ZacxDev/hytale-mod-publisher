package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestToSlug(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"CustomArrows", "custom-arrows"},
		{"My Awesome Mod", "my-awesome-mod"},
		{"SimplePlugin", "simple-plugin"},
		{"Already-Slugged", "already-slugged"},
		{"Mixed_Case_Name", "mixed-case-name"},
		{"ALLCAPS", "allcaps"}, // All uppercase stays together (no lowercase before)
		{"lowercase", "lowercase"},
		{"With  Multiple   Spaces", "with-multiple-spaces"},
		{"Special!@#Chars", "specialchars"}, // Special chars removed, no hyphen inserted
		{"--Leading-Trailing--", "leading-trailing"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := toSlug(tt.input)
			if result != tt.expected {
				t.Errorf("toSlug(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestManifestParser_Parse(t *testing.T) {
	// Create a temp directory with a test manifest
	tmpDir := t.TempDir()
	manifestPath := filepath.Join(tmpDir, "manifest.json")

	manifestJSON := `{
		"Group": "com.example.testmod",
		"Name": "TestMod",
		"Version": "1.0.0",
		"Description": "A test mod for unit testing",
		"Authors": [
			{"Name": "Test Author", "Email": "test@example.com", "Url": "https://example.com"}
		],
		"Website": "https://testmod.example.com",
		"Main": "com.example.testmod.TestPlugin",
		"Dependencies": {
			"Hytale:EntityModule": "*",
			"Hytale:BlockModule": "*"
		},
		"OptionalDependencies": {
			"OtherMod:API": "1.0"
		},
		"LoadBefore": {},
		"DisabledByDefault": false,
		"IncludesAssetPack": true,
		"SubPlugins": []
	}`

	if err := os.WriteFile(manifestPath, []byte(manifestJSON), 0644); err != nil {
		t.Fatalf("failed to write test manifest: %v", err)
	}

	parser := NewManifestParser()
	manifest, err := parser.Parse(manifestPath)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	// Verify basic fields
	if manifest.Name != "TestMod" {
		t.Errorf("Name = %q, want 'TestMod'", manifest.Name)
	}
	if manifest.Slug != "test-mod" {
		t.Errorf("Slug = %q, want 'test-mod'", manifest.Slug)
	}
	if manifest.Version != "1.0.0" {
		t.Errorf("Version = %q, want '1.0.0'", manifest.Version)
	}
	if manifest.Description != "A test mod for unit testing" {
		t.Errorf("Description = %q, want 'A test mod for unit testing'", manifest.Description)
	}
	if manifest.Website != "https://testmod.example.com" {
		t.Errorf("Website = %q, want 'https://testmod.example.com'", manifest.Website)
	}

	// Verify authors
	if len(manifest.Authors) != 1 {
		t.Fatalf("len(Authors) = %d, want 1", len(manifest.Authors))
	}
	if manifest.Authors[0].Name != "Test Author" {
		t.Errorf("Authors[0].Name = %q, want 'Test Author'", manifest.Authors[0].Name)
	}
	if manifest.Authors[0].Email != "test@example.com" {
		t.Errorf("Authors[0].Email = %q, want 'test@example.com'", manifest.Authors[0].Email)
	}

	// Verify dependencies
	if len(manifest.Dependencies) != 2 {
		t.Errorf("len(Dependencies) = %d, want 2", len(manifest.Dependencies))
	}
	if len(manifest.OptionalDependencies) != 1 {
		t.Errorf("len(OptionalDependencies) = %d, want 1", len(manifest.OptionalDependencies))
	}

	// Verify source path
	if manifest.SourcePath != tmpDir {
		t.Errorf("SourcePath = %q, want %q", manifest.SourcePath, tmpDir)
	}

	// Verify ParsedAt is set
	if manifest.ParsedAt.IsZero() {
		t.Error("ParsedAt should be set")
	}
}

func TestManifestParser_Parse_FileNotFound(t *testing.T) {
	parser := NewManifestParser()
	_, err := parser.Parse("/nonexistent/manifest.json")
	if err == nil {
		t.Error("expected error for nonexistent file")
	}
}

func TestManifestParser_Parse_InvalidJSON(t *testing.T) {
	tmpDir := t.TempDir()
	manifestPath := filepath.Join(tmpDir, "manifest.json")

	if err := os.WriteFile(manifestPath, []byte("not valid json"), 0644); err != nil {
		t.Fatalf("failed to write test file: %v", err)
	}

	parser := NewManifestParser()
	_, err := parser.Parse(manifestPath)
	if err == nil {
		t.Error("expected error for invalid JSON")
	}
}
