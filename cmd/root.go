// Package cmd implements the CLI commands.
package cmd

import (
	"context"
	"encoding/json"
	"fmt"
	"os"

	"github.com/spf13/cobra"
	"github.com/zacx-z/hytale-mod-publisher/pkg/api"
	"github.com/zacx-z/hytale-mod-publisher/pkg/generator"
	"github.com/zacx-z/hytale-mod-publisher/pkg/parser"
	"github.com/zacx-z/hytale-mod-publisher/pkg/resolver"
	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
	"github.com/zacx-z/hytale-mod-publisher/pkg/uploader"
)

var (
	// Flags
	outputPath     string
	minioEndpoint  string
	minioBucket    string
	minioAccess    string
	minioSecret    string
	minioPublicURL string
	dryRun         bool
	verbose        bool

	// Upload command flags
	authToken string
	apiURL    string
)

// rootCmd is the base command.
var rootCmd = &cobra.Command{
	Use:   "hytale-mod-publisher",
	Short: "Parse and publish Hytale mod assets",
	Long: `A CLI tool that parses Hytale mod directories, extracts metadata,
resolves asset references, uploads to MinIO S3, and generates structured
JSON manifests for auto-generating mod pages.`,
}

// parseCmd parses a mod without uploading.
var parseCmd = &cobra.Command{
	Use:   "parse [mod-directory]",
	Short: "Parse a mod and output JSON manifest",
	Args:  cobra.ExactArgs(1),
	RunE:  runParse,
}

// publishCmd parses and uploads a mod.
var publishCmd = &cobra.Command{
	Use:   "publish [mod-directory]",
	Short: "Parse a mod, upload assets to S3, and output manifest",
	Args:  cobra.ExactArgs(1),
	RunE:  runPublish,
}

// validateCmd validates a mod structure.
var validateCmd = &cobra.Command{
	Use:   "validate [mod-directory]",
	Short: "Validate mod structure and asset references",
	Args:  cobra.ExactArgs(1),
	RunE:  runValidate,
}

// uploadCmd uploads a mod to HytaleGarage.
var uploadCmd = &cobra.Command{
	Use:   "upload [mod-directory]",
	Short: "Upload a mod to HytaleGarage",
	Long: `Parse a mod and upload its manifest and assets to HytaleGarage.

Requires authentication via --auth-token or HYTALEGARAGE_TOKEN environment variable.
Get your auth token from https://hytalegarage.com/profile after signing in.`,
	Args: cobra.ExactArgs(1),
	RunE: runUpload,
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "Verbose output")

	// Parse command flags
	parseCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output JSON file path (default: stdout)")
	parseCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate S3 URLs without uploading")

	// Publish command flags
	publishCmd.Flags().StringVarP(&outputPath, "output", "o", "", "Output JSON file path (default: stdout)")
	publishCmd.Flags().StringVar(&minioEndpoint, "minio-endpoint", "", "MinIO endpoint (or MINIO_ENDPOINT env)")
	publishCmd.Flags().StringVar(&minioBucket, "minio-bucket", "hytalegarage", "MinIO bucket name")
	publishCmd.Flags().StringVar(&minioAccess, "minio-access", "", "MinIO access key (or MINIO_ACCESS_KEY env)")
	publishCmd.Flags().StringVar(&minioSecret, "minio-secret", "", "MinIO secret key (or MINIO_SECRET_KEY env)")
	publishCmd.Flags().StringVar(&minioPublicURL, "minio-public-url", "", "MinIO public URL (or MINIO_PUBLIC_URL env)")
	publishCmd.Flags().BoolVar(&dryRun, "dry-run", false, "Simulate upload without actually uploading")

	// Upload command flags
	uploadCmd.Flags().StringVar(&authToken, "auth-token", "", "HytaleGarage auth token (or HYTALEGARAGE_TOKEN env)")
	uploadCmd.Flags().StringVar(&apiURL, "api-url", "https://hytalegarage.com", "HytaleGarage API URL")

	rootCmd.AddCommand(parseCmd)
	rootCmd.AddCommand(publishCmd)
	rootCmd.AddCommand(validateCmd)
	rootCmd.AddCommand(uploadCmd)
}

// Execute runs the CLI.
func Execute() error {
	return rootCmd.Execute()
}

