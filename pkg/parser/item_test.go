package parser

import (
	"os"
	"path/filepath"
	"testing"
)

func TestItemParser_ParseFile(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directory structure
	itemDir := filepath.Join(tmpDir, "Server", "Item", "Items", "Weapon", "Arrow")
	if err := os.MkdirAll(itemDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	itemJSON := `{
		"Id": "Weapon_Arrow_Fire",
		"TranslationProperties": {
			"Name": "Fire Arrow",
			"Description": "A blazing arrow that burns targets"
		},
		"Categories": ["Items.Weapons"],
		"Quality": "Common",
		"ItemLevel": 25,
		"MaxStack": 20,
		"PlayerAnimationsId": "Dagger",
		"IconProperties": {
			"Scale": 0.5,
			"Rotation": [45.0, 90.0, 0.0],
			"Translation": [-25.0, -25.0]
		},
		"Model": "Items/Weapons/Arrow/Arrow.blockymodel",
		"Texture": "Items/Weapons/Arrow/Arrow_Fire_Texture.png",
		"Icon": "Icons/ItemsGenerated/Weapon_Arrow_Fire.png",
		"Interactions": {
			"Primary": "Knife_Attack",
			"Secondary": "Knife_Block"
		},
		"InteractionVars": {
			"Knife_Swing_Left_Damage": {
				"Interactions": [{
					"Parent": "Knife_Swing_Left_Damage",
					"DamageCalculator": {
						"BaseDamage": {"Physical": 3, "Fire": 5}
					}
				}]
			},
			"Knife_Throw_Charged_Projectile": {
				"Interactions": [{
					"Parent": "Knife_Throw_Charged_Projectile",
					"ProjectileId": "Arrow_Fire"
				}]
			}
		},
		"Tags": {
			"Type": ["Weapon"],
			"Family": ["Arrow"]
		},
		"Weapon": {},
		"ItemSoundSetId": "ISS_Weapons_Arrows",
		"Recipe": {
			"TimeSeconds": 2.0,
			"Input": [
				{"ItemId": "Weapon_Arrow_Crude", "Quantity": 1},
				{"ItemId": "Ingredient_Tree_Sap", "Quantity": 3}
			],
			"BenchRequirement": [
				{"Id": "Workbench", "Type": "Crafting", "Categories": ["Workbench_Survival"]}
			]
		}
	}`

	itemPath := filepath.Join(itemDir, "Weapon_Arrow_Fire.json")
	if err := os.WriteFile(itemPath, []byte(itemJSON), 0644); err != nil {
		t.Fatalf("failed to write item file: %v", err)
	}

	parser := NewItemParser(tmpDir)
	item, weapon, recipe, err := parser.ParseFile(itemPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	// Verify item
	if item == nil {
		t.Fatal("expected item to be non-nil")
	}
	if item.ID != "Weapon_Arrow_Fire" {
		t.Errorf("ID = %q, want 'Weapon_Arrow_Fire'", item.ID)
	}
	if item.Name != "Fire Arrow" {
		t.Errorf("Name = %q, want 'Fire Arrow'", item.Name)
	}
	if item.Type != "weapon" {
		t.Errorf("Type = %q, want 'weapon'", item.Type)
	}
	if item.Family != "Arrow" {
		t.Errorf("Family = %q, want 'Arrow'", item.Family)
	}
	if item.MaxStack != 20 {
		t.Errorf("MaxStack = %d, want 20", item.MaxStack)
	}
	if item.IconURL != "Icons/ItemsGenerated/Weapon_Arrow_Fire.png" {
		t.Errorf("IconURL = %q, want 'Icons/ItemsGenerated/Weapon_Arrow_Fire.png'", item.IconURL)
	}
	if item.IconProperties == nil {
		t.Fatal("expected IconProperties to be non-nil")
	}
	if item.IconProperties.Scale != 0.5 {
		t.Errorf("IconProperties.Scale = %f, want 0.5", item.IconProperties.Scale)
	}

	// Verify weapon
	if weapon == nil {
		t.Fatal("expected weapon to be non-nil")
	}
	if weapon.PrimaryInteraction != "Knife_Attack" {
		t.Errorf("PrimaryInteraction = %q, want 'Knife_Attack'", weapon.PrimaryInteraction)
	}
	if weapon.Damage.Melee == nil {
		t.Fatal("expected Damage.Melee to be non-nil")
	}
	if weapon.Damage.Melee.Physical != 3 {
		t.Errorf("Damage.Melee.Physical = %d, want 3", weapon.Damage.Melee.Physical)
	}
	if weapon.Damage.Melee.Fire != 5 {
		t.Errorf("Damage.Melee.Fire = %d, want 5", weapon.Damage.Melee.Fire)
	}
	if weapon.ProjectileID != "Arrow_Fire" {
		t.Errorf("ProjectileID = %q, want 'Arrow_Fire'", weapon.ProjectileID)
	}

	// Verify recipe
	if recipe == nil {
		t.Fatal("expected recipe to be non-nil")
	}
	if recipe.OutputItemID != "Weapon_Arrow_Fire" {
		t.Errorf("OutputItemID = %q, want 'Weapon_Arrow_Fire'", recipe.OutputItemID)
	}
	if recipe.TimeSeconds != 2.0 {
		t.Errorf("TimeSeconds = %f, want 2.0", recipe.TimeSeconds)
	}
	if len(recipe.Inputs) != 2 {
		t.Fatalf("len(Inputs) = %d, want 2", len(recipe.Inputs))
	}
	if recipe.Inputs[0].ItemID != "Weapon_Arrow_Crude" {
		t.Errorf("Inputs[0].ItemID = %q, want 'Weapon_Arrow_Crude'", recipe.Inputs[0].ItemID)
	}
	if recipe.Inputs[1].Quantity != 3 {
		t.Errorf("Inputs[1].Quantity = %d, want 3", recipe.Inputs[1].Quantity)
	}
	if recipe.Bench == nil {
		t.Fatal("expected Bench to be non-nil")
	}
	if recipe.Bench.ID != "Workbench" {
		t.Errorf("Bench.ID = %q, want 'Workbench'", recipe.Bench.ID)
	}
}

func TestItemParser_ParseFile_NonWeapon(t *testing.T) {
	tmpDir := t.TempDir()
	itemDir := filepath.Join(tmpDir, "Server", "Item", "Items", "Material")
	if err := os.MkdirAll(itemDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	itemJSON := `{
		"Id": "Ingredient_Tree_Sap",
		"TranslationProperties": {
			"Name": "Tree Sap",
			"Description": "Sticky sap from trees"
		},
		"Categories": ["Items.Materials"],
		"Quality": "Common",
		"ItemLevel": 1,
		"MaxStack": 99,
		"Icon": "Icons/ItemsGenerated/Ingredient_Tree_Sap.png"
	}`

	itemPath := filepath.Join(itemDir, "Ingredient_Tree_Sap.json")
	if err := os.WriteFile(itemPath, []byte(itemJSON), 0644); err != nil {
		t.Fatalf("failed to write item file: %v", err)
	}

	parser := NewItemParser(tmpDir)
	item, weapon, recipe, err := parser.ParseFile(itemPath)
	if err != nil {
		t.Fatalf("ParseFile failed: %v", err)
	}

	if item == nil {
		t.Fatal("expected item to be non-nil")
	}
	if item.Type != "material" {
		t.Errorf("Type = %q, want 'material'", item.Type)
	}
	if weapon != nil {
		t.Error("expected weapon to be nil for non-weapon item")
	}
	if recipe != nil {
		t.Error("expected recipe to be nil for item without recipe")
	}
}

func TestItemParser_ParseAll(t *testing.T) {
	tmpDir := t.TempDir()

	// Create directory structure with multiple items
	arrowDir := filepath.Join(tmpDir, "Server", "Item", "Items", "Weapon", "Arrow")
	if err := os.MkdirAll(arrowDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	// Create two items
	items := []struct {
		name string
		json string
	}{
		{
			"Weapon_Arrow_Fire.json",
			`{"Id": "Weapon_Arrow_Fire", "TranslationProperties": {"Name": "Fire Arrow"}, "Categories": ["Items.Weapons"], "Tags": {"Type": ["Weapon"]}, "Weapon": {}}`,
		},
		{
			"Weapon_Arrow_Ice.json",
			`{"Id": "Weapon_Arrow_Ice", "TranslationProperties": {"Name": "Ice Arrow"}, "Categories": ["Items.Weapons"], "Tags": {"Type": ["Weapon"]}, "Weapon": {}}`,
		},
	}

	for _, item := range items {
		path := filepath.Join(arrowDir, item.name)
		if err := os.WriteFile(path, []byte(item.json), 0644); err != nil {
			t.Fatalf("failed to write %s: %v", item.name, err)
		}
	}

	parser := NewItemParser(tmpDir)
	parsedItems, weapons, recipes, err := parser.ParseAll()
	if err != nil {
		t.Fatalf("ParseAll failed: %v", err)
	}

	if len(parsedItems) != 2 {
		t.Errorf("len(items) = %d, want 2", len(parsedItems))
	}
	if len(weapons) != 2 {
		t.Errorf("len(weapons) = %d, want 2", len(weapons))
	}
	if len(recipes) != 0 {
		t.Errorf("len(recipes) = %d, want 0", len(recipes))
	}
}

func TestDetermineItemType(t *testing.T) {
	// Test item type determination through parsing
	tmpDir := t.TempDir()
	itemDir := filepath.Join(tmpDir, "Server", "Item", "Items")
	if err := os.MkdirAll(itemDir, 0755); err != nil {
		t.Fatalf("failed to create directories: %v", err)
	}

	tests := []struct {
		name       string
		json       string
		expected   string
	}{
		{
			"weapon from field",
			`{"Id": "Test", "TranslationProperties": {"Name": "Test"}, "Weapon": {}}`,
			"weapon",
		},
		{
			"weapon from category",
			`{"Id": "Test", "TranslationProperties": {"Name": "Test"}, "Categories": ["Items.Weapons"]}`,
			"weapon",
		},
		{
			"material from category",
			`{"Id": "Test", "TranslationProperties": {"Name": "Test"}, "Categories": ["Items.Materials"]}`,
			"material",
		},
		{
			"default item",
			`{"Id": "Test", "TranslationProperties": {"Name": "Test"}, "Categories": ["Items.Other"]}`,
			"item",
		},
	}

	parser := NewItemParser(tmpDir)
	for i, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			itemPath := filepath.Join(itemDir, "Test"+string(rune('0'+i))+".json")
			if err := os.WriteFile(itemPath, []byte(tt.json), 0644); err != nil {
				t.Fatalf("failed to write file: %v", err)
			}

			item, _, _, err := parser.ParseFile(itemPath)
			if err != nil {
				t.Fatalf("ParseFile failed: %v", err)
			}

			if item.Type != tt.expected {
				t.Errorf("Type = %q, want %q", item.Type, tt.expected)
			}
		})
	}
}

func TestIntFromAny(t *testing.T) {
	tests := []struct {
		name     string
		input    any
		expected int
	}{
		{"float64", float64(42), 42},
		{"int", int(42), 42},
		{"int64", int64(42), 42},
		{"string", "42", 0},
		{"nil", nil, 0},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := intFromAny(tt.input)
			if result != tt.expected {
				t.Errorf("intFromAny(%v) = %d, want %d", tt.input, result, tt.expected)
			}
		})
	}
}
