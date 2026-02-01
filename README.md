# Hytale Mod Publisher

A CLI tool that parses Hytale mod directories, extracts metadata, resolves asset references, uploads to MinIO S3, and generates structured JSON manifests for auto-generating mod pages.

## Features

- **Parse** Hytale mod manifest.json and content files
- **Extract** items, weapons, projectiles, effects, and recipes
- **Resolve** asset paths (icons, textures, models)
- **Upload** assets to MinIO S3 storage
- **Generate** structured JSON manifests for website integration

## Installation

```bash
go install github.com/zacx-z/hytale-mod-publisher@latest
```

## Usage

### Parse a mod (local paths)

```bash
hytale-mod-publisher parse ./my-mod -o manifest.json
```

### Parse with simulated S3 URLs (dry-run)

```bash
hytale-mod-publisher parse ./my-mod --dry-run -o manifest.json
```

### Publish to MinIO S3

```bash
hytale-mod-publisher publish ./my-mod \
  --minio-endpoint minio.example.com:9000 \
  --minio-access $MINIO_ACCESS_KEY \
  --minio-secret $MINIO_SECRET_KEY \
  --minio-public-url https://s3.example.com \
  -o manifest.json
```

### Validate mod structure

```bash
hytale-mod-publisher validate ./my-mod
```

## Environment Variables

| Variable | Description |
|----------|-------------|
| `MINIO_ENDPOINT` | MinIO server endpoint |
| `MINIO_ACCESS_KEY` | MinIO access key |
| `MINIO_SECRET_KEY` | MinIO secret key |
| `MINIO_PUBLIC_URL` | Public URL base for uploaded assets |

## Output Manifest

The generated manifest includes:

- **Mod metadata**: name, version, authors, dependencies
- **Items**: id, name, type, stats, icon URLs
- **Weapons**: damage profiles (melee/projectile), interactions
- **Projectiles**: physics, launch force, on-hit effects
- **Effects**: status effects, damage over time, visual properties
- **Recipes**: inputs, outputs, crafting bench requirements
- **Assets**: S3 URLs for icons, textures, models

## License

MIT
