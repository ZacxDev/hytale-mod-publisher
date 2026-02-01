// Package schema defines the output data structures for mod manifests.
// These types represent the parsed and normalized mod data ready for
// consumption by the hytalegarage website.
package schema

import "time"

// ModManifest is the top-level output structure containing all parsed mod data.
type ModManifest struct {
	// Mod Metadata (from manifest.json)
	Slug        string   `json:"slug"`                  // kebab-case: "custom-arrows"
	Name        string   `json:"name"`                  // "CustomArrows"
	Version     string   `json:"version"`               // "1.6.0"
	Description string   `json:"description"`           // Full mod description
	Authors     []Author `json:"authors"`               // Mod authors
	Website     string   `json:"website,omitempty"`     // Project website
	LogoURL     string   `json:"logoUrl,omitempty"`     // S3 URL to logo.png

	// Dependencies
	Dependencies         []string `json:"dependencies"`                   // ["Hytale:EntityModule", ...]
	OptionalDependencies []string `json:"optionalDependencies,omitempty"` // Optional deps

	// Content
	Items       []Item       `json:"items"`                 // All items in the mod
	Weapons     []Weapon     `json:"weapons"`               // Items with damage stats
	Projectiles []Projectile `json:"projectiles"`           // Projectile configurations
	Effects     []Effect     `json:"effects"`               // Status effects and trails
	Recipes     []Recipe     `json:"recipes"`               // Crafting recipes
	Prefabs     []Prefab     `json:"prefabs,omitempty"`     // Placeable structures

	// Asset manifest with S3 URLs
	Assets AssetManifest `json:"assets"`

	// Timestamps
	ParsedAt   time.Time `json:"parsedAt"`
	UploadedAt time.Time `json:"uploadedAt,omitempty"`

	// Source info
	SourcePath string `json:"sourcePath,omitempty"` // Original mod directory path
}

// Author represents a mod author.
type Author struct {
	Name  string `json:"name"`
	URL   string `json:"url,omitempty"`
	Email string `json:"email,omitempty"`
}

// Item represents a parsed item definition.
type Item struct {
	ID          string   `json:"id"`          // "Weapon_Arrow_Fire"
	Name        string   `json:"name"`        // "Fire Arrow"
	Description string   `json:"description"` // Item tooltip
	Type        string   `json:"type"`        // "weapon", "consumable", "material", "block"
	Family      string   `json:"family"`      // "Arrow", "Bow", "Sword"
	Quality     string   `json:"quality"`     // "Common", "Uncommon", "Rare", "Epic", "Legendary"
	ItemLevel   int      `json:"itemLevel"`   // Item power level
	MaxStack    int      `json:"maxStack"`    // Maximum stack size
	Categories  []string `json:"categories"`  // ["Items.Weapons"]

	// Tags from the item definition
	Tags map[string][]string `json:"tags,omitempty"` // {"Type": ["Weapon"], "Family": ["Arrow"]}

	// Visual Assets (S3 URLs after upload, local paths before)
	IconURL    string `json:"iconUrl"`              // Inventory icon
	TextureURL string `json:"textureUrl,omitempty"` // 3D model texture
	ModelURL   string `json:"modelUrl,omitempty"`   // .blockymodel file

	// For preview rendering (icon generation settings from game)
	IconProperties *IconProperties `json:"iconProperties,omitempty"`

	// Animations
	PlayerAnimationsID   string `json:"playerAnimationsId,omitempty"`   // Animation set ID
	DroppedItemAnimation string `json:"droppedItemAnimation,omitempty"` // Ground animation

	// Sound
	SoundSetID string `json:"soundSetId,omitempty"` // Item sound set

	// Source file for reference
	SourceFile string `json:"sourceFile,omitempty"`
}

// IconProperties defines how the item icon is rendered in-game.
type IconProperties struct {
	Scale       float64    `json:"scale"`                 // Icon scale
	Rotation    [3]float64 `json:"rotation"`              // [x, y, z] degrees
	Translation [2]float64 `json:"translation,omitempty"` // [x, y] offset
}

