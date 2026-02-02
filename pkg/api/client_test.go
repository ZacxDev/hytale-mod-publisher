package api

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

func TestNewClient(t *testing.T) {
	client := NewClient("https://hytalegarage.com/", "test-token")

	if client.baseURL != "https://hytalegarage.com" {
		t.Errorf("baseURL = %q, want trailing slash removed", client.baseURL)
	}
	if client.authToken != "test-token" {
		t.Errorf("authToken = %q, want %q", client.authToken, "test-token")
	}
}

func TestGetFieldName(t *testing.T) {
	tests := []struct {
		path     string
		filename string
		want     string
	}{
		{"/Common/Icons/ItemsGenerated/Arrow_Fire.png", "Arrow_Fire.png", "icon_Arrow_Fire"},
		{"/resources/Icons/ItemsGenerated/Arrow_Fire.png", "Arrow_Fire.png", "icon_Arrow_Fire"},
		{"/textures/Arrow_Fire_Texture.png", "Arrow_Fire_Texture.png", "texture_Arrow_Fire_Texture"},
		{"/models/Arrow.blockymodel", "Arrow.blockymodel", "model_Arrow"},
		{"/other/data.json", "data.json", "asset_data.json"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			got := getFieldName(tt.path, tt.filename)
			if got != tt.want {
				t.Errorf("getFieldName(%q, %q) = %q, want %q", tt.path, tt.filename, got, tt.want)
			}
		})
	}
}

func TestUploadMod_Success(t *testing.T) {
	// Create test server
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Verify auth header
		auth := r.Header.Get("Authorization")
		if auth != "Bearer test-token" {
			t.Errorf("Authorization = %q, want %q", auth, "Bearer test-token")
		}

		// Verify content type is multipart
		if !strings.HasPrefix(r.Header.Get("Content-Type"), "multipart/form-data") {
			t.Errorf("Content-Type should be multipart/form-data")
		}

		// Parse form
		if err := r.ParseMultipartForm(10 << 20); err != nil {
			t.Errorf("ParseMultipartForm error: %v", err)
		}

		// Check manifest file
		manifestFile, _, err := r.FormFile("manifest")
		if err != nil {
			t.Errorf("FormFile(manifest) error: %v", err)
		} else {
			defer manifestFile.Close()
			data, _ := io.ReadAll(manifestFile)
			var manifest map[string]any
			if err := json.Unmarshal(data, &manifest); err != nil {
				t.Errorf("manifest is not valid JSON: %v", err)
			}
			if manifest["slug"] != "test-mod" {
				t.Errorf("manifest slug = %v, want %v", manifest["slug"], "test-mod")
			}
		}

		// Return success
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(UploadResponse{
			Status:         "uploaded",
			Slug:           "test-mod",
			URL:            "/mods/test-mod",
			AssetsUploaded: 1,
		})
	}))
	defer server.Close()

	// Create client
	client := NewClient(server.URL, "test-token")

	// Create temp asset file
	tmpDir := t.TempDir()
	assetPath := filepath.Join(tmpDir, "Icons", "test.png")
	os.MkdirAll(filepath.Dir(assetPath), 0755)
	os.WriteFile(assetPath, []byte("fake png"), 0644)

	// Upload
	manifest := &schema.ModManifest{
		Slug:    "test-mod",
		Name:    "Test Mod",
		Version: "1.0.0",
	}

	resp, err := client.UploadMod(manifest, []string{assetPath})
	if err != nil {
		t.Fatalf("UploadMod error: %v", err)
	}

	if resp.Status != "uploaded" {
		t.Errorf("Status = %q, want %q", resp.Status, "uploaded")
	}
	if resp.Slug != "test-mod" {
		t.Errorf("Slug = %q, want %q", resp.Slug, "test-mod")
	}
}

func TestUploadMod_Unauthorized(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusUnauthorized)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Unauthorized"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "bad-token")
	manifest := &schema.ModManifest{Slug: "test", Name: "Test", Version: "1.0.0"}

	_, err := client.UploadMod(manifest, nil)
	if err == nil {
		t.Fatal("Expected error for unauthorized request")
	}
	if !strings.Contains(err.Error(), "Unauthorized") {
		t.Errorf("Error = %q, should contain 'Unauthorized'", err.Error())
	}
}

func TestUploadMod_Forbidden(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusForbidden)
		json.NewEncoder(w).Encode(ErrorResponse{Error: "Mod 'test' is owned by another user"})
	}))
	defer server.Close()

	client := NewClient(server.URL, "valid-token")
	manifest := &schema.ModManifest{Slug: "test", Name: "Test", Version: "1.0.0"}

	_, err := client.UploadMod(manifest, nil)
	if err == nil {
		t.Fatal("Expected error for forbidden request")
	}
	if !strings.Contains(err.Error(), "owned by another user") {
		t.Errorf("Error = %q, should contain ownership message", err.Error())
	}
}

func TestValidateToken(t *testing.T) {
	tests := []struct {
		name       string
		statusCode int
		wantErr    bool
	}{
		{"valid token", http.StatusOK, false},
		{"invalid token", http.StatusUnauthorized, true},
		{"server error", http.StatusInternalServerError, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/api/profile" {
					t.Errorf("Path = %q, want /api/profile", r.URL.Path)
				}
				w.WriteHeader(tt.statusCode)
			}))
			defer server.Close()

			client := NewClient(server.URL, "test-token")
			err := client.ValidateToken()

			if (err != nil) != tt.wantErr {
				t.Errorf("ValidateToken() error = %v, wantErr %v", err, tt.wantErr)
			}
		})
	}
}
