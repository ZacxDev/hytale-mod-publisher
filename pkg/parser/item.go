package parser

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/zacx-z/hytale-mod-publisher/pkg/schema"
)

// ItemParser parses item definition JSON files.
type ItemParser struct {
	modRoot string // Root path of the mod's resources
}

// NewItemParser creates a new item parser.
// modRoot should be the path to src/main/resources or the resources root.
func NewItemParser(modRoot string) *ItemParser {
	return &ItemParser{modRoot: modRoot}
}

// ParseAll finds and parses all item JSON files in the mod.
func (p *ItemParser) ParseAll() ([]schema.Item, []schema.Weapon, []schema.Recipe, error) {
	itemsDir := filepath.Join(p.modRoot, "Server", "Item", "Items")

	var items []schema.Item
	var weapons []schema.Weapon
	var recipes []schema.Recipe

	err := filepath.Walk(itemsDir, func(path string, info os.FileInfo, err error) error {
		if err != nil {
			return err
		}
		if info.IsDir() || !strings.HasSuffix(path, ".json") {
			return nil
		}

		item, weapon, recipe, err := p.ParseFile(path)
		if err != nil {
			return fmt.Errorf("parsing %s: %w", path, err)
		}

		if item != nil {
			items = append(items, *item)
		}
		if weapon != nil {
			weapons = append(weapons, *weapon)
		}
		if recipe != nil {
			recipes = append(recipes, *recipe)
		}

		return nil
	})

	if err != nil && !os.IsNotExist(err) {
		return nil, nil, nil, err
	}

	return items, weapons, recipes, nil
}

// ParseFile parses a single item JSON file.
// Returns an Item, optionally a Weapon (if it has damage), and optionally a Recipe.
func (p *ItemParser) ParseFile(path string) (*schema.Item, *schema.Weapon, *schema.Recipe, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, nil, fmt.Errorf("reading file: %w", err)
	}

	var raw schema.RawItem
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, nil, nil, fmt.Errorf("parsing JSON: %w", err)
	}

	item := p.convertItem(raw, path)

	var weapon *schema.Weapon
	if p.isWeapon(raw) {
		weapon = p.convertWeapon(raw, item)
	}

	var recipe *schema.Recipe
	if raw.Recipe != nil {
		recipe = p.convertRecipe(raw)
	}

	return &item, weapon, recipe, nil
}

// convertItem transforms a RawItem to a schema.Item.
func (p *ItemParser) convertItem(raw schema.RawItem, sourcePath string) schema.Item {
	// Determine item type from Categories and Tags
	itemType := p.determineItemType(raw)
	family := p.determineFamily(raw)

	// Calculate relative source path
	relPath, _ := filepath.Rel(p.modRoot, sourcePath)

	item := schema.Item{
		ID:                   raw.ID,
		Name:                 raw.TranslationProperties.Name,
		Description:          raw.TranslationProperties.Description,
		Type:                 itemType,
		Family:               family,
		Quality:              raw.Quality,
		ItemLevel:            raw.ItemLevel,
		MaxStack:             raw.MaxStack,
		Categories:           raw.Categories,
		Tags:                 raw.Tags,
		PlayerAnimationsID:   raw.PlayerAnimationsID,
		DroppedItemAnimation: raw.DroppedItemAnimation,
		SoundSetID:           raw.ItemSoundSetID,
		SourceFile:           relPath,
	}

	// Asset paths (relative to Common/)
	if raw.Icon != "" {
		item.IconURL = raw.Icon
	}
	if raw.Texture != "" {
		item.TextureURL = raw.Texture
	}
	if raw.Model != "" {
		item.ModelURL = raw.Model
	}

	// Icon properties for rendering
	if raw.IconProperties != nil {
		item.IconProperties = &schema.IconProperties{
			Scale:       raw.IconProperties.Scale,
			Rotation:    raw.IconProperties.Rotation,
			Translation: raw.IconProperties.Translation,
		}
	}

	return item
}

// convertWeapon creates a Weapon from an item with damage.
func (p *ItemParser) convertWeapon(raw schema.RawItem, item schema.Item) *schema.Weapon {
	weapon := &schema.Weapon{
		Item: item,
	}

	// Extract interactions
	if raw.Interactions != nil {
		weapon.PrimaryInteraction = raw.Interactions.Primary
		weapon.SecondaryInteraction = raw.Interactions.Secondary
	}

	// Parse damage from InteractionVars
	weapon.Damage = p.extractDamageProfile(raw.InteractionVars)

	// Extract projectile ID if this is a ranged weapon
	if projVar, ok := raw.InteractionVars["Knife_Throw_Charged_Projectile"]; ok {
		weapon.ProjectileID = p.extractProjectileID(projVar)
	}

	return weapon
}

