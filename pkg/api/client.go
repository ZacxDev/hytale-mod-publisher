// Package api provides a client for the HytaleGarage API.
package api

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// Client is the HytaleGarage API client.
type Client struct {
	baseURL    string
	authToken  string
	httpClient *http.Client
}

// UploadResponse is the response from the upload endpoint.
type UploadResponse struct {
	Status         string `json:"status"`
	Slug           string `json:"slug"`
	URL            string `json:"url"`
	AssetsUploaded int    `json:"assetsUploaded"`
}

// ErrorResponse is the error response from the API.
type ErrorResponse struct {
	Error string `json:"error"`
}

// NewClient creates a new API client.
func NewClient(baseURL, authToken string) *Client {
	return &Client{
		baseURL:   strings.TrimSuffix(baseURL, "/"),
		authToken: authToken,
		httpClient: &http.Client{
			Timeout: 5 * time.Minute, // Allow time for large uploads
		},
	}
}

// UploadMod uploads a mod manifest and assets to HytaleGarage.
func (c *Client) UploadMod(manifest *schema.ModManifest, assetPaths []string) (*UploadResponse, error) {
	// Create multipart form
	body := &bytes.Buffer{}
	writer := multipart.NewWriter(body)

	// Add manifest as JSON file
	manifestJSON, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return nil, fmt.Errorf("marshaling manifest: %w", err)
	}

	manifestPart, err := writer.CreateFormFile("manifest", "manifest.json")
	if err != nil {
		return nil, fmt.Errorf("creating manifest part: %w", err)
	}
	if _, err := manifestPart.Write(manifestJSON); err != nil {
		return nil, fmt.Errorf("writing manifest: %w", err)
	}

	// Add assets
	for _, path := range assetPaths {
		if err := c.addAssetToForm(writer, path); err != nil {
			return nil, fmt.Errorf("adding asset %s: %w", path, err)
		}
	}

	if err := writer.Close(); err != nil {
		return nil, fmt.Errorf("closing writer: %w", err)
	}

	// Create request
	url := c.baseURL + "/api/mods/upload"
	req, err := http.NewRequest("POST", url, body)
	if err != nil {
		return nil, fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Content-Type", writer.FormDataContentType())
	req.Header.Set("Authorization", "Bearer "+c.authToken)

	// Send request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	// Read response body
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("reading response: %w", err)
	}

	// Handle errors
	if resp.StatusCode != http.StatusOK {
		var errResp ErrorResponse
		if err := json.Unmarshal(respBody, &errResp); err == nil && errResp.Error != "" {
			return nil, fmt.Errorf("upload failed (%d): %s", resp.StatusCode, errResp.Error)
		}
		return nil, fmt.Errorf("upload failed (%d): %s", resp.StatusCode, string(respBody))
	}

	// Parse success response
	var uploadResp UploadResponse
	if err := json.Unmarshal(respBody, &uploadResp); err != nil {
		return nil, fmt.Errorf("parsing response: %w", err)
	}

	return &uploadResp, nil
}

// addAssetToForm adds an asset file to the multipart form.
func (c *Client) addAssetToForm(writer *multipart.Writer, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()

	filename := filepath.Base(path)
	fieldName := getFieldName(path, filename)

	part, err := writer.CreateFormFile(fieldName, filename)
	if err != nil {
		return err
	}

	_, err = io.Copy(part, file)
	return err
}

// getFieldName determines the form field name based on asset type.
func getFieldName(path, filename string) string {
	ext := strings.ToLower(filepath.Ext(filename))

	switch ext {
	case ".png", ".jpg", ".jpeg", ".webp":
		if strings.Contains(path, "Icons") {
			// Use icon prefix with item ID
			name := strings.TrimSuffix(filename, ext)
			return "icon_" + name
		}
		// Texture
		name := strings.TrimSuffix(filename, ext)
		return "texture_" + name
	case ".blockymodel":
		name := strings.TrimSuffix(filename, ext)
		return "model_" + name
	default:
		return "asset_" + filename
	}
}

// ValidateToken checks if the auth token is valid by making a test request.
func (c *Client) ValidateToken() error {
	url := c.baseURL + "/api/profile"
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return fmt.Errorf("creating request: %w", err)
	}

	req.Header.Set("Authorization", "Bearer "+c.authToken)

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("sending request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusUnauthorized {
		return fmt.Errorf("invalid or expired auth token")
	}
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("token validation failed (%d)", resp.StatusCode)
	}

	return nil
}
