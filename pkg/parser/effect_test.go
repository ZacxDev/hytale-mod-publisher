package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEffectParser_ParseFile_StatusEffect(t *testing.T) {
	tmpDir := t.TempDir()

	effectDir := filepath.Join(tmpDir, "Server", "Entity", "Effects", "Status")
	if err := os.MkdirAll(effectDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	effectJSON := `{
		"Parent": "Burn",
		"Duration": 4.0,
		"Debuff": true,
		"Overwrite": true,
		"EntityBottomTint": "#100600",
		"EntityTopTint": "#cf2302",
		"ScreenEffect": "ScreenEffects/Fire.png",
		"Particles": [
			{"SystemId": "Effect_Fire", "Scale": 1.0}
		],
		"ModelVFX": "Burn",
		"WorldSoundEventId": "SFX_Effect_Burn_World",
		"LocalSoundEventId": "SFX_Effect_Burn_Local",
		"StatusIcon": "UI/StatusEffects/Burn.png",
		"DamageCalculator": {
			"BaseDamage": {"Fire": 4}
		},
		"Cooldown": {"Cooldown": 0.8}
	}`

	effectPath := filepath.Join(effectDir, "Arrow_Fire_Burn.json")
	if err := os.WriteFile(effectPath, []byte(effectJSON), 0644); err != nil {
		t.Fatalf("failed to write effect file: %v", err)
	}

	parser := NewEffectParser(tmpDir)
	effect, err := parser.ParseFile(effectPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if effect == nil {
		t.Fatal("expected effect to be non-nil")
	}

	// Verify basic fields
	if effect.ID != "Arrow_Fire_Burn" {
		t.Errorf("ID = %q, want 'Arrow_Fire_Burn'", effect.ID)
	}
	if effect.Parent != "Burn" {
		t.Errorf("Parent = %q, want 'Burn'", effect.Parent)
	}
	if effect.Type != "status" {
		t.Errorf("Type = %q, want 'status'", effect.Type)
	}
	if effect.Duration != 4.0 {
		t.Errorf("Duration = %f, want 4.0", effect.Duration)
	}
	if !effect.IsDebuff {
		t.Error("IsDebuff should be true")
	}
	if !effect.Overwrite {
		t.Error("Overwrite should be true")
	}

	// Verify visual properties
	if effect.Tint == nil {
		t.Fatal("expected Tint to be non-nil")
	}
	if effect.Tint.Top != "#cf2302" {
		t.Errorf("Tint.Top = %q, want '#cf2302'", effect.Tint.Top)
	}
	if effect.Tint.Bottom != "#100600" {
		t.Errorf("Tint.Bottom = %q, want '#100600'", effect.Tint.Bottom)
	}
	if effect.ScreenEffect != "ScreenEffects/Fire.png" {
		t.Errorf("ScreenEffect = %q, want 'ScreenEffects/Fire.png'", effect.ScreenEffect)
	}
	if effect.ModelVFX != "Burn" {
		t.Errorf("ModelVFX = %q, want 'Burn'", effect.ModelVFX)
	}
	if effect.IconURL != "UI/StatusEffects/Burn.png" {
		t.Errorf("IconURL = %q, want 'UI/StatusEffects/Burn.png'", effect.IconURL)
	}

	// Verify particles
	if len(effect.Particles) != 1 {
		t.Errorf("len(Particles) = %d, want 1", len(effect.Particles))
	}
	if effect.Particles[0] != "Effect_Fire" {
		t.Errorf("Particles[0] = %q, want 'Effect_Fire'", effect.Particles[0])
	}

	// Verify sounds
	if len(effect.Sounds) != 2 {
		t.Errorf("len(Sounds) = %d, want 2", len(effect.Sounds))
	}

	// Verify damage
	if effect.DamagePerTick == nil {
		t.Fatal("expected DamagePerTick to be non-nil")
	}
	if effect.DamagePerTick.Fire != 4 {
		t.Errorf("DamagePerTick.Fire = %d, want 4", effect.DamagePerTick.Fire)
	}
	if effect.TickInterval != 0.8 {
		t.Errorf("TickInterval = %f, want 0.8", effect.TickInterval)
	}
}

func TestEffectParser_ParseFile_ProjectileTrail(t *testing.T) {
	tmpDir := t.TempDir()

	effectDir := filepath.Join(tmpDir, "Server", "Entity", "Effects", "Projectiles")
	if err := os.MkdirAll(effectDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	effectJSON := `{
		"Duration": 30,
		"Particles": [
			{"SystemId": "Torch_Fire", "Scale": 0.5}
		]
	}`

	effectPath := filepath.Join(effectDir, "Arrow_Fire_Trail.json")
	if err := os.WriteFile(effectPath, []byte(effectJSON), 0644); err != nil {
		t.Fatalf("failed to write effect file: %v", err)
	}

	parser := NewEffectParser(tmpDir)
	effect, err := parser.ParseFile(effectPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if effect.Type != "projectile_trail" {
		t.Errorf("Type = %q, want 'projectile_trail'", effect.Type)
	}
	if effect.Duration != 30 {
		t.Errorf("Duration = %f, want 30", effect.Duration)
	}
	if !effect.IsDebuff {
		// Trails are not debuffs - this is correct
	}
}

func TestEffectParser_ParseAll(t *testing.T) {
	tmpDir := t.TempDir()

	// Create both status and projectile effect directories
	statusDir := filepath.Join(tmpDir, "Server", "Entity", "Effects", "Status")
	projDir := filepath.Join(tmpDir, "Server", "Entity", "Effects", "Projectiles")
	if err := os.MkdirAll(statusDir, 0755); err != nil {
		t.Fatalf("failed to create status dir: %v", err)
	}
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatalf("failed to create projectiles dir: %v", err)
	}

	effects := []struct {
		dir  string
		name string
		json string
	}{
		{statusDir, "Burn.json", `{"Parent": "Burn", "Duration": 4.0, "Debuff": true}`},
		{projDir, "Fire_Trail.json", `{"Duration": 30, "Particles": [{"SystemId": "Fire"}]}`},
		{projDir, "Ice_Trail.json", `{"Duration": 30, "Particles": [{"SystemId": "Ice"}]}`},
	}

	for _, e := range effects {
		path := filepath.Join(e.dir, e.name)
		if err := os.WriteFile(path, []byte(e.json), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", e.name, err)
		}
	}

	parser := NewEffectParser(tmpDir)
	parsedEffects, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(parsedEffects) != 3 {
		t.Errorf("len(effects) = %d, want 3", len(parsedEffects))
	}

	// Count by type
	statusCount := 0
	trailCount := 0
	for _, e := range parsedEffects {
		if e.Type == "status" {
			statusCount++
		} else if e.Type == "projectile_trail" {
			trailCount++
		}
	}

	if statusCount != 1 {
		t.Errorf("status effects = %d, want 1", statusCount)
	}
	if trailCount != 2 {
		t.Errorf("trail effects = %d, want 2", trailCount)
	}
}

func TestEffectParser_DetermineEffectType(t *testing.T) {
	tmpDir := t.TempDir()
	parser := NewEffectParser(tmpDir)

	tests := []struct {
		name     string
		path     string
		debuff   bool
		expected string
	}{
		{"status from path", "/Status/Burn.json", false, "status"},
		{"status from debuff", "/Effects/Something.json", true, "status"},
		{"trail from path", "/Projectiles/Trail.json", false, "projectile_trail"},
		{"trail from keyword", "/Effects/Fire_Trail.json", false, "projectile_trail"},
		{"visual default", "/Effects/Glow.json", false, "visual"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// We can't easily test determineEffectType directly without RawEffect,
			// but we can create test files to verify the behavior
			effectDir := filepath.Join(tmpDir, filepath.Dir(tt.path))
			if err := os.MkdirAll(effectDir, 0755); err != nil {
				t.Fatalf("failed to create directory: %v", err)
			}

			json := `{"Duration": 1.0`
			if tt.debuff {
				json += `, "Debuff": true`
			}
			json += `}`

			effectPath := filepath.Join(tmpDir, tt.path)
			if err := os.WriteFile(effectPath, []byte(json), 0644); err != nil {
				t.Fatalf("failed to write file: %v", err)
			}

			effect, err := parser.ParseFile(effectPath)
			if err != nil {
				t.Fatalf("ParseFile failed: %v", err)
			}

			if effect.Type != tt.expected {
				t.Errorf("Type = %q, want %q", effect.Type, tt.expected)
			}
		})
	}
}
