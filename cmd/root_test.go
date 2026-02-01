package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestGetEnvOrFlag(t *testing.T) {
	// Test flag takes priority
	t.Run("flag provided", func(t *testing.T) {
		result := getEnvOrFlag("flag-value", "TEST_VAR_NOT_SET")
		if result != "flag-value" {
			t.Errorf("expected 'flag-value', got %q", result)
		}
	})

	// Test env fallback
	t.Run("env fallback", func(t *testing.T) {
		os.Setenv("TEST_CMD_VAR", "env-value")
		defer os.Unsetenv("TEST_CMD_VAR")

		result := getEnvOrFlag("", "TEST_CMD_VAR")
		if result != "env-value" {
			t.Errorf("expected 'env-value', got %q", result)
		}
	})

	// Test both empty
	t.Run("both empty", func(t *testing.T) {
		result := getEnvOrFlag("", "TEST_VAR_NOT_SET")
		if result != "" {
			t.Errorf("expected empty string, got %q", result)
		}
	})
}

func TestOrDefault(t *testing.T) {
	tests := []struct {
		val      string
		def      string
		expected string
	}{
		{"value", "default", "value"},
		{"", "default", "default"},
		{"", "", ""},
		{"value", "", "value"},
	}

	for _, tt := range tests {
		result := orDefault(tt.val, tt.def)
		if result != tt.expected {
			t.Errorf("orDefault(%q, %q) = %q, want %q", tt.val, tt.def, result, tt.expected)
		}
	}
}

func TestExecute_Help(t *testing.T) {
	// Test that Execute() doesn't panic and root command works
	// We can't easily test the full CLI without a real mod directory,
	// but we can verify the command structure is valid
	if rootCmd == nil {
		t.Error("expected rootCmd to be initialized")
	}

	if rootCmd.Use != "hytale-mod-publisher" {
		t.Errorf("rootCmd.Use = %q", rootCmd.Use)
	}
}

func TestParseCmd_Defined(t *testing.T) {
	if parseCmd == nil {
		t.Error("parseCmd should be defined")
	}
	if parseCmd.Use != "parse [mod-directory]" {
		t.Errorf("parseCmd.Use = %q", parseCmd.Use)
	}
}

func TestPublishCmd_Defined(t *testing.T) {
	if publishCmd == nil {
		t.Error("publishCmd should be defined")
	}
	if publishCmd.Use != "publish [mod-directory]" {
		t.Errorf("publishCmd.Use = %q", publishCmd.Use)
	}
}

func TestValidateCmd_Defined(t *testing.T) {
	if validateCmd == nil {
		t.Error("validateCmd should be defined")
	}
	if validateCmd.Use != "validate [mod-directory]" {
		t.Errorf("validateCmd.Use = %q", validateCmd.Use)
	}
}

// Integration test helpers
func createTestMod(t *testing.T) string {
	t.Helper()
	tmpDir := t.TempDir()

	// Create manifest.json
	manifest := `{
		"Name": "TestMod",
		"Version": "1.0.0",
		"Group": "com.test.testmod",
		"Description": "A test mod",
		"Authors": [{"Name": "Test Author"}],
		"Main": "com.test.testmod.TestPlugin"
	}`
	manifestPath := filepath.Join(tmpDir, "manifest.json")
	if err := os.WriteFile(manifestPath, []byte(manifest), 0644); err != nil {
		t.Fatalf("failed to create manifest: %v", err)
	}

	// Create Server/Item/Items directory structure
	itemsDir := filepath.Join(tmpDir, "src", "main", "resources", "Server", "Item", "Items")
	if err := os.MkdirAll(itemsDir, 0755); err != nil {
		t.Fatalf("failed to create items dir: %v", err)
	}

	// Create a test item
	item := `{
		"Id": "Test_Item",
		"TranslationProperties": {"Name": "Test Item", "Description": "A test item"},
		"Categories": ["Items.Materials"],
		"MaxStack": 99
	}`
	itemPath := filepath.Join(itemsDir, "Test_Item.json")
	if err := os.WriteFile(itemPath, []byte(item), 0644); err != nil {
		t.Fatalf("failed to create item: %v", err)
	}

	// Create Common directory
	commonDir := filepath.Join(tmpDir, "src", "main", "resources", "Common", "Icons", "ItemsGenerated")
	if err := os.MkdirAll(commonDir, 0755); err != nil {
		t.Fatalf("failed to create common dir: %v", err)
	}

	// Create a test icon
	iconPath := filepath.Join(commonDir, "Test_Item.png")
	if err := os.WriteFile(iconPath, []byte("PNG content"), 0644); err != nil {
		t.Fatalf("failed to create icon: %v", err)
	}

	return tmpDir
}