func runParse(cmd *cobra.Command, args []string) error {
	modPath := args[0]

	if verbose {
		fmt.Fprintf(os.Stderr, "Parsing mod at: %s\n", modPath)
	}

	// Parse the mod
	modParser, err := parser.NewModParser(modPath)
	if err != nil {
		return fmt.Errorf("initializing parser: %w", err)
	}

	manifest, err := modParser.Parse()
	if err != nil {
		return fmt.Errorf("parsing mod: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d items, %d weapons, %d projectiles, %d effects, %d recipes\n",
			len(manifest.Items), len(manifest.Weapons), len(manifest.Projectiles),
			len(manifest.Effects), len(manifest.Recipes))
	}

	// Resolve assets
	assetResolver := resolver.NewAssetResolver(modParser.ResourcesRoot())
	if err := assetResolver.DiscoverAssets(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: error discovering assets: %v\n", err)
	}

	resolved, err := assetResolver.ResolveAllAssets(manifest)
	if err != nil {
		return fmt.Errorf("resolving assets: %w", err)
	}

	if resolved.HasErrors() && verbose {
		fmt.Fprintf(os.Stderr, "%s", resolved.ErrorSummary())
	}

	// Generate manifest with local paths or dry-run URLs
	gen := generator.NewManifestGenerator("")
	if dryRun {
		// Simulate S3 URLs
		dryUploader := uploader.NewDryRunUploader("https://s3.example.com/hytalegarage", "mods/"+manifest.Slug)
		mockURLs := dryUploader.UploadAll(resolved.AllAssets())
		manifest = gen.Generate(manifest, resolved, mockURLs)
	} else {
		manifest = gen.GenerateLocal(manifest, resolved)
	}

	// Output
	return outputManifest(manifest)
}

func runPublish(cmd *cobra.Command, args []string) error {
	modPath := args[0]

	// Get MinIO config from flags or env
	cfg := uploader.MinIOConfig{
		Endpoint:  getEnvOrFlag(minioEndpoint, "MINIO_ENDPOINT"),
		AccessKey: getEnvOrFlag(minioAccess, "MINIO_ACCESS_KEY"),
		SecretKey: getEnvOrFlag(minioSecret, "MINIO_SECRET_KEY"),
		PublicURL: getEnvOrFlag(minioPublicURL, "MINIO_PUBLIC_URL"),
		Bucket:    minioBucket,
		UseSSL:    false,
	}

	if !dryRun {
		if cfg.Endpoint == "" {
			return fmt.Errorf("MinIO endpoint required (--minio-endpoint or MINIO_ENDPOINT)")
		}
		if cfg.AccessKey == "" || cfg.SecretKey == "" {
			return fmt.Errorf("MinIO credentials required")
		}
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Parsing mod at: %s\n", modPath)
	}

	// Parse the mod
	modParser, err := parser.NewModParser(modPath)
	if err != nil {
		return fmt.Errorf("initializing parser: %w", err)
	}

	manifest, err := modParser.Parse()
	if err != nil {
		return fmt.Errorf("parsing mod: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d items, %d weapons, %d projectiles, %d effects, %d recipes\n",
			len(manifest.Items), len(manifest.Weapons), len(manifest.Projectiles),
			len(manifest.Effects), len(manifest.Recipes))
	}

	// Resolve assets
	assetResolver := resolver.NewAssetResolver(modParser.ResourcesRoot())
	if err := assetResolver.DiscoverAssets(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: error discovering assets: %v\n", err)
	}

	resolved, err := assetResolver.ResolveAllAssets(manifest)
	if err != nil {
		return fmt.Errorf("resolving assets: %w", err)
	}

	if resolved.HasErrors() && verbose {
		fmt.Fprintf(os.Stderr, "%s", resolved.ErrorSummary())
	}

	assetPaths := resolved.AllAssets()
	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d assets to upload\n", len(assetPaths))
	}

	var uploadedURLs map[string]string

	if dryRun {
		// Simulate uploads
		dryUploader := uploader.NewDryRunUploader(
			orDefault(cfg.PublicURL, "https://s3.example.com/hytalegarage"),
			"mods/"+manifest.Slug,
		)
		uploadedURLs = dryUploader.UploadAll(assetPaths)
		if verbose {
			fmt.Fprintf(os.Stderr, "Dry run: simulated %d uploads\n", len(uploadedURLs))
		}
	} else {
		// Actually upload
		cfg.PathPrefix = "mods/" + manifest.Slug

		minioUploader, err := uploader.NewMinIOUploader(cfg)
		if err != nil {
			return fmt.Errorf("creating uploader: %w", err)
		}

		ctx := context.Background()
		if err := minioUploader.EnsureBucket(ctx); err != nil {
			return fmt.Errorf("ensuring bucket: %w", err)
		}

		uploadedURLs, err = minioUploader.UploadAll(ctx, assetPaths)
		if err != nil {
			return fmt.Errorf("uploading assets: %w", err)
		}

		if verbose {
			fmt.Fprintf(os.Stderr, "Uploaded %d assets\n", len(uploadedURLs))
		}
	}

	// Generate final manifest
	gen := generator.NewManifestGenerator(cfg.PublicURL + "/" + cfg.Bucket + "/mods/" + manifest.Slug)
	manifest = gen.Generate(manifest, resolved, uploadedURLs)

	return outputManifest(manifest)
}

