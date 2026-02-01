# Hytale Mod Publisher

CLI tool that parses Hytale mod directories, uploads assets to MinIO S3, and generates JSON manifests for the hytalegarage website.

## Build & Test

```bash
go build -o hytale-mod-publisher .    # Build binary
go test ./... -cover                   # Run all tests with coverage
go test ./pkg/parser -v                # Run specific package tests
```

## Project Structure

```
cmd/           # CLI commands (parse, publish, validate)
pkg/
├── schema/    # Data types: ModManifest, Item, Weapon, Projectile, Effect, Recipe
├── parser/    # Parse Hytale JSON files into schema types
├── resolver/  # Discover assets, resolve recipe ingredients
├── generator/ # Generate final manifest with S3 URLs
└── uploader/  # MinIO S3 upload (and DryRunUploader for testing)
```

## Key Conventions

- **Schema types** in `pkg/schema/types.go` are the output format (JSON tags use camelCase)
- **Raw types** in `pkg/schema/raw.go` match Hytale's JSON format (PascalCase fields)
- `Weapon` embeds `Item` - access fields via `weapon.Item.ID` or just `weapon.ID`
- Parser functions return `(item, weapon, recipe, error)` tuples - weapon/recipe may be nil

## Hytale Mod Structure

Mods are parsed from this directory layout:
```
my-mod/
├── manifest.json                           # Mod metadata
├── src/main/resources/
│   ├── Server/Item/Items/**/*.json        # Item definitions
│   ├── Server/ProjectileConfigs/**/*.json # Projectile physics
│   ├── Server/Entity/Effects/**/*.json    # Status effects
│   └── Common/
│       ├── Icons/ItemsGenerated/*.png     # Item icons
│       ├── Items/**/*.blockymodel         # 3D models
│       └── Items/**/*_Texture.png         # Model textures
```

## Testing Without MinIO

Use `--dry-run` flag to simulate S3 uploads:
```bash
./hytale-mod-publisher parse ../custom-arrows --dry-run -o manifest.json
```

Or use `DryRunUploader` in tests - it generates mock URLs without network calls.

## Common Gotchas

- Projectile `Interactions` arrays can contain both objects AND string references (e.g., `"Common_Projectile_Despawn"`) - the parser skips string references
- Recipe inputs reference vanilla items by ID (e.g., `Weapon_Arrow_Crude`) - use `RecipeResolver` to get display names
- Asset paths in item JSON are relative to `Common/` directory
- The uploader categorizes files by extension AND path (`Icons/` → icons, `.blockymodel` → models)
