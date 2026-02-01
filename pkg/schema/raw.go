// Package schema contains raw JSON structures matching Hytale mod file formats.
// These are used for parsing and are converted to the output types in types.go.
package schema

import "encoding/json"

// RawManifest matches the manifest.json file structure.
type RawManifest struct {
	Group                string            `json:"Group"`
	Name                 string            `json:"Name"`
	Version              string            `json:"Version"`
	Description          string            `json:"Description"`
	Authors              []RawAuthor       `json:"Authors"`
	Website              string            `json:"Website"`
	Main                 string            `json:"Main"`
	Dependencies         map[string]string `json:"Dependencies"`
	OptionalDependencies map[string]string `json:"OptionalDependencies"`
	LoadBefore           map[string]string `json:"LoadBefore"`
	DisabledByDefault    bool              `json:"DisabledByDefault"`
	IncludesAssetPack    bool              `json:"IncludesAssetPack"`
	SubPlugins           []string          `json:"SubPlugins"`
}

// RawAuthor matches the author object in manifest.json.
type RawAuthor struct {
	Name  string `json:"Name"`
	Email string `json:"Email"`
	URL   string `json:"Url"`
}

// RawItem matches the Server/Item/Items/**/*.json structure.
type RawItem struct {
	ID                     string                 `json:"Id"`
	TranslationProperties  RawTranslation         `json:"TranslationProperties"`
	Categories             []string               `json:"Categories"`
	Quality                string                 `json:"Quality"`
	ItemLevel              int                    `json:"ItemLevel"`
	PlayerAnimationsID     string                 `json:"PlayerAnimationsId"`
	IconProperties         *RawIconProperties     `json:"IconProperties"`
	Model                  string                 `json:"Model"`
	Texture                string                 `json:"Texture"`
	Icon                   string                 `json:"Icon"`
	Interactions           *RawInteractions       `json:"Interactions"`
	InteractionVars        map[string]interface{} `json:"InteractionVars"`
	MaxStack               int                    `json:"MaxStack"`
	DroppedItemAnimation   string                 `json:"DroppedItemAnimation"`
	Tags                   map[string][]string    `json:"Tags"`
	Weapon                 *struct{}              `json:"Weapon"`    // Empty object indicates weapon
	Consumable             *struct{}              `json:"Consumable"` // Consumable item
	ItemSoundSetID         string                 `json:"ItemSoundSetId"`
	Recipe                 *RawRecipe             `json:"Recipe"`
}

// RawTranslation holds localized name and description.
type RawTranslation struct {
	Name        string `json:"Name"`
	Description string `json:"Description"`
}

// RawIconProperties defines icon rendering settings.
type RawIconProperties struct {
	Scale       float64    `json:"Scale"`
	Rotation    [3]float64 `json:"Rotation"`
	Translation [2]float64 `json:"Translation"`
}

// RawInteractions specifies primary/secondary interactions.
type RawInteractions struct {
	Primary   string `json:"Primary"`
	Secondary string `json:"Secondary"`
}

// RawRecipe is embedded in item definitions.
type RawRecipe struct {
	TimeSeconds      float64              `json:"TimeSeconds"`
	Input            []RawRecipeInput     `json:"Input"`
	BenchRequirement []RawBenchRequirement `json:"BenchRequirement"`
}

// RawRecipeInput is an ingredient in a recipe.
type RawRecipeInput struct {
	ItemID   string `json:"ItemId"`
	Quantity int    `json:"Quantity"`
}

// RawBenchRequirement specifies crafting station.
type RawBenchRequirement struct {
	ID         string   `json:"Id"`
	Type       string   `json:"Type"`
	Categories []string `json:"Categories"`
}

// RawInteractionVar is used for parsing InteractionVars which have nested structure.
type RawInteractionVar struct {
	Interactions []RawInteractionDef `json:"Interactions"`
}

// RawInteractionDef defines a single interaction override.
type RawInteractionDef struct {
	Parent           string              `json:"Parent"`
	ProjectileID     string              `json:"ProjectileId"`
	DamageCalculator *RawDamageCalculator `json:"DamageCalculator"`
}

// RawDamageCalculator holds damage values.
type RawDamageCalculator struct {
	BaseDamage RawDamageValues `json:"BaseDamage"`
}

// RawDamageValues maps damage type to amount.
type RawDamageValues struct {
	Physical  int `json:"Physical"`
	Fire      int `json:"Fire"`
	Ice       int `json:"Ice"`
	Poison    int `json:"Poison"`
	Electric  int `json:"Electric"`
	Explosive int `json:"Explosive"`
	True      int `json:"True"`
}

// RawProjectileConfig matches Server/ProjectileConfigs/**/*.json.
type RawProjectileConfig struct {
	Parent                string                `json:"Parent"`
	LaunchForce           float64               `json:"LaunchForce"`
	Physics               *RawProjectilePhysics `json:"Physics"`
	LaunchLocalSoundEventID string              `json:"LaunchLocalSoundEventId"`
	LaunchWorldSoundEventID string              `json:"LaunchWorldSoundEventId"`
	Interactions          *RawProjectileInteractions `json:"Interactions"`
}