// Weapon extends Item with combat-specific stats.
type Weapon struct {
	Item

	// Combat Stats
	Damage    DamageProfile `json:"damage"`              // All damage values
	Knockback *Knockback    `json:"knockback,omitempty"` // Knockback on hit

	// Ranged weapons
	ProjectileID     string `json:"projectileId,omitempty"`     // Linked projectile config ID
	ProjectileConfig string `json:"projectileConfig,omitempty"` // Projectile config file path

	// Interaction info
	PrimaryInteraction   string `json:"primaryInteraction,omitempty"`   // "Knife_Attack", "Bow_Shoot"
	SecondaryInteraction string `json:"secondaryInteraction,omitempty"` // "Knife_Block", "Bow_Aim"
}

// DamageProfile contains all damage values for an item.
type DamageProfile struct {
	Melee      *DamageValues `json:"melee,omitempty"`      // Melee swing damage
	Projectile *DamageValues `json:"projectile,omitempty"` // Ranged hit damage
	Thrown     *DamageValues `json:"thrown,omitempty"`     // Thrown item damage
}

// DamageValues holds damage amounts by type.
type DamageValues struct {
	Physical  int `json:"physical,omitempty"`
	Fire      int `json:"fire,omitempty"`
	Ice       int `json:"ice,omitempty"`
	Poison    int `json:"poison,omitempty"`
	Electric  int `json:"electric,omitempty"`
	Explosive int `json:"explosive,omitempty"`
	True      int `json:"true,omitempty"` // Unmitigated damage
}

// Knockback defines knockback force applied on hit.
type Knockback struct {
	Type         string     `json:"type"`                   // "Force", "Impulse"
	Force        float64    `json:"force"`                  // Knockback strength
	Direction    [3]float64 `json:"direction"`              // Normalized direction [x, y, z]
	VelocityType string     `json:"velocityType,omitempty"` // "Add", "Set"
}

// Projectile represents a projectile configuration.
type Projectile struct {
	ID         string  `json:"id"`                   // "Arrow_Fire"
	Parent     string  `json:"parent,omitempty"`     // Parent config for inheritance
	ConfigFile string  `json:"configFile,omitempty"` // Original file path

	// Physics
	LaunchForce float64           `json:"launchForce"`
	Physics     ProjectilePhysics `json:"physics"`

	// Sound events
	LaunchSoundLocal string `json:"launchSoundLocal,omitempty"`
	LaunchSoundWorld string `json:"launchSoundWorld,omitempty"`

	// Event handlers
	OnSpawn *ProjectileEvent `json:"onSpawn,omitempty"`
	OnHit   *ProjectileEvent `json:"onHit,omitempty"`
	OnMiss  *ProjectileEvent `json:"onMiss,omitempty"`
}

// ProjectilePhysics defines projectile flight behavior.
type ProjectilePhysics struct {
	Type                string  `json:"type"`                          // "Standard"
	Gravity             float64 `json:"gravity"`                       // Gravity strength
	TerminalVelocityAir float64 `json:"terminalVelocityAir"`           // Max speed in air
	TerminalVelocityWater float64 `json:"terminalVelocityWater,omitempty"` // Max speed in water
	RotationMode        string  `json:"rotationMode,omitempty"`        // "VelocityDamped"
	Bounciness          float64 `json:"bounciness"`                    // Bounce factor (0 = no bounce)
	SticksVertically    bool    `json:"sticksVertically,omitempty"`    // Sticks on vertical surfaces
}

// ProjectileEvent represents what happens on spawn/hit/miss.
type ProjectileEvent struct {
	Effects   []string      `json:"effects,omitempty"`   // Applied effect IDs
	Damage    *DamageValues `json:"damage,omitempty"`    // Damage dealt
	Knockback *Knockback    `json:"knockback,omitempty"` // Knockback applied
	Particles []ParticleRef `json:"particles,omitempty"` // Particle systems spawned
	Sounds    []string      `json:"sounds,omitempty"`    // Sound events
	Spawns    []string      `json:"spawns,omitempty"`    // Prefabs/entities spawned
}

// ParticleRef references a particle system with optional scale.
type ParticleRef struct {
	SystemID string  `json:"systemId"`
	Scale    float64 `json:"scale,omitempty"`
}

