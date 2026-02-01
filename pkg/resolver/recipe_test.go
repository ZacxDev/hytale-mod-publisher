package resolver

import (
	"testing"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

func TestRecipeResolver_ResolveRecipes(t *testing.T) {
	resolver := NewRecipeResolver()

	// Register mod items
	modItems := []schema.Item{
		{ID: "Weapon_Arrow_Fire", Name: "Fire Arrow"},
		{ID: "Weapon_Arrow_Ice", Name: "Ice Arrow"},
	}
	resolver.RegisterModItems(modItems)

	// Register icon URLs
	iconURLs := map[string]string{
		"Weapon_Arrow_Fire": "https://s3.example.com/icons/fire.png",
		"Weapon_Arrow_Ice":  "https://s3.example.com/icons/ice.png",
	}
	resolver.RegisterModIconURLs(iconURLs)

	// Create recipes to resolve
	recipes := []schema.Recipe{
		{
			OutputItemID: "Weapon_Arrow_Fire",
			OutputCount:  1,
			TimeSeconds:  2.0,
			Inputs: []schema.RecipeInput{
				{ItemID: "Weapon_Arrow_Crude", Quantity: 1},
				{ItemID: "Ingredient_Tree_Sap", Quantity: 3},
			},
		},
	}

	resolved := resolver.ResolveRecipes(recipes)

	if len(resolved) != 1 {
		t.Fatalf("len(resolved) = %d, want 1", len(resolved))
	}

	recipe := resolved[0]

	// Check output icon URL
	if recipe.OutputIconURL != "https://s3.example.com/icons/fire.png" {
		t.Errorf("OutputIconURL = %q, want fire arrow URL", recipe.OutputIconURL)
	}

	// Check input icons
	if len(recipe.InputIcons) != 2 {
		t.Fatalf("len(InputIcons) = %d, want 2", len(recipe.InputIcons))
	}

	// First input (vanilla item - no URL registered)
	if recipe.InputIcons[0].ItemID != "Weapon_Arrow_Crude" {
		t.Errorf("InputIcons[0].ItemID = %q, want 'Weapon_Arrow_Crude'", recipe.InputIcons[0].ItemID)
	}
	if recipe.InputIcons[0].IconURL != "" {
		t.Errorf("InputIcons[0].IconURL should be empty for unregistered item")
	}
	if recipe.InputIcons[0].Name != "Arrow Crude" {
		t.Errorf("InputIcons[0].Name = %q, want 'Arrow Crude'", recipe.InputIcons[0].Name)
	}

	// Second input (vanilla item)
	if recipe.InputIcons[1].Name != "Tree Sap" {
		t.Errorf("InputIcons[1].Name = %q, want 'Tree Sap'", recipe.InputIcons[1].Name)
	}
}

func TestRecipeResolver_RegisterVanillaIcons(t *testing.T) {
	resolver := NewRecipeResolver()

	vanillaIcons := map[string]string{
		"Weapon_Arrow_Crude":  "https://s3.example.com/vanilla/crude.png",
		"Ingredient_Tree_Sap": "https://s3.example.com/vanilla/sap.png",
	}
	resolver.RegisterVanillaIcons(vanillaIcons)

	recipes := []schema.Recipe{
		{
			OutputItemID: "Weapon_Arrow_Fire",
			Inputs: []schema.RecipeInput{
				{ItemID: "Weapon_Arrow_Crude", Quantity: 1},
			},
		},
	}

	resolved := resolver.ResolveRecipes(recipes)

	// Vanilla item should now have icon URL
	if resolved[0].InputIcons[0].IconURL != "https://s3.example.com/vanilla/crude.png" {
		t.Errorf("InputIcons[0].IconURL = %q, want vanilla URL", resolved[0].InputIcons[0].IconURL)
	}
}

func TestFormatItemID(t *testing.T) {
	tests := []struct {
		input    string
		expected string
	}{
		{"Weapon_Arrow_Crude", "Arrow Crude"},
		{"Ingredient_Tree_Sap", "Tree Sap"},
		{"Block_Stone", "Stone"},
		{"Material_Iron_Ingot", "Iron Ingot"},
		{"Simple_Item", "Simple Item"},
		{"NoPrefix", "NoPrefix"},
	}

	for _, tt := range tests {
		t.Run(tt.input, func(t *testing.T) {
			result := formatItemID(tt.input)
			if result != tt.expected {
				t.Errorf("formatItemID(%q) = %q, want %q", tt.input, result, tt.expected)
			}
		})
	}
}

func TestDefaultVanillaIcons(t *testing.T) {
	baseURL := "https://s3.example.com"
	icons := DefaultVanillaIcons(baseURL)

	// Should have some default icons
	if len(icons) == 0 {
		t.Error("expected some default vanilla icons")
	}

	// Check a specific icon
	if url, ok := icons["Weapon_Arrow_Crude"]; !ok {
		t.Error("expected Weapon_Arrow_Crude in defaults")
	} else if url == "" {
		t.Error("expected non-empty URL for Weapon_Arrow_Crude")
	}

	// Check placeholder
	if _, ok := icons["_placeholder"]; !ok {
		t.Error("expected _placeholder in defaults")
	}
}

func TestRecipeResolver_ModItemsPriority(t *testing.T) {
	resolver := NewRecipeResolver()

	// Register both mod and vanilla icons for the same item
	modItems := []schema.Item{
		{ID: "Weapon_Arrow_Crude", Name: "Custom Crude Arrow"},
	}
	resolver.RegisterModItems(modItems)

	modIcons := map[string]string{
		"Weapon_Arrow_Crude": "https://mod.example.com/crude.png",
	}
	resolver.RegisterModIconURLs(modIcons)

	vanillaIcons := map[string]string{
		"Weapon_Arrow_Crude": "https://vanilla.example.com/crude.png",
	}
	resolver.RegisterVanillaIcons(vanillaIcons)

	recipes := []schema.Recipe{
		{
			OutputItemID: "Test",
			Inputs: []schema.RecipeInput{
				{ItemID: "Weapon_Arrow_Crude", Quantity: 1},
			},
		},
	}

	resolved := resolver.ResolveRecipes(recipes)

	// Mod icons should take priority over vanilla
	if resolved[0].InputIcons[0].IconURL != "https://mod.example.com/crude.png" {
		t.Errorf("mod icons should take priority, got %q", resolved[0].InputIcons[0].IconURL)
	}

	// Mod item name should be used
	if resolved[0].InputIcons[0].Name != "Custom Crude Arrow" {
		t.Errorf("mod item name should be used, got %q", resolved[0].InputIcons[0].Name)
	}
}