// RawProjectilePhysics defines flight behavior.
type RawProjectilePhysics struct {
	Type                  string  `json:"Type"`
	Gravity               float64 `json:"Gravity"`
	TerminalVelocityAir   float64 `json:"TerminalVelocityAir"`
	TerminalVelocityWater float64 `json:"TerminalVelocityWater"`
	RotationMode          string  `json:"RotationMode"`
	Bounciness            float64 `json:"Bounciness"`
	SticksVertically      bool    `json:"SticksVertically"`
}

// RawProjectileInteractions holds event handlers.
type RawProjectileInteractions struct {
	ProjectileSpawn *RawProjectileEventChain `json:"ProjectileSpawn"`
	ProjectileHit   *RawProjectileEventChain `json:"ProjectileHit"`
	ProjectileMiss  *RawProjectileEventChain `json:"ProjectileMiss"`
}

// RawProjectileEventChain is a chain of interactions for an event.
type RawProjectileEventChain struct {
	Cooldown     *RawCooldown         `json:"Cooldown"`
	Rules        *RawInteractionRules `json:"Rules"`
	Interactions []RawInteractionItem `json:"Interactions"`
}

// RawInteractionItem can be either a string reference or an interaction object.
// We use json.RawMessage and unmarshal manually.
type RawInteractionItem struct {
	IsReference bool                     // true if this is a string reference
	Reference   string                   // e.g., "Common_Projectile_Despawn"
	Interaction *RawProjectileInteraction // parsed interaction object
}

// UnmarshalJSON handles both string and object forms.
func (r *RawInteractionItem) UnmarshalJSON(data []byte) error {
	// Try string first
	var s string
	if err := json.Unmarshal(data, &s); err == nil {
		r.IsReference = true
		r.Reference = s
		return nil
	}

	// Try object
	var interaction RawProjectileInteraction
	if err := json.Unmarshal(data, &interaction); err != nil {
		return err
	}
	r.IsReference = false
	r.Interaction = &interaction
	return nil
}

// RawCooldown specifies cooldown time.
type RawCooldown struct {
	Cooldown float64 `json:"Cooldown"`
}

// RawInteractionRules specifies interaction chain rules.
type RawInteractionRules struct {
	Interrupting []string `json:"Interrupting"`
}

// RawProjectileInteraction is a single interaction in an event chain.
type RawProjectileInteraction struct {
	Type             string              `json:"Type"` // "ApplyEffect", "DamageEntity", "RemoveEntity", "Simple"
	Entity           string              `json:"Entity"` // "User", "Target"
	EffectID         string              `json:"EffectId"`
	Parent           string              `json:"Parent"`
	DamageCalculator *RawDamageCalculator `json:"DamageCalculator"`
	DamageEffects    *RawDamageEffects   `json:"DamageEffects"`
	RunTime          float64             `json:"RunTime"`
	Effects          *RawSimpleEffects   `json:"Effects"`
}

// RawDamageEffects contains knockback, particles, sounds for damage.
type RawDamageEffects struct {
	Knockback           *RawKnockback       `json:"Knockback"`
	WorldParticles      []RawParticle       `json:"WorldParticles"`
	WorldSoundEventID   string              `json:"WorldSoundEventId"`
	LocalSoundEventID   string              `json:"LocalSoundEventId"`
}

// RawKnockback defines knockback force.
type RawKnockback struct {
	Type         string        `json:"Type"`
	Direction    RawVector3    `json:"Direction"`
	Force        float64       `json:"Force"`
	VelocityType string        `json:"VelocityType"`
}

// RawVector3 is a 3D vector.
type RawVector3 struct {
	X float64 `json:"X"`
	Y float64 `json:"Y"`
	Z float64 `json:"Z"`
}

// RawParticle references a particle system.
type RawParticle struct {
	SystemID string  `json:"SystemId"`
	Scale    float64 `json:"Scale"`
}

// RawSimpleEffects is for Simple interaction type.
type RawSimpleEffects struct {
	WorldSoundEventID string `json:"WorldSoundEventId"`
	LocalSoundEventID string `json:"LocalSoundEventId"`
}

// RawEffect matches Server/Entity/Effects/**/*.json.
type RawEffect struct {
	Parent           string             `json:"Parent"`
	Duration         float64            `json:"Duration"`
	Debuff           bool               `json:"Debuff"`
	Overwrite        bool               `json:"Overwrite"`
	EntityBottomTint string             `json:"EntityBottomTint"`
	EntityTopTint    string             `json:"EntityTopTint"`
	ScreenEffect     string             `json:"ScreenEffect"`
	Particles        []RawParticle      `json:"Particles"`
	ModelVFX         string             `json:"ModelVFX"`
	WorldSoundEventID string            `json:"WorldSoundEventId"`
	LocalSoundEventID string            `json:"LocalSoundEventId"`
	StatusIcon       string             `json:"StatusIcon"`
	DamageCalculator *RawDamageCalculator `json:"DamageCalculator"`
	Cooldown         *RawCooldown       `json:"Cooldown"`
}

// RawPrefab matches Server/Prefabs/**/*.prefab.json.
type RawPrefab struct {
	Blocks   []RawPrefabBlock   `json:"Blocks"`
	Entities []RawPrefabEntity  `json:"Entities"`
}

// RawPrefabBlock is a block placement in a prefab.
type RawPrefabBlock struct {
	Position RawVector3 `json:"Position"`
	BlockID  string     `json:"BlockId"`
}

// RawPrefabEntity is an entity spawn in a prefab.
type RawPrefabEntity struct {
	Position string `json:"Position"`
	EntityID string `json:"EntityId"`
}