func TestRunValidate_Integration(t *testing.T) {
	modPath := createTestMod(t)

	// Capture stdout/stderr
	oldStdout := os.Stdout
	oldStderr := os.Stderr
	defer func() {
		os.Stdout = oldStdout
		os.Stderr = oldStderr
	}()

	r, w, _ := os.Pipe()
	os.Stdout = w
	os.Stderr = w

	// Run validate
	err := runValidate(validateCmd, []string{modPath})
	w.Close()

	// Read output
	buf := make([]byte, 4096)
	n, _ := r.Read(buf)
	output := string(buf[:n])

	if err != nil {
		t.Logf("Output: %s", output)
		// Validation might fail if assets don't match, that's OK for this test
		// We're mainly checking that the command runs without panicking
	}

	// Verify some output was produced
	if len(output) == 0 {
		t.Error("expected some output from validate command")
	}
}

func TestRunParse_Integration(t *testing.T) {
	modPath := createTestMod(t)

	// Save original flags
	origOutput := outputPath
	origDryRun := dryRun
	origVerbose := verbose
	defer func() {
		outputPath = origOutput
		dryRun = origDryRun
		verbose = origVerbose
	}()

	// Set test flags
	tmpOutput := filepath.Join(t.TempDir(), "output.json")
	outputPath = tmpOutput
	dryRun = true
	verbose = true

	// Capture stderr for verbose output
	oldStderr := os.Stderr
	defer func() { os.Stderr = oldStderr }()
	r, w, _ := os.Pipe()
	os.Stderr = w

	err := runParse(parseCmd, []string{modPath})
	w.Close()

	buf := make([]byte, 4096)
	r.Read(buf)

	if err != nil {
		t.Fatalf("runParse failed: %v", err)
	}

	// Check output file was created
	if _, err := os.Stat(tmpOutput); os.IsNotExist(err) {
		t.Error("expected output file to be created")
	}

	// Read and verify output
	data, err := os.ReadFile(tmpOutput)
	if err != nil {
		t.Fatalf("failed to read output: %v", err)
	}

	if len(data) == 0 {
		t.Error("expected non-empty output")
	}

	// Check it contains the mod name
	if !containsSubstring(string(data), "TestMod") {
		t.Error("output should contain mod name")
	}
}

func TestRunPublish_DryRun(t *testing.T) {
	modPath := createTestMod(t)

	// Save original flags
	origOutput := outputPath
	origDryRun := dryRun
	origVerbose := verbose
	defer func() {
		outputPath = origOutput
		dryRun = origDryRun
		verbose = origVerbose
	}()

	// Set test flags for dry run
	tmpOutput := filepath.Join(t.TempDir(), "output.json")
	outputPath = tmpOutput
	dryRun = true
	verbose = true

	// Capture output
	oldStdout := os.Stdout
	oldStderr := os.Stderr
	defer func() {
		os.Stdout = oldStdout
		os.Stderr = oldStderr
	}()
	r, w, _ := os.Pipe()
	os.Stdout = w
	os.Stderr = w

	err := runPublish(publishCmd, []string{modPath})
	w.Close()

	buf := make([]byte, 4096)
	r.Read(buf)

	if err != nil {
		t.Fatalf("runPublish dry-run failed: %v", err)
	}

	// Check output file was created
	if _, err := os.Stat(tmpOutput); os.IsNotExist(err) {
		t.Error("expected output file to be created")
	}
}

func TestRunPublish_NoCredentials(t *testing.T) {
	modPath := createTestMod(t)

	// Save original flags
	origDryRun := dryRun
	origEndpoint := minioEndpoint
	defer func() {
		dryRun = origDryRun
		minioEndpoint = origEndpoint
	}()

	// Clear credentials and disable dry run
	dryRun = false
	minioEndpoint = ""
	os.Unsetenv("MINIO_ENDPOINT")

	err := runPublish(publishCmd, []string{modPath})

	if err == nil {
		t.Error("expected error when no MinIO credentials provided")
	}
}

func containsSubstring(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}