func runUpload(cmd *cobra.Command, args []string) error {
	modPath := args[0]

	// Get auth token from flag or env
	token := getEnvOrFlag(authToken, "HYTALEGARAGE_TOKEN")
	if token == "" {
		return fmt.Errorf("auth token required (--auth-token or HYTALEGARAGE_TOKEN env)")
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Parsing mod at: %s\n", modPath)
	}

	// Parse the mod
	modParser, err := parser.NewModParser(modPath)
	if err != nil {
		return fmt.Errorf("initializing parser: %w", err)
	}

	manifest, err := modParser.Parse()
	if err != nil {
		return fmt.Errorf("parsing mod: %w", err)
	}

	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d items, %d weapons, %d projectiles, %d effects, %d recipes\n",
			len(manifest.Items), len(manifest.Weapons), len(manifest.Projectiles),
			len(manifest.Effects), len(manifest.Recipes))
	}

	// Resolve assets
	assetResolver := resolver.NewAssetResolver(modParser.ResourcesRoot())
	if err := assetResolver.DiscoverAssets(); err != nil {
		fmt.Fprintf(os.Stderr, "Warning: error discovering assets: %v\n", err)
	}

	resolved, err := assetResolver.ResolveAllAssets(manifest)
	if err != nil {
		return fmt.Errorf("resolving assets: %w", err)
	}

	if resolved.HasErrors() && verbose {
		fmt.Fprintf(os.Stderr, "%s", resolved.ErrorSummary())
	}

	assetPaths := resolved.AllAssets()
	if verbose {
		fmt.Fprintf(os.Stderr, "Found %d assets to upload\n", len(assetPaths))
	}

	// Create API client
	client := api.NewClient(apiURL, token)

	// Validate token first
	if verbose {
		fmt.Fprintf(os.Stderr, "Validating auth token...\n")
	}
	if err := client.ValidateToken(); err != nil {
		return fmt.Errorf("authentication failed: %w", err)
	}

	// Upload mod
	if verbose {
		fmt.Fprintf(os.Stderr, "Uploading mod '%s' to %s...\n", manifest.Slug, apiURL)
	}

	resp, err := client.UploadMod(manifest, assetPaths)
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}

	fmt.Printf("Successfully uploaded mod!\n")
	fmt.Printf("  Status: %s\n", resp.Status)
	fmt.Printf("  Slug: %s\n", resp.Slug)
	fmt.Printf("  URL: %s%s\n", apiURL, resp.URL)
	fmt.Printf("  Assets uploaded: %d\n", resp.AssetsUploaded)

	return nil
}

func runValidate(cmd *cobra.Command, args []string) error {
	modPath := args[0]

	fmt.Fprintf(os.Stderr, "Validating mod at: %s\n", modPath)

	// Parse the mod
	modParser, err := parser.NewModParser(modPath)
	if err != nil {
		return fmt.Errorf("initialization failed: %w", err)
	}

	manifest, err := modParser.Parse()
	if err != nil {
		return fmt.Errorf("parsing failed: %w", err)
	}

	fmt.Printf("Mod: %s v%s\n", manifest.Name, manifest.Version)
	fmt.Printf("  Items: %d\n", len(manifest.Items))
	fmt.Printf("  Weapons: %d\n", len(manifest.Weapons))
	fmt.Printf("  Projectiles: %d\n", len(manifest.Projectiles))
	fmt.Printf("  Effects: %d\n", len(manifest.Effects))
	fmt.Printf("  Recipes: %d\n", len(manifest.Recipes))

	// Resolve assets
	assetResolver := resolver.NewAssetResolver(modParser.ResourcesRoot())
	if err := assetResolver.DiscoverAssets(); err != nil {
		fmt.Printf("  Warning: %v\n", err)
	}

	resolved, _ := assetResolver.ResolveAllAssets(manifest)
	fmt.Printf("  Assets resolved: %d\n", len(resolved.AllAssets()))

	if resolved.HasErrors() {
		fmt.Printf("\nAsset errors:\n%s", resolved.ErrorSummary())
		return fmt.Errorf("validation failed with %d errors", len(resolved.Errors))
	}

	fmt.Println("\nValidation passed!")
	return nil
}

func outputManifest(manifest *schema.ModManifest) error {
	data, err := json.MarshalIndent(manifest, "", "  ")
	if err != nil {
		return fmt.Errorf("serializing manifest: %w", err)
	}

	if outputPath != "" {
		if err := os.WriteFile(outputPath, data, 0644); err != nil {
			return fmt.Errorf("writing output: %w", err)
		}
		if verbose {
			fmt.Fprintf(os.Stderr, "Wrote manifest to: %s\n", outputPath)
		}
	} else {
		fmt.Println(string(data))
	}

	return nil
}

func getEnvOrFlag(flag, envVar string) string {
	if flag != "" {
		return flag
	}
	return os.Getenv(envVar)
}

func orDefault(val, def string) string {
	if val != "" {
		return val
	}
	return def
}
