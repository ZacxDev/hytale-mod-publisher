package uploader

import (
	"testing"
)

func TestDetectContentType(t *testing.T) {
	tests := []struct {
		path     string
		expected string
	}{
		{"icon.png", "image/png"},
		{"texture.PNG", "image/png"},
		{"photo.jpg", "image/jpeg"},
		{"photo.jpeg", "image/jpeg"},
		{"image.webp", "image/webp"},
		{"anim.gif", "image/gif"},
		{"icon.svg", "image/svg+xml"},
		{"item.json", "application/json"},
		{"model.blockymodel", "application/json"},
		{"anim.blockyanim", "application/json"},
		{"unknown.xyz", "chemical/x-xyz"}, // mime package knows .xyz
		{"noextension", "application/octet-stream"},
		{"file.qwerty", "application/octet-stream"}, // truly unknown
	}

	for _, tt := range tests {
		t.Run(tt.path, func(t *testing.T) {
			result := detectContentType(tt.path)
			if result != tt.expected {
				t.Errorf("detectContentType(%q) = %q, want %q", tt.path, result, tt.expected)
			}
		})
	}
}

func TestMinIOUploader_objectName(t *testing.T) {
	uploader := &MinIOUploader{
		pathPrefix: "mods/custom-arrows",
	}

	tests := []struct {
		localPath string
		expected  string
	}{
		{"/path/Common/Icons/ItemsGenerated/Fire_Arrow.png", "mods/custom-arrows/icons/Fire_Arrow.png"},
		{"/path/Common/Items/Textures/Arrow_Texture.png", "mods/custom-arrows/textures/Arrow_Texture.png"},
		{"/path/Common/Items/Arrow.blockymodel", "mods/custom-arrows/models/Arrow.blockymodel"},
		{"/path/Common/Animations/Attack.blockyanim", "mods/custom-arrows/animations/Attack.blockyanim"},
		{"/path/Other/file.txt", "mods/custom-arrows/assets/file.txt"},
		{"/path/Common/Icons/Logo.jpg", "mods/custom-arrows/icons/Logo.jpg"},
	}

	for _, tt := range tests {
		t.Run(tt.localPath, func(t *testing.T) {
			result := uploader.objectName(tt.localPath)
			if result != tt.expected {
				t.Errorf("objectName(%q) = %q, want %q", tt.localPath, result, tt.expected)
			}
		})
	}
}

func TestNewDryRunUploader(t *testing.T) {
	uploader := NewDryRunUploader("https://s3.example.com", "mods/test-mod")

	if uploader == nil {
		t.Fatal("expected non-nil uploader")
	}
	if uploader.publicURL != "https://s3.example.com" {
		t.Errorf("publicURL = %q", uploader.publicURL)
	}
	if uploader.pathPrefix != "mods/test-mod" {
		t.Errorf("pathPrefix = %q", uploader.pathPrefix)
	}
}

func TestDryRunUploader_UploadAll(t *testing.T) {
	uploader := NewDryRunUploader("https://s3.example.com", "mods/test-mod")

	paths := []string{
		"/path/Common/Icons/ItemsGenerated/Fire_Arrow.png",
		"/path/Common/Items/Textures/Arrow_Texture.png",
		"/path/Common/Items/Arrow.blockymodel",
		"/path/Other/data.json",
	}

	result := uploader.UploadAll(paths)

	if len(result) != 4 {
		t.Fatalf("len(result) = %d, want 4", len(result))
	}

	// Check icon path (has "Icons" in path)
	if url, ok := result["/path/Common/Icons/ItemsGenerated/Fire_Arrow.png"]; !ok {
		t.Error("expected icon path in result")
	} else if url != "https://s3.example.com/mods/test-mod/icons/Fire_Arrow.png" {
		t.Errorf("icon URL = %q", url)
	}

	// Check texture path (png without "Icons")
	if url, ok := result["/path/Common/Items/Textures/Arrow_Texture.png"]; !ok {
		t.Error("expected texture path in result")
	} else if url != "https://s3.example.com/mods/test-mod/textures/Arrow_Texture.png" {
		t.Errorf("texture URL = %q", url)
	}

	// Check model path
	if url, ok := result["/path/Common/Items/Arrow.blockymodel"]; !ok {
		t.Error("expected model path in result")
	} else if url != "https://s3.example.com/mods/test-mod/models/Arrow.blockymodel" {
		t.Errorf("model URL = %q", url)
	}

	// Check other file (falls through to assets)
	if url, ok := result["/path/Other/data.json"]; !ok {
		t.Error("expected other path in result")
	} else if url != "https://s3.example.com/mods/test-mod/assets/data.json" {
		t.Errorf("other URL = %q", url)
	}
}

func TestDryRunUploader_UploadAll_Empty(t *testing.T) {
	uploader := NewDryRunUploader("https://s3.example.com", "mods/test")

	result := uploader.UploadAll([]string{})

	if len(result) != 0 {
		t.Errorf("expected empty result, got %d items", len(result))
	}
}

func TestMinIOConfig(t *testing.T) {
	cfg := MinIOConfig{
		Endpoint:   "minio.example.com:9000",
		AccessKey:  "access",
		SecretKey:  "secret",
		Bucket:     "mybucket",
		PublicURL:  "https://s3.example.com",
		UseSSL:     true,
		PathPrefix: "mods/test",
	}

	if cfg.Endpoint != "minio.example.com:9000" {
		t.Errorf("Endpoint = %q", cfg.Endpoint)
	}
	if cfg.Bucket != "mybucket" {
		t.Errorf("Bucket = %q", cfg.Bucket)
	}
	if !cfg.UseSSL {
		t.Error("UseSSL should be true")
	}
}

// Note: Testing NewMinIOUploader, EnsureBucket, UploadFile, and UploadAll
// requires a live MinIO server or mocking the minio-go client.
// For integration tests, use a test container or mock server.
