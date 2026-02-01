package schema

import (
	"encoding/json"
	"testing"
)

func TestRawInteractionItem_UnmarshalJSON_String(t *testing.T) {
	input := `"Common_Projectile_Despawn"`

	var item RawInteractionItem
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if !item.IsReference {
		t.Error("expected IsReference to be true")
	}
	if item.Reference != "Common_Projectile_Despawn" {
		t.Errorf("expected reference 'Common_Projectile_Despawn', got %q", item.Reference)
	}
	if item.Interaction != nil {
		t.Error("expected Interaction to be nil for string reference")
	}
}

func TestRawInteractionItem_UnmarshalJSON_Object(t *testing.T) {
	input := `{
		"Type": "ApplyEffect",
		"Entity": "Target",
		"EffectId": "Arrow_Fire_Burn"
	}`

	var item RawInteractionItem
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if item.IsReference {
		t.Error("expected IsReference to be false")
	}
	if item.Reference != "" {
		t.Errorf("expected empty reference, got %q", item.Reference)
	}
	if item.Interaction == nil {
		t.Fatal("expected Interaction to be non-nil")
	}
	if item.Interaction.Type != "ApplyEffect" {
		t.Errorf("expected Type 'ApplyEffect', got %q", item.Interaction.Type)
	}
	if item.Interaction.EffectID != "Arrow_Fire_Burn" {
		t.Errorf("expected EffectId 'Arrow_Fire_Burn', got %q", item.Interaction.EffectID)
	}
}

func TestRawInteractionItem_UnmarshalJSON_Array(t *testing.T) {
	input := `[
		{
			"Type": "DamageEntity",
			"DamageCalculator": {
				"BaseDamage": { "Physical": 5, "Fire": 8 }
			}
		},
		"Common_Projectile_Despawn"
	]`

	var items []RawInteractionItem
	if err := json.Unmarshal([]byte(input), &items); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if len(items) != 2 {
		t.Fatalf("expected 2 items, got %d", len(items))
	}

	// First item is an object
	if items[0].IsReference {
		t.Error("first item: expected IsReference to be false")
	}
	if items[0].Interaction == nil {
		t.Fatal("first item: expected Interaction to be non-nil")
	}
	if items[0].Interaction.Type != "DamageEntity" {
		t.Errorf("first item: expected Type 'DamageEntity', got %q", items[0].Interaction.Type)
	}

	// Second item is a string
	if !items[1].IsReference {
		t.Error("second item: expected IsReference to be true")
	}
	if items[1].Reference != "Common_Projectile_Despawn" {
		t.Errorf("second item: expected 'Common_Projectile_Despawn', got %q", items[1].Reference)
	}
}

func TestRawManifest_Unmarshal(t *testing.T) {
	input := `{
		"Group": "dev.zacx.customarrows",
		"Name": "CustomArrows",
		"Version": "1.6.0",
		"Description": "Custom arrows mod",
		"Authors": [{"Name": "Zac", "Email": "", "Url": ""}],
		"Website": "",
		"Main": "dev.zacx.customarrows.CustomArrowsPlugin",
		"Dependencies": {"Hytale:EntityModule": "*"},
		"OptionalDependencies": {},
		"LoadBefore": {},
		"DisabledByDefault": false,
		"IncludesAssetPack": true,
		"SubPlugins": []
	}`

	var manifest RawManifest
	if err := json.Unmarshal([]byte(input), &manifest); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if manifest.Name != "CustomArrows" {
		t.Errorf("expected Name 'CustomArrows', got %q", manifest.Name)
	}
	if manifest.Version != "1.6.0" {
		t.Errorf("expected Version '1.6.0', got %q", manifest.Version)
	}
	if len(manifest.Authors) != 1 {
		t.Errorf("expected 1 author, got %d", len(manifest.Authors))
	}
	if manifest.Authors[0].Name != "Zac" {
		t.Errorf("expected author name 'Zac', got %q", manifest.Authors[0].Name)
	}
	if _, ok := manifest.Dependencies["Hytale:EntityModule"]; !ok {
		t.Error("expected dependency 'Hytale:EntityModule'")
	}
	if !manifest.IncludesAssetPack {
		t.Error("expected IncludesAssetPack to be true")
	}
}

