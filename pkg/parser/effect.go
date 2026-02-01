package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// EffectParser parses effect definition files.
type EffectParser struct {
	modRoot string
}

// NewEffectParser creates a new effect parser.
func NewEffectParser(modRoot string) *EffectParser {
	return &EffectParser{modRoot: modRoot}
}

// ParseAll finds and parses all effect files in the mod.
func (p *EffectParser) ParseAll() ([]schema.Effect, error) {
	effectsDir := filepath.Join(p.modRoot, "Server", "Entity", "Effects")

	var effects []schema.Effect

	err := filepath.Walk(effectsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}

		effect, err := p.ParseFile(path)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}

		if effect != nil {
			effects = append(effects, *effect)
		}

		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	return effects, nil
}

// ParseFile parses a single effect file.
func (p *EffectParser) ParseFile(path string) (*schema.Effect, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading file: %w", err)
	}

	var raw schema.RawEffect
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, fmt.Errorf("parsing JSON: %w", err)
	}

	return p.convert(raw, path), nil
}

// convert transforms a RawEffect to a schema.Effect.
func (p *EffectParser) convert(raw schema.RawEffect, sourcePath string) *schema.Effect {
	// Extract ID from filename
	filename := filepath.Base(sourcePath)
	id := strings.TrimSuffix(filename, ".json")

	relPath, _ := filepath.Rel(p.modRoot, sourcePath)

	// Determine effect type from path and properties
	effectType := p.determineEffectType(sourcePath, raw)

	effect := &schema.Effect{
		ID:         id,
		Parent:     raw.Parent,
		Type:       effectType,
		Duration:   raw.Duration,
		IsDebuff:   raw.Debuff,
		Overwrite:  raw.Overwrite,
		SourceFile: relPath,
	}

	// Status icon
	if raw.StatusIcon != "" {
		effect.IconURL = raw.StatusIcon
	}

	// Screen effect
	effect.ScreenEffect = raw.ScreenEffect

	// Model VFX
	effect.ModelVFX = raw.ModelVFX

	// Tint colors
	if raw.EntityTopTint != "" || raw.EntityBottomTint != "" {
		effect.Tint = &schema.Tint{
			Top:    raw.EntityTopTint,
			Bottom: raw.EntityBottomTint,
		}
	}

	// Particles
	for _, particle := range raw.Particles {
		effect.Particles = append(effect.Particles, particle.SystemID)
	}

	// Sounds
	if raw.WorldSoundEventID != "" {
		effect.Sounds = append(effect.Sounds, raw.WorldSoundEventID)
	}
	if raw.LocalSoundEventID != "" && raw.LocalSoundEventID != raw.WorldSoundEventID {
		effect.Sounds = append(effect.Sounds, raw.LocalSoundEventID)
	}

	// DoT damage
	if raw.DamageCalculator != nil {
		effect.DamagePerTick = convertRawDamage(&raw.DamageCalculator.BaseDamage)
	}

	// Tick interval from cooldown
	if raw.Cooldown != nil && raw.Cooldown.Cooldown > 0 {
		effect.TickInterval = raw.Cooldown.Cooldown
	}

	return effect
}

// determineEffectType classifies an effect based on its path and properties.
func (p *EffectParser) determineEffectType(path string, raw schema.RawEffect) string {
	pathLower := strings.ToLower(path)

	// Check path for type hints
	if strings.Contains(pathLower, "status") {
		return "status"
	}
	if strings.Contains(pathLower, "projectile") || strings.Contains(pathLower, "trail") {
		return "projectile_trail"
	}

	// Check properties
	if raw.Debuff {
		return "status"
	}
	if raw.DamageCalculator != nil {
		return "status" // DoT effects are status effects
	}
	if len(raw.Particles) > 0 && raw.Duration > 0 && raw.Duration < 1 {
		return "projectile_trail" // Short duration particle effects are trails
	}

	return "visual"
}