// convertRecipe transforms a RawRecipe embedded in an item to a schema.Recipe.
func (p *ItemParser) convertRecipe(raw schema.RawItem) *schema.Recipe {
	if raw.Recipe == nil {
		return nil
	}

	inputs := make([]schema.RecipeInput, len(raw.Recipe.Input))
	for i, in := range raw.Recipe.Input {
		inputs[i] = schema.RecipeInput{
			ItemID:   in.ItemID,
			Quantity: in.Quantity,
		}
	}

	recipe := &schema.Recipe{
		OutputItemID: raw.ID,
		OutputCount:  1, // Default, could be specified elsewhere
		TimeSeconds:  raw.Recipe.TimeSeconds,
		Inputs:       inputs,
	}

	// Parse bench requirement
	if len(raw.Recipe.BenchRequirement) > 0 {
		bench := raw.Recipe.BenchRequirement[0]
		recipe.Bench = &schema.RecipeBench{
			ID:         bench.ID,
			Type:       bench.Type,
			Categories: bench.Categories,
		}
	}

	return recipe
}

// isWeapon determines if an item is a weapon based on its properties.
func (p *ItemParser) isWeapon(raw schema.RawItem) bool {
	// Explicit Weapon field
	if raw.Weapon != nil {
		return true
	}

	// Check categories
	for _, cat := range raw.Categories {
		if strings.Contains(cat, "Weapon") {
			return true
		}
	}

	// Check tags
	if types, ok := raw.Tags["Type"]; ok {
		for _, t := range types {
			if t == "Weapon" {
				return true
			}
		}
	}

	// Has damage in InteractionVars
	for key := range raw.InteractionVars {
		if strings.Contains(key, "Damage") {
			return true
		}
	}

	return false
}

// determineItemType returns the item type string.
func (p *ItemParser) determineItemType(raw schema.RawItem) string {
	if raw.Weapon != nil {
		return "weapon"
	}
	if raw.Consumable != nil {
		return "consumable"
	}

	// Check categories
	for _, cat := range raw.Categories {
		cat = strings.ToLower(cat)
		if strings.Contains(cat, "weapon") {
			return "weapon"
		}
		if strings.Contains(cat, "consumable") {
			return "consumable"
		}
		if strings.Contains(cat, "material") || strings.Contains(cat, "ingredient") {
			return "material"
		}
		if strings.Contains(cat, "block") {
			return "block"
		}
	}

	return "item"
}

// determineFamily returns the item family (Arrow, Bow, Sword, etc.).
func (p *ItemParser) determineFamily(raw schema.RawItem) string {
	if families, ok := raw.Tags["Family"]; ok && len(families) > 0 {
		return families[0]
	}

	// Try to infer from ID
	id := raw.ID
	if strings.Contains(id, "Arrow") {
		return "Arrow"
	}
	if strings.Contains(id, "Bow") {
		return "Bow"
	}
	if strings.Contains(id, "Sword") {
		return "Sword"
	}
	if strings.Contains(id, "Dagger") || strings.Contains(id, "Knife") {
		return "Dagger"
	}

	return ""
}

// extractDamageProfile parses damage values from InteractionVars.
func (p *ItemParser) extractDamageProfile(vars map[string]any) schema.DamageProfile {
	profile := schema.DamageProfile{}

	// Look for swing damage (melee)
	for _, key := range []string{"Knife_Swing_Left_Damage", "Knife_Swing_Right_Damage", "Swing_Left_Damage", "Swing_Right_Damage"} {
		if v, ok := vars[key]; ok {
			if dmg := p.parseDamageVar(v); dmg != nil {
				profile.Melee = dmg
				break
			}
		}
	}

	// Look for throw damage
	for _, key := range []string{"Knife_Throw_Charged_Damage", "Throw_Damage"} {
		if v, ok := vars[key]; ok {
			if dmg := p.parseDamageVar(v); dmg != nil {
				profile.Thrown = dmg
				break
			}
		}
	}

	return profile
}

// parseDamageVar extracts damage values from an InteractionVar.
func (p *ItemParser) parseDamageVar(v any) *schema.DamageValues {
	// InteractionVars can be either a string reference or an object
	m, ok := v.(map[string]any)
	if !ok {
		return nil
	}

	interactions, ok := m["Interactions"].([]any)
	if !ok || len(interactions) == 0 {
		return nil
	}

	first, ok := interactions[0].(map[string]any)
	if !ok {
		return nil
	}

	calc, ok := first["DamageCalculator"].(map[string]any)
	if !ok {
		return nil
	}

	baseDamage, ok := calc["BaseDamage"].(map[string]any)
	if !ok {
		return nil
	}

	return &schema.DamageValues{
		Physical:  intFromAny(baseDamage["Physical"]),
		Fire:      intFromAny(baseDamage["Fire"]),
		Ice:       intFromAny(baseDamage["Ice"]),
		Poison:    intFromAny(baseDamage["Poison"]),
		Electric:  intFromAny(baseDamage["Electric"]),
		Explosive: intFromAny(baseDamage["Explosive"]),
	}
}

// extractProjectileID gets the projectile ID from a projectile InteractionVar.
func (p *ItemParser) extractProjectileID(v any) string {
	m, ok := v.(map[string]any)
	if !ok {
		return ""
	}

	interactions, ok := m["Interactions"].([]any)
	if !ok || len(interactions) == 0 {
		return ""
	}

	first, ok := interactions[0].(map[string]any)
	if !ok {
		return ""
	}

	projID, _ := first["ProjectileId"].(string)
	return projID
}

// intFromAny safely converts an any value to int.
func intFromAny(v any) int {
	switch n := v.(type) {
	case float64:
		return int(n)
	case int:
		return n
	case int64:
		return int(n)
	default:
		return 0
	}
}
