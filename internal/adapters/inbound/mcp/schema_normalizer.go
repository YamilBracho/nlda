// ----------------------------------------------------------------
// NormalizeSchema
// Check Input/Output schema to fit JSON schema suitable for MCP
//
// Yamil Bracho
// Dic,26, 2026
// ----------------------------------------------------------------

package mcp

import "github.com/google/jsonschema-go/jsonschema"

// ----------------------------------------------------------------
// Review JSOn schema, giving the right attribute for an element
// for example and array could be array or null, so to be consitent
// a nil array is mapped to an empty array
//
// It is common that fields with null value are mapped to null
// or not include in the final json output
// ----------------------------------------------------------------

func normalizeSchema(schema *jsonschema.Schema) {
	if schema == nil {
		return
	}

	// Convert multiple types into anyOf branches.
	if len(schema.Types) > 1 {
		types := schema.Types
		schema.Types = nil

		for _, typ := range types {
			schema.AnyOf = append(schema.AnyOf, &jsonschema.Schema{
				Type: typ,
			})
		}
	}

	// Object properties.
	for _, property := range schema.Properties {
		normalizeSchema(property)
	}

	for _, property := range schema.PatternProperties {
		normalizeSchema(property)
	}

	// Array schemas.
	normalizeSchema(schema.Items)
	normalizeSchema(schema.Contains)
	normalizeSchema(schema.AdditionalItems)
	normalizeSchema(schema.UnevaluatedItems)

	for _, item := range schema.ItemsArray {
		normalizeSchema(item)
	}

	for _, item := range schema.PrefixItems {
		normalizeSchema(item)
	}

	// Logical schemas.
	for _, item := range schema.AnyOf {
		normalizeSchema(item)
	}

	for _, item := range schema.OneOf {
		normalizeSchema(item)
	}

	for _, item := range schema.AllOf {
		normalizeSchema(item)
	}

	normalizeSchema(schema.Not)
	normalizeSchema(schema.If)
	normalizeSchema(schema.Then)
	normalizeSchema(schema.Else)

	// Definitions.
	for _, definition := range schema.Defs {
		normalizeSchema(definition)
	}

	for _, definition := range schema.Definitions {
		normalizeSchema(definition)
	}

	for _, dependency := range schema.DependencySchemas {
		normalizeSchema(dependency)
	}

	for _, dependency := range schema.DependentSchemas {
		normalizeSchema(dependency)
	}

	normalizeSchema(schema.AdditionalProperties)
	normalizeSchema(schema.PropertyNames)
	normalizeSchema(schema.UnevaluatedProperties)
	normalizeSchema(schema.ContentSchema)
}
