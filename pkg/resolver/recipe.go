package resolver

import (
	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// RecipeResolver resolves recipe ingredient references to icons and names.
type RecipeResolver struct {
	modItems     map[string]*schema.Item   // Mod's own items
	modIconURLs  map[string]string         // Item ID -> uploaded icon URL
	vanillaIcons map[string]string         // Vanilla item ID -> icon URL
}

// NewRecipeResolver creates a new recipe resolver.
func NewRecipeResolver() *RecipeResolver {
	return &RecipeResolver{
		modItems:     make(map[string]*schema.Item),
		modIconURLs:  make(map[string]string),
		vanillaIcons: make(map[string]string),
	}
}

// RegisterModItems registers the mod's items for lookup.
func (r *RecipeResolver) RegisterModItems(items []schema.Item) {
	for i := range items {
		item := &items[i]
		r.modItems[item.ID] = item
	}
}

// RegisterModIconURLs registers uploaded icon URLs for mod items.
func (r *RecipeResolver) RegisterModIconURLs(urls map[string]string) {
	for id, url := range urls {
		r.modIconURLs[id] = url
	}
}

// RegisterVanillaIcons registers icon URLs for vanilla Hytale items.
// This would be populated from extracted Assets.zip or a pre-built mapping.
func (r *RecipeResolver) RegisterVanillaIcons(icons map[string]string) {
	for id, url := range icons {
		r.vanillaIcons[id] = url
	}
}

// ResolveRecipes populates icon URLs and names for all recipe inputs.
func (r *RecipeResolver) ResolveRecipes(recipes []schema.Recipe) []schema.Recipe {
	resolved := make([]schema.Recipe, len(recipes))

	for i, recipe := range recipes {
		resolved[i] = r.resolveRecipe(recipe)
	}

	return resolved
}

// resolveRecipe resolves a single recipe's inputs.
func (r *RecipeResolver) resolveRecipe(recipe schema.Recipe) schema.Recipe {
	// Resolve output icon
	recipe.OutputIconURL = r.resolveItemIcon(recipe.OutputItemID)

	// Resolve input icons
	recipe.InputIcons = make([]schema.RecipeInput, len(recipe.Inputs))
	for i, input := range recipe.Inputs {
		recipe.InputIcons[i] = schema.RecipeInput{
			ItemID:   input.ItemID,
			Quantity: input.Quantity,
			IconURL:  r.resolveItemIcon(input.ItemID),
			Name:     r.resolveItemName(input.ItemID),
		}
	}

	return recipe
}

// resolveItemIcon returns the icon URL for an item ID.
func (r *RecipeResolver) resolveItemIcon(itemID string) string {
	// Check mod items first
	if url, ok := r.modIconURLs[itemID]; ok {
		return url
	}

	// Check vanilla items
	if url, ok := r.vanillaIcons[itemID]; ok {
		return url
	}

	// Return empty - caller can use placeholder
	return ""
}

// resolveItemName returns the display name for an item ID.
func (r *RecipeResolver) resolveItemName(itemID string) string {
	// Check mod items
	if item, ok := r.modItems[itemID]; ok {
		return item.Name
	}

	// For vanilla items, convert ID to readable name
	// "Weapon_Arrow_Crude" -> "Crude Arrow"
	// "Ingredient_Tree_Sap" -> "Tree Sap"
	return formatItemID(itemID)
}

// formatItemID converts an item ID to a human-readable name.
func formatItemID(id string) string {
	// This is a basic implementation - could be enhanced with
	// a proper mapping table or more sophisticated parsing

	// Common patterns to strip
	prefixes := []string{
		"Weapon_",
		"Ingredient_",
		"Consumable_",
		"Block_",
		"Material_",
		"Tool_",
		"Armor_",
	}

	name := id
	for _, prefix := range prefixes {
		if len(name) > len(prefix) && name[:len(prefix)] == prefix {
			name = name[len(prefix):]
			break
		}
	}

	// Replace underscores with spaces
	result := make([]byte, 0, len(name))
	for i := 0; i < len(name); i++ {
		if name[i] == '_' {
			result = append(result, ' ')
		} else {
			result = append(result, name[i])
		}
	}

	return string(result)
}

// DefaultVanillaIcons returns a map of common vanilla item icons.
// This would be populated from Assets.zip extraction or a CDN.
func DefaultVanillaIcons(baseURL string) map[string]string {
	// Common items that appear in crafting recipes
	// These URLs would point to extracted/uploaded vanilla assets
	return map[string]string{
		// Arrows
		"Weapon_Arrow_Crude": baseURL + "/vanilla/icons/Weapon_Arrow_Crude.png",

		// Materials
		"Ingredient_Tree_Sap":   baseURL + "/vanilla/icons/Ingredient_Tree_Sap.png",
		"Ingredient_Coal":       baseURL + "/vanilla/icons/Ingredient_Coal.png",
		"Ingredient_Iron_Ingot": baseURL + "/vanilla/icons/Ingredient_Iron_Ingot.png",

		// Torches
		"Furniture_Crude_Torch": baseURL + "/vanilla/icons/Furniture_Crude_Torch.png",

		// Placeholder for unknown items
		"_placeholder": baseURL + "/vanilla/icons/placeholder.png",
	}
}