func TestRawItem_Unmarshal(t *testing.T) {
	input := `{
		"Id": "Weapon_Arrow_Fire",
		"TranslationProperties": {
			"Name": "Fire Arrow",
			"Description": "A blazing arrow"
		},
		"Categories": ["Items.Weapons"],
		"Quality": "Common",
		"ItemLevel": 25,
		"MaxStack": 20,
		"Icon": "Icons/ItemsGenerated/Weapon_Arrow_Fire.png",
		"Model": "Items/Weapons/Arrow/Arrow.blockymodel",
		"Texture": "Items/Weapons/Arrow/Arrow_Fire_Texture.png",
		"Tags": {
			"Type": ["Weapon"],
			"Family": ["Arrow"]
		},
		"Weapon": {},
		"Recipe": {
			"TimeSeconds": 2.0,
			"Input": [
				{"ItemId": "Weapon_Arrow_Crude", "Quantity": 1}
			],
			"BenchRequirement": [
				{"Id": "Workbench", "Type": "Crafting", "Categories": ["Workbench_Survival"]}
			]
		}
	}`

	var item RawItem
	if err := json.Unmarshal([]byte(input), &item); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if item.ID != "Weapon_Arrow_Fire" {
		t.Errorf("expected ID 'Weapon_Arrow_Fire', got %q", item.ID)
	}
	if item.TranslationProperties.Name != "Fire Arrow" {
		t.Errorf("expected Name 'Fire Arrow', got %q", item.TranslationProperties.Name)
	}
	if item.MaxStack != 20 {
		t.Errorf("expected MaxStack 20, got %d", item.MaxStack)
	}
	if item.Weapon == nil {
		t.Error("expected Weapon to be non-nil")
	}
	if item.Recipe == nil {
		t.Fatal("expected Recipe to be non-nil")
	}
	if len(item.Recipe.Input) != 1 {
		t.Errorf("expected 1 recipe input, got %d", len(item.Recipe.Input))
	}
	if item.Recipe.Input[0].ItemID != "Weapon_Arrow_Crude" {
		t.Errorf("expected input 'Weapon_Arrow_Crude', got %q", item.Recipe.Input[0].ItemID)
	}
}

func TestRawProjectileConfig_Unmarshal(t *testing.T) {
	input := `{
		"Parent": "Projectile_Config_Arrow_Base",
		"LaunchForce": 38,
		"Physics": {
			"Type": "Standard",
			"Gravity": 11,
			"TerminalVelocityAir": 52,
			"Bounciness": 0.0,
			"SticksVertically": true
		},
		"Interactions": {
			"ProjectileHit": {
				"Cooldown": {"Cooldown": 0},
				"Interactions": [
					{
						"Type": "DamageEntity",
						"DamageCalculator": {
							"BaseDamage": {"Physical": 5, "Fire": 8}
						}
					}
				]
			}
		}
	}`

	var config RawProjectileConfig
	if err := json.Unmarshal([]byte(input), &config); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if config.Parent != "Projectile_Config_Arrow_Base" {
		t.Errorf("expected Parent 'Projectile_Config_Arrow_Base', got %q", config.Parent)
	}
	if config.LaunchForce != 38 {
		t.Errorf("expected LaunchForce 38, got %f", config.LaunchForce)
	}
	if config.Physics == nil {
		t.Fatal("expected Physics to be non-nil")
	}
	if config.Physics.Gravity != 11 {
		t.Errorf("expected Gravity 11, got %f", config.Physics.Gravity)
	}
	if config.Interactions == nil {
		t.Fatal("expected Interactions to be non-nil")
	}
	if config.Interactions.ProjectileHit == nil {
		t.Fatal("expected ProjectileHit to be non-nil")
	}
	if len(config.Interactions.ProjectileHit.Interactions) != 1 {
		t.Errorf("expected 1 interaction, got %d", len(config.Interactions.ProjectileHit.Interactions))
	}
}

func TestRawEffect_Unmarshal(t *testing.T) {
	input := `{
		"Parent": "Burn",
		"Duration": 4.0,
		"Debuff": true,
		"EntityBottomTint": "#100600",
		"EntityTopTint": "#cf2302",
		"DamageCalculator": {
			"BaseDamage": {"Fire": 4}
		},
		"Cooldown": {"Cooldown": 0.8}
	}`

	var effect RawEffect
	if err := json.Unmarshal([]byte(input), &effect); err != nil {
		t.Fatalf("unmarshal failed: %v", err)
	}

	if effect.Parent != "Burn" {
		t.Errorf("expected Parent 'Burn', got %q", effect.Parent)
	}
	if effect.Duration != 4.0 {
		t.Errorf("expected Duration 4.0, got %f", effect.Duration)
	}
	if !effect.Debuff {
		t.Error("expected Debuff to be true")
	}
	if effect.EntityTopTint != "#cf2302" {
		t.Errorf("expected EntityTopTint '#cf2302', got %q", effect.EntityTopTint)
	}
	if effect.DamageCalculator == nil {
		t.Fatal("expected DamageCalculator to be non-nil")
	}
	if effect.DamageCalculator.BaseDamage.Fire != 4 {
		t.Errorf("expected Fire damage 4, got %d", effect.DamageCalculator.BaseDamage.Fire)
	}
	if effect.Cooldown == nil || effect.Cooldown.Cooldown != 0.8 {
		t.Errorf("expected Cooldown 0.8, got %v", effect.Cooldown)
	}
}