// Effect represents a status effect or visual effect.
type Effect struct {
	ID         string  `json:"id"`         // "Arrow_Fire_Burn"
	Parent     string  `json:"parent,omitempty"` // Parent effect for inheritance
	Type       string  `json:"type"`       // "status", "projectile_trail", "visual"
	Duration   float64 `json:"duration"`   // Duration in seconds
	IsDebuff   bool    `json:"isDebuff"`   // Whether this is a negative effect
	SourceFile string  `json:"sourceFile,omitempty"`

	// Status effect specific
	DamagePerTick *DamageValues `json:"damagePerTick,omitempty"` // DoT damage
	TickInterval  float64       `json:"tickInterval,omitempty"`  // Seconds between ticks
	Overwrite     bool          `json:"overwrite,omitempty"`     // Overwrites existing effect

	// Visual properties
	IconURL       string   `json:"iconUrl,omitempty"`       // Status bar icon
	Particles     []string `json:"particles,omitempty"`     // Particle effects
	ScreenEffect  string   `json:"screenEffect,omitempty"`  // Screen overlay
	ModelVFX      string   `json:"modelVfx,omitempty"`      // Model visual effect
	Tint          *Tint    `json:"tint,omitempty"`          // Entity color tint
	Sounds        []string `json:"sounds,omitempty"`        // Looping sounds
}

// Tint defines entity color tinting for effects.
type Tint struct {
	Top    string `json:"top"`    // Top color hex "#cf2302"
	Bottom string `json:"bottom"` // Bottom color hex "#100600"
}

// Recipe represents a crafting recipe.
type Recipe struct {
	OutputItemID string  `json:"outputItemId"` // Item produced
	OutputCount  int     `json:"outputCount"`  // Quantity produced
	TimeSeconds  float64 `json:"timeSeconds"`  // Craft time

	// Ingredients
	Inputs []RecipeInput `json:"inputs"` // Required items

	// Crafting station requirement
	Bench *RecipeBench `json:"bench,omitempty"`

	// Resolved URLs for rendering (populated after asset upload)
	OutputIconURL string        `json:"outputIconUrl,omitempty"` // S3 URL for output icon
	InputIcons    []RecipeInput `json:"inputIcons,omitempty"`    // Inputs with resolved URLs
}

// RecipeInput represents an ingredient in a recipe.
type RecipeInput struct {
	ItemID   string `json:"itemId"`             // Item ID required
	Quantity int    `json:"quantity"`           // Amount needed
	IconURL  string `json:"iconUrl,omitempty"`  // Resolved icon URL
	Name     string `json:"name,omitempty"`     // Resolved item name
}

// RecipeBench specifies the crafting station requirement.
type RecipeBench struct {
	ID         string   `json:"id"`                   // "Workbench"
	Type       string   `json:"type"`                 // "Crafting"
	Categories []string `json:"categories,omitempty"` // ["Workbench_Survival"]
}

// Prefab represents a placeable structure/entity.
type Prefab struct {
	ID         string   `json:"id"`                   // Prefab identifier
	Name       string   `json:"name,omitempty"`       // Display name
	Blocks     []string `json:"blocks,omitempty"`     // Block IDs used
	Entities   []string `json:"entities,omitempty"`   // Entity IDs spawned
	SourceFile string   `json:"sourceFile,omitempty"` // Original file path
}

// AssetManifest contains all uploaded asset URLs organized by type.
type AssetManifest struct {
	BaseURL  string            `json:"baseUrl"`            // "https://s3.../hytalegarage/mods/custom-arrows"
	Icons    map[string]string `json:"icons,omitempty"`    // item_id -> icon URL
	Textures map[string]string `json:"textures,omitempty"` // item_id -> texture URL
	Models   map[string]string `json:"models,omitempty"`   // item_id -> blockymodel URL
	Logo     string            `json:"logo,omitempty"`     // Mod logo URL
}

// NewAssetManifest creates an empty asset manifest with the given base URL.
func NewAssetManifest(baseURL string) AssetManifest {
	return AssetManifest{
		BaseURL:  baseURL,
		Icons:    make(map[string]string),
		Textures: make(map[string]string),
		Models:   make(map[string]string),
	}
}
