package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// ProjectileParser parses projectile configuration files.
type ProjectileParser struct {
	modRoot string
}

// NewProjectileParser creates a new projectile parser.
func NewProjectileParser(modRoot string) *ProjectileParser {
	return &ProjectileParser{modRoot: modRoot}
}

// ParseAll finds and parses all projectile config files in the mod.
func (p *ProjectileParser) ParseAll() ([]schema.Projectile, error) {
	configsDir := filepath.Join(p.modRoot, "Server", "ProjectileConfigs")

	var projectiles []schema.Projectile

	err := filepath.Walk(configsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}

		proj, err := p.ParseFile(path)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}

		if proj != nil {
			projectiles = append(projectiles, *proj)
		}

		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return projectiles, nil
}

// ParseFile parses a single projectile config file.
func (p *ProjectileParser) ParseFile(path string) (*schema.Projectile, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	var raw schema.RawProjectileConfig
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}

	return p.convert(raw, path), nil
}

// convert transforms a RawProjectileConfig to a schema.Projectile.
func (p *ProjectileParser) convert(raw schema.RawProjectileConfig, sourcePath string) *schema.Projectile {
	// Extract ID from filename: Projectile_Config_Arrow_Fire.json -> Arrow_Fire
	filename := filepath.Base(sourcePath)
	id := strings.TrimSuffix(filename, ".json")
	id = strings.TrimPrefix(id, "Projectile_Config_")

	relPath, _ := filepath.Rel(p.modRoot, sourcePath)

	proj := &schema.Projectile{
		ID:               id,
		Parent:           raw.Parent,
		ConfigFile:       relPath,
		LaunchForce:      raw.LaunchForce,
		LaunchSoundLocal: raw.LaunchLocalSoundEventID,
		LaunchSoundWorld: raw.LaunchWorldSoundEventID,
	}

	// Physics
	if raw.Physics != nil {
		proj.Physics = schema.ProjectilePhysics{
			Type:                  raw.Physics.Type,
			Gravity:               raw.Physics.Gravity,
			TerminalVelocityAir:   raw.Physics.TerminalVelocityAir,
			TerminalVelocityWater: raw.Physics.TerminalVelocityWater,
			RotationMode:          raw.Physics.RotationMode,
			Bounciness:            raw.Physics.Bounciness,
			SticksVertically:      raw.Physics.SticksVertically,
		}
	}

	// Event handlers
	if raw.Interactions != nil {
		if raw.Interactions.ProjectileSpawn != nil {
			proj.OnSpawn = p.convertEventChain(raw.Interactions.ProjectileSpawn)
		}
		if raw.Interactions.ProjectileHit != nil {
			proj.OnHit = p.convertEventChain(raw.Interactions.ProjectileHit)
		}
		if raw.Interactions.ProjectileMiss != nil {
			proj.OnMiss = p.convertEventChain(raw.Interactions.ProjectileMiss)
		}
	}

	return proj
}

// convertEventChain converts a raw event chain to a ProjectileEvent.
func (p *ProjectileParser) convertEventChain(chain *schema.RawProjectileEventChain) *schema.ProjectileEvent {
	if chain == nil || len(chain.Interactions) == 0 {
		return nil
	}

	event := &schema.ProjectileEvent{}

	for _, item := range chain.Interactions {
		// Skip string references (like "Common_Projectile_Despawn")
		if item.IsReference {
			continue
		}

		interaction := item.Interaction
		if interaction == nil {
			continue
		}

		switch interaction.Type {
		case "ApplyEffect":
			if interaction.EffectID != "" {
				event.Effects = append(event.Effects, interaction.EffectID)
			}

		case "DamageEntity":
			if interaction.DamageCalculator != nil {
				event.Damage = convertRawDamage(&interaction.DamageCalculator.BaseDamage)
			}
			if interaction.DamageEffects != nil {
				p.extractDamageEffects(interaction.DamageEffects, event)
			}

		case "Simple":
			if interaction.Effects != nil {
				if interaction.Effects.WorldSoundEventID != "" {
					event.Sounds = append(event.Sounds, interaction.Effects.WorldSoundEventID)
				}
				if interaction.Effects.LocalSoundEventID != "" && interaction.Effects.LocalSoundEventID != interaction.Effects.WorldSoundEventID {
					event.Sounds = append(event.Sounds, interaction.Effects.LocalSoundEventID)
				}
			}

		case "SpawnPrefab":
			// Would need to add prefab field to interaction
		}
	}

	return event
}

// extractDamageEffects populates event fields from damage effects.
func (p *ProjectileParser) extractDamageEffects(effects *schema.RawDamageEffects, event *schema.ProjectileEvent) {
	if effects.Knockback != nil {
		event.Knockback = &schema.Knockback{
			Type:  effects.Knockback.Type,
			Force: effects.Knockback.Force,
			Direction: [3]float64{
				effects.Knockback.Direction.X,
				effects.Knockback.Direction.Y,
				effects.Knockback.Direction.Z,
			},
			VelocityType: effects.Knockback.VelocityType,
		}
	}

	for _, particle := range effects.WorldParticles {
		event.Particles = append(event.Particles, schema.ParticleRef{
			SystemID: particle.SystemID,
			Scale:    particle.Scale,
		})
	}

	if effects.WorldSoundEventID != "" {
		event.Sounds = append(event.Sounds, effects.WorldSoundEventID)
	}
}

// convertRawDamage converts RawDamageValues to schema.DamageValues.
func convertRawDamage(raw *schema.RawDamageValues) *schema.DamageValues {
	if raw == nil {
		return nil
	}
	return &schema.DamageValues{
		Physical:  raw.Physical,
		Fire:      raw.Fire,
		Ice:       raw.Ice,
		Poison:    raw.Poison,
		Electric:  raw.Electric,
		Explosive: raw.Explosive,
		True:      raw.True,
	}
}
