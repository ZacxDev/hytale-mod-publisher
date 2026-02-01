package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestProjectileParser_ParseFile(t *testing.T) {
	tmpDir := t.TempDir()

	projDir := filepath.Join(tmpDir, "Server", "ProjectileConfigs", "Arrows")
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	projJSON := `{
		"Parent": "Projectile_Config_Arrow_Base",
		"LaunchForce": 38,
		"Physics": {
			"Type": "Standard",
			"Gravity": 11,
			"TerminalVelocityAir": 52,
			"TerminalVelocityWater": 15,
			"RotationMode": "VelocityDamped",
			"Bounciness": 0.0,
			"SticksVertically": true
		},
		"LaunchLocalSoundEventId": "SFX_Bow_Shoot_Local",
		"LaunchWorldSoundEventId": "SFX_Bow_Shoot",
		"Interactions": {
			"ProjectileSpawn": {
				"Cooldown": {"Cooldown": 0},
				"Interactions": [
					{
						"Type": "ApplyEffect",
						"Entity": "User",
						"EffectId": "Arrow_Fire_Trail"
					}
				]
			},
			"ProjectileHit": {
				"Cooldown": {"Cooldown": 0},
				"Interactions": [
					{
						"Type": "ApplyEffect",
						"Entity": "Target",
						"EffectId": "Arrow_Fire_Burn"
					},
					{
						"Type": "DamageEntity",
						"DamageCalculator": {
							"BaseDamage": {"Physical": 5, "Fire": 8}
						},
						"DamageEffects": {
							"Knockback": {
								"Type": "Force",
								"Direction": {"X": 0.0, "Y": 0.4, "Z": -1},
								"Force": 5,
								"VelocityType": "Add"
							},
							"WorldParticles": [
								{"SystemId": "Impact_Dagger_Stab"},
								{"SystemId": "Effect_Fire", "Scale": 1.2}
							],
							"WorldSoundEventId": "SFX_Arrow_Fire_Hit"
						}
					},
					"Common_Projectile_Despawn"
				]
			}
		}
	}`

	projPath := filepath.Join(projDir, "Projectile_Config_Arrow_Fire.json")
	if err := os.WriteFile(projPath, []byte(projJSON), 0644); err != nil {
		t.Fatalf("failed to write projectile file: %v", err)
	}

	parser := NewProjectileParser(tmpDir)
	proj, err := parser.ParseFile(projPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if proj == nil {
		t.Fatal("expected projectile to be non-nil")
	}

	// Verify basic fields
	if proj.ID != "Arrow_Fire" {
		t.Errorf("ID = %q, want 'Arrow_Fire'", proj.ID)
	}
	if proj.Parent != "Projectile_Config_Arrow_Base" {
		t.Errorf("Parent = %q, want 'Projectile_Config_Arrow_Base'", proj.Parent)
	}
	if proj.LaunchForce != 38 {
		t.Errorf("LaunchForce = %f, want 38", proj.LaunchForce)
	}

	// Verify physics
	if proj.Physics.Gravity != 11 {
		t.Errorf("Physics.Gravity = %f, want 11", proj.Physics.Gravity)
	}
	if proj.Physics.TerminalVelocityAir != 52 {
		t.Errorf("Physics.TerminalVelocityAir = %f, want 52", proj.Physics.TerminalVelocityAir)
	}
	if proj.Physics.Bounciness != 0 {
		t.Errorf("Physics.Bounciness = %f, want 0", proj.Physics.Bounciness)
	}
	if !proj.Physics.SticksVertically {
		t.Error("Physics.SticksVertically should be true")
	}

	// Verify sounds
	if proj.LaunchSoundLocal != "SFX_Bow_Shoot_Local" {
		t.Errorf("LaunchSoundLocal = %q, want 'SFX_Bow_Shoot_Local'", proj.LaunchSoundLocal)
	}

	// Verify OnSpawn
	if proj.OnSpawn == nil {
		t.Fatal("expected OnSpawn to be non-nil")
	}
	if len(proj.OnSpawn.Effects) != 1 {
		t.Errorf("len(OnSpawn.Effects) = %d, want 1", len(proj.OnSpawn.Effects))
	}
	if proj.OnSpawn.Effects[0] != "Arrow_Fire_Trail" {
		t.Errorf("OnSpawn.Effects[0] = %q, want 'Arrow_Fire_Trail'", proj.OnSpawn.Effects[0])
	}

	// Verify OnHit
	if proj.OnHit == nil {
		t.Fatal("expected OnHit to be non-nil")
	}
	if len(proj.OnHit.Effects) != 1 {
		t.Errorf("len(OnHit.Effects) = %d, want 1", len(proj.OnHit.Effects))
	}
	if proj.OnHit.Effects[0] != "Arrow_Fire_Burn" {
		t.Errorf("OnHit.Effects[0] = %q, want 'Arrow_Fire_Burn'", proj.OnHit.Effects[0])
	}
	if proj.OnHit.Damage == nil {
		t.Fatal("expected OnHit.Damage to be non-nil")
	}
	if proj.OnHit.Damage.Physical != 5 {
		t.Errorf("OnHit.Damage.Physical = %d, want 5", proj.OnHit.Damage.Physical)
	}
	if proj.OnHit.Damage.Fire != 8 {
		t.Errorf("OnHit.Damage.Fire = %d, want 8", proj.OnHit.Damage.Fire)
	}

	// Verify knockback
	if proj.OnHit.Knockback == nil {
		t.Fatal("expected OnHit.Knockback to be non-nil")
	}
	if proj.OnHit.Knockback.Force != 5 {
		t.Errorf("OnHit.Knockback.Force = %f, want 5", proj.OnHit.Knockback.Force)
	}
	if proj.OnHit.Knockback.Type != "Force" {
		t.Errorf("OnHit.Knockback.Type = %q, want 'Force'", proj.OnHit.Knockback.Type)
	}

	// Verify particles
	if len(proj.OnHit.Particles) != 2 {
		t.Errorf("len(OnHit.Particles) = %d, want 2", len(proj.OnHit.Particles))
	}
	if proj.OnHit.Particles[0].SystemID != "Impact_Dagger_Stab" {
		t.Errorf("OnHit.Particles[0].SystemID = %q, want 'Impact_Dagger_Stab'", proj.OnHit.Particles[0].SystemID)
	}
	if proj.OnHit.Particles[1].Scale != 1.2 {
		t.Errorf("OnHit.Particles[1].Scale = %f, want 1.2", proj.OnHit.Particles[1].Scale)
	}
}

func TestProjectileParser_ParseFile_WithStringReferences(t *testing.T) {
	tmpDir := t.TempDir()

	projDir := filepath.Join(tmpDir, "Server", "ProjectileConfigs", "Arrows")
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	// This projectile has string references in the interactions array
	projJSON := `{
		"Parent": "Projectile_Config_Arrow_Base",
		"LaunchForce": 32,
		"Physics": {
			"Type": "Standard",
			"Gravity": 12,
			"TerminalVelocityAir": 45
		},
		"Interactions": {
			"ProjectileHit": {
				"Cooldown": {"Cooldown": 0},
				"Interactions": [
					{
						"Type": "DamageEntity",
						"DamageCalculator": {
							"BaseDamage": {"Physical": 8}
						}
					},
					"Common_Projectile_Despawn"
				]
			},
			"ProjectileMiss": {
				"Cooldown": {"Cooldown": 0},
				"Interactions": [
					"Common_Projectile_Despawn"
				]
			}
		}
	}`

	projPath := filepath.Join(projDir, "Projectile_Config_Arrow_Crude.json")
	if err := os.WriteFile(projPath, []byte(projJSON), 0644); err != nil {
		t.Fatalf("failed to write projectile file: %v", err)
	}

	parser := NewProjectileParser(tmpDir)
	proj, err := parser.ParseFile(projPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if proj == nil {
		t.Fatal("expected projectile to be non-nil")
	}

	// String references should be skipped, only object interactions processed
	if proj.OnHit == nil {
		t.Fatal("expected OnHit to be non-nil")
	}
	if proj.OnHit.Damage == nil {
		t.Fatal("expected OnHit.Damage to be non-nil")
	}
	if proj.OnHit.Damage.Physical != 8 {
		t.Errorf("OnHit.Damage.Physical = %d, want 8", proj.OnHit.Damage.Physical)
	}

	// ProjectileMiss has only a string reference, so no data extracted
	if proj.OnMiss != nil && len(proj.OnMiss.Effects) > 0 {
		t.Error("expected OnMiss.Effects to be empty (only had string reference)")
	}
}

func TestProjectileParser_ParseAll(t *testing.T) {
	tmpDir := t.TempDir()

	projDir := filepath.Join(tmpDir, "Server", "ProjectileConfigs", "Arrows")
	if err := os.MkdirAll(projDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	configs := []struct {
		name string
		json string
	}{
		{
			"Projectile_Config_Arrow_Fire.json",
			`{"Parent": "Base", "LaunchForce": 38, "Physics": {"Type": "Standard", "Gravity": 11, "TerminalVelocityAir": 52}}`,
		},
		{
			"Projectile_Config_Arrow_Ice.json",
			`{"Parent": "Base", "LaunchForce": 36, "Physics": {"Type": "Standard", "Gravity": 10, "TerminalVelocityAir": 50}}`,
		},
	}

	for _, cfg := range configs {
		path := filepath.Join(projDir, cfg.name)
		if err := os.WriteFile(path, []byte(cfg.json), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", cfg.name, err)
		}
	}

	parser := NewProjectileParser(tmpDir)
	projectiles, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(projectiles) != 2 {
		t.Errorf("len(projectiles) = %d, want 2", len(projectiles))
	}
}

func TestProjectileParser_IDExtraction(t *testing.T) {
	tests := []struct {
		filename   string
		expectedID string
	}{
		{"Projectile_Config_Arrow_Fire.json", "Arrow_Fire"},
		{"Projectile_Config_Arrow_Ice.json", "Arrow_Ice"},
		{"Projectile_Config_Arrow_Crude.json", "Arrow_Crude"},
		{"Projectile_Config_Bomb.json", "Bomb"},
	}

	for _, tt := range tests {
		t.Run(tt.filename, func(t *testing.T) {
			tmpDir := t.TempDir()
			projDir := filepath.Join(tmpDir, "Server", "ProjectileConfigs")
			if err := os.MkdirAll(projDir, 0755); err != nil {
				t.Fatalf("failed to create directories: %v", err)
			}

			projJSON := `{"Parent": "Base", "LaunchForce": 30, "Physics": {"Type": "Standard", "Gravity": 10, "TerminalVelocityAir": 40}}`
			projPath := filepath.Join(projDir, tt.filename)
			if err := os.WriteFile(projPath, []byte(projJSON), 0644); err != nil {
				t.Fatalf("failed to write file: %v", err)
			}

			parser := NewProjectileParser(tmpDir)
			proj, err := parser.ParseFile(projPath)
			if err != nil {
				t.Fatalf("ParseFile failed: %v", err)
			}

			if proj.ID != tt.expectedID {
				t.Errorf("ID = %q, want %q", proj.ID, tt.expectedID)
			}
		})
	}
}
