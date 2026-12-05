package want_spec

import (
	"encoding/json"
	"fmt"

	"gopkg.in/yaml.v3"
)

// A want type's file and a recipe's are read in either of two forms:
//
//   - as they have long been written, the document under one key —
//     wantType: {metadata, parameters, …} or recipe: {metadata, wants, …};
//   - as every document is now (resource.go), the document itself, saying
//     what it is at its top — apiVersion: mywant.io/v1, kind: WantType (or
//     Recipe), its fields beside them.
//
// A document of the second form that names another kind is refused.

// hasKey says whether a YAML mapping node has key at its top.
func hasKey(node *yaml.Node, key string) bool {
	if node.Kind == yaml.DocumentNode && len(node.Content) == 1 {
		node = node.Content[0]
	}
	if node.Kind != yaml.MappingNode {
		return false
	}
	for i := 0; i+1 < len(node.Content); i += 2 {
		if node.Content[i].Value == key {
			return true
		}
	}
	return false
}

// UnmarshalYAML reads a want type's file in either form.
func (w *WantTypeWrapper) UnmarshalYAML(node *yaml.Node) error {
	if hasKey(node, "wantType") {
		type plain WantTypeWrapper
		return node.Decode((*plain)(w))
	}
	var def WantTypeDefinition
	if err := node.Decode(&def); err != nil {
		return err
	}
	if err := CheckKind(def.APIVersion, def.Kind, WantTypeKind); err != nil {
		return fmt.Errorf("not a want type: %w", err)
	}
	w.WantType = def
	return nil
}

// UnmarshalYAML reads a recipe's file in either form.
func (g *GenericRecipe) UnmarshalYAML(node *yaml.Node) error {
	if hasKey(node, "recipe") {
		type plain GenericRecipe
		return node.Decode((*plain)(g))
	}
	var content RecipeContent
	if err := node.Decode(&content); err != nil {
		return err
	}
	if err := CheckKind(content.APIVersion, content.Kind, RecipeKind); err != nil {
		return fmt.Errorf("not a recipe: %w", err)
	}
	g.Recipe = content
	return nil
}

// UnmarshalJSON reads a recipe sent in either form.
func (g *GenericRecipe) UnmarshalJSON(b []byte) error {
	var top map[string]json.RawMessage
	if err := json.Unmarshal(b, &top); err != nil {
		return err
	}
	if _, wrapped := top["recipe"]; wrapped {
		type plain GenericRecipe
		return json.Unmarshal(b, (*plain)(g))
	}
	var content RecipeContent
	if err := json.Unmarshal(b, &content); err != nil {
		return err
	}
	if err := CheckKind(content.APIVersion, content.Kind, RecipeKind); err != nil {
		return fmt.Errorf("not a recipe: %w", err)
	}
	g.Recipe = content
	return nil
}
